package app.linager.android.core

import kotlin.math.abs
import kotlin.math.hypot
import kotlin.math.max
import kotlin.math.min
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put

// The Assistant: what goes over its WebSocket and what a finger and a key become (ios/Sources/LinagerKit: AssistantProtocol, AssistantInput,
// TwoFingerGesture). Every message is one byte of its kind and a body.

object AssistFrame {
    const val HELLO = 1
    const val TILES = 2
    const val STATS = 3
    const val END = 4
    const val CLIP = 5
    const val WAKING = 6
    const val TYPED = 7
    /** Who else has the session open, and whether the keyboard and the mouse of the computer are blocked. */
    const val PEERS = 8
    const val CONSENT = 9
    /** The computer says it is there; after the first one, silence means the way to it is lost. */
    const val BEAT = 10
    const val VIDEO = 12
    const val MARK = 13
    const val CURSOR = 14
    /** A block of the sound of the computer (AssistAudio); an empty one says there is none to take. */
    const val AUDIO = 15
    const val INPUT = 16
    const val CLIP_SET = 18
    const val CLIP_GET = 19
    const val MONITOR = 20
    const val PAUSE = 21
    const val TYPE = 22
    const val ACK = 25
    /** Block or free the keyboard and the mouse of the computer itself. */
    const val LOCK = 26
    /** Send the sound of the computer, or stop. */
    const val AUDIO_CTL = 27
}

/** Whether this phone decodes VP9: set once at the start of the application (the core knows nothing of Android). */
object AssistVideoSupport {
    @Volatile var vp9 = false
}

@Serializable data class AssistMonitor(val x: Int = 0, val y: Int = 0, val w: Int = 0, val h: Int = 0, val primary: Boolean = false)

@Serializable
data class AssistHello(val w: Int = 0, val h: Int = 0, val user: String = "", val monitors: List<AssistMonitor> = emptyList(), val monitor: Int = -1, val platform: String = "", @SerialName("no_input") val noInput: Boolean = false, val vp9: Boolean = false, val lock: Boolean = false, val audio: Boolean = false) {
    val isLinux get() = platform == "linux"
    val isMac get() = platform == "mac"
}

@Serializable
data class AssistStats(val fps: Double = 0.0, val kbps: Int = 0, val q: Int = 0, val desktop: String = "", val codec: String = "tiles") {
    val isSignInDesktop get() = desktop == "winlogon"
}

/** A piece of the picture: where it goes and its JPEG. */
class AssistTile(val x: Int, val y: Int, val w: Int, val h: Int, val jpeg: ByteArray)

/** One frame of the VP9 stream. */
class AssistVideo(val w: Int, val h: Int, val key: Boolean, val data: ByteArray)

/** The shape of the pointer of the computer: a picture with its hot spot, or the ordinary arrow of the phone. */
@Serializable
data class AssistCursor(@SerialName("default") val isDefault: Boolean = false, val w: Int = 0, val h: Int = 0, val x: Int = 0, val y: Int = 0, val png: String = "") {
    /** Whether there is a picture to draw: what comes from the computer is bounded. */
    val drawable get() = !isDefault && w in 1..128 && h in 1..128 && png.isNotEmpty() && png.length <= 200_000
}

sealed interface AssistEvent {
    data class Cursor(val shape: AssistCursor) : AssistEvent
    class Video(val frame: AssistVideo) : AssistEvent
    /** The number of the picture just sent: answered once it is shown. */
    data class Mark(val seq: Long) : AssistEvent
    data class Hello(val hello: AssistHello) : AssistEvent
    class Tiles(val tiles: List<AssistTile>) : AssistEvent
    data class Stats(val stats: AssistStats) : AssistEvent
    data class End(val reason: String, val reconnect: Boolean) : AssistEvent
    data class Clip(val text: String) : AssistEvent
    data class Waking(val on: Boolean) : AssistEvent
    /** A computer of Quick Support asks the person at it. */
    data class Consent(val waiting: Boolean) : AssistEvent
    data class Typed(val ok: Boolean, val reason: String = "") : AssistEvent
    /** Who has blocked the keyboard and the mouse of the computer (the name, empty when it is not given); null when they are free. */
    data class Peers(val lockedBy: String?) : AssistEvent
    /** A block of the sound of the computer as it came (see AssistAudio.unpack); empty: the computer has no sound to take. */
    class Audio(val block: ByteArray) : AssistEvent
    /** The connection broke or was closed by the server. */
    data class Closed(val reason: String, val busy: Boolean = false) : AssistEvent
}

