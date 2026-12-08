package app.linager.qs

import kotlin.math.abs
import kotlin.math.hypot

/** One event of the helper's mouse or keyboard, as the Assistant sends it (internal/assist Input). */
data class Input(
    val t: String, val x: Int = 0, val y: Int = 0, val b: Int = 0, val down: Boolean = false,
    val dx: Int = 0, val dy: Int = 0, val sc: Int = 0, val ext: Boolean = false,
)

/** What a phone does for it. Coordinates are pixels of the picture the helper sees. */
sealed interface Act {
    /** A finger put down, moved along the points and lifted after [millis]: a tap, a long press, a swipe or a drag. */
    data class Stroke(val points: List<Pair<Float, Float>>, val millis: Long) : Act
    data object Back : Act
    data object Home : Act
    data object Recents : Act
    /** A key for the text field in focus: the Android key code and meta state. */
    data class Key(val code: Int, val meta: Int) : Act
}

/**
 * Turns the mouse and the keys of a computer into what a touch screen understands. The left button is a finger; the right button
 * and Esc go back, the middle button and the Windows key go home, the menu key shows the recent applications.
 * The scan codes are those of a US keyboard, so letters are typed in the Latin layout; other text comes through the clipboard.
 */
class Remote(private val slop: Float = 12f) {
    private var points: MutableList<Pair<Float, Float>>? = null
    private var since = 0L
    private var at = 0f to 0f
    private var shift = 0
    private var ctrl = 0
    private var alt = 0

    fun take(e: Input, now: Long): Act? = when (e.t) {
        "m" -> {
            at = e.x.toFloat() to e.y.toFloat()
            points?.let { p -> if (hypot(at.first - p.last().first, at.second - p.last().second) >= slop && p.size < MAX_POINTS) p.add(at) }
            null
        }
        "b" -> button(e, now)
        "w" -> wheel(e)
        "k" -> key(e)
        else -> null
    }

    /** Forgets what is held: the helper is gone. */
    fun reset() {
        points = null; shift = 0; ctrl = 0; alt = 0
    }

    private fun button(e: Input, now: Long): Act? {
        at = e.x.toFloat() to e.y.toFloat()
        if (e.b != 0) {
            if (e.down) return null
            return when (e.b) {
                1 -> Act.Home
                2, 3 -> Act.Back
                else -> null
            }
        }
        if (e.down) {
            points = mutableListOf(at); since = now
            return null
        }
        val p = points ?: return null
        points = null
        val last = p.last()
        if (abs(at.first - last.first) >= slop || abs(at.second - last.second) >= slop) p.add(at)
        return Act.Stroke(p, (now - since).coerceIn(MIN_MILLIS, MAX_MILLIS))
    }

    private fun wheel(e: Input): Act? {
        if (e.dx == 0 && e.dy == 0) return null
        // the content follows the finger: turning the wheel down moves the finger up
        val x = (at.first - e.dx.coerceIn(-5, 5) * NOTCH).coerceAtLeast(0f)
        val y = (at.second - e.dy.coerceIn(-5, 5) * NOTCH).coerceAtLeast(0f)
        return Act.Stroke(listOf(at, x to y), 180)
    }

    private fun key(e: Input): Act? {
        val modifier = when (e.sc) {
            0x2A, 0x36 -> { shift = if (e.down) META_SHIFT else 0; true }
            0x1D -> { ctrl = if (e.down) META_CTRL else 0; true }
            0x38 -> { alt = if (e.down) META_ALT else 0; true }
            else -> false
        }
        if (modifier || !e.down) return null
        if (e.ext) {
            when (e.sc) {
                0x5B, 0x5C, 0x32 -> return Act.Home
                0x5D -> return Act.Recents
                0x6A -> return Act.Back
            }
        } else if (e.sc == 0x01) {
            return Act.Back
        }
        val code = (if (e.ext) EXTENDED[e.sc] else PLAIN[e.sc]) ?: return null
        return Act.Key(code, shift or ctrl or alt)
    }

    companion object {
        // android.view.KeyEvent, written out so that this file is tested without Android
        const val META_SHIFT = 0x1
        const val META_ALT = 0x2
        const val META_CTRL = 0x1000
        private const val MIN_MILLIS = 40L
        private const val MAX_MILLIS = 3000L
        private const val MAX_POINTS = 200
        private const val NOTCH = 160f

        /** Scan code of set 1 to KEYCODE_*. */
        private val PLAIN: Map<Int, Int> = buildMap {
            // digits 1..9 and 0
            for (i in 0..8) put(0x02 + i, 8 + i)
            put(0x0B, 7)
            fun row(start: Int, letters: String) = letters.forEachIndexed { i, c -> put(start + i, 29 + (c - 'a')) }
            row(0x10, "qwertyuiop"); row(0x1E, "asdfghjkl"); row(0x2C, "zxcvbnm")
            put(0x0C, 69); put(0x0D, 70); put(0x0E, 67); put(0x0F, 61); put(0x1A, 71); put(0x1B, 72); put(0x1C, 66)
            put(0x27, 74); put(0x28, 75); put(0x29, 68); put(0x2B, 73); put(0x33, 55); put(0x34, 56); put(0x35, 76); put(0x39, 62)
        }
        private val EXTENDED: Map<Int, Int> = mapOf(
            0x1C to 66, 0x47 to 122, 0x48 to 19, 0x49 to 92, 0x4B to 21, 0x4D to 22, 0x4F to 123, 0x50 to 20, 0x51 to 93, 0x53 to 112,
        )
    }
}
