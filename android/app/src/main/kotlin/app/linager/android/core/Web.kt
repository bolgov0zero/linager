package app.linager.android.core

import java.security.SecureRandom
import java.util.Base64
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

// Web resources: a web interface that only a server can reach, opened through the intermediary of that server (ios/Sources/LinagerKit/Web.swift,
// WebAuth.swift). The page of the phone talks to a port of the loopback, WebProxy.kt carries it on.

/** The address of a web resource, split into what the application needs. */
data class WebTarget(val scheme: String, val host: String, val port: Int, val path: String) {
    val isSecure get() = scheme == "https"

    /** The value of `Host` the resource expects: the port only when it is not the one of the scheme, an IPv6 literal in brackets. */
    val hostHeader: String
        get() {
            val name = if (':' in host) "[$host]" else host
            return if (port == if (isSecure) 443 else 80) name else "$name:$port"
        }

    companion object {
        /** Null: not an address of http or https. An address without a scheme is http. */
        fun of(address: String): WebTarget? {
            val raw = address.trim()
            val url = (if ("://" in raw) raw else "http://$raw").toHttpUrlOrNull() ?: return null
            val query = url.encodedQuery?.let { "?$it" }.orEmpty()
            return WebTarget(url.scheme, url.host, url.port, url.encodedPath + query)
        }
    }
}

/** The head of a request on its way from the page to the resource. */
object WebHead {
    /** The cookie that tells our own page from any other application of the phone that finds the port. */
    const val KEY_COOKIE = "linager_web_key"

    /** The place after the empty line that ends a head, or -1 while the head is not complete. */
    fun end(buffer: ByteArray, length: Int = buffer.size): Int {
        var i = 0
        while (i + 4 <= length) {
            if (buffer[i] == CR && buffer[i + 1] == LF && buffer[i + 2] == CR && buffer[i + 3] == LF) return i + 4
            i++
        }
        return -1
    }

    class Rewritten(val data: ByteArray, val upgrade: Boolean, val allowed: Boolean)

    /**
     * The head with `Host` set for the resource (a server with several sites, or one that checks it, answers another page to the name of the
     * loopback). Every request but an upgrade (a WebSocket) is asked to close its connection, so that the next one gets its own head and its
     * own check. `key`: the cookie that must be there; it is taken out and never reaches the resource.
     */
    fun rewrite(head: ByteArray, target: WebTarget, key: String): Rewritten {
        // one byte, one character: what is not rewritten goes on as it came
        val lines = String(head, Charsets.ISO_8859_1).split("\r\n").dropLastWhile { it.isEmpty() }.toMutableList()
        if (lines.isEmpty()) return Rewritten(head, false, false)
        val request = lines.removeAt(0)
        val upgrade = lines.any { it.startsWith("upgrade:", ignoreCase = true) }
        val out = mutableListOf(request)
        var sawHost = false
        var allowed = false
        for (line in lines) {
            when {
                line.startsWith("host:", ignoreCase = true) -> {
                    if (!sawHost) out += "Host: " + target.hostHeader
                    sawHost = true
                }
                line.startsWith("cookie:", ignoreCase = true) -> {
                    val rest = mutableListOf<String>()
                    for (pair in line.substringAfter(':').split(';').map { it.trim() }.filter { it.isNotEmpty() }) {
                        if (pair.substringBefore('=') == KEY_COOKIE) allowed = allowed || same(pair.substringAfter('='), key) else rest += pair
                    }
                    if (rest.isNotEmpty()) out += "Cookie: " + rest.joinToString("; ")
                }
                !upgrade && CLOSING.any { line.startsWith(it, ignoreCase = true) } -> {}
                else -> out += line
            }
        }
        if (!sawHost) out += "Host: " + target.hostHeader
        if (!upgrade) out += "Connection: close"
        return Rewritten((out.joinToString("\r\n") + "\r\n\r\n").toByteArray(Charsets.ISO_8859_1), upgrade, allowed)
    }

