package app.linager.android.core

import java.net.InetAddress
import java.security.MessageDigest
import java.security.Provider
import java.security.SecureRandom
import java.security.cert.CertificateException
import java.security.cert.X509Certificate
import java.util.Base64
import java.util.concurrent.TimeUnit
import javax.net.ssl.SSLContext
import javax.net.ssl.X509TrustManager
import okhttp3.HttpUrl
import okhttp3.OkHttpClient
import okhttp3.Request
import org.conscrypt.Conscrypt

/** The address of a server: the host and the port of the application (not the agent port). */
data class Endpoint(val host: String, val port: Int) {
    /** "host:port", an IPv6 literal in brackets. */
    val display: String get() = if (':' in host) "[$host]:$port" else "$host:$port"

    /** `path` may carry its query, the values already percent-encoded. Null: not an address. */
    fun url(path: String): HttpUrl? = runCatching {
        val builder = HttpUrl.Builder().scheme("https").host(host).port(port)
        val head = path.substringBefore('?').removePrefix("/")
        // a part that carries an escape of its own (a name with a backslash) is taken as it is
        if ('%' in head) builder.addEncodedPathSegments(head) else builder.addPathSegments(head)
        if ('?' in path) builder.encodedQuery(path.substringAfter('?'))
        builder.build()
    }.getOrNull()

    companion object {
        /** What the connect screen typed: an address (a scheme, a port and a path are tolerated and cut) and a port. */
        fun parse(address: String, port: String): Endpoint? {
            var a = address.trim()
            if ("://" in a) a = a.substringAfter("://")
            a = a.substringBefore('/')
            var typed: Int? = null
            if (a.startsWith("[")) {
                val close = a.indexOf(']')
                if (close < 0) return null
                val rest = a.substring(close + 1)
                if (rest.startsWith(":")) typed = rest.drop(1).toIntOrNull()
                a = a.substring(1, close)
            } else if (a.count { it == ':' } == 1) {
                typed = a.substringAfter(':').toIntOrNull()
                a = a.substringBefore(':')
            }
            if (a.isEmpty() || ' ' in a) return null
            val p = typed ?: port.trim().toIntOrNull() ?: return null
            if (p !in 1..65535) return null
            return Endpoint(a, p).takeIf { it.url("api/me") != null }
        }
    }
}

/** Whether the address is one of the local network (Android 17 asks the person before an application reaches it). It resolves the name. */
fun isLocalAddress(host: String): Boolean = runCatching {
    InetAddress.getAllByName(host).any { a ->
        val b = a.address
        a.isSiteLocalAddress || a.isLinkLocalAddress ||
            // unique local addresses of IPv6, and the shared range of 100.64.0.0/10 (overlay networks)
            (b.size == 16 && (b[0].toInt() and 0xFE) == 0xFC) || (b.size == 4 && b[0].toInt() == 100 && (b[1].toInt() and 0xC0) == 64)
    }
}.getOrDefault(false)

/** "SHA256:<base64>" of the DER bytes of a certificate: the form the server, the installer and the other applications show. */
fun fingerprintOf(der: ByteArray): String =
    "SHA256:" + Base64.getEncoder().withoutPadding().encodeToString(MessageDigest.getInstance("SHA-256").digest(der))

/**
 * The TLS of the connections to a Linager server: Conscrypt, bundled with the application, offers the hybrid post-quantum key exchange
 * (X25519MLKEM768), which the TLS of Android does not give an application on every phone. Null when its library cannot be loaded: the
 * TLS of the system then connects as before, and the server shows the connection as classical.
 */
val serverTls: Provider? by lazy { runCatching { Conscrypt.newProvider() }.getOrNull() }

/**
 * One certificate is trusted: the one with the pinned fingerprint. There is no chain to verify, the pin is the trust (as in the other
 * applications and in SSH). Without a pin nothing is accepted: the fingerprint is only read.
 */
class PinTrust(pinned: String?, private val moved: ((String) -> Unit)? = null) : X509TrustManager {
    // moves when the server replaces its certificate and the pinned one signed the new one
    @Volatile private var pinned = pinned
    @Volatile var seen: String? = null
        private set
    @Volatile var mismatched = false
        private set

    override fun checkServerTrusted(chain: Array<out X509Certificate>?, authType: String?) {
        val leaf = chain?.firstOrNull() ?: throw CertificateException("no certificate")
        seen = Successor.identity(leaf)
        val want = pinned ?: throw CertificateException("probe")
        val now = Successor.accept(leaf, want)
        if (now == null) {
            mismatched = true
            throw CertificateException("the certificate is not the pinned one")
        }
        if (now != want) {
            pinned = now
            moved?.invoke(now)
        }
    }

    override fun checkClientTrusted(chain: Array<out X509Certificate>?, authType: String?) = throw CertificateException("not a server")

    override fun getAcceptedIssuers(): Array<X509Certificate> = emptyArray()

    /** A client whose every connection is judged by this pin before a byte of a request is sent. */
    fun client(): OkHttpClient.Builder {
        val context = (serverTls?.let { SSLContext.getInstance("TLS", it) } ?: SSLContext.getInstance("TLS"))
            .apply { init(null, arrayOf(this@PinTrust), SecureRandom()) }
        return OkHttpClient.Builder()
            .sslSocketFactory(context.socketFactory, this)
            // the name in a certificate that a Linager server made itself says nothing: the fingerprint is what is compared
            .hostnameVerifier { _, _ -> true }
            .followRedirects(false)
            .connectTimeout(10, TimeUnit.SECONDS)
    }
}

/** "Trust on first use": reads the fingerprint of the certificate a server shows, without sending anything. */
fun probeFingerprint(endpoint: Endpoint): String {
    val url = endpoint.url("api/me") ?: throw LinagerError.Unreachable("bad address")
    val trust = PinTrust(null)
    val client = trust.client().connectTimeout(8, TimeUnit.SECONDS).callTimeout(10, TimeUnit.SECONDS).build()
    try {
        client.newCall(Request.Builder().url(url).build()).execute().close()
    } catch (e: Exception) {
        trust.seen?.let { return it }
        throw LinagerError.Unreachable(describe(e))
    } finally {
        client.connectionPool.evictAll()
    }
    throw LinagerError.Unreachable("no certificate")
}

/** The error of a request as a line a person can read out. */
fun describe(e: Throwable): String = listOfNotNull(e.javaClass.simpleName, e.message, e.cause?.message).distinct().joinToString("; ")
