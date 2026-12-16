package app.linager.android.core

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable

/** What the phone keeps about a server it is connected to. */
@Serializable
data class Profile(
    val host: String, val port: Int, val fingerprint: String, val login: String? = null,
    /** The session cookie; null until the sign-in. */
    val token: String? = null, val csrf: String? = null,
    /** The name the server gave itself; null until its first answer, and for a server that has none. */
    val name: String? = null,
) {
    val endpoint get() = Endpoint(host, port)

    /** One server is one address: the same address is the same server. */
    val id: String get() = "$host:$port"

    /** What the lists call the server: the name it gave itself, else its host. */
    val title: String get() = name?.trim().orEmpty().ifEmpty { host }
}

/** Every server of the phone, in the order they were added, and which of them is open (ios/Sources/LinagerKit/Store.swift). */
@Serializable
data class ProfileBook(val current: String? = null, val list: List<Profile> = emptyList()) {
    /** The open server. */
    val open: Profile? get() = list.firstOrNull { it.id == current }

    /** Keeps a server (a new one goes to the end, a known one is replaced) and opens it. */
    fun save(p: Profile) = copy(current = p.id, list = if (list.any { it.id == p.id }) list.map { if (it.id == p.id) p else it } else list + p)

    /** Changes a known server; the open one stays the same. */
    fun update(p: Profile) = copy(list = list.map { if (it.id == p.id) p else it })

    fun select(id: String) = if (list.any { it.id == id }) copy(current = id) else this

    fun remove(id: String) = copy(current = if (current == id) null else current, list = list.filter { it.id != id })
}

/** The servers of the phone and the tokens of the device, kept encrypted (data/SecureStore.kt; a test brings its own). */
interface ProfileStore {
    /** The server that is open. */
    fun load(): Profile?
    /** Keeps a server (a new one, or a known one by its address) and opens it. */
    fun save(profile: Profile)
    /** Forgets the server that is open. */
    fun clear()
    /** Every server of the phone, in the order they were added (a store of one server has just that one). */
    fun all(): List<Profile> = listOfNotNull(load())
    /** Changes a known server without opening it. */
    fun update(profile: Profile) { if (load()?.id == profile.id) save(profile) }
    /** Opens a known server. */
    fun select(id: String) {}
    /** Forgets a server. */
    fun remove(id: String) { if (load()?.id == id) clear() }
    /** The token of this device for a server; made and kept at the first call. */
    fun deviceToken(endpoint: Endpoint): String
    fun forgetDeviceToken(endpoint: Endpoint)
    /** The last copy of the keyboard of an account: the bar is right before the server answers, and without it. */
    fun loadKeyboard(account: String): KeyboardDoc? = null
    fun saveKeyboard(account: String, doc: KeyboardDoc) {}
}

data class PinProblem(val pinned: String, val seen: String?)

data class PendingTrust(val endpoint: Endpoint, val fingerprint: String)

enum class Screen { LAUNCHING, CONNECT, LOGIN, WAITING, DASHBOARD }

/**
 * The state of the whole application: which screen, what the server said last, what to show when it does not answer
 * (ios/Sources/LinagerKit/AppModel.swift). The screens only read it and call its methods, all on the main thread.
 */
