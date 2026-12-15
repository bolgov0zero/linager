package app.linager.android

import app.linager.android.core.*
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

// Several servers on one phone (ios/Tests/LinagerKitTests/ServersTests.swift): the book, the list, switching, adding, signing out, forgetting.

private const val OFFICE = "office.example.net:9443"
private const val HOME = "home.example.net:9443"
private const val ALFA = "alfa.example.org:9443"

private fun profile(host: String, token: String? = "tok", login: String? = "admin", name: String? = null) =
    Profile(host, 9443, "SHA256:$host", login, token, if (token == null) null else "c", name)

/** The server of one address: it answers for itself and remembers what it was asked. */
private class ServerApi(val cards: List<ServerCard>, var name: String? = null) : LinagerApi {
    var loggedOut = false
    var failure: LinagerError? = null
    var signedIn = true
    private fun session() = SessionInfo("c", "admin", server = name?.let { ServerBrief("id-$it", it) })
    override suspend fun login(login: String, password: String, totp: String?): SessionInfo { signedIn = true; return session() }
    override suspend fun me(): SessionInfo { failure?.let { throw it }; return session() }
    override suspend fun dashboard(): List<ServerCard> { failure?.let { throw it }; return cards }
    override suspend fun folders() = emptyList<Folder>()
    override suspend fun agentFlags() = emptyMap<String, AgentFlag>()
    override suspend fun favorites() = emptyList<Favorite>()
    override suspend fun webResources() = emptyList<WebResource>()
    override suspend fun serverDetail(serverId: String): ServerDetail = ServerDetail(serverId)
    override suspend fun history(serverId: String) = History()
    override suspend fun logout() { loggedOut = true; signedIn = false }
    override suspend fun terminalUsers(serverId: String) = emptyList<String>()
    override suspend fun keyboard() = KeyboardDoc()
    override suspend fun setKeyboard(doc: KeyboardDoc) = doc
    override suspend fun snippetRan(id: Long, serverId: String) {}
    override fun live(): Flow<String> = MutableSharedFlow()
    override fun credentials() = if (signedIn) Credentials("token", "c") else Credentials()
}

@OptIn(ExperimentalCoroutinesApi::class)
class ServersTest {
    private val office = ServerApi(listOf(ServerCard("o1", "web-01", online = true)))
    private val home = ServerApi(listOf(ServerCard("h1", "nas-home", online = true)))
    private val alfa = ServerApi(listOf(ServerCard("a1", "crm", online = true)))
    private val apis = mapOf(OFFICE to office, HOME to home, ALFA to alfa)

    private fun TestScope.model(store: MemoryProfileStore, probe: (Endpoint) -> String = { "SHA256:new" }) = AppModel(
        backgroundScope, store, { apis[it.id] ?: ServerApi(emptyList()) }, probe = probe, blocking = StandardTestDispatcher(testScheduler),
        now = { testScheduler.currentTime },
    )

    private fun book(vararg p: Profile, current: String? = p.firstOrNull()?.id) = MemoryProfileStore(ProfileBook(current, p.toList()))

    // the book

    @Test
    fun aBookKeepsTheOrderAndOpensWhatWasSavedLast() {
        var b = ProfileBook()
        b = b.save(profile("office.example.net"))
        b = b.save(profile("home.example.net"))
        assertEquals(listOf(OFFICE, HOME), b.list.map { it.id })
        assertEquals("home.example.net", b.open?.host)
        b = b.select(OFFICE)
        assertEquals("office.example.net", b.open?.host)
        b = b.save(profile("home.example.net", token = null)) // a known server is replaced in its place and opened
        assertEquals(2, b.list.size)
        assertNull(b.open?.token)
    }

