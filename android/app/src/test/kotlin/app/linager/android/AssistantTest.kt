package app.linager.android

import app.linager.android.core.*
import java.io.ByteArrayOutputStream
import java.io.DataOutputStream
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.*
import org.junit.Test

/** The logic of the Assistant; the expectations are the ones of the iPhone application. */
@OptIn(ExperimentalCoroutinesApi::class)
class AssistantTest {
    private fun tiles(vararg tiles: AssistTile, count: Int = tiles.size): ByteArray {
        val bytes = ByteArrayOutputStream()
        DataOutputStream(bytes).use { out ->
            out.writeByte(AssistFrame.TILES)
            out.writeShort(count)
            for (t in tiles) {
                out.writeShort(t.x); out.writeShort(t.y); out.writeShort(t.w); out.writeShort(t.h)
                out.writeInt(t.jpeg.size)
                out.write(t.jpeg)
            }
        }
        return bytes.toByteArray()
    }

    private fun message(type: Int, json: String) = byteArrayOf(type.toByte()) + json.toByteArray()

    @Test
    fun theMessagesOfTheComputer() {
        val read = AssistProtocol.event(tiles(AssistTile(300, 2, 4, 5, byteArrayOf(1, 2, 3)), AssistTile(0, 0, 1, 1, byteArrayOf(9)))) as AssistEvent.Tiles
        assertEquals(2, read.tiles.size)
        assertEquals(300, read.tiles[0].x)
        assertArrayEquals(byteArrayOf(1, 2, 3), read.tiles[0].jpeg)
        // a message that is cut is nothing
        assertNull(AssistProtocol.event(tiles(AssistTile(0, 0, 1, 1, byteArrayOf(9)), count = 2)))
        assertNull(AssistProtocol.event(byteArrayOf(2, 0, 1, 0, 0, 0, 0, 0, 1, 0, 1, 127, -1, -1, -1)))

        val hello = (AssistProtocol.event(message(1, """{"w":1920,"h":1080,"user":"a","monitors":[{"w":1920,"h":1080,"primary":true}],"monitor":-1,"platform":"linux"}""")) as AssistEvent.Hello).hello
        assertTrue(hello.isLinux && hello.monitors.size == 1 && hello.w == 1920)
        assertTrue((AssistProtocol.event(message(3, """{"fps":14.5,"kbps":800,"q":80,"desktop":"winlogon"}""")) as AssistEvent.Stats).stats.isSignInDesktop)
        assertEquals(AssistEvent.End("done", true), AssistProtocol.event(message(4, """{"reason":"done","reconnect":true}""")))
        assertEquals(AssistEvent.Consent(true), AssistProtocol.event(message(9, """{"state":"waiting"}""")))
        assertEquals(AssistEvent.Typed(false, "desktop"), AssistProtocol.event(message(7, """{"ok":false,"reason":"desktop"}""")))
        assertNull(AssistProtocol.event(message(10, "")))
        assertNull(AssistProtocol.event(ByteArray(0)))
    }

    private fun said(frame: ByteArray) = "${frame[0]}:" + String(frame, 1, frame.size - 1)

    @Test
    fun theMessagesToTheComputer() {
        assertEquals("""16:{"t":"m","x":65535,"y":0}""", said(AssistInput.Move(70000, -1).frame()))
        assertEquals("""16:{"t":"b","b":2,"d":true,"x":1,"y":2}""", said(AssistInput.Button(2, true, 1, 2).frame()))
        assertEquals("""16:{"t":"w","dx":50,"dy":-50}""", said(AssistInput.Wheel(90, -90).frame()))
        assertEquals("""16:{"t":"k","sc":28,"ext":false,"d":false}""", said(AssistInput.Key(28, false, false).frame()))
        assertEquals("""16:{"t":"cad"}""", said(AssistInput.CtrlAltDel.frame()))
        assertEquals("""20:{"i":-1}""", said(AssistCommand.monitor(-1)))
        assertEquals("""21:{"on":true}""", said(AssistCommand.pause(true)))
        assertArrayEquals(byteArrayOf(19), AssistCommand.clipGet())
        assertEquals("""22:{"text":"pass","after":"tab","label":"a b"}""", said(AssistCommand.typing("pass", "tab", "a\nb")!!))
        assertNull(AssistCommand.typing("a\nb"))
        assertNull(AssistCommand.typing(""))
        assertNull(AssistCommand.typing("x".repeat(513)))
        assertNull(AssistCommand.clipSet("x".repeat((1 shl 20) + 1)))
    }