class AppModel(
    private val scope: CoroutineScope,
    private val store: ProfileStore,
    private val makeClient: (Profile) -> LinagerApi,
    private val probe: (Endpoint) -> String = ::probeFingerprint,
    private val blocking: CoroutineDispatcher = Dispatchers.IO,
    private val now: () -> Long = System::currentTimeMillis,
    private val liveDelay: Long = 1_000,
    private val retryDelay: Long = 3_000,
    private val waitDelay: Long = 3_000,
    private val flagsEvery: Long = 30_000,
) {
    var screen by mutableStateOf(Screen.LAUNCHING)
        private set
    var endpoint by mutableStateOf<Endpoint?>(null)
        private set
    var fingerprint by mutableStateOf<String?>(null)
        private set
    var session by mutableStateOf<SessionInfo?>(null)
        private set

    var probing by mutableStateOf(false)
        private set
    var connectError by mutableStateOf<LinagerError?>(null)
        private set
    var pending by mutableStateOf<PendingTrust?>(null)
        private set

    var signingIn by mutableStateOf(false)
        private set
    var needsCode by mutableStateOf(false)
        private set
    var loginError by mutableStateOf<LinagerError?>(null)
        private set
    var rememberedLogin by mutableStateOf<String?>(null)
        private set

    var waitingOffline by mutableStateOf(false)
        private set

    var cards by mutableStateOf(emptyList<ServerCard>())
        private set
    var folders by mutableStateOf(emptyList<Folder>())
        private set
    var agentFlags by mutableStateOf(emptyMap<String, AgentFlag>())
        private set
    var favorites by mutableStateOf(emptyList<Favorite>())
        private set
    var webResources by mutableStateOf(emptyList<WebResource>())
        private set
    var loading by mutableStateOf(false)
        private set
    /** The lists have been read from the server since the sign-in: an empty one is really empty. */
    var listsRead by mutableStateOf(false)
        private set
    /** The server cannot be reached: what is shown comes from the last answer. */
    var offline by mutableStateOf(false)
        private set
    var updatedAt by mutableStateOf<Long?>(null)
        private set
    var pinProblem by mutableStateOf<PinProblem?>(null)
        private set

    /** Every server of the phone, in the order they were added. */
    var servers by mutableStateOf(emptyList<ServerEntry>())
        private set

    /** The change of the servers the person has not been told of yet (the screen words it and clears it). */
    var notice by mutableStateOf<ServerNotice?>(null)

    /** Grows with every change of the server that is open: the screen that belonged to the one that was left is built again. */
    var serverEpoch by mutableIntStateOf(0)
        private set

    private var epoch = 0
    private var refreshEpoch = -1

    /** The server that was open when "add a server" began: the way back leads to it. */
    private var previousId: String? = null

    private var client: LinagerApi? = null
    private var liveJob: Job? = null
    private var waitJob: Job? = null
    private var refreshJob: Job? = null
    private var liveScheduled = false
    private var flagsAt: Long? = null
    private var dismissedPin: PinProblem? = null
    /** The application is on the screen: only then the stream of events runs. */
    private var visible = false

    // start

    fun launch() {
        if (store.load() == null) store.all().firstOrNull()?.let { store.select(it.id) }
        val profile = store.load()
        if (profile == null) {
            reloadServers()
            screen = Screen.CONNECT
            return
        }
        open(profile)
    }

    /** Opens a server whose profile is the open one of the store: the sign-in when it has no session, else the dashboard. */
    private fun open(profile: Profile) {
        adopt(profile)
        if (profile.token == null) {
            screen = Screen.LOGIN
            return
        }
        screen = Screen.DASHBOARD
        loading = true
        val mine = epoch
        scope.launch {
            val api = client ?: return@launch
            try {
                val info = api.me()
                if (mine != epoch) return@launch
                session = info
                persist(api)
                if (info.isWaiting) {
                    loading = false
                    becomeWaiting()
                    return@launch
                }
                refresh()
                startLive()
            } catch (e: LinagerError) {
                if (mine != epoch) return@launch
                loading = false
                handle(e)
                // the server did not answer: the stream tries again by itself
                startLive()
            }
        }
    }

    private fun adopt(profile: Profile) {
        endpoint = profile.endpoint
        fingerprint = profile.fingerprint
        rememberedLogin = profile.login
        client = makeClient(profile)
        epoch++
        serverEpoch = epoch
        reloadServers()
    }

    /** Reads the servers of the store again, for the lists that show them. */
    private fun reloadServers() {
        val open = endpoint?.let { "${it.host}:${it.port}" }
        servers = store.all().map { ServerEntry(it.id, it.title, it.endpoint.display, it.token == null, it.id == open, it.login) }
    }

    // connect

    /** Reads the certificate of the server and asks the person to confirm it. */
    fun connect(address: String, port: String) {
        if (probing) return
        connectError = null
        val target = Endpoint.parse(address, port)
        if (target == null) {
            connectError = LinagerError.Unreachable("bad address")
            return
        }
        store.all().firstOrNull { it.endpoint == target }?.let {
            // the same address is the same server: it is opened, not added twice
            switchServer(it.id, ServerNotice.Exists(it.title))
            return
        }
        probing = true
        scope.launch {
            try {
                pending = PendingTrust(target, withContext(blocking) { probe(target) })
            } catch (e: LinagerError) {
                connectError = e
            } finally {
                probing = false
            }
        }
    }

    fun cancelTrust() {
        pending = null
    }

    /** The person compared the fingerprint and trusts it: it is pinned and the sign-in follows. */
    fun trust() {
        val p = pending ?: return
        pending = null
        val profile = Profile(p.endpoint.host, p.endpoint.port, p.fingerprint)
        store.save(profile)
        adopt(profile)
        reset()
        screen = Screen.LOGIN
    }

    // sign-in

    fun signIn(login: String, password: String, code: String?) {
        val api = client ?: return
        if (signingIn) return
        loginError = null
        signingIn = true
        scope.launch {
            try {
                val info = api.login(login.trim(), password, code?.trim()?.ifEmpty { null })
                session = info
                needsCode = false
                rememberedLogin = info.login
                persist(api, info.login)
                if (info.isWaiting) {
                    becomeWaiting()
                    return@launch
                }
                previousId = null
                if (servers.size > 1) store.load()?.title?.let { notice = ServerNotice.Opened(it) }
                screen = Screen.DASHBOARD
                loading = true
                refresh()
                startLive()
            } catch (e: LinagerError.TotpRequired) {
                needsCode = true
            } catch (e: LinagerError) {
                if (e is LinagerError.PinMismatch) pinProblem = PinProblem(fingerprint.orEmpty(), e.seen)
                loginError = e
            } finally {
                signingIn = false
            }
        }
    }

    /** Back from the second step to the password. */
    fun restartLogin() {
        needsCode = false
        loginError = null
    }

    // dashboard

    /** Asks the server for the dashboard. Several callers at once share one request. */
    suspend fun refresh() {
        val running = refreshJob
        if (running?.isActive == true && refreshEpoch == epoch) {
            running.join()
            return
        }
        val job = scope.launch { load() }
        refreshJob = job
        refreshEpoch = epoch
        job.join()
    }

    private suspend fun load() {
        val api = client ?: return
        val mine = epoch
        // the server did not answer at the launch: who is signed in is asked first
        if (session == null) {
            try {
                val info = api.me()
                session = info
                if (info.isWaiting) {
                    loading = false
                    becomeWaiting()
                    return
                }
            } catch (e: LinagerError) {
                if (mine != epoch) return
                loading = false
                handle(e)
                return
            }
            if (mine != epoch) return
        }
        // only an administrator may ask for the flags of the agents, and they change rarely
        val askFlags = session?.role == "admin" && flagsAt.let { it == null || now() - it >= flagsEvery }
        try {
            coroutineScope {
                val newCards = async { api.dashboard() }
                val newFolders = async { api.folders() }
                val flags = async { if (askFlags) api.agentFlags() else null }
                val marks = async { api.favorites() }
                val web = async { api.webResources() }
                val quick = async { api.quickSupport() }
                val gotCards = newCards.await()
                val gotFolders = newFolders.await()
                val gotMarks = marks.await()
                val gotWeb = web.await()
                val gotQuick = quick.await()
                val gotFlags = flags.await()
                // the person moved to another server meanwhile: this answer is of the one they left
                if (mine != epoch) return@coroutineScope
                cards = gotCards
                folders = gotFolders
                favorites = gotMarks
                webResources = gotWeb
                quickSupport = gotQuick
                // one that left and comes back is new again
                quickSupportSeen = quickSupportSeen.filter { id -> quickSupport.any { it.id == id } }.toSet()
                gotFlags?.let {
                    agentFlags = it
                    flagsAt = now()
                }
            }
            if (mine != epoch) return
            offline = false
            pinProblem = null
            loading = false
            listsRead = true
            updatedAt = now()
            persist(api)
        } catch (e: LinagerError) {
            if (mine != epoch) return
            loading = false
            handle(e)
        }
    }

    private fun handle(e: LinagerError) {
        when (e) {
            is LinagerError.PinMismatch -> {
                // the stream and the refreshes would only try again and again against a certificate that is not trusted
                offline = true
                stopLive()
                val problem = PinProblem(fingerprint.orEmpty(), e.seen)
                if (problem != dismissedPin) pinProblem = problem
            }
            LinagerError.Unauthorized -> endSession()
            LinagerError.ApprovalPending -> becomeWaiting()
            LinagerError.DeviceDenied, LinagerError.DeviceRequired -> endSession(e)
            LinagerError.TwoFactorSetupRequired -> endSession(e)
            is LinagerError.Unreachable, is LinagerError.Server, LinagerError.BadResponse, LinagerError.RateLimited, LinagerError.AccessDenied -> offline = true
            LinagerError.InvalidCredentials, LinagerError.TotpRequired, LinagerError.NotFound, LinagerError.NoPermission, LinagerError.AgentOffline,
            LinagerError.FileChanged, LinagerError.Exists, LinagerError.ConfirmRequired, LinagerError.TooLarge, LinagerError.NotText,
            is LinagerError.Warnings, is LinagerError.Archive -> {}
        }
    }

    /** The server no longer knows the session: the sign-in again, on the same server. `notice` is why, when the screen should say it. */
    private fun endSession(notice: LinagerError? = null) {
        stopLive()
        stopWaiting()
        flagsAt = null
        store.load()?.let {
            val signedOut = it.copy(token = null, csrf = null)
            store.save(signedOut)
            adopt(signedOut)
        }
        session = null
        listsRead = false
        needsCode = false
        screen = Screen.LOGIN
        loginError = notice
    }

    // waiting for the approval of the device

    private fun becomeWaiting() {
        if (screen == Screen.WAITING) return
        stopLive()
        screen = Screen.WAITING
        waitJob?.cancel()
        // "who am I" is the one thing a device that waits may ask
        waitJob = scope.launch {
            while (true) {
                val api = client ?: return@launch
                try {
                    val info = api.me()
                    waitingOffline = false
                    if (!info.isWaiting) {
                        session = info
                        persist(api)
                        waitJob = null
                        screen = Screen.DASHBOARD
                        loading = true
                        refresh()
                        startLive()
                        return@launch
                    }
                } catch (e: LinagerError.DeviceDenied) {
                    endSession(e)
                    return@launch
                } catch (e: LinagerError.Unauthorized) {
                    // an administrator removed the device, and with it the session
                    endSession(e)
                    return@launch
                } catch (e: LinagerError) {
                    waitingOffline = true
                }
                delay(waitDelay)
            }
        }
    }

    private fun stopWaiting() {
        waitJob?.cancel()
        waitJob = null
        waitingOffline = false
    }

    // live

    fun appear() {
        visible = true
        startLive()
    }

    fun disappear() {
        visible = false
        stopLive()
    }

    /** Every event asks for the dashboard again, after a short pause. A broken stream is opened again. */
    private fun startLive() {
        if (!visible || liveJob != null || screen != Screen.DASHBOARD) return
        liveJob = scope.launch {
            while (true) {
                val api = client ?: return@launch
                readSession(api) // the rights may have changed while the stream was not open
                refresh() // catches up after a pause or a broken stream
                try {
                    api.live().collect {
                        // an administrator changed the role or the access of this account
                        if (it == "access") readSession(api)
                        liveEvent()
                    }
                } catch (e: CancellationException) {
                    throw e
                } catch (e: LinagerError) {
                    handle(e)
                }
                delay(retryDelay)
            }
        }
    }

    /** Asks who is signed in again, so that what is offered follows the rights without a restart. A failure is left to the next call. */
    private suspend fun readSession(api: LinagerApi) {
        if (session == null) return
        try {
            val info = api.me()
            if (!info.isWaiting && info != session) session = info
        } catch (e: LinagerError) {
            // the stream or the next refresh tells what is wrong
        }
    }

    private fun liveEvent() {
        if (liveScheduled) return
        liveScheduled = true
        scope.launch {
            delay(liveDelay)
            liveScheduled = false
            refresh()
        }
    }

    private fun stopLive() {
        liveJob?.cancel()
        liveJob = null
    }

    // the page of a server

    /** A call of a page: a session that has ended or a certificate that changed is dealt with here. */
    suspend fun <T> page(call: suspend (LinagerApi) -> T): T {
        val api = client ?: throw LinagerError.Unauthorized
        try {
            return call(api)
        } catch (e: LinagerError) {
            if (e is LinagerError.Unauthorized || e is LinagerError.PinMismatch || e is LinagerError.ApprovalPending || e is LinagerError.DeviceDenied) handle(e)
            throw e
        }
    }

    // the extra keyboard of the account: the same blocks on every phone of the person, kept by the server

    var keyboard by mutableStateOf(KeyboardDoc())
        private set

    private val keyboardAccount get() = endpoint?.display.orEmpty() + " " + (session?.login ?: rememberedLogin.orEmpty())

    suspend fun loadKeyboard() {
        if (keyboard == KeyboardDoc()) store.loadKeyboard(keyboardAccount)?.let { keyboard = it }
        val mine = epoch
        try {
            val fresh = page { it.keyboard() }
            // what the person is changing right now is not taken from under their fingers
            if (savingKeyboard == 0 && mine == epoch) {
                keyboard = fresh
                store.saveKeyboard(keyboardAccount, fresh)
            }
        } catch (e: LinagerError) {
            // an extra: what there was stays
        }
    }

    /** Changes that are on their way to the server. */
    var savingKeyboard by mutableStateOf(0)
        private set
    var keyboardError by mutableStateOf<LinagerError?>(null)
        private set

    /** The screen shows the change at once, the server is told; if it refuses (or cannot be reached) the screen goes back. */
    fun saveKeyboard(doc: KeyboardDoc, kept: () -> Unit = {}) {
        val before = keyboard
        keyboard = doc
        keyboardError = null
        savingKeyboard++
        scope.launch {
            try {
                val answer = page { it.setKeyboard(doc) }
                if (keyboard == doc) keyboard = answer
                store.saveKeyboard(keyboardAccount, answer)
                kept()
            } catch (e: LinagerError) {
                if (keyboard == doc) keyboard = before
                keyboardError = e
            } finally {
                savingKeyboard--
            }
        }
    }

    /** The client for a terminal: a session that has ended or a certificate that changed is dealt with here, as for every call. */
    fun shellApi(): LinagerApi {
        val api = client ?: throw IllegalStateException("not connected")
        return object : LinagerApi by api {
            override suspend fun openTerminal(serverId: String, cols: Int, rows: Int, user: String, events: (TerminalEvent) -> Unit): TerminalConnection =
                page { it.openTerminal(serverId, cols, rows, user, events) }
        }
    }

    suspend fun assistantSettings(): AssistSettings = page { it.assistantSettings() }

    suspend fun saveAssistantSettings(settings: AssistSettings) = page { it.setAssistantSettings(settings) }

    /** The computers that run Quick Support now, and the ones of them a list has shown. */
    var quickSupport by mutableStateOf(emptyList<QsComputer>())
        private set
    var quickSupportSeen by mutableStateOf(emptySet<String>())
        private set
    val quickSupportUnseen: Boolean get() = quickSupport.any { it.id !in quickSupportSeen }

    fun markQuickSupportSeen() {
        if (quickSupportUnseen) quickSupportSeen = quickSupport.map { it.id }.toSet()
    }

    /** The records of the Console that are marked: the list follows at once. */
    suspend fun setFavorite(serverId: String, mode: String, on: Boolean) {
        page { it.call(if (on) "PUT" else "DELETE", "api/servers/$serverId/favorites/$mode") }
        val rest = favorites.filterNot { it.serverId == serverId && it.mode == mode }
        favorites = if (on) rest + Favorite(serverId, mode) else rest
    }

    suspend fun setWebFavorite(id: Long, on: Boolean) {
        page { it.call(if (on) "PUT" else "DELETE", "api/web/resources/$id/favorite") }
        webResources = webResources.map { if (it.id == id) it.copy(favorite = on) else it }
    }

    // leaving

    fun signOut() {
        stopLive()
        stopWaiting()
        val api = client
        scope.launch {
            api?.logout()
            endSession()
            clearData()
        }
    }

    /** Ends the session on a server that is not open (the server is told, the session on the phone goes), and keeps the server.
     *  For the open one it is the sign-out of the screen: the sign-in follows. */
    fun signOutServer(id: String) {
        val profile = store.all().firstOrNull { it.id == id } ?: return
        if (profile.id == currentId) {
            signOut()
            return
        }
        scope.launch {
            runCatching { makeClient(profile).logout() }
            store.update(profile.copy(token = null, csrf = null))
            reloadServers()
            notice = ServerNotice.SignedOut(profile.title)
        }
    }

    /**
     * Forgets the server: the pin, the session and the token of the device are erased. When it was the open one the application moves to another
     * server (the one it came from, else one that has a session), or to the connect screen when there is none.
     */
    fun forgetServer(id: String? = null) {
        val target = id ?: currentId
        val profile = store.all().firstOrNull { it.id == target }
        if (profile == null) {
            // nothing is known under this address: the connect screen is all that is left
            if (store.all().isEmpty()) screen = Screen.CONNECT
            return
        }
        val wasOpen = profile.id == currentId
        val api = if (wasOpen) client else makeClient(profile)
        if (wasOpen) {
            stopLive()
            stopWaiting()
        }
        scope.launch {
            runCatching { api?.logout() }
            store.forgetDeviceToken(profile.endpoint)
            store.remove(profile.id)
            if (previousId == profile.id) previousId = null
            if (!wasOpen) {
                reloadServers()
                notice = ServerNotice.Forgotten(profile.title, null)
                return@launch
            }
            client = null
            endpoint = null
            fingerprint = null
            rememberedLogin = null
            epoch++
            serverEpoch = epoch
            reset()
            reloadServers()
            val next = nextServer()
            if (next != null) switchServer(next.id, ServerNotice.Forgotten(profile.title, next.title)) else screen = Screen.CONNECT
        }
    }

    /** The server to go to when the open one is left: the one the person came from, else one that has a session, else the first. */
    private fun nextServer(): Profile? {
        val list = store.all()
        return list.firstOrNull { it.id == previousId } ?: list.firstOrNull { it.token != null } ?: list.firstOrNull()
    }

    // several servers

    /** The id of the server that is open. */
    val currentId: String? get() = endpoint?.let { "${it.host}:${it.port}" }

    /**
     * Opens a server of the phone: the sign-in when it has no session, else its dashboard. What belonged to the server that was open (the
     * stream, the answers on the way, the connections) is let go.
     */
    fun switchServer(id: String, told: ServerNotice? = null) {
        val profile = store.all().firstOrNull { it.id == id } ?: return
        if (profile.id == currentId && screen == Screen.DASHBOARD) return
        stopLive()
        stopWaiting()
        refreshJob?.cancel()
        refreshJob = null
        store.select(id)
        reset()
        pending = null
        previousId = null
        notice = if (profile.token == null) null else told ?: ServerNotice.Opened(profile.title)
        open(profile)
    }

    /** "Add a server": the connect screen over the servers the phone has; the way back leads to the open one. */
    fun beginAddingServer() {
        previousId = currentId
        stopLive()
        stopWaiting()
        refreshJob?.cancel()
        refreshJob = null
        pending = null
        connectError = null
        screen = Screen.CONNECT
    }

    /** Back from the connect screen to the server that was open. */
    fun cancelAddingServer() {
        val target = previousId ?: store.load()?.id ?: store.all().firstOrNull()?.id ?: return
        pending = null
        connectError = null
        switchServer(target)
    }

    /**
     * Back from the sign-in screen when the phone has other servers: a server that was added a moment ago and never signed in is not kept,
     * then the application goes back to the one it came from.
     */
    fun leaveLogin() {
        store.load()?.let {
            if (it.login == null && it.token == null) {
                store.forgetDeviceToken(it.endpoint)
                store.remove(it.id)
                client = null
                endpoint = null
                epoch++
                serverEpoch = epoch
                reloadServers()
            }
        }
        val next = nextServer()
        if (next == null) {
            reset()
            screen = Screen.CONNECT
            return
        }
        switchServer(next.id)
    }

    /** The server shows a new certificate and the person confirmed it, after comparing: it replaces the pinned one. */
    fun acceptNewCertificate() {
        val seen = pinProblem?.seen ?: return
        val profile = store.load()?.copy(fingerprint = seen) ?: return
        store.save(profile)
        adopt(profile)
        pinProblem = null
        dismissedPin = null
        connectError = null
        loginError = null
        offline = false
        if (screen == Screen.DASHBOARD) {
            stopLive()
            scope.launch { refresh() }
            startLive()
        }
    }

    /** "Not now": the same certificate is not announced again until the server shows another one. */
    fun dismissPinProblem() {
        dismissedPin = pinProblem
        pinProblem = null
    }

    private fun persist(api: LinagerApi, login: String? = null) {
        val c = api.credentials()
        val p = store.load() ?: return
        if (p.endpoint != endpoint) return
        val next = p.copy(token = c.token, csrf = c.csrf, login = login ?: p.login, name = session?.serverName ?: p.name)
        if (next != p) {
            store.save(next)
            reloadServers()
        }
    }

    private fun clearData() {
        cards = emptyList()
        folders = emptyList()
        agentFlags = emptyMap()
        favorites = emptyList()
        webResources = emptyList()
        quickSupport = emptyList()
        quickSupportSeen = emptySet()
        flagsAt = null
        updatedAt = null
        offline = false
        keyboard = KeyboardDoc()
        keyboardError = null
    }

    private fun reset() {
        clearData()
        session = null
        listsRead = false
        pinProblem = null
        dismissedPin = null
        loginError = null
        needsCode = false
        connectError = null
    }
}

