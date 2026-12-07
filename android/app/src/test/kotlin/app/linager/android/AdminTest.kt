package app.linager.android

import app.linager.android.core.*
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

/** The pages of the administrator; the answers of the server and the expectations are the ones of the tests of the iPhone application. */
@OptIn(ExperimentalCoroutinesApi::class)
class AdminTest {
    private inline fun <reified T> read(text: String): T = Wire.decodeFromString(text)

    /** A server that writes down what it is asked and answers by the method and the path. */
    private class Server : AdminServer {
        val asked = mutableListOf<String>()
        val answers = mutableMapOf<String, ArrayDeque<String>>()
        var refuse: ((String) -> LinagerError?)? = null

        fun answer(call: String, vararg text: String) {
            answers[call] = ArrayDeque(text.toList())
        }

        override suspend fun call(method: String, path: String, body: String?, seconds: Long): String {
            val call = "$method $path"
            asked += call + (body?.let { " $it" } ?: "")
            refuse?.invoke(call)?.let { throw it }
            val list = answers[call] ?: return "{}"
            // the last answer of a call is said again
            return if (list.size > 1) list.removeFirst() else list.first()
        }
    }

    @Test
    fun theUsersAndTheirForms() {
        val u: UserRow = read("""{"id":4,"login":"p.orlov","name":"Павел Орлов","role":"operator","totp_enabled":true,"created_at":"2026-11-18T10:00:00Z","current":false,"notify":true,"access":{"servers":["web-01"],"groups":[2,3],"tags":[1],"modules":["terminal","logs"],"web":[5]}}""")
        assertEquals(UserRole.OPERATOR, u.userRole)
        assertEquals(4, u.access!!.reach)
        assertEquals("ПО", u.initials)
        assertTrue(u.notify && u.totpEnabled && !u.disabled)
        val old: UserRow = read("""{"id":1,"login":"admin"}""")
        assertEquals("admin", old.displayName)
        assertNull(old.access)
        assertTrue(UserForm.loginValid("p.orlov"))
        assertFalse(UserForm.loginValid("Pavel") || UserForm.loginValid("ab") || UserForm.loginValid("a".repeat(33)))
        assertTrue(UserForm.passwordValid("twelve-chars") && !UserForm.passwordValid("short"))
        assertTrue(AdminModules.hasRoot(listOf("logs", "files")) && !AdminModules.hasRoot(listOf("logs", "services", "apt")))
        assertEquals(16, AdminModules.groups.flatMap { it.second }.size)
        val quick = UserAccess(modules = listOf("terminal"), qsTags = listOf(3)).withQuickSupport(true)
        assertEquals(listOf("terminal", "quicksupport") to listOf(3L), quick.modules to quick.qsTags)
        assertEquals(listOf("terminal") to emptyList<Long>(), quick.withQuickSupport(false).let { it.modules to it.qsTags })
    }

