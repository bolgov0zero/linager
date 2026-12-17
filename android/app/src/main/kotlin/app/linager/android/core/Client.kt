package app.linager.android.core

import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.launch
import java.io.File
import java.io.IOException
import java.io.InputStream
import java.net.URLEncoder
import java.security.SecureRandom
import java.util.Base64
import java.util.concurrent.TimeUnit
import kotlin.coroutines.resume
import kotlin.coroutines.resumeWithException
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import okhttp3.Call
import okhttp3.Callback
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.Request
import okhttp3.RequestBody
import okio.BufferedSink
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import okhttp3.WebSocketListener

/** A field the application does not know is skipped, a null where a value has a default takes the default. */
val Wire = Json {
    ignoreUnknownKeys = true
    coerceInputValues = true
    explicitNulls = false
}

/** What the application tells the server about itself (the header `X-Linager-Client`). */
data class ClientInfo(val app: String, val os: String, val model: String) {
    /** A query string: `platform=android&app=1.13.3&os=16&model=Pixel%209`. */
    val header: String
        get() = listOf("platform" to "android", "app" to app, "os" to os, "model" to model).filter { it.second.isNotEmpty() }
            .joinToString("&") { (k, v) -> "$k=" + URLEncoder.encode(v, "UTF-8").replace("+", "%20") }
}

/** The identity of this installation to one server: a secret token only this phone has. The server keeps a hash of it. */
data class DeviceIdentity(val token: String, val info: ClientInfo) {
    companion object {
        /** 32 random bytes, base64url without padding (43 characters). */
        fun makeToken(): String = ByteArray(32).also { SecureRandom().nextBytes(it) }.let { Base64.getUrlEncoder().withoutPadding().encodeToString(it) }
    }
}

private const val COOKIE = "linager_session"

