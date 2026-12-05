package app.linager.android.core

import java.io.Closeable
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.net.BindException
import java.net.InetAddress
import java.net.InetSocketAddress
import java.net.ServerSocket
import java.net.Socket
import java.security.KeyStore
import java.security.SecureRandom
import java.security.cert.CertificateException
import java.security.cert.X509Certificate
import java.util.Collections
import java.util.Date
import java.util.concurrent.Executors
import javax.net.ssl.SNIHostName
import javax.net.ssl.SSLContext
import javax.net.ssl.SSLSocket
import javax.net.ssl.TrustManagerFactory
import javax.net.ssl.X509TrustManager

// The intermediary on the phone of a web resource that is open (ios/App/Web/WebProxy.swift).

/** A connection of bytes: the tunnel to the resource, or TLS over it. */
interface ByteStream : Closeable {
    val input: InputStream
    val output: OutputStream
}

/** What a certificate says about itself. */
data class CertInfo(val subject: String, val issuer: String, val notAfter: Date?, val pin: String) {
    /** A certificate that signed itself. */
    val selfSigned get() = subject == issuer

    companion object {
        fun of(cert: X509Certificate) =
            CertInfo(nameOf(cert.subjectX500Principal.name), nameOf(cert.issuerX500Principal.name), cert.notAfter, fingerprintOf(cert.encoded))

        /** The common name of "CN=x,O=y" (RFC 2253), or the organization, or what stands first. */
        fun nameOf(distinguished: String): String {
            val parts = mutableListOf<Pair<String, String>>()
            val key = StringBuilder()
            val value = StringBuilder()
            var inValue = false
            var i = 0
            fun end() {
                if (key.isNotEmpty()) parts += key.toString().trim().uppercase() to value.toString()
                key.clear()
                value.clear()
                inValue = false
            }
            while (i < distinguished.length) {
                val c = distinguished[i]
                when {
                    c == '\\' && i + 1 < distinguished.length -> (if (inValue) value else key).append(distinguished[++i])
                    c == ',' || c == '+' -> end()
                    c == '=' && !inValue -> inValue = true
                    else -> (if (inValue) value else key).append(c)
                }
                i++
            }
            end()
            return parts.firstOrNull { it.first == "CN" }?.second ?: parts.firstOrNull { it.first == "O" }?.second ?: parts.firstOrNull()?.second.orEmpty()
        }
    }
}

/** The certificate a resource showed in the handshake, and whether it is valid for the name by the authorities of the phone. */
data class WebCertificate(val info: CertInfo?, val valid: Boolean)

/** Why a secure connection to a resource was refused. */
sealed class WebTlsError(message: String) : IOException(message) {
    class Changed : WebTlsError("changed")
    class Untrusted : WebTlsError("untrusted")
    class Failed(val why: String) : WebTlsError(why)
}

private fun isAddress(host: String) = ':' in host || host.matches(Regex("""\d{1,3}(\.\d{1,3}){3}"""))

/** Whether the certificate is one of this host: the names (or the addresses) it lists, a wildcard standing for one label. */
fun nameMatches(cert: X509Certificate, host: String): Boolean {
    val names = runCatching { cert.subjectAlternativeNames }.getOrNull() ?: return false
    if (isAddress(host)) {
        val wanted = runCatching { InetAddress.getByName(host) }.getOrNull() ?: return false
        return names.any { it[0] == 7 && runCatching { InetAddress.getByName(it[1] as String) }.getOrNull() == wanted }
    }
    val name = host.lowercase().trimEnd('.')
    return names.any { entry ->
        if (entry[0] != 2) return@any false
        val pattern = (entry[1] as String).lowercase().trimEnd('.')
        if (!pattern.startsWith("*.")) return@any pattern == name
        val rest = pattern.substring(1)
        rest.count { it == '.' } >= 2 && name.endsWith(rest) && name.length > rest.length && '.' !in name.dropLast(rest.length)
    }
}

/** The judgement of the platform: a chain to a trusted authority, and a certificate of this name. */
fun interface SystemTrust {
    fun trusts(chain: Array<X509Certificate>, authType: String, host: String): Boolean
}

val DefaultTrust = SystemTrust { chain, authType, host ->
    runCatching {
        val factory = TrustManagerFactory.getInstance(TrustManagerFactory.getDefaultAlgorithm())
        factory.init(null as KeyStore?)
        factory.trustManagers.filterIsInstance<X509TrustManager>().first().checkServerTrusted(chain, authType)
    }.isSuccess && nameMatches(chain[0], host)
}