    @Test
    fun updatingKeepsTheOpenServerAndRemovingTheOpenOneOpensNone() {
        var b = ProfileBook(OFFICE, listOf(profile("office.example.net"), profile("home.example.net")))
        b = b.update(profile("home.example.net", token = null))
        assertEquals(OFFICE, b.current)
        assertNull(b.list[1].token)
        b = b.remove(OFFICE)
        assertNull(b.current)
        assertEquals(1, b.list.size)
    }

    @Test
    fun aProfileIsNamedByTheServerOrByItsHost() {
        assertEquals("Офис", profile("office.example.net", name = "Офис").title)
        assertEquals("office.example.net", profile("office.example.net", name = "  ").title)
        assertEquals("office.example.net", profile("office.example.net").title)
    }

    @Test
    fun theNameOfTheServerComesFromTheAnswerOfMe() {
        val info = Wire.decodeFromString<SessionInfo>("""{"csrf":"c","login":"admin","role":"admin","server":{"id":"abc","name":"Офис"}}""")
        assertEquals("Офис", info.serverName)
        assertEquals("abc", info.serverId)
        assertNull(Wire.decodeFromString<SessionInfo>("""{"csrf":"c","login":"admin"}""").serverName)
    }

    @Test
    fun aProfileWrittenByAnEarlierVersionDecodes() {
        val p = Wire.decodeFromString<Profile>("""{"host":"srv.example.com","port":8443,"fingerprint":"SHA256:x","login":"admin","token":"t","csrf":"c"}""")
        assertNull(p.name)
        assertEquals("srv.example.com:8443", p.id)
    }

    @Test
    fun aStoreOfOneServerStillWorksAsBefore() {
        val one = object : ProfileStore {
            var profile: Profile? = profile("office.example.net")
            override fun load() = profile
            override fun save(profile: Profile) { this.profile = profile }
            override fun clear() { profile = null }
            override fun deviceToken(endpoint: Endpoint) = "t"
            override fun forgetDeviceToken(endpoint: Endpoint) {}
        }
        assertEquals(listOf(OFFICE), one.all().map { it.id })
        one.remove(HOME)
        assertNotNull(one.load())
        one.remove(OFFICE)
        assertNull(one.load())
    }

    // the list the screens read

    @Test
    fun theListSaysWhichServerIsOpenAndWhichNeedsASignIn() = runTest {
        val m = model(book(profile("office.example.net", name = "Офис"), profile("home.example.net"), profile("alfa.example.org", token = null, login = "ivan")))
        m.launch()
        runCurrent()
        assertEquals(listOf("Офис", "home.example.net", "alfa.example.org"), m.servers.map { it.title })
        assertEquals(listOf(true, false, false), m.servers.map { it.isCurrent })
        assertEquals(listOf(false, false, true), m.servers.map { it.needsLogin })
        assertEquals("alfa.example.org:9443", m.servers[2].address)
        assertEquals(OFFICE, m.currentId)
    }

    @Test
    fun theNameTheServerGaveItselfIsKept() = runTest {
        office.name = "Офис"
        val store = book(profile("office.example.net"))
        val m = model(store)
        m.launch()
        runCurrent()
        assertEquals("Офис", store.load()?.name)
        assertEquals("Офис", m.servers.first().title)
    }

    // switching

    @Test
    fun switchingOpensTheOtherServerAndShowsItsOwnData() = runTest {
        val m = model(book(profile("office.example.net", name = "Офис"), profile("home.example.net", name = "Дом")))
        m.launch()
        runCurrent()
        assertEquals(listOf("web-01"), m.cards.map { it.name })
        m.switchServer(HOME)
        runCurrent()
        assertEquals(Screen.DASHBOARD, m.screen)
        assertEquals(listOf("nas-home"), m.cards.map { it.name })
        assertEquals(HOME, m.currentId)
        assertEquals(ServerNotice.Opened("Дом"), m.notice)
        assertEquals(listOf(false, true), m.servers.map { it.isCurrent })
    }

