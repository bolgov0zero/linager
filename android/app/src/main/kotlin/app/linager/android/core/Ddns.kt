package app.linager.android.core

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.serialization.Serializable
import okhttp3.HttpUrl.Companion.toHttpUrl
import okhttp3.OkHttpClient
import okhttp3.Request
import java.io.IOException
import java.util.concurrent.TimeUnit
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlinx.coroutines.suspendCancellableCoroutine

// DDNS (Settings, "DDNS"): the phone tells DuckDNS its address, so that the name in the list of "Access to the server" follows it. The call goes straight
// to DuckDNS, not through the Linager server. The token is a secret: it is kept in the secure store, never logged and never shown but in its own field.

/** What made an update: the application was opened, the button, the network changed, the timer of the background. */
enum class DdnsSource(val wire: String) {
    START("start"), MANUAL("manual"), NETWORK("network"), BACKGROUND("background");

    companion object {
        fun of(wire: String) = entries.firstOrNull { it.wire == wire } ?: START
    }
}

/** What the person sees of the state. */
enum class DdnsState { UNSET, WAITING, OK, ERROR }

/** Why the last call did not work. */
enum class DdnsFailure { REJECTED, OFFLINE }

/** One line of the history. */
@Serializable
data class DdnsEntry(val t: Long, val ip: String, val source: String, val changed: Boolean = false)

/** What is kept between starts (without the token). */
@Serializable
data class DdnsSaved(
    val on: Boolean = false, val name: String = "", val ip: String = "", val last: Long = 0, val ok: Boolean = false,
    val history: List<DdnsEntry> = emptyList(),
)

interface DdnsStore {
    fun load(): DdnsSaved
    fun save(saved: DdnsSaved)
    fun token(): String
    fun saveToken(token: String)
}

/** What DuckDNS answered. */
sealed interface DdnsReply {
    /** `ip` is the IPv4 the call came from, or the IPv6 when there is no IPv4; "" when DuckDNS said none. */
    data class Updated(val ip: String) : DdnsReply
    data object Rejected : DdnsReply
}

fun interface DdnsFetch {
    /** Throws [IOException] when DuckDNS cannot be reached. */
    suspend fun update(name: String, token: String): DdnsReply
}

object DdnsName {
    private const val SUFFIX = ".duckdns.org"
    private val valid = Regex("[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?")

    /** What was typed or pasted, as the name DuckDNS knows: no spaces, no address around it, no ".duckdns.org", lower case. */
    fun normalize(raw: String): String {
        var s = raw.trim().lowercase().replace(" ", "")
        s = s.removePrefix("https://").removePrefix("http://").substringBefore('/').trimEnd('.')
        if (s.endsWith(SUFFIX)) s = s.removeSuffix(SUFFIX)
        return s
    }

    fun isValid(name: String) = valid.matches(name)
}

object DuckDns {
    /** The answer: the first line OK or KO; after OK the IPv4, the IPv6 (either may be empty) and UPDATED or NOCHANGE. Null when it is neither. */
    fun parse(text: String): DdnsReply? {
        val lines = text.trim().lines().map { it.trim() }
        return when (lines.firstOrNull()) {
            "OK" -> {
                val words = setOf("UPDATED", "NOCHANGE")
                val v4 = lines.getOrNull(1).orEmpty().takeIf { it !in words }.orEmpty()
                val v6 = lines.getOrNull(2).orEmpty().takeIf { it !in words }.orEmpty()
                DdnsReply.Updated(v4.ifEmpty { v6 })
            }
            "KO" -> DdnsReply.Rejected
            else -> null
        }
    }

    private val http: OkHttpClient by lazy {
        OkHttpClient.Builder().callTimeout(15, TimeUnit.SECONDS).connectTimeout(8, TimeUnit.SECONDS).followRedirects(false).build()
    }

    /** The real call: HTTPS to duckdns.org with the trust of the system, the address of the caller is the one DuckDNS sees. */
    val fetch = DdnsFetch { name, token ->
        val url = "https://www.duckdns.org/update".toHttpUrl().newBuilder()
            .addQueryParameter("domains", name).addQueryParameter("token", token).addQueryParameter("verbose", "true").build()
        val call = http.newCall(Request.Builder().url(url).build())
        suspendCancellableCoroutine<DdnsReply> { cont ->
            cont.invokeOnCancellation { call.cancel() }
            call.enqueue(object : okhttp3.Callback {
                override fun onFailure(call: okhttp3.Call, e: IOException) {
                    // the message of an OkHttp error may carry the address of the request, and the token is in it: it is not passed on
                    cont.resumeWithException(IOException("unreachable"))
                }

                override fun onResponse(call: okhttp3.Call, response: okhttp3.Response) {
                    response.use {
                        val text = it.peekBody(2048).string()
                        val parsed = parse(text)
                        if (parsed == null) cont.resumeWithException(IOException("unreadable")) else cont.resume(parsed)
                    }
                }
            })
        }
    }
}