/**
 * A listener of the loopback that carries every connection of the web view to the address of a resource through the tunnel of the server and
 * its agent. Any application of the phone can reach a port of the loopback, so a request is carried only when it brings the cookie `key` that
 * only our web view was given; nothing is opened to the server before that. The head of a request is rewritten for the resource (WebHead), the
 * rest is bytes both ways. For https the TLS of the phone runs over the tunnel and the certificate is judged as the desktop application judges
 * it: "pin" accepts only the fingerprint the server keeps, "verify" a certificate valid for the name, "off" any.
 */
class WebProxy(
    private val target: WebTarget,
    private val tlsMode: String,
    private val tlsPin: String,
    val key: String,
    /** A new tunnel to the resource; called on a thread of the proxy, may take its time. */
    private val open: () -> ByteStream,
    /** What the page shows when the resource could not be reached. */
    private val explain: (Throwable) -> String = { it.message.orEmpty() },
    private val system: SystemTrust = DefaultTrust,
) : Closeable {
    private val threads = Executors.newCachedThreadPool { run -> Thread(run, "web-proxy").apply { isDaemon = true } }
    private val listeners = mutableListOf<ServerSocket>()
    private val held: MutableSet<Closeable> = Collections.synchronizedSet(mutableSetOf())
    private var clients = 0
    @Volatile private var closed = false

    /** For an https address: a connection is made and its certificate judged now, so that a refusal is told on the screen of the resource. */
    fun check(): WebCertificate? {
        if (!target.isSecure) return null
        val (stream, certificate) = secure(keep(open()))
        stream.close()
        return certificate
    }

    /**
     * Starts listening and says on which port. Both addresses of the loopback are taken: the web view may try either one of them for a name
     * under `localhost`, and none of them must be left to another application.
     */
    fun start(): Int {
        val v4 = InetAddress.getByAddress(byteArrayOf(127, 0, 0, 1))
        val v6 = InetAddress.getByAddress(ByteArray(16).also { it[15] = 1 })
        fun bind(address: InetAddress, port: Int) = ServerSocket().apply {
            try {
                bind(InetSocketAddress(address, port), 16)
            } catch (e: IOException) {
                close()
                throw e
            }
        }
        // a phone without the IPv6 loopback: nobody else can listen on it either
        val hasV6 = runCatching { bind(v6, 0).close() }.isSuccess
        var failure: IOException = BindException("no port")
        repeat(8) {
            val first = bind(v4, 0)
            try {
                val second = if (hasV6) bind(v6, first.localPort) else null
                synchronized(listeners) {
                    listeners += listOfNotNull(first, second)
                    if (closed) listeners.forEach { it.close() }
                }
                listOfNotNull(first, second).forEach { listener -> threads.execute { accept(listener) } }
                return first.localPort
            } catch (e: IOException) {
                first.close()
                failure = e
            }
        }
        throw failure
    }

    override fun close() {
        synchronized(listeners) {
            closed = true
            listeners.forEach { runCatching { it.close() } }
        }
        synchronized(held) { held.toList() }.forEach { runCatching { it.close() } }
        held.clear()
        threads.shutdown()
    }

    private fun <T : Closeable> keep(thing: T): T {
        held.add(thing)
        if (closed) {
            thing.close()
            throw IOException("closed")
        }
        return thing
    }

    private fun drop(thing: Closeable) {
        held.remove(thing)
        runCatching { thing.close() }
    }

    private fun accept(listener: ServerSocket) {
        while (!closed) {
            val client = try { listener.accept() } catch (e: IOException) { return }
            val room = synchronized(this) { (clients < CLIENTS).also { if (it) clients++ } }
            if (!room) {
                runCatching { client.close() }
                continue
            }
            val run = Runnable {
                try {
                    serve(client)
                } catch (e: Exception) {
                    // the connection ended
                } finally {
                    drop(client)
                    synchronized(this) { clients-- }
                }
            }
            runCatching {
                keep(client)
                threads.execute(run)
            }.onFailure { drop(client) }
        }
    }

    private fun serve(client: Socket) {
        // the head of the request is read whole, checked, rewritten and sent first
        client.soTimeout = HEAD_TIMEOUT
        val input = client.getInputStream()
        val buffer = ByteArray(HEAD_LIMIT)
        var length = 0
        var end = -1
        while (end < 0) {
            if (length == buffer.size) return
            val n = input.read(buffer, length, buffer.size - length)
            if (n < 0) return
            length += n
            end = WebHead.end(buffer, length)
        }
        val head = WebHead.rewrite(buffer.copyOf(end), target, key)
        if (!head.allowed) return reply(client, "403 Forbidden", "")
        val up = try {
            upstream()
        } catch (e: Exception) {
            return reply(client, "502 Bad Gateway", explain(e))
        }
        try {
            client.soTimeout = 0
            up.output.write(head.data)
            if (length > end) up.output.write(buffer, end, length - end)
            up.output.flush()
            // the resource to the web view
            threads.execute {
                try {
                    pipe(up.input, client.getOutputStream())
                } catch (e: IOException) {
                    // either side ended
                } finally {
                    drop(client)
                }
            }
            // the web view to the resource
            pipe(input, up.output)
        } finally {
            drop(up)
        }
    }

    private fun reply(client: Socket, status: String, text: String) {
        val body = text.toByteArray()
        val head = "HTTP/1.1 $status\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Length: ${body.size}\r\nConnection: close\r\n\r\n"
        client.getOutputStream().apply {
            write(head.toByteArray())
            write(body)
            flush()
        }
    }

    private fun upstream(): ByteStream {
        val tunnel = keep(open())
        return if (target.isSecure) secure(tunnel).first else tunnel
    }

    /**
     * TLS of the phone over a tunnel. The sockets of Android run TLS over a socket of their own, so a pair of loopback connections stands
     * between: what the TLS client writes comes out at the other end of the pair and goes into the tunnel, and back.
     */
    private fun secure(under: ByteStream): Pair<ByteStream, WebCertificate> {
        var near: Socket? = null
        var far: Socket? = null
        var seen: WebCertificate? = null
        var refusal: WebTlsError? = null
        fun end() {
            listOfNotNull(near, far, under).forEach(::drop)
        }
        try {
            val loopback = InetAddress.getByAddress(byteArrayOf(127, 0, 0, 1))
            ServerSocket(0, 4, loopback).use { server ->
                server.soTimeout = 5_000
                val mine = keep(Socket(loopback, server.localPort))
                near = mine
                // only our own end of the pair is taken: another application may knock at the same port
                while (far == null) {
                    val other = server.accept()
                    if (other.port == mine.localPort) far = keep(other) else other.close()
                }
            }
            val outer = near!!
            val inner = far!!
            threads.execute { carry(under.input, inner.getOutputStream(), inner) }
            threads.execute { carry(inner.getInputStream(), under.output, under) }

            val judge = object : X509TrustManager {
                override fun checkServerTrusted(chain: Array<X509Certificate>?, authType: String?) {
                    val leaf = chain?.firstOrNull() ?: throw CertificateException("no certificate")
                    val valid = system.trusts(chain, authType.orEmpty().ifEmpty { "RSA" }, target.host)
                    seen = WebCertificate(runCatching { CertInfo.of(leaf) }.getOrNull(), valid)
                    refusal = when {
                        tlsMode == "pin" && (tlsPin.isEmpty() || fingerprintOf(leaf.encoded) != tlsPin) -> WebTlsError.Changed()
                        tlsMode == "verify" && !valid -> WebTlsError.Untrusted()
                        else -> null
                    }
                    refusal?.let { throw CertificateException(it.message) }
                }

                override fun checkClientTrusted(chain: Array<X509Certificate>?, authType: String?) = throw CertificateException("not a server")

                override fun getAcceptedIssuers(): Array<X509Certificate> = emptyArray()
            }
            val context = SSLContext.getInstance("TLS").apply { init(null, arrayOf(judge), SecureRandom()) }
            val tls = context.socketFactory.createSocket(outer, target.host, target.port, true) as SSLSocket
            tls.enabledProtocols = tls.supportedProtocols.filter { it == "TLSv1.2" || it == "TLSv1.3" }.toTypedArray()
            // a name goes into the handshake (SNI), an address does not
            if (!isAddress(target.host)) {
                runCatching { SNIHostName(target.host) }.getOrNull()?.let { name -> tls.sslParameters = tls.sslParameters.apply { serverNames = listOf(name) } }
            }
            // a resource that does not answer the handshake
            outer.soTimeout = 15_000
            tls.startHandshake()
            outer.soTimeout = 0
            val certificate = seen ?: throw WebTlsError.Failed("")
            val stream = object : ByteStream {
                override val input: InputStream = tls.inputStream
                override val output: OutputStream = tls.outputStream
                override fun close() {
                    held.remove(this)
                    // the sockets under TLS are closed first: closing TLS itself may wait for the other side
                    end()
                    runCatching { tls.close() }
                }
            }
            return keep(stream) to certificate
        } catch (e: Exception) {
            end()
            throw refusal ?: e as? WebTlsError ?: WebTlsError.Failed(e.message.orEmpty())
        }
    }

    private fun carry(from: InputStream, to: OutputStream, close: Closeable) {
        try {
            pipe(from, to)
        } catch (e: IOException) {
            // either side ended
        } finally {
            runCatching { close.close() }
        }
    }

    private fun pipe(from: InputStream, to: OutputStream) {
        val chunk = ByteArray(32 * 1024)
        while (true) {
            val n = from.read(chunk)
            if (n < 0) return
            to.write(chunk, 0, n)
            to.flush()
        }
    }

    private companion object {
        const val HEAD_LIMIT = 64 * 1024
        const val HEAD_TIMEOUT = 60_000
        const val CLIENTS = 48
    }
}
