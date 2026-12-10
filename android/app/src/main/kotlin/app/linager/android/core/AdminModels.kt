package app.linager.android.core

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.jsonObject

// What the pages of the administrator hold (the models of ios/App/Admin and ios/App/Updates). They live while the person is signed in, so
// that the dots of the menu can say where something waits.

/** A call of the server: `LinagerApi.call` through the state of the application. */
fun interface AdminServer {
    suspend fun call(method: String, path: String, body: String?, seconds: Long): String
}

/** What a page says went wrong: an error of the server, or words of its own (a key of the strings). */
sealed interface Problem {
    data class Failed(val error: LinagerError) : Problem
    data class Words(val key: String, val args: List<Any> = emptyList()) : Problem
}

private fun element(v: Any?): JsonElement = when (v) {
    null -> JsonPrimitive(null as String?)
    is JsonElement -> v
    is String -> JsonPrimitive(v)
    is Boolean -> JsonPrimitive(v)
    is Number -> JsonPrimitive(v)
    is List<*> -> JsonArray(v.map(::element))
    else -> throw IllegalArgumentException("not a value of a body")
}

private fun body(vararg pairs: Pair<String, Any?>) = JsonObject(pairs.associate { (k, v) -> k to element(v) }).toString()

abstract class AdminModel(private val server: AdminServer) {
    var error by mutableStateOf<Problem?>(null)
    var working by mutableStateOf(false)
        protected set

    protected suspend fun send(method: String, path: String, body: String? = null, seconds: Long = 90): String = server.call(method, path, body, seconds)

    protected inline fun <reified T> read(text: String): T = try {
        Wire.decodeFromString<T>(text.ifBlank { "{}" })
    } catch (e: IllegalArgumentException) {
        throw LinagerError.BadResponse
    }

    /** A change: what fails is kept for the page, which reads the list again either way. */
    protected suspend fun change(then: suspend () -> Unit, block: suspend () -> Unit): Boolean {
        working = true
        return try {
            block()
            error = null
            then()
            true
        } catch (e: LinagerError) {
            then()
            error = Problem.Failed(e)
            false
        } finally {
            working = false
        }
    }
}

class UsersModel(server: AdminServer) : AdminModel(server) {
    var users by mutableStateOf(emptyList<UserRow>())
        private set
    var loaded by mutableStateOf(false)
        private set
    var tags by mutableStateOf(emptyList<Tag>())
        private set
    var qsTags by mutableStateOf(emptyList<Tag>())
        private set
    var filter by mutableStateOf<UserRole?>(null)

    val shown get() = users.filter { filter == null || it.userRole == filter }
    fun user(id: Long) = users.firstOrNull { it.id == id }

    suspend fun load(quiet: Boolean = false) {
        if (!quiet) error = null
        try {
            users = read<UserList>(send("GET", "api/users")).users
        } catch (e: LinagerError) {
            if (!quiet || !loaded) error = Problem.Failed(e)
        }
        loaded = true
    }

    /** The tags an operator can be given; a server without them leaves the lists empty. */
    suspend fun loadTags() {
        if (tags.isEmpty()) tags = try { read<TagList>(send("GET", "api/tags")).tags } catch (e: LinagerError) { emptyList() }
        if (qsTags.isEmpty()) qsTags = try { read<TagList>(send("GET", "api/quicksupport/tags")).tags } catch (e: LinagerError) { emptyList() }
    }

    private suspend fun run(block: suspend () -> Unit) = change({ load(quiet = true) }, block)

    suspend fun setDisabled(ids: List<Long>, disabled: Boolean) =
        run { ids.forEach { send("PUT", "api/users/$it/disabled", body("disabled" to disabled, "confirm" to true)) } }

    suspend fun setNotify(id: Long, enabled: Boolean) = run { send("PUT", "api/users/$id/notify", body("enabled" to enabled)) }

    suspend fun delete(ids: List<Long>) = run { ids.forEach { send("DELETE", "api/users/$it", body("confirm" to true)) } }

    suspend fun reset2fa(ids: List<Long>) = run { ids.forEach { send("POST", "api/users/$it/2fa/reset", body("confirm" to true)) } }

    suspend fun setPassword(id: Long, password: String) = run { send("POST", "api/users/$id/password", body("password" to password, "confirm" to true)) }