object AssistProtocol {
    /** A count, then for every tile its place, its size, the length of the JPEG and the JPEG; all numbers big end first. Null: cut. */
    fun parseTiles(data: ByteArray, from: Int = 0): List<AssistTile>? {
        if (data.size - from < 2) return null
        fun u8(o: Int) = data[o].toInt() and 0xff
        fun u16(o: Int) = (u8(o) shl 8) or u8(o + 1)
        val count = u16(from)
        val tiles = ArrayList<AssistTile>(min(count, 4096))
        var at = from + 2
        repeat(count) {
            if (at + 12 > data.size) return null
            val length = (u8(at + 8).toLong() shl 24) or (u8(at + 9).toLong() shl 16) or (u8(at + 10).toLong() shl 8) or u8(at + 11).toLong()
            val start = at + 12
            if (length > data.size - start) return null
            tiles.add(AssistTile(u16(at), u16(at + 2), u16(at + 4), u16(at + 6), data.copyOfRange(start, start + length.toInt())))
            at = start + length.toInt()
        }
        return tiles
    }

    /** The payload of a video message: flags (bit 0: a key frame), width and height (16 bits each), the frame. */
    fun parseVideo(data: ByteArray, from: Int = 0): AssistVideo? {
        if (data.size - from <= 5) return null
        fun u16(o: Int) = ((data[o].toInt() and 0xff) shl 8) or (data[o + 1].toInt() and 0xff)
        val w = u16(from + 1)
        val h = u16(from + 3)
        if (w <= 0 || h <= 0) return null
        return AssistVideo(w, h, data[from].toInt() and 1 != 0, data.copyOfRange(from + 5, data.size))
    }

    @Serializable private data class Marked(val seq: Long = 0)
    @Serializable private data class Ended(val reason: String = "", val reconnect: Boolean = false)
    @Serializable private data class Clipped(val text: String = "")
    @Serializable private data class Asked(val state: String = "")
    @Serializable private data class Woken(val on: Boolean = false)
    @Serializable private data class Typed(val ok: Boolean = false, val reason: String = "")
    @Serializable private data class Crowd(val locked: Boolean = false, @SerialName("locked_by") val lockedBy: String = "")

    fun event(message: ByteArray): AssistEvent? {
        if (message.isEmpty()) return null
        val type = message[0].toInt() and 0xff
        if (type == AssistFrame.TILES) return parseTiles(message, 1)?.let { AssistEvent.Tiles(it) }
        if (type == AssistFrame.VIDEO) return parseVideo(message, 1)?.let { AssistEvent.Video(it) }
        if (type == AssistFrame.AUDIO) return AssistEvent.Audio(message.copyOfRange(1, message.size))
        val body = String(message, 1, message.size - 1, Charsets.UTF_8)
        return runCatching {
            when (type) {
                AssistFrame.HELLO -> AssistEvent.Hello(Wire.decodeFromString<AssistHello>(body))
                AssistFrame.CURSOR -> AssistEvent.Cursor(Wire.decodeFromString<AssistCursor>(body))
                AssistFrame.MARK -> AssistEvent.Mark(Wire.decodeFromString<Marked>(body).seq)
                AssistFrame.STATS -> AssistEvent.Stats(Wire.decodeFromString<AssistStats>(body))
                AssistFrame.END -> Wire.decodeFromString<Ended>(body).let { AssistEvent.End(it.reason, it.reconnect) }
                AssistFrame.CLIP -> AssistEvent.Clip(Wire.decodeFromString<Clipped>(body).text)
                AssistFrame.CONSENT -> AssistEvent.Consent(Wire.decodeFromString<Asked>(body).state == "waiting")
                AssistFrame.PEERS -> Wire.decodeFromString<Crowd>(body).let { c -> AssistEvent.Peers(if (c.locked) c.lockedBy.map { if (it.code < 0x20 || it.code == 0x7f) ' ' else it }.joinToString("").trim().take(80) else null) }
                AssistFrame.WAKING -> AssistEvent.Waking(Wire.decodeFromString<Woken>(body).on)
                AssistFrame.TYPED -> Wire.decodeFromString<Typed>(body).let { AssistEvent.Typed(it.ok, it.reason) }
                else -> null
            }
        }.getOrNull()
    }

    fun frame(type: Int, body: JsonObject? = null): ByteArray {
        val head = byteArrayOf(type.toByte())
        return if (body == null) head else head + body.toString().toByteArray()
    }
}