    @Test
    fun aServerWithoutASessionOpensTheSignIn() = runTest {
        val m = model(book(profile("office.example.net"), profile("alfa.example.org", token = null, login = "ivan")))
        m.launch()
        runCurrent()
        m.switchServer(ALFA)
        assertEquals(Screen.LOGIN, m.screen)
        assertEquals("ivan", m.rememberedLogin)
        assertNull(m.notice)
        assertTrue(m.cards.isEmpty())
    }

    @Test
    fun theSignInToAnotherServerSaysItIsOpen() = runTest {
        val m = model(book(profile("office.example.net", name = "Офис"), profile("alfa.example.org", token = null, login = "ivan", name = "Альфа")))
        m.launch()
        runCurrent()
        m.switchServer(ALFA)
        m.signIn("ivan", "pw", null)
        runCurrent()
        assertEquals(Screen.DASHBOARD, m.screen)
        assertEquals(ServerNotice.Opened("Альфа"), m.notice)
    }

    @Test
    fun everySwitchBuildsTheScreenOfTheServerAgain() = runTest {
        val m = model(book(profile("office.example.net"), profile("home.example.net")))
        m.launch()
        runCurrent()
        val before = m.serverEpoch
        m.switchServer(HOME)
        runCurrent()
        assertTrue(m.serverEpoch > before)
    }

    // adding

    @Test
    fun addingAServerKeepsTheOthersAndGoesBackOnCancel() = runTest {
        val store = book(profile("office.example.net", name = "Офис"))
        val m = model(store)
        m.launch()
        runCurrent()
        m.beginAddingServer()
        assertEquals(Screen.CONNECT, m.screen)
        m.cancelAddingServer()
        runCurrent()
        assertEquals(Screen.DASHBOARD, m.screen)
        assertEquals(OFFICE, m.currentId)
        assertEquals(1, store.all().size)
    }

    @Test
    fun aNewServerIsPinnedAfterTheConfirmationAndAddedToTheList() = runTest {
        val store = book(profile("office.example.net", name = "Офис"))
        val m = model(store)
        m.launch()
        runCurrent()
        m.beginAddingServer()
        m.connect("alfa.example.org", "9443")
        runCurrent()
        assertEquals("SHA256:new", m.pending?.fingerprint)
        assertEquals(1, store.all().size) // nothing is kept before the person confirms
        m.trust()
        assertEquals(Screen.LOGIN, m.screen)
        assertEquals(listOf(OFFICE, ALFA), store.all().map { it.id })
        assertEquals(ALFA, m.currentId)
        assertEquals(listOf(false, true), m.servers.map { it.isCurrent })
    }

    @Test
    fun theSameAddressIsNotAddedTwiceItIsOpened() = runTest {
        val store = book(profile("office.example.net", name = "Офис"), profile("home.example.net", name = "Дом"))
        val m = model(store)
        m.launch()
        runCurrent()
        m.beginAddingServer()
        m.connect("home.example.net", "9443")
        runCurrent()
        assertEquals(2, store.all().size)
        assertEquals(Screen.DASHBOARD, m.screen)
        assertEquals(HOME, m.currentId)
        assertEquals(ServerNotice.Exists("Дом"), m.notice)
        assertNull(m.pending)
    }

    @Test
    fun backFromTheSignInOfANewServerDropsItAndReturnsToThePreviousOne() = runTest {
        val store = book(profile("office.example.net", name = "Офис"))
        val m = model(store)
        m.launch()
        runCurrent()
        m.beginAddingServer()
        m.connect("alfa.example.org", "9443")
        runCurrent()
        m.trust()
        m.leaveLogin()
        runCurrent()
        assertEquals(listOf(OFFICE), store.all().map { it.id })
        assertEquals(Screen.DASHBOARD, m.screen)
        assertEquals(OFFICE, m.currentId)
    }

