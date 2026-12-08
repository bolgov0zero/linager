package app.linager.android

import app.linager.android.core.AssistHello
import app.linager.android.core.MacUpdateList
import app.linager.android.core.isMac
import app.linager.android.core.isWindows
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class MacTest {
    private val json = Json { ignoreUnknownKeys = true }

    @Test fun aMacIsToldByTheNameOfItsSystem() {
        assertTrue(isMac("macOS 26.2"))
        assertFalse(isMac("Debian 12") || isMac("Windows 11 Pro") || isWindows("macOS 26.2"))
    }

    @Test fun theListOfUpdatesIsRead() {
        val list = json.decodeFromString<MacUpdateList>("""{"updates":[{"label":"a","title":"macOS","version":"26.2","size":2048,"restart":true}],"checked":1}""")
        assertEquals(1, list.updates.size)
        assertTrue(list.updates[0].restart)
        assertTrue(json.decodeFromString<MacUpdateList>("{}").updates.isEmpty())
    }

    @Test fun theHelloOfAMacSaysWhenItCanOnlyBeWatched() {
        val hello = json.decodeFromString<AssistHello>("""{"w":10,"h":10,"platform":"mac","no_input":true}""")
        assertTrue(hello.isMac && hello.noInput && !hello.isLinux)
        assertFalse(json.decodeFromString<AssistHello>("""{"w":10,"h":10}""").noInput)
    }
}
