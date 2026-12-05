package app.linager.android

import app.linager.android.core.*
import java.io.File
import java.nio.file.Files
import java.security.cert.CertificateFactory
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.toList
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.runBlocking
import org.junit.AfterClass
import org.junit.Assert.*
import org.junit.BeforeClass
import org.junit.Test

/** The client against the stand-in of the server that the tests of the iPhone application use (ios/Tests/LinagerKitTests/Fixtures). */
class ClientTest {
    companion object {
        private lateinit var server: Process
        private lateinit var dir: File
        private lateinit var endpoint: Endpoint
        private lateinit var fingerprint: String

        /** The tests run in android/app. */
        private val fixtures = File("../../ios/Tests/LinagerKitTests/Fixtures")

        @BeforeClass
        @JvmStatic
        fun start() {
            dir = Files.createTempDirectory("linager").toFile()
            val key = File(dir, "key.pem")
            val cert = File(dir, "cert.pem")
            val made = ProcessBuilder(
                "openssl", "req", "-x509", "-newkey", "ec", "-pkeyopt", "ec_paramgen_curve:prime256v1", "-pkeyopt", "ec_param_enc:named_curve", "-nodes", "-days", "1",
                "-subj", "/CN=another-name", "-keyout", key.path, "-out", cert.path,
            ).redirectErrorStream(true).start()
            made.inputStream.readBytes()
            assertEquals("openssl", 0, made.waitFor())
            server = ProcessBuilder(
                "python3", File(fixtures, "fake_server.py").path, cert.path, key.path, File(fixtures, "dashboard.json").path, File(fixtures, "groups.json").path,
            ).redirectError(File(dir, "server.log")).start()
            endpoint = Endpoint("127.0.0.1", server.inputStream.bufferedReader().readLine().toInt())
            val der = cert.inputStream().use { CertificateFactory.getInstance("X.509").generateCertificate(it).encoded }
            fingerprint = fingerprintOf(der)
        }

        @AfterClass
        @JvmStatic
        fun stop() {
            server.destroy()
            dir.deleteRecursively()
        }
    }

    private fun client(pin: String = fingerprint, credentials: Credentials = Credentials(), device: String = "token-of-this-test-0123456789012345678901") =
        LinagerClient(endpoint, pin, credentials, DeviceIdentity(device, ClientInfo("1.13.3", "16", "Pixel 9, test")))

    private suspend fun signedIn(): LinagerClient = client().also { it.login("admin", "secret", null) }

    private inline fun <reified E : LinagerError> fails(block: () -> Unit): E {
        try {
            block()
        } catch (e: LinagerError) {
            assertTrue("$e", e is E)
            return e as E
        }
        throw AssertionError("no error")
    }

    @Test
    fun theProbeReadsTheFingerprint() {
        assertEquals(fingerprint, probeFingerprint(endpoint))
        assertTrue(fingerprint.startsWith("SHA256:") && !fingerprint.endsWith("="))
    }

    @Test
    fun anotherCertificateIsRefused() = runBlocking<Unit> {
        val error = fails<LinagerError.PinMismatch> { client(pin = "SHA256:somethingelse").login("admin", "secret", null) }
        assertEquals(fingerprint, error.seen)
    }

    @Test
    fun theSignInAndItsSteps() = runBlocking<Unit> {
        fails<LinagerError.InvalidCredentials> { client().login("admin", "wrong", null) }
        fails<LinagerError.TotpRequired> { client().login("twofa", "secret", null) }
        fails<LinagerError.InvalidCredentials> { client().login("twofa", "secret", "000000") }
        val api = client()
        assertEquals("admin", api.login("twofa", "secret", "123456").role)
        assertEquals(Credentials("tok123", "csrf-abc"), api.credentials())
        fails<LinagerError.Unauthorized> { client().dashboard() }
    }