    @Test
    fun backFromTheSignInOfAKnownServerKeepsIt() = runTest {
        val store = book(profile("office.example.net", name = "Офис"), profile("alfa.example.org", token = null, login = "ivan"))
        val m = model(store)
        m.launch()
        runCurrent()
        m.switchServer(ALFA)
        m.leaveLogin()
        runCurrent()
        assertEquals(2, store.all().size)
        assertEquals(OFFICE, m.currentId)
        assertEquals(Screen.DASHBOARD, m.screen)
    }

    // signing out and forgetting

    @Test
    fun signingOutOfAServerThatIsNotOpenEndsItsSessionAndKeepsIt() = runTest {
        val store = book(profile("office.example.net", name = "Офис"), profile("home.example.net", name = "Дом"))
        val m = model(store)
        m.launch()
        runCurrent()
        m.signOutServer(HOME)
        runCurrent()
        assertTrue(home.loggedOut)
        assertFalse(office.loggedOut)
        assertEquals(listOf("token", null), store.all().map { it.token }) // the open one keeps the session the server gave, the other has none
        assertEquals(listOf(false, true), m.servers.map { it.needsLogin })
        assertEquals(OFFICE, m.currentId)
        assertEquals(ServerNotice.SignedOut("Дом"), m.notice)
    }

    @Test
    fun forgettingAServerThatIsNotOpenErasesItsPinSessionAndDevice() = runTest {
        val store = book(profile("office.example.net", name = "Офис"), profile("home.example.net", name = "Дом"))
        val device = store.deviceToken(Endpoint("home.example.net", 9443))
        val m = model(store)
        m.launch()
        runCurrent()
        m.forgetServer(HOME)
        runCurrent()
        assertEquals(listOf(OFFICE), store.all().map { it.id })
        assertNotEquals(device, store.deviceToken(Endpoint("home.example.net", 9443))) // a new device if it is added again
        assertTrue(home.loggedOut)
        assertEquals(OFFICE, m.currentId)
        assertEquals(Screen.DASHBOARD, m.screen)
        assertEquals(ServerNotice.Forgotten("Дом", null), m.notice)
    }

    @Test
    fun forgettingTheOpenServerMovesToAnotherOne() = runTest {
        val store = book(profile("office.example.net", name = "Офис"), profile("home.example.net", name = "Дом"))
        val m = model(store)
        m.launch()
        runCurrent()
        m.forgetServer()
        runCurrent()
        assertEquals(listOf(HOME), store.all().map { it.id })
        assertEquals(Screen.DASHBOARD, m.screen)
        assertEquals(HOME, m.currentId)
        assertEquals(listOf("nas-home"), m.cards.map { it.name })
        assertEquals(ServerNotice.Forgotten("Офис", "Дом"), m.notice)
    }

    @Test
    fun forgettingTheOpenServerPrefersOneThatHasASession() = runTest {
        val m = model(book(profile("office.example.net", name = "Офис"), profile("alfa.example.org", token = null, login = "ivan", name = "Альфа"), profile("home.example.net", name = "Дом")))
        m.launch()
        runCurrent()
        m.forgetServer()
        runCurrent()
        assertEquals(HOME, m.currentId)
    }

    @Test
    fun forgettingTheOnlyServerLeadsToTheConnectScreen() = runTest {
        val store = book(profile("office.example.net"))
        val m = model(store)
        m.launch()
        runCurrent()
        m.forgetServer()
        runCurrent()
        assertTrue(store.all().isEmpty())
        assertEquals(Screen.CONNECT, m.screen)
        assertTrue(m.servers.isEmpty())
        assertNull(m.currentId)
    }

    @Test
    fun aPhoneThatWasUpdatedOpensItsOneServer() = runTest {
        val m = model(MemoryProfileStore(Profile("office.example.net", 9443, "SHA256:x", "admin", "tok", "c")))
        m.launch()
        runCurrent()
        assertEquals(Screen.DASHBOARD, m.screen)
        assertEquals(listOf("office.example.net"), m.servers.map { it.title })
    }
}
