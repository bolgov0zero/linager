package app.linager.android

import app.linager.android.core.*
import kotlinx.serialization.json.Json
import org.junit.Assert.*
import org.junit.Test

// A file sent to the folder of a terminal (ios/Tests/LinagerKitTests/TermDropTests.swift): the answer is read, the mark is the one the server takes.
class TermDropTest {
    private val json = Json { ignoreUnknownKeys = true }

    @Test
    fun theFolderIsRead() {
        val d = json.decodeFromString<TermDropDir>("""{"ok":true,"path":"/srv/www","user":"deploy"}""")
        assertTrue(d.usable)
        assertEquals("/srv/www", d.path)
        assertEquals("deploy", d.user)
    }

    @Test
    fun aClosedTerminalAndAFolderThatIsGoneAreNotAPlace() {
        val closed = json.decodeFromString<TermDropDir>("""{"ok":false,"reason":"closed"}""")
        assertFalse(closed.usable)
        assertEquals("closed", closed.reason)
        assertFalse(json.decodeFromString<TermDropDir>("""{"ok":true,"path":""}""").usable)
    }

    @Test
    fun theMarkIsTheOneTheServerTakes() {
        val m = TermDrop.newMark()
        assertTrue(m.length in 16..64)
        assertTrue(m.all { it.isLetterOrDigit() })
        assertNotEquals(m, TermDrop.newMark())
    }
}