    private fun keys(steps: List<AssistTyping.Step>) = steps.joinToString(" ") {
        when (it) {
            is AssistTyping.Step.Input -> (it.input as AssistInput.Key).let { k -> (if (k.down) "+" else "-") + k.sc.toString(16) }
            is AssistTyping.Step.Clipboard -> "[${it.text}]"
        }
    }

    @Test
    fun theTypedTextBecomesKeysAndTheClipboard() {
        assertEquals("+1e -1e +2a +30 -30 -2a", keys(AssistTyping.plan("aB")))
        // what the US layout has no key for goes through the clipboard of the computer and Ctrl+V
        assertEquals("[Да] +1d +2f -2f -1d +1c -1c", keys(AssistTyping.plan("Да\r\n")))
        // a held key goes with the first key only
        assertEquals("+1d +2e -2e -1d +2d -2d", keys(AssistTyping.plan("cx", setOf(PcModifier.CTRL))))
        assertEquals("+1d +38 +53 -53 -38 -1d", keys(AssistTyping.press(ScanCodes.DELETE, setOf(PcModifier.ALT, PcModifier.CTRL))))
        assertEquals(KeyStroke(0x57), ScanCodes.function(11))
        assertEquals(KeyStroke(0x3b), ScanCodes.function(1))
        assertNull(ScanCodes.function(13))
    }

    @Test
    fun twoFingersAreToldByTheWholeGesture() {
        val a = TwoFingerArbiter()
        assertEquals(TwoFingerArbiter.Mode.UNDECIDED, a.update(100f, 50f, 50f))
        assertEquals(TwoFingerArbiter.Mode.UNDECIDED, a.update(105f, 54f, 50f))
        assertEquals(TwoFingerArbiter.Mode.SCROLL, a.update(104f, 50f, 60f))
        assertEquals(TwoFingerArbiter.Mode.SCROLL, a.update(200f, 50f, 60f))
        a.reset()
        a.update(100f, 50f, 50f)
        assertEquals(TwoFingerArbiter.Mode.ZOOM, a.update(112f, 52f, 50f))
        assertEquals(0f, EdgeScroll.speed(200f, 400f), 0f)
        assertEquals(-EdgeScroll.MAX_SPEED, EdgeScroll.speed(0f, 400f), 0f)
        assertTrue(EdgeScroll.speed(390f, 400f) > 0)
    }

    @Test
    fun theSettingsOfThePicture() {
        assertEquals(AssistSettings.Preset.HQ, AssistSettings("24", 30, 12.0).preset)
        assertNull(AssistSettings("24", 20, 4.0).preset)
        // VP9 has no colour modes, so they do not make a quality custom; a quality keeps the way and the pointer
        assertEquals(AssistSettings.Preset.ECO, AssistSettings("24", 8, 1.0, codec = "vp9").preset)
        assertEquals("vp9", AssistSettings(codec = "vp9", showCursor = true).with(AssistSettings.Preset.HQ).codec)
        val video = AssistProtocol.parseVideo(byteArrayOf(1, 0x07, 0x80.toByte(), 0x04, 0x38, 0x82.toByte(), 0x49))!!
        assertTrue(video.w == 1920 && video.h == 1080 && video.key && video.data.size == 2)
        assertNull(AssistProtocol.parseVideo(byteArrayOf(0, 0, 1, 0, 1)))
        val pointer = AssistProtocol.event(byteArrayOf(14) + """{"w":16,"h":24,"x":7,"y":11,"png":"AAAA"}""".toByteArray()) as AssistEvent.Cursor
        assertTrue(pointer.shape.drawable)
        assertTrue(!(AssistProtocol.event(byteArrayOf(14) + """{"default":true}""".toByteArray()) as AssistEvent.Cursor).shape.drawable)
        assertEquals("{\"seq\":0,\"key\":true}", String(AssistCommand.ack(0, key = true).copyOfRange(1, AssistCommand.ack(0, key = true).size)))
        val sent = Wire.decodeFromString<AssistSettings>("""{"colors":"256","fps":8,"mbit":1,"nolimit":false,"auto":false,"show_cursor":true}""")
        assertTrue(sent.showCursor && sent.preset == AssistSettings.Preset.ECO)
        assertEquals("anna", QsComputer("q", user = "PC\\anna").shortUser)
        assertTrue(QsComputer("q", name = "Home", tags = listOf(Tag(1, "Office", "blue"))).matches("off"))
    }