/** The connection to one server: TLS pinned to a fingerprint, the session cookie kept by hand, so it can be stored encrypted. */
class LinagerClient(
    private val endpoint: Endpoint, fingerprint: String, credentials: Credentials = Credentials(), private val device: DeviceIdentity? = null,
    // told the new fingerprint when the server replaced its certificate
    moved: ((String) -> Unit)? = null,
) : LinagerApi {
    private val trust = PinTrust(fingerprint, moved)
    private val http = trust.client().readTimeout(60, TimeUnit.SECONDS).callTimeout(30, TimeUnit.SECONDS).build()
    // the stream of events has no end: only the silence between two bytes is limited (the server pings every 15 seconds)
    private val stream = http.newBuilder().callTimeout(0, TimeUnit.SECONDS).build()

    @Volatile private var token = credentials.token
    @Volatile private var csrf = credentials.csrf

    override fun credentials() = Credentials(token, csrf)

    private fun request(method: String, path: String, body: String? = null): Request {
        val url = endpoint.url(path) ?: throw LinagerError.Unreachable("bad address")
        val builder = Request.Builder().url(url).header("Accept", "application/json").header("User-Agent", "Linager-Android")
        token?.let { builder.header("Cookie", "$COOKIE=$it") }
        device?.let {
            builder.header("X-Linager-Device", it.token)
            builder.header("X-Linager-Client", it.info.header)
        }
        if (method != "GET") csrf?.let { builder.header("X-CSRF-Token", it) }
        return builder.method(method, if (method == "GET") null else (body ?: "{}").toRequestBody("application/json".toMediaType())).build()
    }

    private fun failure(e: Throwable): LinagerError =
        if (trust.mismatched) LinagerError.PinMismatch(trust.seen) else LinagerError.Unreachable(describe(e))

    private suspend fun execute(call: Call): Response = suspendCancellableCoroutine { next ->
        next.invokeOnCancellation { call.cancel() }
        call.enqueue(object : Callback {
            override fun onFailure(call: Call, e: IOException) = next.resumeWithException(failure(e))
            override fun onResponse(call: Call, response: Response) = next.resume(response) { _, r, _ -> r.close() }
        })
    }

    /** The session cookie of an answer: kept, or dropped when the server clears it. */
    private fun takeCookie(response: Response) {
        for (line in response.headers("Set-Cookie")) {
            val pair = line.substringBefore(';')
            if (pair.substringBefore('=').trim() == COOKIE) token = pair.substringAfter('=').trim().ifEmpty { null }
        }
    }

    private suspend fun send(method: String, path: String, body: String? = null): String {
        val response = execute(http.newCall(request(method, path, body)))
        return withContext(Dispatchers.IO) {
            response.use {
                takeCookie(it)
                val text = try { it.body.string() } catch (e: IOException) { throw failure(e) }
                if (!it.isSuccessful) throw LinagerError.fromStatus(it.code, errorMessage(text))
                text
            }
        }
    }

    private inline fun <reified T> read(text: String): T = try {
        Wire.decodeFromString<T>(text)
    } catch (e: IllegalArgumentException) {
        throw LinagerError.BadResponse
    }

    private fun errorMessage(text: String): String {
        @Serializable data class E(val error: String? = null)
        return runCatching { Wire.decodeFromString<E>(text).error }.getOrNull() ?: text.trim()
    }

    /** An id is a part of a path: nothing in it may start another part or a query. */
    private fun part(id: String): String {
        if (id.isEmpty() || id == "." || id == ".." || id.any { it == '/' || it == '\\' || it == '?' || it == '#' || it == '%' }) throw LinagerError.BadResponse
        return id
    }

    override suspend fun login(login: String, password: String, totp: String?): SessionInfo {
        @Serializable data class Body(val login: String, val password: String, val totp: String? = null)
        val info = read<SessionInfo>(send("POST", "api/login", Wire.encodeToString(Body(login, password, totp))))
        csrf = info.csrf
        return info
    }

    override suspend fun me(): SessionInfo = read<SessionInfo>(send("GET", "api/me")).also { csrf = it.csrf }

    override suspend fun dashboard(): List<ServerCard> {
        @Serializable data class Reply(val items: List<ServerCard> = emptyList())
        return read<Reply>(send("GET", "api/dashboard")).items
    }

    override suspend fun folders(): List<Folder> = read(send("GET", "api/groups"))

    /** Any failure of an extra gives nothing; a cancellation stays a cancellation. */
    private suspend fun <T> extra(otherwise: T, call: suspend () -> T): T = try {
        call()
    } catch (e: CancellationException) {
        throw e
    } catch (e: Exception) {
        otherwise
    }

    override suspend fun agentFlags(): Map<String, AgentFlag> = extra(emptyMap()) {
        @Serializable data class Agent(val id: String, val status: String = "")
        @Serializable data class Reply(val agents: List<Agent> = emptyList())
        read<Reply>(send("GET", "api/updates")).agents.mapNotNull { a ->
            when (a.status) {
                "available" -> a.id to AgentFlag.AVAILABLE
                "unsupported" -> a.id to AgentFlag.UNSUPPORTED
                else -> null
            }
        }.toMap()
    }

    override suspend fun favorites(): List<Favorite> = extra(emptyList()) { read(send("GET", "api/favorites")) }

    override suspend fun webResources(): List<WebResource> = extra(emptyList()) { read(send("GET", "api/web/resources")) }

    override suspend fun serverDetail(serverId: String): ServerDetail = read(send("GET", "api/servers/${part(serverId)}"))

    override suspend fun history(serverId: String): History = read(send("GET", "api/servers/${part(serverId)}/metrics?period=1h"))

    override suspend fun keyboard(): KeyboardDoc = read(send("GET", "api/keyboard"))

    // every field is written, the empty ones too: the document is replaced as a whole
    private val whole = Json(Wire) { encodeDefaults = true }

    override suspend fun setKeyboard(doc: KeyboardDoc): KeyboardDoc = read(send("PUT", "api/keyboard", whole.encodeToString(doc)))

    override suspend fun snippets(): List<Snippet> {
        @Serializable data class Reply(val snippets: List<Snippet> = emptyList())
        return read<Reply>(send("GET", "api/snippets")).snippets
    }

    override suspend fun snippetRan(id: Long, serverId: String) = extra(Unit) {
        @Serializable data class Body(val server_id: String)
        send("POST", "api/snippets/$id/ran", Wire.encodeToString(Body(serverId)))
        Unit
    }

    override suspend fun terminalUsers(serverId: String): List<String> = extra(emptyList()) {
        @Serializable data class Account(val name: String, val human: Boolean = false)
        @Serializable data class Reply(val users: List<Account> = emptyList())
        // the people of the server and root
        read<Reply>(send("GET", "api/servers/${part(serverId)}/users")).users.filter { it.human || it.name == "root" }.map { it.name }
    }

    override suspend fun openTerminal(serverId: String, cols: Int, rows: Int, user: String, events: (TerminalEvent) -> Unit): TerminalConnection {
        var path = "api/servers/${part(serverId)}/stream?kind=terminal&cols=${maxOf(1, cols)}&rows=${maxOf(1, rows)}"
        if (user.isNotEmpty()) {
            // the server accepts only plain account names and so do we: nothing odd goes into the address
            if (!user.matches(Regex("[A-Za-z0-9._][A-Za-z0-9._-]{0,63}"))) throw LinagerError.Server(400)
            path += "&user=$user"
        }
        val mark = TermDrop.newMark()
        return socket("$path&tid=$mark", events, mark = mark)
    }

    /** `forbidden`: what a refusal by the rights of the account means for this stream. */
    private suspend fun socket(path: String, events: (TerminalEvent) -> Unit, forbidden: LinagerError = LinagerError.NoPermission, mark: String = ""): TerminalConnection {
        val socket = SocketTerminal(events, mark)
        upgrade(path, forbidden) { opened, failed -> socket.listener(opened, failed) }
        return socket
    }

    /** Opens a WebSocket and waits until it is open; a refusal is told as the errors of the application. */
    private suspend fun upgrade(path: String, forbidden: LinagerError, listener: (() -> Unit, (Throwable, Response?) -> Unit) -> WebSocketListener) {
        val upgrade = request("GET", path)
        return suspendCancellableCoroutine { next ->
            val held = java.util.concurrent.atomic.AtomicReference<okhttp3.WebSocket>()
            val web = stream.newBuilder().pingInterval(30, TimeUnit.SECONDS).build().newWebSocket(
                upgrade,
                listener(
                    // a screen that was left while this was opening gets nothing, and the socket does not stay behind
                    { next.resume(Unit) { _, _, _ -> held.get()?.cancel() } },
                    { error, response ->
                        val status = response?.code
                        val said = response?.let { r -> runCatching { errorMessage(r.peekBody(4096).string()) }.getOrNull() }.orEmpty()
                        next.resumeWithException(
                            when {
                                status == null -> failure(error)
                                status == 503 -> LinagerError.AgentOffline
                                status == 403 && said != "approval_pending" && said != "device_denied" && said != "device_required" -> forbidden
                                else -> LinagerError.fromStatus(status, said)
                            },
                        )
                    },
                ),
            )
            held.set(web)
            next.invokeOnCancellation { web.cancel() }
        }
    }

    override suspend fun openAssistant(serverId: String, session: String, resume: String, events: (AssistEvent) -> Unit): AssistConnection {
        if (!Regex("^(console|[0-9]{1,6})$").matches(session)) throw LinagerError.Server(400)
        val socket = SocketAssist(events)
        val mark = if (resume.isEmpty()) "" else "&resume=${queryValue(resume)}"
        val can = "&ack=1" + if (AssistVideoSupport.vp9) "&vp9=1" else "" // this viewer confirms the pictures it has shown
        upgrade("api/servers/${part(serverId)}/assistant?session=$session$mark$can", LinagerError.AccessDenied) { opened, failed -> socket.listener(opened, failed) }
        return socket
    }

    override suspend fun openDesktop(serverId: String, params: RdpParams, engine: RdpEngine, events: (RdpEvent) -> Unit): RdpConnection {
        val link = RdpLink(engine, params, events)
        // the name goes only to the journal of the server, which takes up to 64 characters without control characters
        val login = params.username.filter { it.code >= 0x20 }.take(64)
        try {
            upgrade("api/servers/${part(serverId)}/desktop?login=${queryValue(login)}", LinagerError.AccessDenied) { opened, failed -> link.listener(opened, failed) }
        } catch (e: Exception) {
            link.close()
            throw e
        }
        if (!link.started) {
            link.close()
            throw LinagerError.Unreachable("the RDP core did not start")
        }
        return link
    }

    override suspend fun openWebTunnel(resourceId: Long): ByteStream {
        val tunnel = SocketTunnel()
        try {
            upgrade("api/web/resources/$resourceId/tunnel", LinagerError.AccessDenied) { opened, failed -> tunnel.listener(opened, failed) }
        } catch (e: Exception) {
            tunnel.close()
            throw e
        }
        return tunnel
    }

    override suspend fun assistantSettings(serverId: String): AssistSettings = read(call("GET", "api/servers/${part(serverId)}/assistant/settings"))

    override suspend fun setAssistantSettings(serverId: String, settings: AssistSettings) {
        call("PUT", "api/servers/${part(serverId)}/assistant/settings", whole.encodeToString(settings))
    }

    // the same settings without a computer (the page of the Settings); a server of an earlier version has no such route
    override suspend fun assistantSettings(): AssistSettings = read(send("GET", "api/me/assistant"))

    override suspend fun setAssistantSettings(settings: AssistSettings) {
        send("PUT", "api/me/assistant", whole.encodeToString(settings))
    }

    override suspend fun quickSupport(): List<QsComputer> = extra(emptyList()) {
        read<QsList>(send("GET", "api/quicksupport/computers")).computers.sortedWith(compareBy<QsComputer> { it.name.lowercase() }.thenBy { it.id })
    }

    override suspend fun openStream(serverId: String, stream: ServerStream, events: (TerminalEvent) -> Unit): TerminalConnection {
        val query = stream.query() ?: throw LinagerError.Server(400)
        return socket("api/servers/${part(serverId)}/stream?" + query.joinToString("&") { (k, v) -> "$k=${queryValue(v)}" }, events, LinagerError.AccessDenied)
    }

    override suspend fun call(method: String, path: String, body: String?, seconds: Long): String {
        // Windows takes long over some of these, the server waits for the agent
        val slow = http.newBuilder().callTimeout(seconds, TimeUnit.SECONDS).readTimeout(seconds, TimeUnit.SECONDS).build()
        val response = execute(slow.newCall(request(method, path, if (method == "GET") null else body ?: "{}")))
        return withContext(Dispatchers.IO) {
            response.use {
                takeCookie(it)
                val text = try { it.body.string() } catch (e: IOException) { throw failure(e) }
                if (!it.isSuccessful) {
                    if (it.code == 409) warnings(text)?.let { list -> throw LinagerError.Warnings(list) }
                    throw LinagerError.fromStatus(it.code, errorMessage(text))
                }
                text
            }
        }
    }

    private fun warnings(text: String): List<String>? {
        @Serializable data class Warning(val message: String = "")
        @Serializable data class Answer(val warnings: List<Warning> = emptyList())
        return runCatching { Wire.decodeFromString<Answer>(text).warnings.map { it.message } }.getOrNull()?.takeIf { it.isNotEmpty() }
    }

    override suspend fun download(serverId: String, path: String, target: File) {
        val long = http.newBuilder().callTimeout(600, TimeUnit.SECONDS).build()
        val response = execute(long.newCall(request("GET", "api/servers/${part(serverId)}/files/download?path=${queryValue(path)}")))
        withContext(Dispatchers.IO) {
            response.use {
                if (!it.isSuccessful) throw LinagerError.fromStatus(it.code, errorMessage(it.body.string()))
                try {
                    target.outputStream().use { out -> it.body.byteStream().copyTo(out) }
                } catch (e: IOException) {
                    target.delete()
                    throw failure(e)
                }
            }
        }
    }

    override suspend fun upload(serverId: String, path: String, length: Long, source: () -> InputStream, progress: (Float) -> Unit) {
        val body = object : RequestBody() {
            override fun contentType() = "application/octet-stream".toMediaType()
            override fun contentLength() = length
            override fun isOneShot() = true
            override fun writeTo(sink: BufferedSink) {
                source().use { input ->
                    val buffer = ByteArray(64 * 1024)
                    var gone = 0L
                    while (true) {
                        val n = input.read(buffer)
                        if (n < 0) break
                        sink.write(buffer, 0, n)
                        gone += n
                        if (length > 0) progress((gone.toFloat() / length).coerceAtMost(1f))
                    }
                }
            }
        }
        val long = http.newBuilder().callTimeout(3600, TimeUnit.SECONDS).writeTimeout(60, TimeUnit.SECONDS).build()
        val upgrade = request("POST", "api/servers/${part(serverId)}/files/upload?path=${queryValue(path)}").newBuilder().post(body).build()
        val response = execute(long.newCall(upgrade))
        withContext(Dispatchers.IO) {
            response.use { if (!it.isSuccessful) throw LinagerError.fromStatus(it.code, errorMessage(it.body.string())) }
        }
    }

    override suspend fun assistantDropDirs(serverId: String, session: String): AssistDropDirs =
        read(call("GET", "api/servers/${part(serverId)}/assistant/drop?session=${queryValue(session)}"))

    override suspend fun assistantDrop(
        serverId: String, session: String, folder: String, batch: String, name: String, length: Long, source: () -> InputStream, progress: (Float) -> Unit,
    ): AssistDropAnswer {
        val query = "session=${queryValue(session)}&folder=${queryValue(folder)}&batch=${queryValue(batch)}&path=${queryValue(AssistDrop.cleanName(name))}"
        return dropFile("api/servers/${part(serverId)}/assistant/drop?$query", length, source, progress)
    }

    override suspend fun terminalDropDir(serverId: String, mark: String): TermDropDir =
        read(call("GET", "api/servers/${part(serverId)}/terminal/drop?tid=${queryValue(mark)}"))

    override suspend fun terminalDrop(
        serverId: String, mark: String, batch: String, name: String, length: Long, source: () -> InputStream, progress: (Float) -> Unit,
    ): AssistDropAnswer =
        dropFile("api/servers/${part(serverId)}/terminal/drop?tid=${queryValue(mark)}&batch=${queryValue(batch)}&path=${queryValue(AssistDrop.cleanName(name))}", length, source, progress)

    /** One file of a drop, sent as the body of a POST to `path`; the answer is what the computer said about it. */
    private suspend fun dropFile(path: String, length: Long, source: () -> InputStream, progress: (Float) -> Unit): AssistDropAnswer {
        val body = object : RequestBody() {
            override fun contentType() = "application/octet-stream".toMediaType()
            override fun contentLength() = length
            override fun isOneShot() = true
            override fun writeTo(sink: BufferedSink) {
                source().use { input ->
                    val buffer = ByteArray(64 * 1024)
                    var gone = 0L
                    while (true) {
                        val n = input.read(buffer)
                        if (n < 0) break
                        sink.write(buffer, 0, n)
                        gone += n
                        if (length > 0) progress((gone.toFloat() / length).coerceAtMost(1f))
                    }
                }
            }
        }
        val long = http.newBuilder().callTimeout(3600, TimeUnit.SECONDS).writeTimeout(60, TimeUnit.SECONDS).build()
        val upgrade = request("POST", path).newBuilder().post(body).build()
        val response = execute(long.newCall(upgrade))
        return withContext(Dispatchers.IO) {
            response.use {
                val text = it.body.string()
                if (!it.isSuccessful) throw LinagerError.fromStatus(it.code, errorMessage(text))
                read<AssistDropAnswer>(text)
            }
        }
    }

    override suspend fun archive(serverId: String, action: String, body: String, progress: (Float) -> Unit): ArchiveResult {
        // the answer comes line by line for as long as the work goes
        val long = http.newBuilder().callTimeout(0, TimeUnit.SECONDS).readTimeout(600, TimeUnit.SECONDS).build()
        val call = long.newCall(request("POST", "api/servers/${part(serverId)}/files/$action", body))
        return coroutineScope {
            // dropping the request stops the work on the server, and frees the thread that waits for the next line
            val watcher = launch { try { awaitCancellation() } finally { call.cancel() } }
            try {
                val response = execute(call)
                withContext(Dispatchers.IO) {
                    response.use {
                        try {
                            readArchive(it, progress)
                        } catch (e: IOException) {
                            ensureActive()
                            throw failure(e)
                        }
                    }
                }
            } finally {
                watcher.cancel()
            }
        }
    }

    private fun readArchive(response: Response, progress: (Float) -> Unit): ArchiveResult {
        fun refused(message: String): LinagerError = Zip.errorKey(response.code, message)?.let { LinagerError.Archive(it) }
            ?: LinagerError.fromStatus(if (message == "already exists") 409 else response.code, message)
        if (!response.isSuccessful) throw refused(errorMessage(response.body.string()))
        val source = response.body.source()
        while (true) {
            val text = source.readUtf8Line() ?: break
            val line = runCatching { Wire.decodeFromString<ArchiveLine>(text) }.getOrNull() ?: throw LinagerError.BadResponse
            line.error?.let { throw refused(it) }
            if (line.ok) return ArchiveResult(line.name, line.skipped)
            progress(line.fraction)
        }
        throw LinagerError.BadResponse
    }

    override suspend fun logout() {
        extra(Unit) { send("POST", "api/logout") }
        token = null
        csrf = null
    }

    override fun live(): Flow<String> = callbackFlow {
        val call = stream.newCall(request("GET", "api/live").newBuilder().header("Accept", "text/event-stream").build())
        val reader = Thread {
            try {
                call.execute().use { response ->
                    if (!response.isSuccessful) throw LinagerError.fromStatus(response.code, errorMessage(response.body.string()))
                    val source = response.body.source()
                    // an event is announced by its `event:` line; the data is not read
                    while (true) {
                        val line = source.readUtf8Line() ?: break
                        if (line.startsWith("event:")) trySend(line.removePrefix("event:").trim())
                    }
                }
                close()
            } catch (e: LinagerError) {
                close(e)
            } catch (e: Exception) {
                close(if (call.isCanceled()) null else failure(e))
            }
        }
        reader.start()
        awaitClose { call.cancel() }
    }
}
