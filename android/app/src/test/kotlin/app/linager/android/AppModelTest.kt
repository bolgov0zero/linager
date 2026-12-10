package app.linager.android

import app.linager.android.core.*
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

private class MemoryStore(var profile: Profile? = null) : ProfileStore {
    val tokens = mutableMapOf<String, String>()
    override fun load() = profile
    override fun save(profile: Profile) { this.profile = profile }
    override fun clear() { profile = null }
    override fun deviceToken(endpoint: Endpoint) = tokens.getOrPut(endpoint.display) { DeviceIdentity.makeToken() }
    override fun forgetDeviceToken(endpoint: Endpoint) { tokens.remove(endpoint.display) }
    val keyboards = mutableMapOf<String, KeyboardDoc>()
    override fun loadKeyboard(account: String) = keyboards[account]
    override fun saveKeyboard(account: String, doc: KeyboardDoc) { keyboards[account] = doc }
}

private class FakeApi : LinagerApi {
    var password = "secret"
    var totp: String? = null
    var waiting = false
    var failure: LinagerError? = null
    var cards = listOf(ServerCard("a", "web-01", online = true))
    var asked = 0
    var loggedOut = false
    private var signedIn = false

    var role = "admin"
    var modules = emptyList<String>()
    val events = MutableSharedFlow<String>(extraBufferCapacity = 8)
    private fun session() = SessionInfo("c", "admin", role, modules, device = DeviceState(confirm = waiting, status = if (waiting) "pending" else "approved"))
    private fun check() { failure?.let { throw it } }

    override suspend fun login(login: String, password: String, totp: String?): SessionInfo {
        check()
        if (password != this.password) throw LinagerError.InvalidCredentials
        if (this.totp != null && totp == null) throw LinagerError.TotpRequired
        if (this.totp != null && totp != this.totp) throw LinagerError.InvalidCredentials
        signedIn = true
        return session()
    }
    override suspend fun me(): SessionInfo { check(); return session() }
    override suspend fun dashboard(): List<ServerCard> { check(); asked++; return cards }
    override suspend fun folders() = emptyList<Folder>()
    override suspend fun agentFlags() = emptyMap<String, AgentFlag>()
    override suspend fun favorites() = emptyList<Favorite>()
    override suspend fun webResources() = emptyList<WebResource>()
    override suspend fun serverDetail(serverId: String): ServerDetail { check(); return ServerDetail(serverId) }
    override suspend fun history(serverId: String) = History()
    override suspend fun logout() { loggedOut = true; signedIn = false }
    val shells = mutableListOf<Shell>()
    var terminalFailure: LinagerError? = null
    override suspend fun openTerminal(serverId: String, cols: Int, rows: Int, user: String, events: (TerminalEvent) -> Unit): TerminalConnection {
        terminalFailure?.let { throw it }
        return Shell("$cols x $rows $user", events).also { shells += it }
    }
    override suspend fun terminalUsers(serverId: String) = listOf("root", "anna")
    var kept = KeyboardDoc()
    val ran = mutableListOf<Pair<Long, String>>()
    override suspend fun keyboard(): KeyboardDoc { check(); return kept }
    override suspend fun setKeyboard(doc: KeyboardDoc): KeyboardDoc { check(); kept = doc; return doc }
    override suspend fun snippetRan(id: Long, serverId: String) { ran += id to serverId }
    override fun live(): Flow<String> = events
    override fun credentials() = if (signedIn) Credentials("token", "c") else Credentials()
}

private class Shell(val opened: String, val events: (TerminalEvent) -> Unit) : TerminalConnection {
    val sent = StringBuilder()
    val sizes = mutableListOf<Pair<Int, Int>>()
    var closed = false
    override fun send(bytes: ByteArray) { sent.append(String(bytes)) }
    override fun resize(cols: Int, rows: Int) { sizes += cols to rows }
    override fun close() { closed = true }
}

@OptIn(ExperimentalCoroutinesApi::class)
class AppModelTest {
    private val api = FakeApi()
    private val store = MemoryStore()