    private fun access(access: UserAccess): Map<String, JsonElement> = Full.encodeToJsonElement(UserAccess.serializer(), access).jsonObject

    /** Creates a user with its access; false when it was refused. */
    suspend fun create(login: String, name: String, password: String, role: UserRole, given: UserAccess = UserAccess(), notify: Boolean = false): Boolean = run {
        val fields = mapOf("login" to JsonPrimitive(login), "name" to JsonPrimitive(name), "password" to JsonPrimitive(password), "role" to JsonPrimitive(role.wire), "notify" to JsonPrimitive(notify))
        send("POST", "api/users", JsonObject(fields + access(given)).toString())
    }

    suspend fun saveAccess(user: UserRow, name: String, role: UserRole, notify: Boolean, given: UserAccess): Boolean = run {
        if (name != user.name) send("PUT", "api/users/${user.id}/name", body("name" to name))
        val tell = notify && role != UserRole.AUDITOR
        if (tell != user.notify) send("PUT", "api/users/${user.id}/notify", body("enabled" to tell))
        val fields = mapOf("role" to JsonPrimitive(role.wire)) + access(if (role == UserRole.ADMIN) UserAccess() else given)
        send("PUT", "api/users/${user.id}/access", JsonObject(fields).toString())
    }
}

class SnippetsModel(server: AdminServer) : AdminModel(server) {
    var items by mutableStateOf(emptyList<Snippet>())
        private set
    var loaded by mutableStateOf(false)
        private set
    var ordering by mutableStateOf(false)

    @kotlinx.serialization.Serializable
    private data class Reply(val snippets: List<Snippet> = emptyList())

    suspend fun load(quiet: Boolean = false) {
        if (!quiet) error = null
        try {
            items = read<Reply>(send("GET", "api/snippets")).snippets
        } catch (e: LinagerError) {
            if (!quiet || !loaded) error = Problem.Failed(e)
        }
        loaded = true
    }

    suspend fun save(id: Long?, name: String, command: String) = change({ load(quiet = true) }) {
        val fields = body("name" to name, "command" to command)
        if (id != null) send("PUT", "api/snippets/$id", fields) else send("POST", "api/snippets", fields)
    }

    suspend fun delete(ids: List<Long>) = change({ load(quiet = true) }) { ids.forEach { send("DELETE", "api/snippets/$it") } }

    /** The row moves at once and goes back if the server does not take the order. */
    suspend fun move(from: Int, to: Int) {
        val before = items
        items = Reorder.moved(items, from, to)
        if (items == before) return
        try {
            send("PUT", "api/snippets/order", body("ids" to items.map { it.id }))
            error = null
        } catch (e: LinagerError) {
            items = before
            error = Problem.Failed(e)
        }
    }
}

enum class AccessLogFilter(val wire: String) { ALL("all"), DENIED("denied"), LOGIN("login"), FAIL("fail") }

class AccessModel(server: AdminServer, private val scope: CoroutineScope) : AdminModel(server) {
    var state by mutableStateOf<AccessState?>(null)
        private set
    var check by mutableStateOf<AccessCheck?>(null)
        private set
    var loading by mutableStateOf(false)
        private set
    var draft by mutableStateOf(AccessConfig())
        private set
    var log by mutableStateOf(emptyList<AccessLogRow>())
        private set
    var logLoaded by mutableStateOf(false)
        private set
    var logFilter by mutableStateOf(AccessLogFilter.ALL)
    private var checking: Job? = null

    /** The lists were changed and the changes are not applied. */
    val dirty get() = state?.let { it.config != draft } ?: false
    val you get() = check?.you ?: state?.you
    val problems get() = check?.problems.orEmpty()
    val hosts get() = state?.hosts.orEmpty() + check?.hosts.orEmpty()

    suspend fun load(quiet: Boolean = false) {
        if (!quiet) {
            loading = true
            error = null
        }
        try {
            // a draft that has changes stays over what comes from the server
            val keep = dirty
            val got = read<AccessState>(send("GET", "api/app-access"))
            state = got
            if (!keep) draft = got.config
            recheck()
        } catch (e: LinagerError) {
            if (!quiet || state == null) error = Problem.Failed(e)
        } finally {
            loading = false
        }
    }

    private fun checkBody(config: AccessConfig, testIp: String) =
        JsonObject(mapOf("config" to Full.encodeToJsonElement(AccessConfig.serializer(), config), "test_ip" to JsonPrimitive(testIp))).toString()

