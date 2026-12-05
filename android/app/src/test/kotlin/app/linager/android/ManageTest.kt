package app.linager.android

import app.linager.android.core.*
import org.junit.Assert.*
import org.junit.Test

/** The logic of the pages of a server; the expectations are the ones of the tests of the iPhone application. */
class ManageTest {
    private val lists = listOf(FwSet("office", "ipv4", listOf("10.0.0.0/24")), FwSet("web", "ipv4"))

    @Test
    fun aRuleOfTheFormOpensInTheFormAgain() {
        val forms = listOf(
            FwRuleForm(FwProto.TCP, "22", "192.168.1.0/24", FwVerdict.ACCEPT, "SSH"),
            FwRuleForm(FwProto.TCP, "80,443"),
            FwRuleForm(FwProto.UDP, source = "@office", action = FwVerdict.DROP),
            FwRuleForm(FwProto.ICMP, comment = "ping"),
            FwRuleForm(FwProto.ANY, source = "10.0.0.7", action = FwVerdict.REJECT),
        )
        for (f in forms) {
            val text = FwRules.build(f, lists).text!!
            assertEquals(text, f, FwRules.form(text, lists))
            val listed = FwRules.setLogged(text, "input", true).replace("counter", "counter packets 5 bytes 300")
            assertEquals(listed, f, FwRules.form(listed, lists))
        }
        for (text in listOf("iifname \"docker0\" counter accept", "ct state invalid drop", "ip saddr { 1.1.1.1, 2.2.2.2 } drop", "counter drop", "tcp sport 22 accept")) {
            assertNull(text, FwRules.form(text, lists))
        }
        assertEquals("portProto", FwRules.build(FwRuleForm(FwProto.ICMP, "1")).error)
        assertEquals("portRange", FwRules.build(FwRuleForm(port = "70000")).error)
        assertEquals("list", FwRules.build(FwRuleForm(source = "@nope")).error)
    }

    // the ids are the ones the desktop application computes: the journal tells the rules apart by them
    @Test
    fun theJournalPartAndTheSystemRule() {
        val rule = "tcp dport 22 counter accept"
        assertEquals("2568", FwRules.logId(rule))
        val logged = FwRules.setLogged(rule, "input", true)
        assertEquals("tcp dport 22 limit rate 5/second log prefix \"lg:input:2568:A \" counter accept", logged)
        assertEquals(rule, FwRules.setLogged(logged, "input", false))
        assertTrue(FwRules.isSystem("ct state established,related accept"))
        assertTrue(FwRules.isSystem("ct state { established, related } counter packets 1 bytes 2 accept"))
        assertEquals("TCP 80, 443", FwRules.parse("ip saddr 10.0.0.0/8 tcp dport { 80, 443 } accept comment \"web\"").what)
        val (good, bad) = FwRules.addresses("198.51.100.20, 10.20.0.0/24;\n10.20.0.0/24 300.1.1.1 2001:db8::/32", "ipv4")
        assertEquals(listOf("198.51.100.20", "10.20.0.0/24"), good)
        assertEquals(listOf("300.1.1.1", "2001:db8::/32"), bad)
        assertTrue(FwRules.isIpv6("2001:db8::/32"))
        assertFalse(FwRules.isIpv6("2001:::1"))
        assertEquals(1, FwRules.uses("web", listOf("ip saddr @web accept", "ip saddr @web2 drop")))
    }

    @Test
    fun theDraftOfTheFirewallAsItIsShown() {
        val info = Snake.decodeFromString<FirewallInfo>(
            """{"available":true,"chains":[{"name":"input","policy":"drop","rules":[{"text":"ct state established,related accept"},{"text":"tcp dport 22 accept"}]}],
               "sets":[{"name":"office","family":"ipv4","elements":["10.0.0.1"]}],
               "draft":{"chains":[{"name":"input","policy":"accept","rules":[{"text":"ct state established,related accept"},{"text":"tcp dport 80 accept"}]}],"sets":[]},"ufw_active":true}""",
        )
        assertTrue(info.ufwActive)
        assertEquals(CHAINS, info.shown.chains.map { it.name })
        assertEquals(listOf("tcp dport 80 accept"), info.shown.chains[0].rules.map { it.text })
        assertEquals(listOf("input: drop → accept", "input: + tcp dport 80 accept", "input: − tcp dport 22 accept", "− @office"), info.changes)
        assertEquals(emptyList<String>(), info.copy(draft = null).changes)
    }