    @Test
    fun theDataOfTheDashboard() = runBlocking<Unit> {
        val api = signedIn()
        val cards = api.dashboard()
        assertEquals(listOf("web-01", "db-replica", "mail-01", "office-pc"), cards.take(4).map { it.name })
        assertEquals(53.0, cards[0].sample!!.memPct, 0.0)
        assertEquals(listOf("web", "prod"), cards[0].tags.map { it.name })
        assertEquals(emptyList<Tag>(), cards[1].tags) // the server writes null for none
        assertNull(cards[2].sample)
        assertEquals(listOf(1L, 2L, 3L, 4L), api.folders().map { it.id })
        assertEquals(mapOf("srv-b" to AgentFlag.AVAILABLE), api.agentFlags())
        // what the server does not have is empty
        assertEquals(emptyList<Favorite>(), api.favorites())
        assertEquals(emptyList<WebResource>(), api.webResources())
    }

    @Test
    fun thePageOfAServer() = runBlocking<Unit> {
        val api = signedIn()
        val detail = api.serverDetail("srv-a")
        assertEquals("6.1.0-18-amd64", detail.system!!.kernel)
        assertEquals(listOf("/"), detail.sample!!.disks.map { it.mount })
        assertEquals("main web", detail.note)
        assertEquals(5, api.history("srv-a").points.size)
        fails<LinagerError> { api.serverDetail("missing") }
        fails<LinagerError.BadResponse> { api.serverDetail("../me") }
    }

    @Test
    fun theLiveStreamNamesItsEvents() = runBlocking<Unit> {
        assertEquals(listOf("metrics", "status", "dashboard"), signedIn().live().toList())
        fails<LinagerError.Unauthorized> { client().live().toList() }
        Unit
    }

    @Test
    fun theSignOutForgetsTheSession() = runBlocking<Unit> {
        val api = signedIn()
        api.logout()
        assertEquals(Credentials(), api.credentials())
    }

    @Test
    fun aDeviceThatWaitsOrIsRefused() = runBlocking<Unit> {
        val waiting = client(device = "P-waiting-0123456789012345678901234567")
        assertTrue(waiting.login("admin", "secret", null).isWaiting)
        fails<LinagerError.ApprovalPending> { waiting.dashboard() }
        val refused = client(device = "D-refused-0123456789012345678901234567", credentials = Credentials("tok123", "csrf-abc"))
        fails<LinagerError.DeviceDenied> { refused.dashboard() }
        Unit
    }

    @Test
    fun aShellOverTheSocket() = runBlocking<Unit> {
        val api = signedIn()
        val events = Channel<TerminalEvent>(Channel.UNLIMITED)
        val shell = api.openTerminal("srv-a", 100, 30, "anna") { events.trySend(it) }
        suspend fun said() = String((withTimeout(5000) { events.receive() } as TerminalEvent.Output).bytes)
        assertEquals("opened 100x30 kind=terminal user=anna\n", said())
        shell.send("ls\n".toByteArray())
        assertEquals("echo:ls\n", said())
        shell.resize(80, 24)
        assertEquals("resized 80x24\n", said())
        shell.send("exit\n".toByteArray())
        assertEquals(TerminalEvent.Closed("exit"), withTimeout(5000) { events.receive() })
        assertEquals(listOf("root", "debian", "anna"), api.terminalUsers("srv-a"))
        assertEquals(emptyList<String>(), api.terminalUsers("denied"))
    }

    @Test
    fun aShellThatIsRefused() = runBlocking<Unit> {
        val api = signedIn()
        fails<LinagerError.AgentOffline> { api.openTerminal("off", 80, 24, "") {} }
        fails<LinagerError.NoPermission> { api.openTerminal("denied", 80, 24, "") {} }
        fails<LinagerError.Server> { api.openTerminal("srv-a", 80, 24, "a b&c") {} }
        val events = Channel<TerminalEvent>(Channel.UNLIMITED)
        api.openTerminal("full", 80, 24, "") { events.trySend(it) }
        assertEquals(TerminalEvent.Closed("too many open terminals", tooMany = true), withTimeout(5000) { events.receive() })
    }

    @Test
    fun theSnippets() = runBlocking<Unit> {
        val api = signedIn()
        val snippets = api.snippets()
        assertEquals(listOf("Disk usage", "Two lines"), snippets.map { it.name })
        assertEquals("cd /var/log\nls", snippets[1].command)
        api.snippetRan(2, "srv-a")
    }