    private fun TestScope.model(): AppModel = AppModel(
        backgroundScope, store, { api }, probe = { "SHA256:abc" }, blocking = StandardTestDispatcher(testScheduler), now = { testScheduler.currentTime },
    )

    private fun saved(token: String? = "token") = Profile("ops.example", 8443, "SHA256:abc", "admin", token, "c")

    @Test
    fun theEventOfAccessAsksWhoIsSignedInAgain() = runTest {
        store.profile = saved()
        api.role = "operator"
        api.modules = listOf("terminal")
        val model = model()
        model.launch()
        model.appear()
        runCurrent()
        assertFalse(model.session!!.can("files"))
        assertTrue(model.listsRead)
        api.modules = listOf("terminal", "files")
        api.events.emit("access")
        runCurrent()
        assertTrue(model.session!!.can("files"))
        model.disappear()
    }

    @Test
    fun fromTheAddressToTheDashboard() = runTest {
        val model = model()
        model.launch()
        assertEquals(Screen.CONNECT, model.screen)
        model.connect("https://ops.example:8443/", "")
        runCurrent()
        assertEquals(PendingTrust(Endpoint("ops.example", 8443), "SHA256:abc"), model.pending)
        assertNull(store.profile) // nothing is kept before the person has compared the fingerprint
        model.trust()
        assertEquals(Screen.LOGIN, model.screen)
        model.signIn("admin", "wrong", null)
        runCurrent()
        assertEquals(LinagerError.InvalidCredentials, model.loginError)
        api.totp = "123456"
        model.signIn("admin", "secret", null)
        runCurrent()
        assertTrue(model.needsCode)
        assertNull(model.loginError)
        model.signIn("admin", "secret", "123456")
        runCurrent()
        assertEquals(Screen.DASHBOARD, model.screen)
        assertEquals(listOf("web-01"), model.cards.map { it.name })
        assertEquals("token", store.profile!!.token)
    }

    @Test
    fun aSessionThatEndedAsksForTheSignInAgain() = runTest {
        store.profile = saved()
        val model = model()
        model.launch()
        runCurrent()
        assertEquals(Screen.DASHBOARD, model.screen)
        api.failure = LinagerError.Unauthorized
        model.refresh()
        assertEquals(Screen.LOGIN, model.screen)
        assertNull(store.profile!!.token)
        assertEquals("SHA256:abc", store.profile!!.fingerprint)
    }

    @Test
    fun aServerOutOfReachKeepsWhatWasShown() = runTest {
        store.profile = saved()
        val model = model()
        model.appear()
        model.launch()
        runCurrent()
        api.failure = LinagerError.Unreachable("down")
        model.refresh()
        assertEquals(Screen.DASHBOARD, model.screen)
        assertTrue(model.offline)
        assertEquals(1, model.cards.size)
        // the stream asks again by itself once it is opened anew
        api.failure = null
        model.disappear()
        model.appear()
        runCurrent()
        assertFalse(model.offline)
    }

    @Test
    fun aServerThatDidNotAnswerAtTheLaunch() = runTest {
        store.profile = saved()
        api.failure = LinagerError.Unreachable("down")
        val model = model()
        model.appear()
        model.launch()
        runCurrent()
        assertNull(model.session)
        api.failure = null
        advanceTimeBy(10_000)
        model.refresh()
        assertEquals("admin", model.session!!.role)
        assertEquals(1, model.cards.size)
    }

    @Test
    fun aDeviceWaitsForTheApproval() = runTest {
        store.profile = saved(token = null)
        api.waiting = true
        val model = model()
        model.launch()
        model.signIn("admin", "secret", null)
        runCurrent()
        assertEquals(Screen.WAITING, model.screen)
        assertEquals(0, api.asked)
        api.waiting = false
        advanceTimeBy(3_500)
        runCurrent()
        assertEquals(Screen.DASHBOARD, model.screen)
        assertEquals(1, model.cards.size)
    }

