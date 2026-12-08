package app.linager.android.core

import kotlinx.serialization.Serializable

// Zip archives of a server (ios/Sources/LinagerKit/ServerPage.swift).

/** What packing or unpacking made: the archive or the folder, null when the files went beside the archive. */
data class ArchiveResult(val name: String? = null, val skipped: Int = 0)

/** One line of the answer of the server while it packs or unpacks. */
@Serializable
data class ArchiveLine(val done: Long = 0, val total: Long = 0, val ok: Boolean = false, val name: String? = null, val skipped: Int = 0, val error: String? = null) {
    val fraction: Float get() = if (total > 0) (done.toFloat() / total).coerceAtMost(1f) else 0f
}

@Serializable
data class CompressBody(val dir: String, val names: List<String>, val name: String)

@Serializable
data class ExtractBody(val path: String, val into: String, val mode: String, val confirm: Boolean)

object Zip {
    fun isArchive(name: String) = name.length > 4 && name.lowercase().endsWith(".zip")

    /** The folder "extract to" makes: the archive without its extension. */
    fun folderOf(archive: String) = if (isArchive(archive)) archive.dropLast(4) else archive

    fun withExtension(name: String) = if (name.lowercase().endsWith(".zip")) name else "$name.zip"

    /** The name offered for a new archive: of the one entry (name to "is a folder"), or of the folder; a taken one gets a number. */
    fun offered(chosen: List<Pair<String, Boolean>>, folder: String, taken: Collection<String>): String {
        val one = chosen.singleOrNull()
        var stem = if (one != null) {
            val dot = one.first.lastIndexOf('.')
            if (!one.second && dot > 0) one.first.substring(0, dot) else one.first
        } else {
            FilePath.name(folder.trimEnd('/')).removeSuffix(":")
        }
        if (stem.isEmpty()) stem = "archive"
        var name = "$stem.zip"
        var i = 2
        while (name in taken) name = "$stem (${i++}).zip"
        return name
    }

    /** The words of a failure; null when there are none of its own. */
    fun errorKey(status: Int, message: String): String? {
        // an agent without these commands says "module disabled"; an older server has no such address at all
        if (status == 501 || (status == 404 && message != "not found")) return "srv.files.zip.err.update"
        val key = when (message) {
            "not enough disk space" -> "space"
            "not a zip archive" -> "notZip"
            "archive is damaged" -> "damaged"
            "archive is encrypted" -> "encrypted"
            "unsupported compression method" -> "method"
            "unsafe path in the archive" -> "unsafe"
            else -> return null
        }
        return "srv.files.zip.err.$key"
    }
}