    // the session

    internal open class FakeApiBase : LinagerApi {
        override suspend fun login(login: String, password: String, totp: String?): SessionInfo = throw LinagerError.NotFound
        override suspend fun me(): SessionInfo = throw LinagerError.NotFound
        override suspend fun dashboard(): List<ServerCard> = emptyList()
        override suspend fun folders(): List<Folder> = emptyList()
        override suspend fun agentFlags(): Map<String, AgentFlag> = emptyMap()
        override suspend fun favorites(): List<Favorite> = emptyList()
        override suspend fun webResources(): List<WebResource> = emptyList()
        override suspend fun serverDetail(serverId: String): ServerDetail = throw LinagerError.NotFound
        override suspend fun history(serverId: String): History = History()
        override suspend fun logout() {}
        override fun live() = kotlinx.coroutines.flow.emptyFlow<String>()
        override fun credentials() = Credentials()
    }

    private class Line(val events: (AssistEvent) -> Unit) : AssistConnection {
        val sent = mutableListOf<String>()
        var closed = false
        override var beats = false
        override var silentMillis = 0L
        override fun send(frame: ByteArray) {
            sent.add("${frame[0]}:" + String(frame, 1, frame.size - 1))
        }
        override fun close() {
            closed = true
        }
    }

    private class Api : FakeApiBase() {
        val lines = mutableListOf<Line>()
        var refuse: LinagerError? = null
        override suspend fun openAssistant(serverId: String, session: String, resume: String, events: (AssistEvent) -> Unit): AssistConnection {
            refuse?.let { throw it }
            return Line(events).also(lines::add)
        }
        override suspend fun assistantSettings(serverId: String) = AssistSettings()
    }

    private class Picture : RemotePicture {
        var size = 0 to 0
        var applied = 0
        override fun resize(width: Int, height: Int) {
            size = width to height
        }
        override fun apply(tiles: List<AssistTile>) {
            applied += tiles.size
        }
    }

    private class Run(val scope: TestScope) {
        val api = Api()
        val picture = Picture()
        var copied = ""
        val session = RemoteSession(
            scope.backgroundScope, api, "pc", "console", picture, words = { it }, copy = { copied = it },
            now = { scope.testScheduler.currentTime }, decode = StandardTestDispatcher(scope.testScheduler),
        )
        val line get() = api.lines.last()

        fun tell(event: AssistEvent) {
            line.events(event)
            scope.runCurrent()
        }

        fun open() {
            session.start()
            scope.runCurrent()
            tell(AssistEvent.Hello(AssistHello(800, 600)))
        }
    }

