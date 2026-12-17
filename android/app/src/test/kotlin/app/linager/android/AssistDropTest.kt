package app.linager.android

import app.linager.android.core.*
import kotlinx.serialization.json.Json
import org.junit.Assert.*
import org.junit.Test

// A file sent from the Assistant (ios/Tests/LinagerKitTests/AssistDropTests.swift): the answers are read, the marks are the ones the server takes.
class AssistDropTest {
    private val json = Json { ignoreUnknownKeys = true }

    @Test
    fun theAnswerWithTheFoldersIsRead() {
        val d = json.decodeFromString<AssistDropDirs>("""{"ok":true,"user":"ACME\\ivan","dirs":[{"id":"desk","path":"C:\\Users\\ivan\\Desktop"},{"id":"down","path":"C:\\Users\\ivan\\Downloads"}]}""")
        assertTrue(d.ok && !d.nobody)
        assertEquals("ACME\\ivan", d.user)
        assertEquals("C:\\Users\\ivan\\Desktop", d.path("desk"))
        assertNull(d.path("docs")) // this person has no such folder here
    }

    @Test
    fun nobodySignedInHasNoFolders() {
        val d = json.decodeFromString<AssistDropDirs>("""{"ok":false,"reason":"nobody"}""")
        assertTrue(d.nobody)
        assertEquals("nobody", d.reason)
        assertNull(d.path("docs"))
    }

    @Test
    fun whatTheComputerSaysAboutTheFileIsRead() {
        val a = json.decodeFromString<AssistDropAnswer>("""{"ok":true,"name":"a (1).pdf","path":"C:\\d\\a (1).pdf","renamed":true,"size":2400000,"user":"ACME\\ivan"}""")
        assertTrue(a.renamed)
        assertEquals("a (1).pdf", a.name)
        assertEquals(2_400_000L, a.size)
    }

    @Test
    fun theBatchMarkIsTheOneTheServerTakesAndNamesHaveNoFoldersInThem() {
        val b = AssistDrop.newBatch()
        assertTrue(b.length in 6..64)
        assertTrue(b.all { it.isLetterOrDigit() })
        assertNotEquals(b, AssistDrop.newBatch())
        assertEquals("a_b_c.txt", AssistDrop.cleanName("a/b\\c.txt"))
        assertEquals("file", AssistDrop.cleanName("  "))
        assertEquals(listOf("desk", "docs", "down"), AssistDrop.folders)
    }
}
