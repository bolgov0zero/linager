package app.linager.android

import app.linager.android.core.*
import org.junit.Assert.*
import org.junit.Test

class KeyboardTest {
    private fun bytes(a: KeyAction) = (a as KeyAction.Bytes).bytes.map { it.toInt() and 0xff }

    @Test
    fun everyKeyOfTheCatalogHasAFaceAndDoesSomething() {
        for (id in KeyboardCatalog.categories.flatMap { it.keys }) {
            assertNotNull(id, KeyboardCatalog.face(id))
            if (id !in KeyboardCatalog.sticky && id != "win") assertNotEquals(id, KeyAction.None, HeldKeys().press(id))
        }
        for (preset in KeyboardCatalog.presets) assertEquals(4, preset.keys.count { KeyboardCatalog.face(it) != null })
        assertNull(KeyboardCatalog.face("hyper"))
        assertEquals(KeyFace.Word("^C"), KeyboardCatalog.face("cc"))
        assertEquals(KeyFace.Glyph("backspace"), KeyboardCatalog.face("bksp"))
    }

    @Test
    fun theBytesOfTheKeys() {
        val keys = HeldKeys()
        assertEquals(listOf(27), bytes(keys.press("esc")))
        assertEquals(listOf(9), bytes(keys.press("tab")))
        assertEquals(listOf(27, 91, 90), bytes(keys.press("stab")))
        assertEquals(listOf(3), bytes(keys.press("cc")))
        assertEquals(listOf(127), bytes(keys.press("bksp")))
        assertEquals(listOf(124), bytes(keys.press("|")))
        assertEquals(KeyAction.Key(VtKey.UP, 0), keys.press("up"))
        assertEquals(KeyAction.Key(VtKey.F0 + 5, 0), keys.press("f5"))
        assertEquals(KeyAction.Paste, keys.press("paste"))
        assertEquals(KeyAction.None, keys.press("win"))
    }

    @Test
    fun aHeldKeyChangesTheNextOneAndIsLetGo() {
        var changes = 0
        val keys = HeldKeys { changes++ }
        keys.press("alt")
        assertTrue(keys.isActive("alt"))
        assertEquals(listOf(27, 3), bytes(keys.press("cc")))
        assertFalse(keys.alt)
        keys.press("shift")
        assertEquals(listOf(27, 91, 90), bytes(keys.press("tab")))
        keys.press("ctrl")
        keys.press("alt")
        assertEquals(KeyAction.Key(VtKey.LEFT, VtKey.CTRL or VtKey.ALT), keys.press("left"))
        keys.press("ctrl")
        assertEquals(listOf(28), bytes(keys.press("\\")))
        keys.press("ctrl")
        keys.press("ctrl")
        assertFalse(keys.ctrl)
        assertTrue(changes > 0)
    }

    @Test
    fun shiftMakesTheTypedLetterACapital() {
        val keys = HeldKeys()
        fun typed(text: String) = String(keys.typed(text.toByteArray()))
        assertEquals("c", typed("c"))
        keys.press("shift")
        keys.releaseAfterTyping() // the system keyboard took the key
        assertFalse(keys.shift)
        assertEquals("C", typed("c"))
        assertEquals("c", typed("c"))
        // the bytes may come before the keyboard lets go; Alt goes first as an Escape
        keys.press("shift")
        assertEquals("\u001BB", typed("\u001Bb"))
        keys.releaseAfterTyping()
        assertEquals("1", typed("1"))
        keys.press("shift")
        assertEquals("ls", typed("ls")) // a pasted or a suggested word is left as it is
    }

    @Test
    fun theThreeBlocksOfTheBar() {
        assertEquals(listOf("ctl", "arr", "nav"), KeyboardDoc().bar().slots)
        val mine = KeyboardBlock("u1", "Vim", listOf("esc", ":", "/", "cc"))
        assertEquals(listOf("u1", "con", "nav"), KeyboardDoc(listOf(mine), listOf("u1", "con")).bar().slots)
        // a block that is gone and one named twice give way to the defaults
        assertEquals(listOf("ctl", "arr", "nav"), KeyboardDoc(slots = listOf("gone", "arr", "arr")).bar().slots)
        assertEquals("Vim", KeyboardDoc(listOf(mine), listOf("u1")).bar().blocks.first().name)
    }

    @Test
    fun theBlocksArePutChangedAndDeleted() {
        val mine = KeyboardBlock("u1", "  Vim ", listOf("esc", ":", "/", "cc"))
        var doc = KeyboardDoc().upsert(mine)
        assertEquals("Vim", doc.blocks.single().name)
        doc = doc.assign("u1", 1)
        assertEquals(listOf("ctl", "u1", "nav"), doc.slots)
        // a block that stood on another place changes places
        doc = doc.assign("u1", 2)
        assertEquals(listOf("ctl", "nav", "u1"), doc.slots)
        assertEquals(doc, doc.assign("u1", 7))
        doc = doc.upsert(doc.blocks.single().copy(name = "Editor"))
        assertEquals("Editor", doc.blocks.single().name)
        doc = doc.remove("u1")
        assertTrue(doc.blocks.isEmpty())
        assertEquals(listOf("ctl", "nav", "arr"), doc.slots) // the first preset that was not on the bar
        assertEquals(KeyboardCatalog.defaultSlots, STANDARD_KEYBOARD.bar().slots)
        var next = 0L
        val ids = KeyboardDoc(listOf(KeyboardBlock("u0")))
        assertEquals("u1", KeyboardCatalog.newId(ids) { next++ })
    }

    @Test
    fun theDocumentOfTheServer() {
        val doc = Wire.decodeFromString<KeyboardDoc>("""{"blocks":[{"id":"u1","name":"Vim","keys":["esc","tab","cc","cd"]}],"slots":["u1","arr","nav"]}""")
        assertEquals("u1", doc.bar().slots.first())
        assertEquals(KeyboardDoc(), Wire.decodeFromString<KeyboardDoc>("""{"blocks":null,"slots":null}"""))
    }

    @Test
    fun theEndOfAStream() {
        assertEquals("exit", closedReason("""{"closed":"exit"}"""))
        assertNull(closedReason("""{"other":1}"""))
        assertNull(closedReason("not json"))
    }
}