    @Test
    fun whatTheUsersSend() = runTest {
        val server = Server()
        server.answer("GET api/users", """{"users":[{"id":1,"login":"admin","current":true},{"id":2,"login":"ivan","name":"Ivan","role":"operator"}]}""")
        val model = UsersModel(server)
        model.load()
        assertEquals(2, model.users.size)
        server.asked.clear()
        assertTrue(model.setDisabled(listOf(2), true))
        assertTrue(model.setPassword(2, "twelve-chars"))
        assertTrue(model.reset2fa(listOf(2)))
        assertTrue(model.delete(listOf(2)))
        assertEquals(
            listOf(
                """PUT api/users/2/disabled {"disabled":true,"confirm":true}""", "GET api/users",
                """POST api/users/2/password {"password":"twelve-chars","confirm":true}""", "GET api/users",
                """POST api/users/2/2fa/reset {"confirm":true}""", "GET api/users",
                """DELETE api/users/2 {"confirm":true}""", "GET api/users",
            ),
            server.asked,
        )
        server.asked.clear()
        assertTrue(model.saveAccess(model.user(2)!!, "Ivan P", UserRole.OPERATOR, true, UserAccess(servers = listOf("srv-a"), modules = listOf("logs"))))
        assertEquals("""PUT api/users/2/name {"name":"Ivan P"}""", server.asked[0])
        assertEquals("""PUT api/users/2/notify {"enabled":true}""", server.asked[1])
        // every field of the access is written, the empty ones too
        assertEquals("""PUT api/users/2/access {"role":"operator","servers":["srv-a"],"groups":[],"tags":[],"modules":["logs"],"web":[],"qs_tags":[]}""", server.asked[2])
        server.asked.clear()
        // an administrator has no list of what it may reach, an auditor no notices
        model.saveAccess(model.user(2)!!, "Ivan", UserRole.ADMIN, false, UserAccess(servers = listOf("srv-a")))
        assertEquals("""PUT api/users/2/access {"role":"admin","servers":[],"groups":[],"tags":[],"modules":[],"web":[],"qs_tags":[]}""", server.asked[0])
        server.asked.clear()
        server.answer("GET api/users", """{"users":[{"id":7,"login":"new"}]}""")
        assertEquals(7L, model.create("new", "New", "twelve-chars", UserRole.OPERATOR))
        assertTrue(server.asked[0], server.asked[0].startsWith("""POST api/users {"login":"new","name":"New","password":"twelve-chars","role":"operator","notify":false,"servers":[]"""))

        // a refusal is kept for the page and the list is read again
        server.refuse = { if (it.startsWith("DELETE")) LinagerError.Server(409) else null }
        assertFalse(model.delete(listOf(7)))
        assertEquals(Problem.Failed(LinagerError.Server(409)), model.error)
    }

    @Test
    fun theSnippetsAndTheirOrder() = runTest {
        val server = Server()
        server.answer("GET api/snippets", """{"snippets":[{"id":1,"name":"a","command":"x"},{"id":2,"name":"b","command":"y"},{"id":3,"name":"c","command":"z"}]}""")
        val model = SnippetsModel(server)
        model.load()
        model.move(0, 2)
        assertEquals(listOf(2L, 3L, 1L), model.items.map { it.id })
        assertEquals("""PUT api/snippets/order {"ids":[2,3,1]}""", server.asked.last())
        // the order the server does not take is taken back
        server.refuse = { if (it.startsWith("PUT")) LinagerError.Server(500) else null }
        model.move(0, 1)
        assertEquals(listOf(2L, 3L, 1L), model.items.map { it.id })
        assertNotNull(model.error)
        server.refuse = null
        // an order that is taken leaves no error of the one before
        model.move(0, 1)
        assertNull(model.error)
        model.save(null, "d", "echo")
        assertEquals("""POST api/snippets {"name":"d","command":"echo"}""", server.asked[server.asked.size - 2])
        model.save(2, "b", "y2")
        assertEquals("""PUT api/snippets/2 {"name":"b","command":"y2"}""", server.asked[server.asked.size - 2])

        assertEquals(listOf(4, 1, 2, 3), Reorder.moved(listOf(1, 2, 3, 4), 3, 0))
        assertEquals(listOf(1, 2, 3), Reorder.moved(listOf(1, 2, 3), 5, 0))
        assertEquals(2, Reorder.target(1, 70f, 60f, 5))
        assertEquals(0, Reorder.target(1, -400f, 60f, 5))
        assertEquals(4, Reorder.target(3, 900f, 60f, 5))
    }

    private val accessState =
        """{"config":{"mode":"white","white":[{"cidr":"203.0.113.7","note":"home"},{"cidr":"home.example.org","note":""}],"black":[]},"you":{"ip":"203.0.113.7","allowed":true,"reason":"in_white"},"denied_24h":3,"hosts":{"home.example.org":{"ips":["203.0.113.7"],"checked_at":1700000000,"failing":false,"expired":false}}}"""