    @Test
    fun aRefusedDeviceIsTold() = runTest {
        store.profile = saved(token = null)
        api.waiting = true
        val model = model()
        model.launch()
        model.signIn("admin", "secret", null)
        runCurrent()
        api.failure = LinagerError.DeviceDenied
        advanceTimeBy(3_500)
        runCurrent()
        assertEquals(Screen.LOGIN, model.screen)
        assertEquals(LinagerError.DeviceDenied, model.loginError)
    }

    @Test
    fun aChangedCertificateWaitsForThePerson() = runTest {
        store.profile = saved()
        val model = model()
        model.launch()
        runCurrent()
        api.failure = LinagerError.PinMismatch("SHA256:new")
        model.refresh()
        assertEquals(PinProblem("SHA256:abc", "SHA256:new"), model.pinProblem)
        assertEquals("SHA256:abc", store.profile!!.fingerprint)
        model.dismissPinProblem()
        model.refresh()
        assertNull(model.pinProblem) // the same certificate is not announced again
        api.failure = LinagerError.PinMismatch("SHA256:other")
        model.refresh()
        api.failure = null
        model.acceptNewCertificate()
        runCurrent()
        assertEquals("SHA256:other", store.profile!!.fingerprint)
        assertNull(model.pinProblem)
    }

    @Test
    fun forgettingTheServerErasesEverything() = runTest {
        store.profile = saved()
        val model = model()
        model.launch()
        runCurrent()
        store.deviceToken(Endpoint("ops.example", 8443))
        model.forgetServer()
        runCurrent()
        assertEquals(Screen.CONNECT, model.screen)
        assertNull(store.profile)
        assertTrue(store.tokens.isEmpty())
        assertTrue(api.loggedOut)
        assertTrue(model.cards.isEmpty())
    }

    @Test
    fun aTerminalFromTheSizeToTheEnd() = runTest {
        val screen = StringBuilder()
        val session = TerminalSession(backgroundScope, api, "a", output = { screen.append(String(it)) }, post = { it() })
        session.start()
        runCurrent()
        assertEquals(listOf("root", "anna"), session.users)
        assertTrue(api.shells.isEmpty()) // nothing is opened before the screen has a size
        session.size(100, 30)
        runCurrent()
        val first = api.shells.single()
        assertEquals("100 x 30 ", first.opened)
        assertEquals(TerminalState.Open, session.state)
        session.size(100, 30)
        session.size(90, 25)
        session.size(80, 20)
        assertTrue(first.sizes.isEmpty()) // the server is told when the size has settled
        advanceTimeBy(200)
        runCurrent()
        assertEquals(listOf(80 to 20), first.sizes)
        session.send("ls".toByteArray())
        assertEquals("ls", first.sent.toString())
        first.events(TerminalEvent.Output("hello".toByteArray()))
        first.events(TerminalEvent.Closed("exit"))
        assertEquals(TerminalState.Closed("exit"), session.state)
        session.reconnect()
        runCurrent()
        assertEquals(TerminalState.Open, session.state)
        session.switchUser("anna")
        runCurrent()
        assertTrue(api.shells[1].closed)
        assertEquals("80 x 20 anna", api.shells[2].opened)
        // what an earlier shell still says is not drawn
        first.events(TerminalEvent.Output("late".toByteArray()))
        assertFalse(screen.contains("late"))
        session.close()
        assertTrue(api.shells[2].closed)
    }

    @Test
    fun aTerminalThatCannotBeOpened() = runTest {
        api.terminalFailure = LinagerError.AgentOffline
        val session = TerminalSession(backgroundScope, api, "a", output = {}, post = { it() })
        session.size(80, 24)
        runCurrent()
        assertEquals(TerminalState.Failed(LinagerError.AgentOffline), session.state)
    }