    private val mark = "\u001E"
    private val run = "Reading package lists...\n" +
        mark + """{"t":"queue","pkgs":[{"name":"openssl","current":"3.0.1","candidate":"3.0.2","security":true},{"name":"vim"}]}""" + "\n" +
        mark + """{"t":"progress","stage":"download","pct":40}""" + "\n" +
        mark + """{"t":"pkg","name":"openssl","state":"done"}""" + "\n" +
        mark + """{"t":"pkg","name":"vim","state":"error","msg":"dpkg failed"}""" + "\n" +
        mark + """{"t":"pkg","name":"vim","state":"running"}""" + "\n" +
        "E: Sub-process /usr/bin/dpkg returned an error code (1)\n"

    @Test
    fun theMarksOfAptComeOutWhereverTheStreamIsCut() {
        for (size in listOf(1, 3, 7, 40, run.length)) {
            val parser = AptStreamParser()
            var progress = UpdateProgress()
            val text = StringBuilder()
            run.chunked(size).forEach { piece ->
                val (plain, events) = parser.feed(piece)
                text.append(plain)
                events.forEach { progress = progress.apply(it) }
                progress = progress.note(plain)
            }
            assertEquals("pieces of $size", "Reading package lists...\nE: Sub-process /usr/bin/dpkg returned an error code (1)\n", text.toString())
            assertEquals(listOf("openssl", "vim"), progress.order)
            // a state that is final does not go back
            assertEquals(PackageState.ERROR, progress.states["vim"])
            assertEquals(PackageState.DONE, progress.states["openssl"])
            assertEquals("dpkg failed", progress.messages["vim"])
            assertEquals(40, progress.pct)
            assertTrue(progress.hasFailure)
        }
        // the line "E: " is only noted when it comes whole
        assertEquals("bad", UpdateProgress().note("x\nE: bad").error)
    }

    @Test
    fun theWordsOfWindowsUpdate() {
        val parser = WinUpdateStreamParser()
        var progress = UpdateProgress()
        val log = "Found 2 update(s).\r\n  First update\r\n  Second update\r\nDownloading...\r\nInstalling...\r\n  First update -> result 2 (0)\r\n  Second update -> result 4 (5)\r\n"
        log.chunked(5).forEach { piece -> parser.feed(piece).forEach { progress = progress.apply(it) } }
        assertEquals(listOf("First update", "Second update"), progress.order)
        assertEquals(PackageState.DONE, progress.states["First update"])
        assertEquals(PackageState.ERROR, progress.states["Second update"])
        assertEquals("install", progress.stage)
    }

    @Test
    fun theTextOfAStream() {
        val bytes = "Привет, €!".toByteArray()
        for (size in 1..4) {
            val stream = Utf8Stream()
            assertEquals("Привет, €!", bytes.toList().chunked(size).joinToString("") { stream.append(it.toByteArray()) })
        }
        assertEquals("red\n100%\n", LogText.clean("\u001B[31mred\u001B[0m\r\n10%\r50%\r100%\n"))
        val lines = mutableListOf<String>()
        LogText.append("one\ntw", lines, 2)
        LogText.append("o\nthree", lines, 2)
        assertEquals(listOf("two", "three"), lines)
    }

