package app.linager.qs

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class RemoteTest {
    private fun left(down: Boolean, x: Int, y: Int) = Input("b", x = x, y = y, down = down)
    private fun key(sc: Int, down: Boolean = true, ext: Boolean = false) = Input("k", sc = sc, down = down, ext = ext)

    @Test fun theLeftButtonIsAFinger() {
        val r = Remote()
        assertNull(r.take(left(true, 10, 20), 1000))
        assertEquals(Act.Stroke(listOf(10f to 20f), 40), r.take(left(false, 12, 21), 1010))
        // held long: a long press; moved: a drag along the way of the pointer
        r.take(left(true, 100, 100), 0)
        r.take(Input("m", x = 100, y = 200), 100)
        assertEquals(Act.Stroke(listOf(100f to 100f, 100f to 200f, 100f to 300f), 700), r.take(left(false, 100, 300), 700))
        assertNull(r.take(left(false, 1, 1), 0))
    }

    @Test fun theButtonsAndKeysOfAPhone() {
        val r = Remote()
        assertEquals(Act.Back, r.take(Input("b", b = 2), 0))
        assertEquals(Act.Home, r.take(Input("b", b = 1), 0))
        assertEquals(Act.Back, r.take(key(0x01), 0))
        assertEquals(Act.Home, r.take(key(0x5B, ext = true), 0))
        assertEquals(Act.Recents, r.take(key(0x5D, ext = true), 0))
    }

    @Test fun keysCarryTheModifiers() {
        val r = Remote()
        assertNull(r.take(key(0x1D), 0))
        assertEquals(Act.Key(50, Remote.META_CTRL), r.take(key(0x2F), 0)) // Ctrl+V
        r.take(key(0x1D, down = false), 0)
        assertEquals(Act.Key(29, 0), r.take(key(0x1E), 0))
        assertEquals(Act.Key(19, 0), r.take(key(0x48, ext = true), 0))
        assertNull(r.take(key(0x1E, down = false), 0))
    }
}