    @Test
    fun aSessionOpensShowsAndSends() = runTest {
        val run = Run(this)
        run.open()
        assertEquals(RemoteState.Open, run.session.state)
        assertEquals(800 to 600, run.picture.size)
        assertFalse(run.session.hasPicture)
        run.tell(AssistEvent.Tiles(listOf(AssistTile(0, 0, 1, 1, ByteArray(1)))))
        assertTrue(run.session.hasPicture && run.picture.applied == 1)

        run.session.toggle(PcModifier.CTRL)
        run.session.typeText("с")
        runCurrent()
        // the clipboard goes first, the keys wait for the computer to take it
        assertEquals(listOf("""18:{"text":"с"}"""), run.line.sent)
        advanceTimeBy(200)
        assertEquals(5, run.line.sent.size)
        assertTrue(run.session.modifiers.isEmpty())

        run.session.fetchClipboard()
        run.tell(AssistEvent.Clip("from there"))
        assertEquals("from there", run.copied)
        assertEquals("remote.clip.got", run.session.notice)
        advanceTimeBy(1800)
        assertNull(run.session.notice)
        run.session.close()
        assertTrue(run.line.closed)
    }

    @Test
    fun theComputerThatAsksToComeAgainIsAskedAgain() = runTest {
        val run = Run(this)
        run.open()
        run.tell(AssistEvent.End("", reconnect = true))
        assertTrue(run.session.reconnecting)
        assertEquals(1, run.api.lines.size)
        advanceTimeBy(2100)
        assertEquals(2, run.api.lines.size)
        assertFalse(run.session.reconnecting)
        // an end without the wish to come again closes with its words
        run.tell(AssistEvent.End("", reconnect = false))
        assertEquals(RemoteState.Closed("remote.ended"), run.session.state)
        run.session.reconnect()
        runCurrent()
        assertEquals(3, run.api.lines.size)
        run.tell(AssistEvent.End("qs_denied", reconnect = true))
        assertEquals(RemoteState.Closed("qs.end.qs_denied"), run.session.state)
    }

    @Test
    fun aSignInBringsTheSessionBack() = runTest {
        val run = Run(this)
        run.open()
        run.tell(AssistEvent.Stats(AssistStats(desktop = "winlogon")))
        assertTrue(run.session.typeOnSignIn("secret", "enter"))
        assertEquals("""22:{"text":"secret","after":"enter","label":"Android"}""", run.line.sent.last())
        run.tell(AssistEvent.Closed("gone"))
        assertTrue(run.session.reconnecting)
        advanceTimeBy(2100)
        assertEquals(2, run.api.lines.size)
        // long after the sign-in the same break is the end
        advanceTimeBy(40_000)
        run.tell(AssistEvent.Closed(""))
        assertEquals(RemoteState.Closed("remote.lost"), run.session.state)
    }

    @Test
    fun aSilentComputerIsALostOne() = runTest {
        val run = Run(this)
        run.open()
        run.line.beats = true
        run.line.silentMillis = 10_000
        run.api.refuse = LinagerError.Unreachable("x")
        advanceTimeBy(1100)
        runCurrent()
        assertTrue(run.line.closed && run.session.reconnecting)
        // the way does not come back: after ten seconds it is told
        advanceTimeBy(15_000)
        assertEquals(RemoteState.Closed("remote.lost"), run.session.state)
    }

    @Test
    fun aBusySessionAndARefusal() = runTest {
        val run = Run(this)
        run.open()
        run.tell(AssistEvent.Closed(ASSIST_BUSY_REASON, busy = true))
        assertEquals(RemoteState.Busy, run.session.state)
        assertTrue(run.session.isOver)

        val refused = Run(this)
        refused.api.refuse = LinagerError.AgentOffline
        refused.session.start()
        runCurrent()
        assertEquals(RemoteState.Failed(LinagerError.AgentOffline), refused.session.state)
    }

    @Test
    fun aSessionThatIsNotLookedAtIsPaused() = runTest {
        val run = Run(this)
        run.session.setPaused(true)
        run.open()
        assertEquals("""21:{"on":true}""", run.line.sent.first())
        run.session.setPaused(false)
        assertEquals("""21:{"on":false}""", run.line.sent.last())
        run.session.close()
    }