    // the names of the lists are looked up in DNS: it may take a few seconds
    private suspend fun recheck() {
        try {
            check = read<AccessCheck>(send("POST", "api/app-access/check", checkBody(draft, ""), 30))
        } catch (e: LinagerError) {
            // the check is an extra: the apply asks the server again
        }
    }

    /** The server judges the draft a little after the last change of it. */
    private fun changed(next: AccessConfig) {
        draft = next
        checking?.cancel()
        checking = scope.launch {
            delay(350)
            recheck()
        }
    }

    fun setMode(mode: String) = changed(draft.copy(mode = mode))

    fun setInterval(seconds: Int) = changed(draft.copy(interval = seconds))

    fun remove(entries: List<String>) = changed(draft.withRules(draft.rules.filter { it.cidr !in entries }))

    fun setNote(entry: String, note: String) {
        draft = draft.withRules(draft.rules.map { if (it.cidr == entry) it.copy(note = note) else it })
    }

    /** The private networks of a home or an office into the white list; false when all of them were there. */
    fun addPrivateNetworks(note: String): Boolean {
        val add = listOf("10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16").filter { net -> draft.white.none { it.cidr == net } }
        changed(draft.copy(white = draft.white + add.map { AccessRule(it, note) }))
        return add.isNotEmpty()
    }

    /** Adds a typed entry to the list of the mode; the answer says why it was not. */
    suspend fun add(raw: String, note: String): Problem? {
        val entry = raw.trim()
        if (AccessAddress.kind(entry) == null) return Problem.Words("acc.err.addr")
        if (draft.rules.any { it.cidr.equals(entry, ignoreCase = true) }) return Problem.Words(if (AccessAddress.isHost(entry)) "acc.err.dupHost" else "acc.err.dup")
        if (AccessAddress.isHost(entry)) {
            working = true
            try {
                val host = read<ResolvedHost>(send("POST", "api/app-access/resolve", body("host" to entry), 30)).status
                if (host.ips.isEmpty()) return Problem.Words("acc.err.unresolved", listOf(entry))
            } catch (e: LinagerError) {
                return Problem.Failed(e)
            } finally {
                working = false
            }
        }
        changed(draft.withRules(draft.rules + AccessRule(entry, note)))
        return null
    }

    suspend fun refreshHost(name: String) {
        try {
            val host = read<ResolvedHost>(send("POST", "api/app-access/resolve", body("host" to name), 30)).status
            state = state?.let { it.copy(hosts = it.hosts + (name to host)) }
        } catch (e: LinagerError) {
            error = Problem.Failed(e)
        }
    }

    fun revert() {
        changed(state?.config ?: return)
    }

    suspend fun apply(): Boolean {
        working = true
        return try {
            val got = read<AccessState>(send("PUT", "api/app-access", Full.encodeToString(AccessConfig.serializer(), draft)))
            state = got
            draft = got.config
            error = null
            recheck()
            true
        } catch (e: LinagerError) {
            error = Problem.Failed(e)
            false
        } finally {
            working = false
        }
    }

    /** What the applied rules say of an address. */
    suspend fun test(ip: String): AccessVerdict? {
        val config = state?.config ?: return null
        return try {
            read<AccessCheck>(send("POST", "api/app-access/check", checkBody(config, ip), 30)).test
        } catch (e: LinagerError) {
            error = Problem.Failed(e)
            null
        }
    }

    suspend fun loadLog() {
        try {
            log = read<AccessLog>(send("GET", "api/app-access/log?filter=${logFilter.wire}&limit=50")).rows
        } catch (e: LinagerError) {
            error = Problem.Failed(e)
        }
        logLoaded = true
    }

    /** An address of the log into a list; false when it is there already. */
    fun addFromLog(ip: String, mode: String): Boolean {
        val list = if (mode == "white") draft.white else draft.black
        if (list.any { it.cidr == ip }) return false
        val next = draft.copy(mode = mode)
        changed(next.withRules(next.rules + AccessRule(ip)))
        return true
    }
}

class DevicesModel(server: AdminServer) : AdminModel(server) {
    var state by mutableStateOf<DevicesState?>(null)
        private set
    var loading by mutableStateOf(false)
        private set