    private fun same(a: String, b: String) = java.security.MessageDigest.isEqual(a.toByteArray(), b.toByteArray())

    private val CLOSING = listOf("connection:", "proxy-connection:", "keep-alive:")
    private const val CR = '\r'.code.toByte()
    private const val LF = '\n'.code.toByte()
}

/** A secret of one opening of a resource. */
fun webKey(): String = ByteArray(24).also { SecureRandom().nextBytes(it) }.let { Base64.getUrlEncoder().withoutPadding().encodeToString(it) }

/** The steps of the scale of a page (the ones of the iPhone application). */
object WebZoom {
    val steps = listOf(0.5, 0.67, 0.75, 0.8, 0.9, 1.0, 1.1, 1.25, 1.5, 1.75, 2.0, 2.5, 3.0)

    fun next(value: Double, up: Boolean): Double =
        if (up) steps.firstOrNull { it > value + 0.001 } ?: value else steps.lastOrNull { it < value - 0.001 } ?: value
}

/** What the person is asked for. `wrong`: the name and the password that were sent were refused. */
data class WebPrompt(val id: Int, val realm: String, val wrong: Boolean)

/**
 * The requests for a sign-in (HTTP Basic or Digest) of one open resource: one question at a time, every request of the same realm gets the
 * same answer, and what was typed is kept in memory only, for as long as the resource is open. The web view does the signing itself.
 */
class WebAuth(private val changed: (WebPrompt?) -> Unit = {}) {
    private class Waiting(val realm: String, val wrong: Boolean, val answer: (Pair<String, String>?) -> Unit)

    var prompt: WebPrompt? = null
        private set(value) {
            field = value
            changed(value)
        }

    private val waiting = mutableListOf<Waiting>()
    private val known = mutableMapOf<String, Pair<String, String>>()
    // the realms that were answered from memory since the page was asked for: a second challenge means the answer was refused
    private val sent = mutableSetOf<String>()
    private val declined = mutableSetOf<String>()
    private var serial = 0

    /** A challenge of the resource itself. `answer` is called once: with the name and the password, or with null to let the page show the refusal. */
    fun handle(realm: String, answer: (Pair<String, String>?) -> Unit) {
        var wrong = false
        val kept = known[realm]
        if (kept != null) {
            if (sent.add(realm)) return answer(kept)
            known.remove(realm)
            wrong = true
        }
        // the person closed the question: the page shows the answer of the resource until it is loaded again
        if (realm in declined) return answer(null)
        waiting += Waiting(realm, wrong, answer)
        if (prompt == null) askNext()
    }

    fun submit(id: Int, user: String, password: String) {
        val p = prompt?.takeIf { it.id == id } ?: return
        val credential = user to password
        known[p.realm] = credential
        sent.add(p.realm)
        resolve(p.realm, credential)
    }

    fun cancel(id: Int) {
        val p = prompt?.takeIf { it.id == id } ?: return
        declined += p.realm
        resolve(p.realm, null)
    }

    /** A new page was asked for: a question that was closed may be asked again, a password kept is tried again. */
    fun navigationStarted() {
        declined.clear()
        sent.clear()
    }

    /** The resource is closed or opened anew: nothing stays, and every request that waits is let go. */
    fun reset() {
        val left = waiting.toList()
        waiting.clear()
        known.clear()
        sent.clear()
        declined.clear()
        prompt = null
        left.forEach { it.answer(null) }
    }

    private fun resolve(realm: String, credential: Pair<String, String>?) {
        val done = waiting.filter { it.realm == realm }
        waiting.removeAll { it.realm == realm }
        prompt = null
        askNext()
        done.forEach { it.answer(credential) }
    }

    private fun askNext() {
        val first = waiting.firstOrNull() ?: return
        serial += 1
        prompt = WebPrompt(serial, first.realm, first.wrong)
    }
}
