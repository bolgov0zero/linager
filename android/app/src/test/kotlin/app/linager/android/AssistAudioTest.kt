package app.linager.android

import app.linager.android.core.*
import java.io.File
import java.util.Base64
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.int
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.*
import org.junit.Test

/** The sound of the computer and the lock of its keyboard and mouse. */
@OptIn(ExperimentalCoroutinesApi::class)
class AssistAudioTest {
    /** The block and the samples the computer side (Go) decoded: internal/assist/testdata/audio.json, the file the other viewers read too. */
    private fun fixture(): JsonObject {
        val file = generateSequence(File("").absoluteFile) { it.parentFile }.map { File(it, "internal/assist/testdata/audio.json") }.first { it.exists() }
        return Json.parseToJsonElement(file.readText()).jsonObject
    }

    @Test
    fun aBlockDecodesToTheSamplesTheComputerSideDecodesTo() {
        val f = fixture()
        val block = Base64.getDecoder().decode(f["block"]!!.jsonPrimitive.content)
        val got = AssistAudio.unpack(block)!!
        assertEquals(f["rate"]!!.jsonPrimitive.int, got.rate)
        assertArrayEquals(f["samples"]!!.jsonArray.map { it.jsonPrimitive.int.toShort() }.toShortArray(), got.samples)
        // what is not a known block is nothing
        assertNull(AssistAudio.unpack(ByteArray(0)))
        assertNull(AssistAudio.unpack(block.copyOf(4)))
        assertNull(AssistAudio.unpack(block.copyOf().also { it[0] = 9 }))
        assertNull(AssistAudio.unpack(block.copyOf().also { it[1] = 2 }))
    }

    private fun message(type: Int, json: String) = byteArrayOf(type.toByte()) + json.toByteArray()
    private fun said(frame: ByteArray) = "${frame[0]}:" + String(frame, 1, frame.size - 1)

    @Test
    fun theFramesOfTheSoundAndTheLock() {
        assertEquals("""26:{"on":true}""", said(AssistCommand.lock(true)))
        assertEquals("""27:{"on":false}""", said(AssistCommand.audio(false)))
        assertEquals(AssistEvent.Peers(null), AssistProtocol.event(message(8, """{"others":["anna"]}""")))
        assertEquals(AssistEvent.Peers("Anna P."), AssistProtocol.event(message(8, """{"others":[],"locked":true,"locked_by":"Anna P."}""")))
        assertEquals(AssistEvent.Peers(""), AssistProtocol.event(message(8, """{"locked":true}""")))
        assertArrayEquals(byteArrayOf(1, 2, 3), (AssistProtocol.event(byteArrayOf(15, 1, 2, 3)) as AssistEvent.Audio).block)
        assertEquals(0, (AssistProtocol.event(byteArrayOf(15)) as AssistEvent.Audio).block.size)
        val hello = (AssistProtocol.event(message(1, """{"w":100,"h":50,"lock":true,"audio":true}""")) as AssistEvent.Hello).hello
        assertTrue(hello.lock && hello.audio)
        val old = (AssistProtocol.event(message(1, """{"w":100,"h":50}""")) as AssistEvent.Hello).hello
        assertFalse(old.lock || old.audio)
    }

    private class Line(val events: (AssistEvent) -> Unit) : AssistConnection {
        val sent = mutableListOf<String>()
        override var beats = false
        override var silentMillis = 0L
        override fun send(frame: ByteArray) {
            sent.add(said0(frame))
        }
        override fun close() {}
        private fun said0(frame: ByteArray) = "${frame[0]}:" + String(frame, 1, frame.size - 1)
    }

    private class Sink : SoundSink {
        val played = mutableListOf<Int>()
        var stopped = false
        override fun play(samples: ShortArray, rate: Int) {
            played.add(samples.size)
        }
        override fun stop() {
            stopped = true
        }
    }

    private class Run(val scope: TestScope) {
        val lines = mutableListOf<Line>()
        val sink = Sink()
        val api = object : AssistantTest.FakeApiBase() {
            override suspend fun openAssistant(serverId: String, session: String, resume: String, events: (AssistEvent) -> Unit): AssistConnection = Line(events).also(lines::add)
            override suspend fun assistantSettings(serverId: String) = AssistSettings()
        }
        val session = RemoteSession(
            scope.backgroundScope, api, "pc", "console", object : RemotePicture {
                override fun resize(width: Int, height: Int) {}
                override fun apply(tiles: List<AssistTile>) {}
            }, words = { it }, copy = {}, now = { scope.testScheduler.currentTime }, decode = StandardTestDispatcher(scope.testScheduler), soundOut = { sink },
        )
        val line get() = lines.last()

        fun tell(event: AssistEvent) {
            line.events(event)
            scope.runCurrent()
        }

        fun open(hello: AssistHello = AssistHello(800, 600, lock = true, audio = true)) {
            session.start()
            scope.runCurrent()
            tell(AssistEvent.Hello(hello))
        }
    }

    @Test
    fun theSoundIsOffUntilAskedForAndPlaysOnlyThen() = runTest {
        val run = Run(this)
        run.open()
        val block = Base64.getDecoder().decode(fixture()["block"]!!.jsonPrimitive.content)
        // a block that comes while the sound is off is not played
        run.tell(AssistEvent.Audio(block))
        assertTrue(run.sink.played.isEmpty() && !run.session.soundOn)
        run.session.toggleSound()
        assertTrue(run.session.soundOn)
        assertEquals("""27:{"on":true}""", run.line.sent.last())
        run.tell(AssistEvent.Audio(block))
        assertEquals(listOf(AssistAudio.unpack(block)!!.samples.size), run.sink.played)
        // "no sound card" ends it, and the person is told
        run.tell(AssistEvent.Audio(ByteArray(0)))
        assertFalse(run.session.soundOn)
        assertTrue(run.sink.stopped)
        assertEquals("remote.sound.none", run.session.notice)
    }

    @Test
    fun theLockIsAskedForAndShownFromThePeersMessage() = runTest {
        val run = Run(this)
        run.open()
        assertNull(run.session.lockedBy)
        run.session.setLock(true)
        assertEquals("""26:{"on":true}""", run.line.sent.last())
        run.tell(AssistEvent.Peers("Anna"))
        assertEquals("Anna", run.session.lockedBy)
        run.tell(AssistEvent.Peers(null))
        assertNull(run.session.lockedBy)
        // a computer that cannot block (older agent, not Windows) gets no request
        val old = Run(this)
        old.open(AssistHello(800, 600))
        old.session.setLock(true)
        old.session.toggleSound()
        assertTrue(old.line.sent.none { it.startsWith("26:") || it.startsWith("27:") })
        runCurrent()
    }
}