    @Test
    fun theBitsOfAMode() {
        var m = FileMode.of("0644")!!
        assertTrue(m.has(4, 2) && m.has(2, 2) && !m.has(1, 2) && m.has(4, 0) && !m.has(2, 0))
        m = m.with(1, 2, true).with(2, 1, true).with(4, 0, false)
        assertEquals("0760", m.octal)
        assertEquals("rwxrw----", m.symbolic)
        assertEquals("rwsr-xr-x", FileMode.of("4755")!!.symbolic)
        assertEquals("rwSr--r--", FileMode.of("4644")!!.symbolic)
        assertEquals("rwxr-sr-x", FileMode.of("2755")!!.symbolic)
        assertEquals("rwxrwxrwt", FileMode.of("1777")!!.symbolic)
        assertTrue(FileMode.of("4755")!!.isDangerous && !FileMode.of("0755")!!.isDangerous)
        assertNull(FileMode.of("abc"))
        assertNull(FileMode.of("17777"))
    }

    @Test
    fun theListsOfFilesServicesAndPaths() {
        val list = FileList("/", listOf(FileEntry("b.txt", size = 5, mtime = 3), FileEntry(".hidden"), FileEntry("A.log", size = 9, mtime = 1), FileEntry("z", "dir")))
        assertEquals(listOf("z", "A.log", "b.txt"), list.arranged(FileSort.NAME, false).map { it.name })
        assertEquals(listOf("z", "b.txt", "A.log"), list.arranged(FileSort.DATE, false).map { it.name })
        assertEquals(listOf("z", "A.log", "b.txt", ".hidden"), list.arranged(FileSort.SIZE, true).map { it.name })
        assertEquals(listOf("A.log"), list.arranged(FileSort.NAME, false, "log").map { it.name })
        assertTrue(FileEntry("nginx.conf", size = 100).isEditable && FileEntry("Makefile").isEditable)
        assertFalse(FileEntry("a.png").isEditable || FileEntry("big.txt", size = (1L shl 20) + 1).isEditable || FileEntry("d", "dir").isEditable)
        assertEquals("/etc", FilePath.parent("/etc/hosts"))
        assertEquals("/", FilePath.parent("/etc"))
        assertEquals("/etc/hosts", FilePath.child("/etc", "hosts"))
        assertEquals(listOf("/var", "/var/log"), FilePath.chain("/var/log"))

        val units = listOf(ServiceUnit("b.service", active = "active"), ServiceUnit("z.service", active = "failed"), ServiceUnit("a.service", active = "inactive"))
        assertEquals(listOf("z", "b", "a"), arrange(units, "", ServiceFilter.ALL).map { it.shortName })
        assertEquals(listOf("a"), arrange(units, "", ServiceFilter.STOPPED).map { it.shortName })
        assertEquals("nginx", ProcessItem(1, cmd = "/usr/sbin/nginx -g daemon off;").program)
        assertEquals("app.exe", ProcessItem(1, cmd = "\"C:\\Program Files\\x\\app.exe\" /s").program)
    }

    @Test
    fun whatMayGoIntoAnAddress() {
        assertEquals("a%5Cx2d%3F%23%25", pathPart("a\\x2d?#%"))
        for (bad in listOf("", ".", "..", "a/b")) assertThrows(LinagerError.BadResponse::class.java) { pathPart(bad) }
        assertEquals("a%20%26b%3Dc%2Fd", queryValue("a &b=c/d"))
        assertNull(ServerStream.Logs("nginx; rm", 6, false).query())
        assertNull(ServerStream.Apt("packages", listOf("BAD name")).query())
        assertNull(ServerStream.DockerPull("-x").query())
        assertNull(ServerStream.DockerUpdate(emptyList()).query())
        assertNull(ServerStream.WinUpdate(listOf("not-an-id")).query())
        assertEquals(listOf("kind" to "logs", "lines" to "1000", "priority" to "7", "unit" to "nginx.service", "kernel" to "1"), ServerStream.Logs("nginx.service", 9, true, 5000).query())
        assertEquals(listOf("kind" to "docker-update", "containers" to "a,b"), ServerStream.DockerUpdate(listOf("a", "b")).query())
    }