    val waiting get() = state?.waiting?.size ?: 0
    fun device(id: Long) = state?.devices?.firstOrNull { it.id == id }

    suspend fun load(quiet: Boolean = false) {
        if (!quiet) {
            loading = true
            error = null
        }
        try {
            state = read<DevicesState>(send("GET", "api/devices"))
        } catch (e: LinagerError) {
            if (!quiet || state == null) error = Problem.Failed(e)
        } finally {
            loading = false
        }
    }

    private suspend fun run(block: suspend () -> Unit) = change({ load(quiet = true) }, block)

    suspend fun approve(ids: List<Long>) = run { ids.forEach { send("POST", "api/devices/$it/approve", "{}") } }
    suspend fun deny(ids: List<Long>) = run { ids.forEach { send("POST", "api/devices/$it/deny", "{}") } }
    suspend fun remove(ids: List<Long>) = run { ids.forEach { send("DELETE", "api/devices/$it", body("confirm" to true)) } }
    suspend fun rename(id: Long, label: String) = run { send("PUT", "api/devices/$id", body("label" to label)) }

    /** Turns the confirmation of devices on or off; `keepSessions`: the ones that are signed in stay. */
    suspend fun setGate(on: Boolean, keepSessions: Boolean = true): Boolean = change({}) {
        state = read<DevicesState>(send("PUT", "api/devices/gate", body("enabled" to on, "keep_sessions" to keepSessions, "confirm" to true)))
    }
}

class UpdatesModel(server: AdminServer, private val scope: CoroutineScope) : AdminModel(server) {
    var info by mutableStateOf<UpdatesInfo?>(null)
        private set
    var loading by mutableStateOf(false)
        private set
    var checking by mutableStateOf(false)
        private set
    /** The server does not answer while it is replaced: the phone waits and goes on by itself. */
    var reconnecting by mutableStateOf(false)
        private set
    var filter by mutableStateOf(AgentFilter.ALL)
    var mode by mutableStateOf(RolloutMode.FIRST_THEN_REST)
    var stopOnError by mutableStateOf(true)

    private var poll: Job? = null
    private var watched by mutableStateOf<String?>(null)
    /** The run that was the last one before this update was asked for: its answers are not the ones of the new one. */
    private var stale by mutableStateOf<String?>(null)
    private var staleAnswers = 0

    val starting get() = stale != null
    val run: ServerRun get() = if (starting) ServerRun(state = "running") else info?.server?.run ?: ServerRun()

    private fun apply(new: UpdatesInfo) {
        val was = info?.server?.run?.isRunning == true
        info = new
        reconnecting = false
        error = null
        if (new.server.run.isRunning) watched = new.server.run.runId
        if (was && !new.server.run.isRunning) watched = null
        val old = stale ?: return
        if (new.server.run.runId != old) {
            stale = null
            if (!new.server.run.isRunning) watched = null
        } else if (++staleAnswers > 30) giveUp()
    }

    private fun giveUp() {
        stale = null
        watched = null
        error = Problem.Words("upd.run.noStart")
    }

    private suspend fun ask(method: String, path: String, body: String? = null, seconds: Long = 90) = read<UpdatesInfo>(send(method, path, body, seconds))

    suspend fun load(quiet: Boolean = false) {
        if (!quiet) {
            loading = true
            error = null
        }
        try {
            apply(ask("GET", "api/updates"))
        } catch (e: LinagerError) {
            if (!quiet) error = Problem.Failed(e)
            if (watched != null) reconnecting = true
        } finally {
            loading = false
        }
        keepAsking()
    }

    private val busy get() = info?.isBusy == true || reconnecting || starting

    /** While something is being updated the server is asked every two seconds. */
    private fun keepAsking() {
        if (poll?.isActive == true || !busy) return
        poll = scope.launch {
            var silent = 0
            while (busy) {
                delay(2000)
                try {
                    val new = ask("GET", "api/updates", seconds = 20)
                    silent = 0
                    apply(new)
                } catch (e: LinagerError) {
                    silent++
                    if (watched != null) reconnecting = true
                    if (silent > 90) {
                        reconnecting = false
                        watched = null
                        if (starting) giveUp()
                        break
                    }
                }
            }
        }
    }

    fun stopAsking() {
        poll?.cancel()
        poll = null
    }

    private suspend fun attempt(block: suspend () -> Unit): Boolean = try {
        block()
        true
    } catch (e: LinagerError) {
        error = Problem.Failed(e)
        false
    }