    @Test
    fun noServerThere() = runBlocking<Unit> {
        fails<LinagerError.Unreachable> { LinagerClient(Endpoint("127.0.0.1", 1), fingerprint).me() }
        Unit
    }

    // the pages of a server

    private suspend fun ops(api: LinagerClient): String = api.call("GET", "api/test/ops")

    @Test
    fun theServicesTheProcessesAndTheReboot() = runBlocking<Unit> {
        val api = signedIn()
        val units = api.ask<ServiceList>("srv-a", "GET", "services").services
        assertEquals(listOf("cron", "nginx", "sshd", "old"), arrange(units, "", ServiceFilter.ALL).map { it.shortName })
        // a dangerous action waits for the word of the person
        fails<LinagerError.ConfirmRequired> { api.act("srv-a", "POST", "services/sshd.service/stop", json(ConfirmFlag(false))) }
        api.act("srv-a", "POST", "services/sshd.service/stop", json(ConfirmFlag(true)))
        val processes = api.ask<ProcessList>("srv-a", "GET", "processes?sort=mem&n=40")
        assertEquals(212, processes.total)
        assertEquals(40.0, processes.processes[0].memPct, 0.0)
        api.act("srv-a", "POST", "processes/20/kill", json(SignalBody("KILL")))
        fails<LinagerError.ConfirmRequired> { api.act("srv-a", "POST", "reboot", json(ConfirmFlag(false))) }
        api.act("srv-a", "POST", "reboot", json(Confirmed()))
        val log = ops(api)
        assertTrue(log, log.contains("[\"service\", \"sshd.service\", \"stop\", true]"))
        assertTrue(log, log.contains("[\"kill\", 20, \"KILL\"]") && log.contains("[\"reboot\", \"srv-a\"]"))
    }

    @Test
    fun theUpdatesTheDiskAndDocker() = runBlocking<Unit> {
        val api = signedIn()
        val apt = api.ask<AptList>("srv-a", "GET", "apt")
        assertTrue(apt.rebootRequired && apt.counted.map { it.name } == listOf("openssl", "linux-image") && apt.securityCount == 1)
        val disk = api.ask<DiskState>("srv-a", "GET", "disk")
        assertEquals(120.0, disk.filesystems[0].daysLeft, 0.0)
        assertEquals(700000000L, api.ask<DiskCleanResult>("srv-a", "POST", "disk/clean", json(DiskCleanRequest("journal"))).freed)
        val docker = api.ask<DockerInfo>("srv-a", "GET", "docker")
        assertTrue(docker.available && docker.containers[0].hasNewImage && docker.containers[0].memUsed == 50000000L)
        assertEquals(listOf("nginx:1.25", "bbbbbbbbbbbb"), docker.images.map { it.title })
        assertFalse(api.ask<DockerInfo>("nodocker", "GET", "docker").available)
        val updates = api.ask<WinUpdateList>("srv-d", "POST", "win/winupdate/list", "{}", 400)
        assertTrue(updates.rebootPending && updates.updates[0].needReboot)
    }