/** What the person does with the mouse and the keys of the computer. */
sealed interface AssistInput {
    data class Move(val x: Int, val y: Int) : AssistInput
    /** `button`: 0 left, 1 middle, 2 right. */
    data class Button(val button: Int, val down: Boolean, val x: Int, val y: Int) : AssistInput
    data class Wheel(val dx: Int, val dy: Int) : AssistInput
    data class Key(val sc: Int, val ext: Boolean, val down: Boolean) : AssistInput
    data object CtrlAltDel : AssistInput
    /** A character itself: the remote desktop takes it, the Assistant does not. */
    data class Unicode(val scalar: Int, val down: Boolean) : AssistInput

    fun frame(): ByteArray = AssistProtocol.frame(
        AssistFrame.INPUT,
        buildJsonObject {
            fun place(v: Int) = v.coerceIn(0, 65535)
            when (val i = this@AssistInput) {
                is Move -> { put("t", "m"); put("x", place(i.x)); put("y", place(i.y)) }
                is Button -> { put("t", "b"); put("b", i.button); put("d", i.down); put("x", place(i.x)); put("y", place(i.y)) }
                is Wheel -> { put("t", "w"); put("dx", i.dx.coerceIn(-50, 50)); put("dy", i.dy.coerceIn(-50, 50)) }
                is Key -> { put("t", "k"); put("sc", i.sc); put("ext", i.ext); put("d", i.down) }
                CtrlAltDel -> put("t", "cad")
                is Unicode -> put("t", "")
            }
        },
    )
}

object AssistCommand {
    const val CLIP_MAX = 1 shl 20
    const val TYPING_MAX = 512

    fun clipSet(text: String): ByteArray? =
        if (text.toByteArray().size > CLIP_MAX) null else AssistProtocol.frame(AssistFrame.CLIP_SET, buildJsonObject { put("text", text) })

    fun clipGet() = AssistProtocol.frame(AssistFrame.CLIP_GET)
    /** The pictures up to `seq` are shown; `key` asks for a whole one (the decoder lost its place). */
    fun ack(seq: Long, key: Boolean = false) = AssistProtocol.frame(AssistFrame.ACK, buildJsonObject { put("seq", seq); if (key) put("key", true) })
    fun monitor(index: Int) = AssistProtocol.frame(AssistFrame.MONITOR, buildJsonObject { put("i", index) })
    fun pause(on: Boolean) = AssistProtocol.frame(AssistFrame.PAUSE, buildJsonObject { put("on", on) })
    /** Blocks (or frees) the keyboard and the mouse of the computer itself; the state comes back as Peers. */
    fun lock(on: Boolean) = AssistProtocol.frame(AssistFrame.LOCK, buildJsonObject { put("on", on) })
    /** Starts or stops the sound of the computer. It is off until it is asked for. */
    fun audio(on: Boolean) = AssistProtocol.frame(AssistFrame.AUDIO_CTL, buildJsonObject { put("on", on) })

    /** Text typed on the sign-in screen, where the clipboard does not work. `label` is what the audit log says of it. */
    fun typing(text: String, after: String = "", label: String = ""): ByteArray? {
        fun control(c: Char) = c.code < 0x20 || c.code == 0x7f
        if (text.isEmpty() || text.codePointCount(0, text.length) > TYPING_MAX || text.any(::control)) return null
        val clean = label.map { if (control(it)) ' ' else it }.joinToString("").take(80)
        return AssistProtocol.frame(
            AssistFrame.TYPE,
            buildJsonObject {
                put("text", text)
                if (after.isNotEmpty()) put("after", after)
                if (clean.isNotEmpty()) put("label", clean)
            },
        )
    }
}

/** The picture settings of the Assistant: one set for every computer and every client of the account. */
@Serializable
data class AssistSettings(
    val colors: String = "24", val fps: Int = 15, val mbit: Double = 4.0, val nolimit: Boolean = false, val auto: Boolean = false,
    @SerialName("show_cursor") val showCursor: Boolean = false,
    /** "tiles" or "vp9"; a server of an earlier version says nothing. */
    val codec: String? = null,
    /** "off": the wallpaper and the effects of a Windows computer are switched off while it is looked at. */
    val effects: String? = null,
) {
    /** The three ready qualities: performance, standard, quality. */
    enum class Preset(val colors: String, val fps: Int, val mbit: Double) { ECO("256", 8, 1.0), NORMAL("24", 15, 4.0), HQ("24", 30, 12.0) }

    /** These settings with a ready quality: the colours, the frame rate and the limit; the rest stays. */
    fun with(p: Preset) = copy(colors = p.colors, fps = p.fps, mbit = p.mbit, nolimit = false)

    /** The ready quality these settings equal. The pointer and "lower by itself" are not part of one; VP9 has no colour modes. */
    val preset: Preset?
        get() = Preset.entries.firstOrNull { it.fps == fps && !nolimit && it.mbit == mbit && (codec == "vp9" || it.colors == colors) }

    companion object {
        /** The values of the fine settings; "no limit" of the traffic is one more beside the last. */
        val FPS_STEPS = listOf(5, 8, 15, 20, 30)
        val MBIT_STEPS = listOf(0.5, 1.0, 2.0, 4.0, 8.0, 12.0)
        val COLOR_MODES = listOf("24", "16", "256", "gray")

        fun of(p: Preset) = AssistSettings().with(p)
    }
}