/** A server of the phone as the list of the servers shows it. */
data class ServerEntry(
    val id: String,
    /** The name the server gave itself, else its host. */
    val title: String,
    /** "host:port". */
    val address: String,
    /** No session: the sign-in is needed to open it. */
    val needsLogin: Boolean,
    /** The server that is open now. */
    val isCurrent: Boolean,
    val login: String?,
)

/** What the person is told after a change of the servers; the screen words it (it is shown when the main screen is there). */
sealed interface ServerNotice {
    /** A server was opened (chosen, or added and signed in to). */
    data class Opened(val name: String) : ServerNotice
    /** The address that was typed is a server that is already there: it was opened. */
    data class Exists(val name: String) : ServerNotice
    /** A server was forgotten; `opened` is the one the application moved to (null: the forgotten one was not open). */
    data class Forgotten(val name: String, val opened: String?) : ServerNotice
    data class SignedOut(val name: String) : ServerNotice
}

/** For the tests and for a phone that has no store yet: the servers are in memory. */
class MemoryProfileStore(var book: ProfileBook = ProfileBook()) : ProfileStore {
    constructor(profile: Profile?) : this(if (profile == null) ProfileBook() else ProfileBook().save(profile))

    val tokens = mutableMapOf<String, String>()
    val keyboards = mutableMapOf<String, KeyboardDoc>()
    override fun load() = book.open
    override fun all() = book.list
    override fun save(profile: Profile) { book = book.save(profile) }
    override fun update(profile: Profile) { book = book.update(profile) }
    override fun select(id: String) { book = book.select(id) }
    override fun remove(id: String) { book = book.remove(id) }
    override fun clear() { book.current?.let { book = book.remove(it) } }
    override fun deviceToken(endpoint: Endpoint) = tokens.getOrPut(endpoint.display) { DeviceIdentity.makeToken() }
    override fun forgetDeviceToken(endpoint: Endpoint) { tokens.remove(endpoint.display) }
    override fun loadKeyboard(account: String) = keyboards[account]
    override fun saveKeyboard(account: String, doc: KeyboardDoc) { keyboards[account] = doc }
}