    @Test
    fun theFilesOfAServer() = runBlocking<Unit> {
        val api = signedIn()
        val list = api.ask<FileList>("srv-a", "GET", "files?path=${queryValue("/")}")
        assertEquals("/var", list.entries.first { it.type == "link" }.linkTarget)
        assertEquals("b & c=d.txt", api.ask<FileList>("srv-a", "GET", "files?path=${queryValue("/a b&c")}").entries[0].name)
        fails<LinagerError.NotText> { api.act("srv-a", "GET", "files/content?path=${queryValue("/bin.dat")}") }
        fails<LinagerError.TooLarge> { api.act("srv-a", "GET", "files/content?path=${queryValue("/huge.log")}") }

        val path = "/tmp/android test.txt"
        val read = api.ask<FileContent>("srv-a", "GET", "files/content?path=${queryValue(path)}")
        val saved = api.ask<FileSaved>("srv-a", "PUT", "files/content", json(SaveBody(path, "new\n", read.mtime)))
        assertTrue(saved.mtime > read.mtime)
        // the file has changed since it was read
        fails<LinagerError.FileChanged> { api.act("srv-a", "PUT", "files/content", json(SaveBody(path, "old", read.mtime))) }

        fails<LinagerError.Exists> { api.act("srv-a", "POST", "files/create", json(PathBody("/tmp/exists"))) }
        fails<LinagerError.Exists> { api.act("srv-a", "POST", "files/copy", json(TransferBody("/tmp/a", "/taken", "fail", false))) }
        api.act("srv-a", "POST", "files/delete", json(DeleteBody("/etc")))
        val stat = api.ask<FileStat>("srv-a", "GET", "files/stat?path=${queryValue("/suid")}")
        assertTrue(FileMode.of(stat.mode)!!.has(FileMode.SETUID) && stat.group == "adm" && !stat.protected)

        val target = File(dir, "taken")
        api.download("srv-a", path, target)
        assertEquals("content of $path", target.readText())
        fails<LinagerError.AccessDenied> { api.download("srv-a", "/denied", File(dir, "no")) }

        val bytes = ByteArray(200_000) { it.toByte() }
        var sent = 0f
        api.upload("srv-a", "/tmp/up.bin", bytes.size.toLong(), { bytes.inputStream() }) { sent = it }
        assertEquals(1f, sent, 0f)
        // a size the phone does not know is sent all the same
        api.upload("srv-a", "/tmp/unknown.bin", -1, { bytes.inputStream() }) {}
        fails<LinagerError.Exists> { api.upload("srv-a", "/tmp/exists", 1, { byteArrayOf(1).inputStream() }) {} }
        val log = ops(api)
        assertTrue(log, log.contains("[\"upload\", \"/tmp/up.bin\", 200000, \"application/octet-stream\"]"))
    }

    @Test
    fun theStreamsOfText() = runBlocking<Unit> {
        val api = signedIn()
        val events = Channel<TerminalEvent>(Channel.UNLIMITED)
        val connection = api.openStream("srv-a", ServerStream.Logs("nginx.service", 4, true)) { events.trySend(it) }
        val first = withTimeout(5000) { events.receive() } as TerminalEvent.Output
        assertEquals("stream kind=logs unit=nginx.service priority=4 kernel=1 lines=200 mode= names= ids=\n", String(first.bytes))
        connection.close()
        fails<LinagerError.AgentOffline> { api.openStream("off", ServerStream.Apt("update")) {} }
        fails<LinagerError.AccessDenied> { api.openStream("denied", ServerStream.Apt("update")) {} }
    }

    @Test
    fun theAssistantOverItsSocket() = runBlocking<Unit> {
        val api = signedIn()
        val events = Channel<AssistEvent>(Channel.UNLIMITED)
        val connection = api.openAssistant("srv-d", "console", "mark") { events.trySend(it) }
        suspend fun next() = withTimeout(5000) { events.receive() }
        val hello = next() as AssistEvent.Hello
        assertEquals(64, hello.hello.w)
        assertEquals(2, hello.hello.monitors.size)
        val tiles = (next() as AssistEvent.Tiles).tiles
        assertTrue(tiles.size == 1 && tiles[0].x == 4 && tiles[0].w == 16 && tiles[0].jpeg.size > 100)
        assertTrue((next() as AssistEvent.Stats).stats.isSignInDesktop)
        // the stand-in says back what it was sent
        connection.send(AssistInput.Move(3, 4).frame())
        assertEquals("""16:{"t":"m","x":3,"y":4}""", (next() as AssistEvent.Clip).text)
        connection.close()
        fails<LinagerError.AgentOffline> { api.openAssistant("off", "console", "") {} }
        fails<LinagerError.AccessDenied> { api.openAssistant("denied", "console", "") {} }
        fails<LinagerError.Server> { api.openAssistant("srv-d", "1; x", "") {} }

        val full = Channel<AssistEvent>(Channel.UNLIMITED)
        api.openAssistant("full", "2", "") { full.trySend(it) }
        assertTrue((withTimeout(5000) { full.receive() } as AssistEvent.Closed).busy)
        assertEquals(15, api.assistantSettings("srv-d").fps)
        api.setAssistantSettings("srv-d", AssistSettings.of(AssistSettings.Preset.HQ))
        assertEquals(AssistSettings.Preset.HQ, api.assistantSettings("srv-d").preset)
        api.setAssistantSettings("srv-d", AssistSettings.of(AssistSettings.Preset.NORMAL))
        // a server without Quick Support has no computers of it
        assertEquals(emptyList<QsComputer>(), api.quickSupport())
    }