    suspend fun check() {
        if (checking) return
        checking = true
        // the server asks the source of the releases: it may be slow
        attempt { apply(ask("POST", "api/updates/check", "{}", 40)) }
        checking = false
    }

    suspend fun setChannel(channel: String) {
        if (info?.channel != channel) attempt { apply(ask("PUT", "api/updates/channel", body("channel" to channel))) }
    }

    private suspend fun busyWith(block: suspend () -> Unit): Boolean {
        working = true
        return try {
            attempt(block)
        } finally {
            working = false
        }
    }

    suspend fun prefetch() {
        val version = info?.server?.available ?: return
        busyWith { apply(ask("POST", "api/updates/cache", body("version" to version), 120)) }
    }

    suspend fun prune() {
        busyWith { apply(ask("POST", "api/updates/cache/prune", body("confirm" to true))) }
    }

    /** Starts the update of the server itself. */
    suspend fun updateServer(): Boolean {
        val version = info?.server?.available ?: return false
        val before = info?.server?.run?.runId.orEmpty()
        val ok = busyWith { send("POST", "api/updates/server", body("version" to version, "confirm" to true)) }
        if (ok) {
            stale = before
            staleAnswers = 0
            watched = "started"
            load(quiet = true)
        }
        return ok
    }

    suspend fun updateAgents(ids: List<String>?): Boolean {
        val request = RolloutRequest(if (ids == null) true else null, ids, mode.wire, stopOnError)
        val ok = busyWith { apply(ask("POST", "api/updates/agents", Full.encodeToString(RolloutRequest.serializer(), request).let(::withoutNulls))) }
        if (ok) keepAsking()
        return ok
    }

    private fun withoutNulls(json: String) = JsonObject(Wire.parseToJsonElement(json).jsonObject.filterValues { it !is kotlinx.serialization.json.JsonNull }).toString()

    val agents get() = info?.agents.orEmpty().filter(filter::passes)
    fun agent(id: String) = info?.agents?.firstOrNull { it.id == id }

    /** How the last update of the server ended, for an hour after it. */
    fun recentOutcome(nowSeconds: Long): ServerRun? {
        if (starting) return null
        val last = info?.server?.run ?: return null
        return last.takeIf { it.hasOutcome && nowSeconds - it.finishedAt < 3600 }
    }

    val needsLook: Boolean
        get() {
            val i = info ?: return false
            return i.server.hasNewer || i.agentsToUpdate.isNotEmpty() || i.agents.any { it.status == "failed" }
        }
}

class JournalModel(server: AdminServer) : AdminModel(server) {
    var items by mutableStateOf(emptyList<AuditItem>())
        private set
    var next by mutableStateOf(0L)
        private set
    var loading by mutableStateOf(false)
        private set
    var loaded by mutableStateOf(false)
        private set
    var search by mutableStateOf("")
    var result by mutableStateOf("")
    var group by mutableStateOf("")
    var actor by mutableStateOf("")
    var pages = 0
        private set
    private var asked = 0

    val query get() = AuditQuery(action = group, actor = actor.trim(), result = result, search = search.trim())
    fun record(id: Long) = items.firstOrNull { it.id == id }

    /** The newest records anew (`reset`), or the ones that follow what is shown. */
    suspend fun load(reset: Boolean) {
        if (!reset && next <= 0) return
        val mine = ++asked
        loading = true
        try {
            val page = read<AuditPage>(send("GET", "api/audit?" + query.copy(before = if (reset) 0 else next).query))
            if (mine != asked) return
            items = if (reset) page.items else items + page.items
            next = page.nextBefore
            pages = if (reset) 1 else pages + 1
            error = null
        } catch (e: LinagerError) {
            if (mine != asked) return
            error = Problem.Failed(e)
        }
        loading = false
        loaded = true
    }
}

/** The pages of the administrator of one signed-in session. */
class AdminModels(server: AdminServer, scope: CoroutineScope) {
    val account = AccountModel(server)
    val warnings = WarningsModel(server)
    val users = UsersModel(server)
    val snippets = SnippetsModel(server)
    val access = AccessModel(server, scope)
    val devices = DevicesModel(server)
    val health = HealthModel(server)
    val updates = UpdatesModel(server, scope)
    val journal = JournalModel(server)
}