    @Test
    fun whatATextBecomesForARemoteDesktop() {
        fun written(steps: List<AssistInput>) = steps.joinToString(" ") {
            when (it) {
                is AssistInput.Key -> (if (it.down) "+" else "-") + it.sc.toString(16)
                is AssistInput.Unicode -> (if (it.down) "+u" else "-u") + it.scalar.toString(16)
                else -> "?"
            }
        }
        // a sign of the US layout is a key, a line end is Enter, anything else goes as the character itself
        assertEquals("+1e -1e +1c -1c +u44f -u44f +u1f600 -u1f600", written(RdpTyping.steps("a\r\n\u044f\uD83D\uDE00")))
        // what is held goes around the first sign only
        assertEquals("+1d +2e -2e -1d +2e -2e", written(RdpTyping.steps("cc", setOf(PcModifier.CTRL))))
    }

    private class Screen : RemotePicture {
        val log = mutableListOf<String>()
        override fun resize(width: Int, height: Int) {
            log += "size ${width}x$height"
        }

        override fun apply(tiles: List<AssistTile>) {}
        override fun applyRgba(x: Int, y: Int, w: Int, h: Int, rgba: ByteArray) {
            log += "at $x,$y ${w}x$h"
        }
    }

    @Test
    fun theSessionOfARemoteDesktop() = runTest {
        val picture = Screen()
        val sent = mutableListOf<AssistInput>()
        var closed = 0
        var tell: (RdpEvent) -> Unit = {}
        val scope = TestScope(testScheduler)
        val session = RemoteSession(
            scope, object : FakeApiBase() {}, "srv-d", "console", picture, words = { it }, copy = {}, decode = StandardTestDispatcher(testScheduler),
            desktop = { events ->
                tell = events
                object : RdpConnection {
                    override fun input(input: AssistInput) {
                        sent += input
                    }

                    override fun close() {
                        closed++
                    }
                }
            },
        )
        assertTrue(session.isRdp)
        session.start()
        runCurrent()
        assertEquals(RemoteState.Connecting, session.state)
        tell(RdpEvent.Connected(800, 600))
        tell(RdpEvent.Frame(0, 0, 2, 2, ByteArray(16)))
        tell(RdpEvent.Frame(4, 4, 1, 1, ByteArray(4)))
        runCurrent()
        assertEquals(RemoteState.Open, session.state)
        assertTrue(session.hasPicture)
        assertEquals(listOf("size 800x600", "at 0,0 2x2", "at 4,4 1x1"), picture.log)

        session.ctrlAltDel()
        runCurrent()
        // Ctrl+Alt+End: both held around the key
        assertEquals(6, sent.size)
        assertTrue(sent.all { it is AssistInput.Key })

        tell(RdpEvent.Closed("", limit = true))
        runCurrent()
        assertEquals(RemoteState.Closed("rdp.limit"), session.state)
        session.reconnect()
        runCurrent()
        tell(RdpEvent.Closed(""))
        runCurrent()
        assertEquals(RemoteState.Closed("remote.ended"), session.state)
        session.close()
        assertEquals(0, closed)
    }

    @Test
    fun theSignInWithAKey() = runTest {
        val run = Run(this)
        run.open()
        val office = VaultEntry("1", "Office", "uac", "admin", "CORP", "pw")
        // not a sign-in screen: nothing is typed
        assertFalse(run.session.signIn(office.typing(SignInAction.SIGN_IN)))
        run.tell(AssistEvent.Stats(AssistStats(desktop = "winlogon")))
        val before = run.line.sent.size
        assertTrue(run.session.signIn(office.typing(SignInAction.SIGN_IN)))
        runCurrent()
        // the login first, the password after the screen has had time to move the focus
        assertEquals(listOf("""22:{"text":"CORP\\admin","after":"tab","label":"Office"}"""), run.line.sent.drop(before))
        advanceTimeBy(300)
        runCurrent()
        assertEquals("""22:{"text":"pw","after":"enter","label":"Office"}""", run.line.sent.last())
        run.session.close()
    }
}
