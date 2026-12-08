package app.linager.android

import app.linager.android.core.*
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ZipTest {
    @Test
    fun namesOfArchivesAndFolders() {
        assertTrue(Zip.isArchive("a.ZIP"))
        assertFalse(Zip.isArchive(".zip"))
        assertEquals("site.backup", Zip.folderOf("site.backup.zip"))
        assertEquals("report.zip", Zip.offered(listOf("report.txt" to false), "/root", emptyList()))
        assertEquals(".env.zip", Zip.offered(listOf(".env" to false), "/root", emptyList()))
        assertEquals("v1.2 (2).zip", Zip.offered(listOf("v1.2" to true), "/root", listOf("v1.2.zip")))
        assertEquals("www.zip", Zip.offered(listOf("a" to false, "b" to false), "/var/www", emptyList()))
        assertEquals("archive.zip", Zip.offered(listOf("a" to false, "b" to false), "/", emptyList()))
    }

    @Test
    fun failures() {
        assertEquals("srv.files.zip.err.update", Zip.errorKey(501, "module disabled"))
        assertEquals("srv.files.zip.err.space", Zip.errorKey(200, "not enough disk space"))
        assertNull(Zip.errorKey(404, "not found"))
        assertNull(Zip.errorKey(409, "already exists"))
    }
}