    @Test
    fun theAddressesOfTheLists() {
        val s: AccessState = read(accessState)
        assertEquals(2 to 3, s.config.rules.size to s.denied24h)
        assertEquals(listOf("203.0.113.7"), s.hosts.getValue("home.example.org").ips)
        val kinds = mapOf(
            "203.0.113.7" to AddressKind.IPV4, "203.0.113.0/24" to AddressKind.IPV4, "203.0.113.0/33" to null, "300.1.1.1" to null,
            "2001:db8::1" to AddressKind.IPV6, "2001:db8::/32" to AddressKind.IPV6, "home.example.duckdns.org" to AddressKind.HOST,
            "localhost" to null, "" to null, "a/b/c" to null, "1.2.3.4/x" to null,
        )
        for ((raw, kind) in kinds) assertEquals(raw, kind, AccessAddress.kind(raw))
        // the rules follow the mode; off has no list to change
        val c = AccessConfig("black", white = listOf(AccessRule("10.0.0.0/8")))
        val added = c.withRules(c.rules + AccessRule("192.0.2.44"))
        assertEquals(1 to 1, added.black.size to added.white.size)
        val off = added.copy(mode = "off")
        assertEquals(off, off.withRules(listOf(AccessRule("1.1.1.1"))))
    }

    @Test
    fun theDraftOfTheAccess() = runTest {
        val server = Server()
        server.answer("GET api/app-access", accessState)
        server.answer("POST api/app-access/check", """{"problems":[],"you":{"ip":"203.0.113.7","allowed":true,"reason":"in_white"}}""")
        val model = AccessModel(server, backgroundScope)
        model.load()
        assertFalse(model.dirty)
        server.asked.clear()

        assertEquals(Problem.Words("acc.err.addr"), model.add("not an address", ""))
        assertEquals(Problem.Words("acc.err.dup"), model.add("203.0.113.7", ""))
        server.answer("POST api/app-access/resolve", """{"status":{"ips":[]}}""")
        assertEquals(Problem.Words("acc.err.unresolved", listOf("x.example.org")), model.add("x.example.org", ""))
        assertFalse(model.dirty)
        assertNull(model.add(" 198.51.100.0/24 ", "office"))
        assertTrue(model.dirty)
        // the server judges the draft a little after the last change of it, once for several of them
        server.asked.clear()
        model.setMode("white")
        model.remove(listOf("home.example.org"))
        advanceTimeBy(400)
        runCurrent()
        assertEquals(1, server.asked.size)
        assertTrue(server.asked[0], server.asked[0].startsWith("""POST api/app-access/check {"config":{"mode":"white","white":[{"cidr":"203.0.113.7","note":"home"},{"cidr":"198.51.100.0/24","note":"office"}],"black":[],"interval":60},"test_ip":""}"""))
        // an answer of the server does not take the draft away
        model.load(quiet = true)
        assertTrue(model.dirty)

        assertTrue(model.addPrivateNetworks("lan"))
        assertFalse(model.addPrivateNetworks("lan"))
        model.revert()
        assertFalse(model.dirty)
        assertTrue(model.addFromLog("192.0.2.44", "black"))
        assertEquals("black", model.draft.mode)
        assertFalse(model.addFromLog("192.0.2.44", "black"))

        server.answer("PUT api/app-access", """{"config":{"mode":"black","white":[],"black":[{"cidr":"192.0.2.44","note":""}]}}""")
        server.asked.clear()
        assertTrue(model.apply())
        assertTrue(server.asked[0].startsWith("""PUT api/app-access {"mode":"black""""))
        assertFalse(model.dirty)
    }

    @Test
    fun theDevices() = runTest {
        val s: DevicesState = read("""{"enabled":true,"pending":1,"can_enable":true,"devices":[{"id":1,"user_id":1,"user":"admin","platform":"ios","app_version":"1.7.0","os_version":"iOS 27.1","model":"iPhone18,1","label":"","status":"approved","last_ip":"203.0.113.7","last_seen":"2026-12-01T16:00:00Z","current":true},{"id":2,"user":"a","platform":"android","status":"pending","model":"Pixel"}]}""")
        assertTrue(s.enabled && s.canEnable)
        assertEquals(listOf(2L) to listOf(1L), s.waiting.map { it.id } to s.others.map { it.id })
        assertEquals("1.7.0 · iOS 27.1", s.devices[0].versions)
        assertEquals("Pixel", s.devices[1].title("Android"))
        assertTrue(s.devices[1].isMobile)

        val server = Server()
        val model = DevicesModel(server)
        server.answer("PUT api/devices/gate", """{"enabled":true,"devices":[{"id":2,"status":"pending"}]}""")
        assertTrue(model.setGate(true, keepSessions = false))
        assertEquals("""PUT api/devices/gate {"enabled":true,"keep_sessions":false,"confirm":true}""", server.asked.last())
        assertEquals(1, model.waiting)
        server.asked.clear()
        model.approve(listOf(2))
        model.deny(listOf(2))
        model.remove(listOf(2))
        model.rename(2, "My")
        assertEquals(
            listOf("POST api/devices/2/approve {}", "POST api/devices/2/deny {}", """DELETE api/devices/2 {"confirm":true}""", """PUT api/devices/2 {"label":"My"}"""),
            server.asked.filter { !it.startsWith("GET") },
        )
    }

    @Test
    fun theJournal() = runTest {
        val sample = """{"items":[{"id":7,"ts":1700000000,"actor":"admin","action":"user.create","target_type":"user","target_name":"ivan","result":"ok","client_ip":"192.0.2.1","remote_addr":"192.0.2.1","details":{"role":"operator","n":2,"list":["a"]}},{"id":6,"action":"auth.logout","details":null}],"next_before":6}"""
        val page: AuditPage = read(sample)
        assertEquals(6L, page.nextBefore)
        assertEquals("ivan", page.items[0].targetName)
        // the keys in order, indented
        assertTrue(page.items[0].detailsText.replace(Regex("\\s"), "") == """{"list":["a"],"n":2,"role":"operator"}""")
        assertEquals("", page.items[1].detailsText)
        assertEquals("limit=50", AuditQuery().query)
        assertEquals("limit=50&before=9&action=enroll.%2Cserver.&q=a%20b%26c", AuditQuery(before = 9, action = "enroll.,server.", search = "a b&c").query)

        val server = Server()
        server.answer("GET api/audit?limit=50", sample)
        server.answer("GET api/audit?limit=50&before=6", """{"items":[{"id":5}],"next_before":0}""")
        val model = JournalModel(server)
        model.load(reset = true)
        model.load(reset = false)
        assertEquals(listOf(7L, 6L, 5L), model.items.map { it.id })
        assertEquals(2, model.pages)
        model.load(reset = false)
        assertEquals(2, server.asked.size)
    }

    private val updates = """{"channel":"stable","server":{"current":"1.6.0","available":"1.7.0","checked_at":1796000000,"notes":["a","b"],"notes_version":"1.7.0",
        "db_migrations":{"applied":34,"shipped":34,"pending":0},"can_update":true,"update_run":{"run_id":"r1","state":"done","from":"1.5.0","to":"1.6.0","finished_at":1796000000,
        "steps":[{"id":"verify","state":"done","started_ms":1,"finished_ms":2}]}},
        "cache":[{"version":"1.7.0","size":50503680,"downloaded_at":1796000050,"verified":true,"downloaded":true}],"cache_prunable":1,
        "agents":[{"id":"a","name":"web-01","os":"Debian 13","version":"1.5.4","status":"available","online":true,"steps_total":5},
        {"id":"b","name":"erp","os":"Windows Server 2019","status":"available","online":true,"manual":true},
        {"id":"c","name":"db-01","status":"updating","online":true,"step":2,"steps_total":5,"step_id":"verify"},
        {"id":"d","name":"nas","status":"available","online":false},{"id":"e","name":"ci","status":"failed","online":true},{"id":"f","name":"web-02","status":"current","online":true}],
        "rollout":{"state":"running","mode":"first_then_rest","stop_on_error":true,"version":"1.6.0"},
        "history":[{"id":7,"ts":1795000000,"kind":"agents","from":"1.5.4","to":"1.6.0","status":"success","detail":"8 of 8"}],"min_agent":"0.1.0","agents_target":"1.6.0","latest_known":"1.7.0"}"""

    @Test
    fun theAnswerAboutUpdates() {
        val i: UpdatesInfo = read(updates)
        assertTrue(i.server.hasNewer && i.server.canUpdate && i.server.run.hasOutcome)
        assertEquals(listOf("a", "e"), i.agentsToUpdate.map { it.id })
        assertEquals(listOf("c"), i.agentsBusy.map { it.id })
        assertEquals(listOf("d", "e"), i.agentsWithProblems.map { it.id })
        assertEquals(listOf("a", "c", "e"), i.agents.filter(AgentFilter.NEED::passes).map { it.id })
        assertEquals(0.4f, i.agents[2].progress, 0.001f)
        assertTrue(i.agents[1].isWindows && i.rolloutRunning && i.isBusy)
        assertEquals("1.6.0", i.agentsTarget)
        val bare: UpdatesInfo = read("""{"server":{"current":"1.7.0","available":""}}""")
        assertTrue(!bare.server.hasNewer && !bare.isBusy && bare.rollout == null)
        assertEquals("v1.2.0" to "", versionLabel("V1.2.0") to versionLabel(null))
    }

    private fun info(run: String, state: String, current: String = "1.6.0") =
        """{"server":{"current":"$current","available":"1.7.0","can_update":true,"update_run":{"run_id":"$run","state":"$state","from":"1.6.0","to":"1.7.0","finished_at":100}}}"""

    @Test
    fun theUpdateOfTheServerIsFollowed() = runTest {
        val server = Server()
        server.answer("GET api/updates", info("r1", "done"))
        val model = UpdatesModel(server, backgroundScope)
        model.load()
        assertTrue(model.needsLook)
        assertNotNull(model.recentOutcome(200))
        assertNull(model.recentOutcome(100 + 3600))

        // the first answers still tell of the run before: they are not taken for the new one
        server.answer("GET api/updates", info("r1", "done"), info("r2", "running"), info("r2", "done", "1.7.0"))
        assertTrue(model.updateServer())
        assertTrue(model.starting && model.run.isRunning)
        assertNull(model.recentOutcome(200))
        assertTrue(server.asked.contains("""POST api/updates/server {"version":"1.7.0","confirm":true}"""))
        // the server is down while it is replaced
        var down = true
        server.refuse = { if (down && it == "GET api/updates") LinagerError.Unreachable("down") else null }
        advanceTimeBy(2100)
        runCurrent()
        assertTrue(model.reconnecting)
        down = false
        advanceTimeBy(2000)
        runCurrent()
        assertFalse(model.starting)
        assertTrue(model.run.isRunning)
        advanceTimeBy(2000)
        runCurrent()
        assertEquals("done", model.run.state)
        assertFalse(model.reconnecting)
        // nothing is being updated: nothing more is asked
        val before = server.asked.size
        advanceTimeBy(10_000)
        runCurrent()
        assertEquals(before, server.asked.size)
    }

    @Test
    fun theAgentsAreAskedToUpdate() = runTest {
        val server = Server()
        val model = UpdatesModel(server, backgroundScope)
        assertTrue(model.updateAgents(listOf("a", "e")))
        assertEquals("""POST api/updates/agents {"server_ids":["a","e"],"mode":"first_then_rest","stop_on_error":true}""", server.asked.last())
        model.mode = RolloutMode.ALL
        model.stopOnError = false
        model.updateAgents(null)
        assertEquals("""POST api/updates/agents {"all":true,"mode":"all","stop_on_error":false}""", server.asked.last())
        model.setChannel("beta")
        assertEquals("""PUT api/updates/channel {"channel":"beta"}""", server.asked.last())
    }
}
