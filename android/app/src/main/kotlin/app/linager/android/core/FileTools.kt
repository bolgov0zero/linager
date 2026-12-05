package app.linager.android.core

import kotlinx.serialization.Serializable

// The files of a server (ios/Sources/LinagerKit/ServerPage.swift).

@Serializable
data class FileEntry(
    val name: String, val type: String = "file", val size: Long = 0, val modeStr: String = "", val owner: String = "", val group: String = "", val mtime: Long = 0, val linkTarget: String = "",
) {
    val isFolder get() = type == "dir"

    /** A text of up to a megabyte opens in the editor. */
    val isEditable: Boolean
        get() {
            if (type != "file" || size > (1 shl 20)) return false
            val ext = name.substringAfterLast('.', "").lowercase()
            return ext.isEmpty() || ext !in NOT_TEXT
        }
}

private val NOT_TEXT = ("zip gz tgz bz2 tbz tbz2 xz txz 7z rar tar zst lz lz4 lzma z cab deb rpm apk ipa msi dmg iso img qcow qcow2 vmdk vdi vhd vhdx squashfs " +
    "jar war ear whl egg png jpg jpeg gif webp heic heif bmp ico icns tif tiff psd raw cr2 nef avif mp3 mp4 m4a m4v mov avi mkv wav flac ogg oga ogv opus webm " +
    "wmv wma aac mpg mpeg 3gp pdf doc docx xls xlsx ppt pptx odt ods odp pages numbers key epub bin exe dll so dylib o a lib obj class pyc pyo wasm elf ko dat " +
    "core swp db sqlite sqlite3 mdb ldb lmdb mdf frm ibd dump ttf otf woff woff2 eot p12 pfx der jks keystore lvault gpg kdbx").split(' ').toSet()

enum class FileSort { NAME, DATE, SIZE }

@Serializable
data class FileList(val path: String = "/", val entries: List<FileEntry> = emptyList()) {
    fun arranged(sort: FileSort, hidden: Boolean, query: String = ""): List<FileEntry> {
        val q = query.trim()
        val byName = compareBy<FileEntry, String>(String.CASE_INSENSITIVE_ORDER) { it.name }
        val order = when (sort) {
            FileSort.NAME -> byName
            FileSort.DATE -> compareByDescending<FileEntry> { it.mtime }.then(byName)
            FileSort.SIZE -> compareByDescending<FileEntry> { if (it.isFolder) 0 else it.size }.then(byName)
        }
        return entries.filter { (hidden || !it.name.startsWith(".")) && (q.isEmpty() || it.name.contains(q, true)) }
            .sortedWith(compareByDescending<FileEntry> { it.isFolder }.then(order))
    }
}

@Serializable data class FileContent(val path: String = "", val content: String = "", val mtime: Long = 0)
@Serializable data class FileSaved(val mtime: Long = 0)
@Serializable
data class FileStat(
    val name: String = "", val path: String = "", val type: String = "", val size: Long = 0, val mode: String = "0644", val modeStr: String = "", val owner: String = "",
    val group: String = "", val mtime: Long = 0, val protected: Boolean = false,
) {
    val isFolder get() = type == "dir"
}

@Serializable data class PathBody(val path: String)
@Serializable data class DeleteBody(val path: String, val confirm: Boolean = true)
@Serializable data class RenameBody(val path: String, val name: String)
@Serializable data class TransferBody(val path: String, val dir: String, val mode: String, val confirm: Boolean)
@Serializable data class ChmodBody(val path: String, val mode: String, val recursive: Boolean, val confirm: Boolean = true)
@Serializable data class ChownBody(val path: String, val owner: String, val group: String, val recursive: Boolean, val confirm: Boolean = true)
@Serializable data class SaveBody(val path: String, val content: String, val mtime: Long)

/** The bits of a mode: who (owner 2, group 1, others 0), what (read 4, write 2, execute 1), and the three special ones. */
data class FileMode(val bits: Int = 0) {
    fun has(what: Int, who: Int) = bits and (what shl (who * 3)) != 0
    fun with(what: Int, who: Int, on: Boolean) = FileMode(if (on) bits or (what shl (who * 3)) else bits and (what shl (who * 3)).inv())
    fun has(special: Int) = bits and special != 0
    fun with(special: Int, on: Boolean) = FileMode(if (on) bits or special else bits and special.inv())
    val octal: String get() = bits.toString(8).padStart(4, '0')
    val symbolic: String
        get() = listOf(2, 1, 0).joinToString("") { who ->
            var x = if (has(1, who)) "x" else "-"
            val special = if (who == 2) SETUID else if (who == 1) SETGID else STICKY
            if (has(special)) x = if (who == 0) (if (x == "x") "t" else "T") else (if (x == "x") "s" else "S")
            (if (has(4, who)) "r" else "-") + (if (has(2, who)) "w" else "-") + x
        }
    val isDangerous get() = bits and 0xE00 != 0

    companion object {
        const val SETUID = 2048
        const val SETGID = 1024
        const val STICKY = 512

        fun of(octal: String): FileMode? = octal.trim().toIntOrNull(8)?.takeIf { it in 0..4095 }?.let(::FileMode)
    }
}

object FilePath {
    fun child(folder: String, name: String) = if (folder == "/") "/$name" else "$folder/$name"
    fun parent(path: String): String = path.substringBeforeLast('/', "").ifEmpty { "/" }
    fun name(path: String): String = path.substringAfterLast('/')

    /** The paths of the folders from the top down. */
    fun chain(path: String): List<String> {
        var current = "/"
        return path.split('/').filter { it.isNotEmpty() }.map { current = child(current, it); current }
    }
}
