package app.linager.android.core

/** The codes of the keys the emulator encodes itself (their sequences follow its modes); the numbers are the ones of libvterm. */
object VtKey {
    const val UP = 5
    const val DOWN = 6
    const val LEFT = 7
    const val RIGHT = 8
    const val INS = 9
    const val DEL = 10
    const val HOME = 11
    const val END = 12
    const val PAGEUP = 13
    const val PAGEDOWN = 14
    const val F0 = 256

    const val SHIFT = 1
    const val ALT = 2
    const val CTRL = 4
}

/** What a key of the extra keyboard does to a terminal. */
sealed interface KeyAction {
    class Bytes(val bytes: ByteArray) : KeyAction
    data class Key(val code: Int, val modifiers: Int) : KeyAction
    data object Paste : KeyAction
    data object Copy : KeyAction
    /** A held key was switched, or the key does nothing here. */
    data object None : KeyAction
}

/**
 * The held keys (Ctrl, Alt, Shift) and what every key sends (`KeyBarModel` of ios/App/Terminal/ExtraKeyboard.swift). A held key changes the
 * next key, of the bar or of the system keyboard, and is let go.
 */
class HeldKeys(private val changed: () -> Unit = {}) {
    var ctrl = false
        private set
    var alt = false
        private set
    var shift = false
        private set

    fun isActive(id: String) = (id == "ctrl" && ctrl) || (id == "alt" && alt) || (id == "shift" && shift)

    fun release() {
        if (!ctrl && !alt && !shift) return
        ctrl = false
        alt = false
        shift = false
        changed()
    }

    /** Shift was held when the system keyboard typed: the letter that is on its way is to be a capital. */
    private var capital = false

    /** The system keyboard has taken the held keys for what it typed. */
    fun releaseAfterTyping() {
        capital = shift
        release()
    }

    /**
     * What the system keyboard typed, on its way to the shell. The emulator puts Ctrl and Alt on a letter itself but leaves Shift out, so
     * the capital is made here.
     */
    fun typed(bytes: ByteArray): ByteArray {
        val shifted = capital || shift
        capital = false
        if (!shifted || bytes.isEmpty()) return bytes
        // alone, or after the Escape of Alt
        val letter = if (bytes.size == 1) 0 else if (bytes.size == 2 && bytes[0] == 0x1b.toByte()) 1 else return bytes
        if (bytes[letter] !in 'a'.code.toByte()..'z'.code.toByte()) return bytes
        return bytes.copyOf().also { it[letter] = (it[letter] - 0x20).toByte() }
    }

    private val control = mapOf(
        "cc" to 0x03, "cd" to 0x04, "cz" to 0x1a, "cl" to 0x0c, "ca" to 0x01, "ce" to 0x05, "cu" to 0x15, "cr" to 0x12, "cw" to 0x17,
        "ck" to 0x0b, "cb" to 0x02, "cx" to 0x18, "co" to 0x0f,
    )

    private fun bytes(vararg values: Int) = KeyAction.Bytes(ByteArray(values.size) { values[it].toByte() })

    /** A terminal has no Win key. */
    fun isAvailable(id: String) = id != "win"

    fun press(id: String): KeyAction {
        when (id) {
            "ctrl" -> { ctrl = !ctrl; changed(); return KeyAction.None }
            "alt" -> { alt = !alt; changed(); return KeyAction.None }
            "shift" -> { shift = !shift; changed(); return KeyAction.None }
            "paste" -> return KeyAction.Paste
            "copy" -> return KeyAction.Copy
            "win" -> return KeyAction.None
        }
        val withAlt = alt
        val withShift = shift
        val withCtrl = ctrl
        val mods = (if (withShift) VtKey.SHIFT else 0) or (if (withAlt) VtKey.ALT else 0) or (if (withCtrl) VtKey.CTRL else 0)
        release()
        val key = mapOf(
            "up" to VtKey.UP, "down" to VtKey.DOWN, "left" to VtKey.LEFT, "right" to VtKey.RIGHT, "home" to VtKey.HOME, "end" to VtKey.END,
            "pgup" to VtKey.PAGEUP, "pgdn" to VtKey.PAGEDOWN, "ins" to VtKey.INS, "del" to VtKey.DEL,
        )[id]
        if (key != null) return KeyAction.Key(key, mods)
        return when (id) {
            "esc" -> bytes(0x1b)
            "tab" -> if (withShift) bytes(0x1b, 0x5b, 0x5a) else bytes(0x09)
            "stab" -> bytes(0x1b, 0x5b, 0x5a)
            "enter" -> bytes(0x0d)
            "bksp" -> if (withAlt) bytes(0x1b, 0x7f) else bytes(0x7f)
            "ab" -> bytes(0x1b, 0x62)
            "af" -> bytes(0x1b, 0x66)
            else -> {
                val code = control[id]
                val function = if (id.startsWith("f")) id.drop(1).toIntOrNull() else null
                when {
                    code != null -> if (withAlt) bytes(0x1b, code) else bytes(code)
                    function != null && function in 1..12 -> KeyAction.Key(VtKey.F0 + function, mods)
                    id !in KeyboardCatalog.symbols -> KeyAction.None
                    else -> {
                        var out = id.toByteArray()
                        // Ctrl with a mark that has a control code: Ctrl+[ is Escape, Ctrl+\ is FS and so on
                        if (withCtrl && id.length == 1 && id[0].code in 0x40..0x5f) out = byteArrayOf((id[0].code and 0x1f).toByte())
                        KeyAction.Bytes(if (withAlt) byteArrayOf(0x1b) + out else out)
                    }
                }
            }
        }
    }
}