    @Test
    fun theKeyboardOfTheAccount() = runTest {
        store.profile = saved()
        val model = model()
        model.launch()
        runCurrent()
        val mine = KeyboardDoc().upsert(KeyboardBlock("u1", "Vim", listOf("esc", ":", "/", "cc"))).assign("u1", 0)
        var told = false
        model.saveKeyboard(mine) { told = true }
        assertEquals(mine, model.keyboard) // the screen shows it at once
        assertEquals(1, model.savingKeyboard)
        runCurrent()
        assertEquals(0, model.savingKeyboard)
        assertTrue(told)
        assertEquals(mine, api.kept)
        // refused or out of reach: the screen goes back and says why
        api.failure = LinagerError.Unreachable("down")
        model.saveKeyboard(STANDARD_KEYBOARD)
        runCurrent()
        assertEquals(mine, model.keyboard)
        assertEquals(LinagerError.Unreachable("down"), model.keyboardError)
        // the last copy is there while the server is not
        val again = model()
        again.launch()
        runCurrent()
        again.loadKeyboard()
        assertEquals(mine, again.keyboard)
    }

    @Test
    fun aSnippetIsTypedIntoTheShell() = runTest {
        val session = TerminalSession(backgroundScope, api, "a", output = {}, post = { it() })
        val snippet = Snippet(7, "Two lines", "cd /var/log\r\nls\n")
        session.run(snippet, paste = false) // nothing is open yet
        session.size(80, 24)
        runCurrent()
        session.run(snippet, paste = false)
        session.run(snippet, paste = true)
        runCurrent()
        assertEquals("cd /var/log\rls\rcd /var/log\rls", api.shells.single().sent.toString())
        assertEquals(listOf(7L to "a", 7L to "a"), api.ran)
    }

    @Test
    fun oneConnectionForAServerAndWhatIsMinimizedComesBack() {
        class C(val key: String) { var ended = false }
        val shelf = ConnectionShelf<C>({ it.key }, { it.ended = true })
        shelf.open("a") { C("a") }
        val a = shelf.active!!
        shelf.open("b") { C("b") } // one screen at a time
        assertSame(a, shelf.active)
        shelf.minimize()
        shelf.open("b") { C("b") }
        val b = shelf.active!!
        shelf.minimize()
        assertEquals(listOf(a, b), shelf.minimized)
        shelf.open("a") { throw AssertionError("a second one") }
        assertSame(a, shelf.active)
        assertEquals(listOf(a, b), shelf.all)
        shelf.close(b)
        assertTrue(b.ended)
        assertFalse(a.ended)
        shelf.close(b) // closed once
        shelf.minimize()
        shelf.closeAll()
        assertTrue(a.ended)
        assertTrue(shelf.all.isEmpty())
    }

    @Test
    fun aShellIsHeldWhileItIsThere() = runTest {
        val session = TerminalSession(backgroundScope, api, "a", output = {}, post = { it() })
        assertFalse(session.live) // no size yet, nothing was asked for
        session.size(80, 24)
        assertTrue(session.live)
        runCurrent()
        assertTrue(session.live)
        api.shells.single().events(TerminalEvent.Closed("exit"))
        assertFalse(session.live)
    }

    @Test
    fun addresses() {
        assertEquals(Endpoint("ops.example", 9000), Endpoint.parse("https://ops.example:9000/x", "8443"))
        assertEquals(Endpoint("10.0.0.5", 8443), Endpoint.parse(" 10.0.0.5 ", "8443"))
        assertEquals(Endpoint("::1", 8443), Endpoint.parse("[::1]:8443", ""))
        assertNull(Endpoint.parse("ops.example", ""))
        assertNull(Endpoint.parse("ops.example", "70000"))
        assertNull(Endpoint.parse("two words", "1"))
        assertEquals("https://ops.example:1/api/x?period=1h", Endpoint("ops.example", 1).url("api/x?period=1h").toString())
        assertTrue(isLocalAddress("192.168.1.10"))
        assertTrue(isLocalAddress("100.64.1.1"))
        assertFalse(isLocalAddress("8.8.8.8"))
    }
}