/** "5 s ago", "3 min ago": the unit and the number, for the words of the screen. */
fun ddnsAgo(seconds: Long): Pair<String, Int> = when {
    seconds < 10 -> "now" to 0
    seconds < 60 -> "s" to seconds.toInt()
    seconds < 3600 -> "m" to (seconds / 60).toInt()
    seconds < 86400 -> "h" to (seconds / 3600).toInt()
    else -> "d" to (seconds / 86400).toInt()
}

/** The whole of the page: the switch, the name and the token, the state of the last call and the history. */
class DdnsModel(private val store: DdnsStore, private val fetch: DdnsFetch, private val now: () -> Long = System::currentTimeMillis) {
    private val saved = store.load()
    var on by mutableStateOf(saved.on)
        private set
    var name by mutableStateOf(saved.name)
        private set
    var token by mutableStateOf(store.token())
        private set
    var ip by mutableStateOf(saved.ip)
        private set
    /** Milliseconds of the last good call; 0 when there was none. */
    var last by mutableStateOf(saved.last)
        private set
    var history by mutableStateOf(saved.history)
        private set
    var busy by mutableStateOf(false)
        private set
    var failure by mutableStateOf<DdnsFailure?>(null)
        private set
    private var ok by mutableStateOf(saved.ok)
    private var attemptAt = 0L

    val configured get() = DdnsName.isValid(name) && token.isNotBlank()
    /** The background work is needed: it is on and there is something to send. */
    val active get() = on && configured
    val state: DdnsState
        get() = when {
            !configured -> DdnsState.UNSET
            failure != null -> DdnsState.ERROR
            ok -> DdnsState.OK
            else -> DdnsState.WAITING
        }

    private fun persist() = store.save(DdnsSaved(on, name, ip, last, ok, history))

    suspend fun turn(value: Boolean) {
        if (on == value) return
        on = value
        persist()
        if (value && configured) refresh(DdnsSource.START)
    }

    fun rename(raw: String) {
        val next = DdnsName.normalize(raw)
        if (next == name) return
        name = next
        credentialsChanged()
    }

    fun retoken(raw: String) {
        val next = raw.trim()
        if (next == token) return
        token = next
        store.saveToken(next)
        credentialsChanged()
    }

    private fun credentialsChanged() {
        failure = null
        ok = false
        persist()
    }

    /**
     * Tells DuckDNS the address. Calls that nobody asked for (the start, the network, the timer) wait 20 seconds after the last one; the button never waits.
     * The history gets a line for a start or a press, and for any other cause only when the address changed. The time of the last call moves on every good one.
     */
    suspend fun refresh(source: DdnsSource) {
        if (!configured || busy) return
        val at = now()
        if (source != DdnsSource.MANUAL && at - attemptAt < THROTTLE_MS) return
        attemptAt = at
        busy = true
        try {
            when (val reply = try { fetch.update(name, token) } catch (e: IOException) { null }) {
                is DdnsReply.Updated -> {
                    val fresh = reply.ip.ifEmpty { ip }
                    val changed = ip.isNotEmpty() && fresh.isNotEmpty() && fresh != ip
                    if (source == DdnsSource.START || source == DdnsSource.MANUAL || changed) {
                        history = (listOf(DdnsEntry(now(), fresh, source.wire, changed)) + history).take(KEEP)
                    }
                    ip = fresh
                    last = now()
                    ok = true
                    failure = null
                }
                DdnsReply.Rejected -> {
                    ok = false
                    failure = DdnsFailure.REJECTED
                }
                // a network that goes and comes is no reason to turn a working page red; the person who pressed the button is told
                null -> if (source == DdnsSource.MANUAL || !ok) failure = DdnsFailure.OFFLINE
            }
            persist()
        } finally {
            busy = false
        }
    }

    companion object {
        const val THROTTLE_MS = 20_000L
        const val KEEP = 20
    }
}

/**
 * The background work is one for the connections and for DDNS (a service with a notification keeps the process): it is allowed by one switch,
 * and it runs while there is a connection to hold or DDNS is on.
 */
fun holdsInBackground(wanted: Boolean, connections: Int, ddns: Boolean) = wanted && (connections > 0 || ddns)

/** The one switch of the background work (Settings, "Background work"): on until the person turns it off. */
class BackgroundWork(initial: Boolean, private val save: (Boolean) -> Unit) {
    var wanted by mutableStateOf(initial)
        private set

    fun set(value: Boolean) {
        wanted = value
        save(value)
    }
}