    @Test
    fun theTunnelOfAWebResource() = runBlocking<Unit> {
        val api = signedIn()
        val tunnel = api.openWebTunnel(1)
        // more than one message of the socket, in both directions
        val sent = ByteArray(300_000) { (it * 7).toByte() }
        val writer = Thread { tunnel.output.write(sent) }.apply { start() }
        val got = ByteArray(sent.size)
        var length = 0
        while (length < got.size) {
            val n = tunnel.input.read(got, length, got.size - length)
            assertTrue("$length", n > 0)
            length += n
        }
        writer.join(5000)
        assertArrayEquals(sent, got)
        // what came before the end is read, then the end
        tunnel.output.write("bye".toByteArray())
        assertEquals("last", tunnel.input.readBytes().decodeToString())
        tunnel.close()
        assertThrows(java.io.IOException::class.java) { tunnel.output.write(1) }
        fails<LinagerError> { api.openWebTunnel(9) }
    }

    /** A core of the remote desktop that writes down what it is given. */
    private class Core(private val starts: Boolean = true) : RdpEngine {
        val log = java.util.concurrent.LinkedBlockingQueue<String>()
        lateinit var send: (ByteArray) -> Unit
        lateinit var told: (RdpEvent) -> Unit

        override fun start(params: RdpParams, send: (ByteArray) -> Unit, event: (RdpEvent) -> Unit): Boolean {
            this.send = send
            told = event
            log.add("start ${params.destination}")
            return starts
        }

        override fun feed(data: ByteArray) {
            log.add("feed " + data.decodeToString())
        }

        override fun feedEnd() {
            log.add("end of feed")
        }

        override fun input(input: AssistInput) {
            log.add("input $input")
        }

        override fun stop() {
            log.add("stop")
        }

        fun next() = log.poll(5, java.util.concurrent.TimeUnit.SECONDS)
    }

    private val desktop = RdpParams("anna adm\n", "hidden", destination = "pc:3389")

    @Test
    fun theRemoteDesktopOverItsSocket() = runBlocking<Unit> {
        val api = signedIn()
        val events = Channel<RdpEvent>(Channel.UNLIMITED)
        val core = Core()
        val connection = api.openDesktop("srv-d", desktop, core) { events.trySend(it) }
        assertEquals("start pc:3389", core.next())
        // the name for the journal, without what does not belong in it
        assertEquals("feed hello:anna adm", core.next())
        core.send("ping".toByteArray())
        assertEquals("feed echo:ping", core.next())
        connection.input(AssistInput.CtrlAltDel)
        assertEquals("input CtrlAltDel", core.next())
        core.told(RdpEvent.Connected(10, 20))
        assertEquals(RdpEvent.Connected(10, 20), withTimeout(5000) { events.receive() })
        core.send("drop".toByteArray())
        assertEquals("end of feed", core.next())
        core.told(RdpEvent.Ended(""))
        assertEquals(RdpEvent.Closed("cannot open the remote desktop"), withTimeout(5000) { events.receive() })
        assertEquals("stop", core.next())

        val second = Core()
        val full = Channel<RdpEvent>(Channel.UNLIMITED)
        api.openDesktop("full", desktop, second) { full.trySend(it) }
        assertEquals("start pc:3389", second.next())
        assertEquals("end of feed", second.next())
        second.told(RdpEvent.Ended("whatever"))
        assertTrue((withTimeout(5000) { full.receive() } as RdpEvent.Closed).limit)

        fails<LinagerError.AgentOffline> { api.openDesktop("off", desktop, Core()) {} }
        val broken = Core(starts = false)
        fails<LinagerError.Unreachable> { api.openDesktop("srv-d", desktop, broken) {} }
        assertFalse(desktop.toString().contains("hidden"))
    }
}