    @Test
    fun theAccountsAndTheChecksOfSecurity() {
        val users = Snake.decodeFromString<HostUsers>(
            """{"root_login":false,"users":[{"name":"ivan","sudo":"pw","human":true,"last_login":5,"no_shell":false},{"name":"bob","human":true}],"groups":["adm"]}""",
        )
        assertTrue(users.isLastAdmin("ivan"))
        assertFalse(users.isLastAdmin("bob"))
        assertFalse(users.copy(rootLogin = true).isLastAdmin("ivan"))
        assertEquals(5, users.users[0].lastLogin)
        assertTrue(WinUser("g", enabled = false, sid = "S-1-5-21-1-2-3-501").isSystem)

        val state = Snake.decodeFromString<SecState>(
            """{"self_ip":"1.2.3.4","auto_updates":false,"ssh":{"installed":true,"permit_root_login":"yes","password_auth":"yes","pubkey_auth":"yes"},
               "fail2ban":{"installed":true,"active":true,"jails":[{"name":"sshd","total_banned":7}]},"failures":{"total":3,"top_ips":[{"ip":"1.1.1.1","count":3}]},
               "keys":[{"user":"a","type":"ssh-rsa","bits":2048,"fingerprint":"f"}]}""",
        )
        assertEquals(7, state.fail2ban!!.totalBanned)
        assertEquals("RSA 2048", state.keys[0].typeName)
        assertEquals("1.1.1.1", state.failures.topIps[0].ip)
        val checks = securityChecks(state, securityUpdates = 2)
        assertEquals(Tone.CRIT, checks.first { it.label == "sec.chk.root" }.tone)
        assertEquals(listOf("sec.chk.password", "sec.chk.auto", "sec.chk.secupd"), checks.filter { it.tone == Tone.WARN }.map { it.label })
    }

    @Test
    fun theNetworkAndTheBodiesSent() {
        val net = Snake.decodeFromString<NetworkInfo>(
            """{"backend":"netplan","dns_editable":true,"interfaces":[{"name":"docker0","kind":"virtual","state":"UP"},{"name":"ens18","primary":true,"rx_bytes":10,"mode":"static","addresses":["10.0.0.2/24"]}],
               "netplan_files":[{"name":"50.yaml","text":"x"}],"pending":{"id":"p","deadline":12.5}}""",
        )
        assertTrue(net.dnsEditable)
        assertEquals("ens18", net.main!!.name)
        assertEquals("x", net.netplanFiles[0].text)
        assertEquals(12.5, net.pending!!.deadline, 0.0)
        assertEquals(NetChange("ens18", "dhcp", "", "", 1500, true), NetChange("ens18", "dhcp", "1.2.3.4/24", "1.1.1.1", 1500, true).cleaned)
        // the names the server reads
        assertEquals("""{"remove_home":true,"confirm":true}""", json(RemoveHome(true)))
        assertEquals("""{"locked":true,"confirm":true}""", json(UserPatch(locked = true)))
        assertEquals("""{"path":"/a"}""", json(PathBody("/a")))
        assertTrue(json(HostUserAdd("a", "", "/bin/sh", "", emptyList(), "none", "", "k")).contains("\"ssh_key\":\"k\""))
        assertEquals("""{"name":"a","full_name":"B","password":"p","groups":[],"confirm":true}""", json(WinUserAdd("a", "B", "p", emptyList())))
        assertEquals("""{"index":1,"mode":"dhcp","dns":[],"confirm":true}""", json(WinApply(1, "dhcp", dns = emptyList())))
    }

    @Test
    fun theCurveNeverOvershoots() {
        val xs = floatArrayOf(0f, 1f, 2f, 3f, 4f)
        val ys = floatArrayOf(0f, 0f, 10f, 10f, 3f)
        val slopes = monotoneSlopes(xs, ys)
        // flat at the corners of a step and at a peak: a smooth line stays within the values
        assertEquals(0f, slopes[1], 0f)
        assertEquals(0f, slopes[2], 0f)
        assertEquals(0f, slopes[3], 0f)
        assertEquals(2f, monotoneSlopes(floatArrayOf(0f, 1f), floatArrayOf(1f, 3f))[0], 0f)
        assertEquals(1, monotoneSlopes(floatArrayOf(0f), floatArrayOf(1f)).size)
    }
}