// the keys of a PC keyboard

data class KeyStroke(val sc: Int, val ext: Boolean = false, val shift: Boolean = false)

object ScanCodes {
    val ESC = KeyStroke(0x01)
    val BACKSPACE = KeyStroke(0x0e)
    val TAB = KeyStroke(0x0f)
    val ENTER = KeyStroke(0x1c)
    val CTRL = KeyStroke(0x1d)
    val SHIFT = KeyStroke(0x2a)
    val ALT = KeyStroke(0x38)
    val SPACE = KeyStroke(0x39)
    val WIN = KeyStroke(0x5b, ext = true)
    val UP = KeyStroke(0x48, ext = true)
    val DOWN = KeyStroke(0x50, ext = true)
    val LEFT = KeyStroke(0x4b, ext = true)
    val RIGHT = KeyStroke(0x4d, ext = true)
    val HOME = KeyStroke(0x47, ext = true)
    val END = KeyStroke(0x4f, ext = true)
    val PAGE_UP = KeyStroke(0x49, ext = true)
    val PAGE_DOWN = KeyStroke(0x51, ext = true)
    val INSERT = KeyStroke(0x52, ext = true)
    val DELETE = KeyStroke(0x53, ext = true)

    fun function(n: Int): KeyStroke? = when (n) {
        in 1..10 -> KeyStroke(0x3a + n)
        11 -> KeyStroke(0x57)
        12 -> KeyStroke(0x58)
        else -> null
    }

    private val table: Map<Char, KeyStroke> = buildMap {
        fun row(plain: String, shifted: String, from: Int) {
            plain.forEachIndexed { i, p ->
                put(p, KeyStroke(from + i))
                val s = shifted[i]
                if (s != ' ') put(s, KeyStroke(from + i, shift = true))
            }
        }
        row("1234567890-=", "!@#$%^&*()_+", 0x02)
        row("qwertyuiop[]", "QWERTYUIOP{}", 0x10)
        row("asdfghjkl;'`", "ASDFGHJKL:\"~", 0x1e)
        row("zxcvbnm,./", "ZXCVBNM<>?", 0x2c)
        put('\\', KeyStroke(0x2b))
        put('|', KeyStroke(0x2b, shift = true))
        put(' ', SPACE)
    }

    /** The key of a sign of the US layout. */
    fun of(c: Char): KeyStroke? = table[c]
}

enum class PcModifier(val stroke: KeyStroke) { CTRL(ScanCodes.CTRL), ALT(ScanCodes.ALT), WIN(ScanCodes.WIN), SHIFT(ScanCodes.SHIFT) }

/** What a typed text becomes: keys, and for what the US layout has no key for, the clipboard of the computer and Ctrl+V. */
object AssistTyping {
    sealed interface Step {
        data class Input(val input: AssistInput) : Step
        data class Clipboard(val text: String) : Step
    }

    fun press(key: KeyStroke, modifiers: Set<PcModifier> = emptySet()): List<Step> {
        val held = PcModifier.entries.filter { it in modifiers }.map { it.stroke }.toMutableList()
        if (key.shift && PcModifier.SHIFT !in modifiers) held.add(ScanCodes.SHIFT)
        fun step(k: KeyStroke, down: Boolean) = Step.Input(AssistInput.Key(k.sc, k.ext, down))
        return held.map { step(it, true) } + step(key, true) + step(key, false) + held.reversed().map { step(it, false) }
    }

    /** The held modifiers go with the first key of the text only. */
    fun plan(text: String, modifiers: Set<PcModifier> = emptySet()): List<Step> {
        val steps = mutableListOf<Step>()
        val pending = StringBuilder()
        var held = modifiers
        fun flush() {
            if (pending.isEmpty()) return
            steps.add(Step.Clipboard(pending.toString()))
            steps.addAll(press(KeyStroke(0x2f), setOf(PcModifier.CTRL))) // Ctrl+V
            pending.setLength(0)
        }
        for (c in text.replace("\r\n", "\n")) {
            val key = when (c) {
                '\n', '\r' -> ScanCodes.ENTER
                '\t' -> ScanCodes.TAB
                '\b', '\u007f' -> ScanCodes.BACKSPACE
                else -> ScanCodes.of(c)
            }
            if (key != null) {
                flush()
                steps.addAll(press(key, held))
                held = emptySet()
            } else {
                pending.append(c)
            }
        }
        flush()
        return steps
    }
}

/**
 * Tells a scroll of two fingers from a pinch by the whole gesture: when their centre or the distance between them has moved far enough, it
 * chooses once, and the choice stays until the fingers are lifted. The numbers are in points (dp).
 */
class TwoFingerArbiter {
    enum class Mode { UNDECIDED, SCROLL, ZOOM }

    var mode = Mode.UNDECIDED
        private set
    private var start: Triple<Float, Float, Float>? = null

    fun update(distance: Float, x: Float, y: Float): Mode {
        if (mode != Mode.UNDECIDED) return mode
        val s = start ?: run {
            start = Triple(distance, x, y)
            return mode
        }
        val travel = hypot(x - s.second, y - s.third)
        val change = abs(distance - s.first)
        if (max(travel, change) < THRESHOLD) return mode
        mode = if (change >= travel) Mode.ZOOM else Mode.SCROLL
        return mode
    }

    fun reset() {
        mode = Mode.UNDECIDED
        start = null
    }

    companion object {
        const val THRESHOLD = 8f
    }
}

/** With the keyboard up, a pointer near an edge moves the picture. */
object EdgeScroll {
    const val MAX_SPEED = 20f

    fun zone(size: Float) = min(56f, size * 0.3f)

    fun speed(pos: Float, size: Float): Float {
        if (size <= 0) return 0f
        val zone = zone(size)
        if (pos < zone) return -MAX_SPEED * min(1f, (zone - max(0f, pos)) / zone)
        if (pos > size - zone) return MAX_SPEED * min(1f, (min(size, pos) - (size - zone)) / zone)
        return 0f
    }
}

// Quick Support: computers that run it for the moment (ios/Sources/LinagerKit/QuickSupport.swift)

@Serializable
data class QsComputer(
    val id: String, val name: String = "", val user: String = "", val os: String = "", val address: String = "",
    val tags: List<Tag> = emptyList(), val busy: String = "",
) {
    val card get() = ServerCard(id, name = name, address = address, os = os, online = true, tags = tags)
    val shortUser get() = user.substringAfterLast('\\')

    fun matches(query: String): Boolean {
        val q = query.trim()
        return q.isEmpty() || (listOf(name, user, address) + tags.map { it.name }).any { it.contains(q, ignoreCase = true) }
    }
}

@Serializable data class QsList(val computers: List<QsComputer> = emptyList())

/** Why the person at a computer of Quick Support ended it: the keys `qs.end.<reason>`. */
val QS_END_REASONS = listOf("qs_denied", "qs_disconnected", "qs_revoked", "busy")

/** The folders of the person at the computer that a file sent from the Assistant can go into: `id` is "desk", "docs" or "down". */
@Serializable
data class AssistDropDir(val id: String, val path: String)

/** Whose folders a file would go into. `ok` false with the reason "nobody": nobody is signed in to the session, so there are no folders. */
@Serializable
data class AssistDropDirs(val ok: Boolean, val reason: String? = null, val user: String? = null, val dirs: List<AssistDropDir>? = null) {
    val nobody get() = !ok
    fun path(id: String): String? = dirs?.firstOrNull { it.id == id }?.path
}

/** What the computer said about the file it took: the name it was saved under (a taken name gets a number) and where it is now. */
@Serializable
data class AssistDropAnswer(val ok: Boolean = true, val name: String, val path: String, val renamed: Boolean = false, val size: Long = 0, val user: String = "")

/** The folders a file can be sent into, and the mark of one drop. */
object AssistDrop {
    val folders = listOf("desk", "docs", "down")

    /** The server takes letters, digits, "_" and "-", 6 to 64 of them. */
    fun newBatch(): String = java.util.UUID.randomUUID().toString().replace("-", "")

    /** The name of a file as it goes in the path of the request: no folders in it. */
    fun cleanName(name: String): String = name.replace('/', '_').replace('\\', '_').trim().ifEmpty { "file" }
}
