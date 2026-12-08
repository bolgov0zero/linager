package app.linager.android.ui

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.provider.OpenableColumns
import android.webkit.MimeTypeMap
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.PickVisualMediaRequest
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.core.content.FileProvider
import app.linager.android.core.*
import java.io.File
import java.io.IOException
import java.util.UUID
import kotlin.coroutines.cancellation.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

// The files of a server (ios/App/Server/FilesSection.swift).

private val PLACES = listOf("/" to "home", "/home" to "user", "/etc" to "gears", "/var/log" to "lines", "/var/www" to "globe", "/opt" to "box", "/tmp" to "clock")
private val MAC_PLACES = listOf("/" to "home", "/Users" to "user", "/Applications" to "box", "/Library" to "gears", "/var/log" to "lines", "/tmp" to "clock")

private sealed interface FileSheet {
    data object NewFile : FileSheet
    data object NewFolder : FileSheet
    data class Rename(val entry: FileEntry) : FileSheet
    data class NewZip(val folder: String, val entries: List<FileEntry>, val offered: String) : FileSheet
    data class Permissions(val path: String) : FileSheet
    data class Pick(val folder: String, val entries: List<FileEntry>, val move: Boolean) : FileSheet
}

private fun fileIcon(e: FileEntry): String = when {
    e.isFolder -> "folder"
    e.type == "link" -> "share"
    e.type != "file" -> "info"
    else -> when (e.name.substringAfterLast('.', "").lowercase()) {
        "sh", "bash", "py", "js", "ts", "go", "rb", "pl", "php" -> "terminal"
        "conf", "cfg", "ini", "yml", "yaml", "json", "toml", "env", "service", "timer" -> "gears"
        "log", "txt", "md" -> "lines"
        else -> "file"
    }
}

private fun meta(e: FileEntry) = buildList {
    if (e.type == "file") add(sizeText(e.size).takeIf { e.size > 0 } ?: formatBytes(0, 1000, Strings.ru))
    if (e.type == "link" && e.linkTarget.isNotEmpty()) add("→ " + e.linkTarget)
    if (e.mtime > 0) add(clock(e.mtime, "d MMM, HH:mm"))
}.joinToString(" · ")

/** The folder of a server in `api/servers/{id}/files?path=`. */
suspend fun ServerUi.folder(path: String): FileList = get("files?path=${queryValue(path)}")

private fun mime(name: String) = MimeTypeMap.getSingleton().getMimeTypeFromExtension(name.substringAfterLast('.', "").lowercase()) ?: "application/octet-stream"

/** Takes a file of the server into the cache of the application. */
private suspend fun ServerUi.fetch(context: Context, path: String): File {
    val name = FilePath.name(path).takeIf { it.isNotEmpty() && it != "." && it != ".." } ?: "file"
    val folder = File(context.cacheDir, "shared/${UUID.randomUUID()}").apply { mkdirs() }
    val target = File(folder, name)
    model.page { it.download(id, path, target) }
    return target
}

private fun hand(context: Context, file: File, share: Boolean): Boolean {
    val uri = FileProvider.getUriForFile(context, context.packageName + ".files", file)
    val intent = if (share) Intent(Intent.ACTION_SEND).setType(mime(file.name)).putExtra(Intent.EXTRA_STREAM, uri)
    else Intent(Intent.ACTION_VIEW).setDataAndType(uri, mime(file.name))
    intent.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
    intent.clipData = android.content.ClipData.newRawUri(file.name, uri)
    return try {
        context.startActivity(if (share) Intent.createChooser(intent, file.name).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION) else intent)
        true
    } catch (e: ActivityNotFoundException) {
        false
    }
}

private data class Source(val name: String, val size: Long, val uri: Uri)

private fun describe(context: Context, uri: Uri): Source {
    var name = uri.lastPathSegment.orEmpty()
    var size = -1L
    runCatching {
        context.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE), null, null, null)?.use {
            if (it.moveToFirst()) {
                it.getString(0)?.let { shown -> name = shown }
                if (!it.isNull(1)) size = it.getLong(1)
            }
        }
    }
    return Source(name.substringAfterLast('/').ifEmpty { "file" }, size, uri)
}

private fun ServerUi.upload(context: Context, uris: List<Uri>, folder: String, done: () -> Unit) {
    if (uris.isEmpty()) return
    val app = context.applicationContext
    run(failed = { transfer = null; say(errorText(it)) }) {
        var failed: String? = null
        uris.forEachIndexed { i, uri ->
            val source = withContext(Dispatchers.IO) { describe(app, uri) }
            val left = uris.size - i
            val words = L(if (left > 1) "srv.files.uploadingMore" else "srv.files.uploading", source.name, left)
            transfer = words to if (source.size > 0) 0f else null
            try {
                model.page {
                    it.upload(id, FilePath.child(folder, source.name), source.size, { app.contentResolver.openInputStream(source.uri) ?: throw IOException("no file") }) { p ->
                        transfer = words to p
                    }
                }
            } catch (e: LinagerError) {
                failed = if (e is LinagerError.Exists) L("srv.files.uploadExists", source.name) else errorText(e)
            }
        }
        transfer = null
        done()
        say(failed ?: L("srv.files.uploaded", uris.size))
    }
}

@Composable
fun Crumbs(folder: String, go: (String) -> Unit, modifier: Modifier = Modifier) {
    val scroll = rememberScrollState()
    LaunchedEffect(folder, scroll.maxValue) { scroll.scrollTo(scroll.maxValue) }
    Row(modifier.horizontalScroll(scroll).padding(horizontal = 14.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        val chain = FilePath.chain(folder)
        Crumb("/", "disk", chain.isEmpty()) { go("/") }
        chain.forEachIndexed { i, p ->
            Icon("right", 12, theme.mute)
            Crumb(FilePath.name(p), null, i == chain.lastIndex) { go(p) }
        }
    }
}

@Composable
private fun Crumb(label: String, icon: String?, current: Boolean, go: () -> Unit) {
    Row(
        Modifier.height(32.dp).background(if (current) theme.accentSoft else theme.chip, Capsule).press(Capsule, enabled = !current, onClick = go).padding(horizontal = 11.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp),
    ) {
        val color = if (current) theme.accentT else theme.chipFg
        if (icon != null) Icon(icon, 16, color)
        Txt(label, 14f, color, weight = if (current) FontWeight.Medium else FontWeight.Normal, lines = 1)
    }
}

@Composable
fun FilesPage(ui: ServerUi) {
    val context = LocalContext.current
    val lock = LocalLock.current?.first
    val last = "srv.files.last.${ui.id}"
    var folder by remember { mutableStateOf(ui.state.recall(last, "/")) }
    var sort by remember { mutableStateOf(FileSort.entries.firstOrNull { it.name == ui.state.recall("srv.files.sort", "NAME") } ?: FileSort.NAME) }
    var hidden by remember { mutableStateOf(ui.state.recall("srv.files.hidden", "0") == "1") }
    var query by remember { mutableStateOf("") }
    var sheet by remember { mutableStateOf<FileSheet?>(null) }
    // a folder has a load of its own: the list of the one before is not shown under the name of the next
    val load = remember(folder) { Load<FileList>() }
    key(folder) { refresh(load, 15) { ui.folder(folder) } }
    val list = load.data
    val entries = remember(list, sort, hidden, query) { list?.arranged(sort, hidden, query).orEmpty() }
    ui.selection.keep(list?.entries.orEmpty().map { it.name })

    fun go(path: String) {
        ui.selection.end()
        folder = path
        query = ""
        ui.state.keep(last, path)
    }
    fun reload() = ui.run { load.reload() }
    fun edit(path: String) {
        ui.state.editor = EditorDraft(ui.id, path)
    }
    fun open(path: String, share: Boolean) {
        if (ui.transfer != null) return
        ui.run(failed = { ui.transfer = null; ui.say(errorText(it)) }) {
            ui.transfer = L("srv.files.loading", FilePath.name(path)) to null
            val file = ui.fetch(context, path)
            ui.transfer = null
            if (!hand(context, file, share)) ui.say(L("droid.files.noApp"))
        }
    }
    // the pickers of the system: the application is not locked for going to one
    var uploadTo by remember { mutableStateOf("/") }
    val files = rememberLauncherForActivityResult(ActivityResultContracts.OpenMultipleDocuments()) {
        lock?.picked()
        ui.upload(context, it, uploadTo) { reload() }
    }
    val media = rememberLauncherForActivityResult(ActivityResultContracts.PickMultipleVisualMedia()) {
        lock?.picked()
        ui.upload(context, it, uploadTo) { reload() }
    }
    var saving by remember { mutableStateOf<String?>(null) }
    val save = rememberLauncherForActivityResult(ActivityResultContracts.CreateDocument("application/octet-stream")) { target ->
        lock?.picked()
        val path = saving
        saving = null
        if (target != null && path != null) {
            val app = context.applicationContext
            ui.run(failed = { ui.transfer = null; ui.say(errorText(it)) }) {
                ui.transfer = L("srv.files.loading", FilePath.name(path)) to null
                val file = ui.fetch(app, path)
                val written = withContext(Dispatchers.IO) {
                    runCatching { app.contentResolver.openOutputStream(target, "wt")!!.use { out -> file.inputStream().use { it.copyTo(out) } } }.isSuccess
                }
                file.parentFile?.deleteRecursively()
                ui.transfer = null
                ui.say(L(if (written) "droid.files.saved" else "srv.files.failed"))
            }
        }
    }

    fun addMenu() = ui.popups.menu(
        listOf(
            MenuItem("filenew", L("srv.files.newFile")) { sheet = FileSheet.NewFile },
            MenuItem("foldernew", L("srv.files.newFolder")) { sheet = FileSheet.NewFolder },
            MenuItem("upload", L("srv.files.uploadFiles"), gap = true) { uploadTo = folder; lock?.pick(); files.launch(arrayOf("*/*")) },
            MenuItem("download", L("srv.files.uploadPhotos")) {
                uploadTo = folder
                lock?.pick()
                media.launch(PickVisualMediaRequest(ActivityResultContracts.PickVisualMedia.ImageAndVideo))
            },
        ),
    )
    fun moreMenu() {
        fun order(icon: String, key: String, value: FileSort) = MenuItem(icon, L(key), checked = sort == value) {
            sort = value
            ui.state.keep("srv.files.sort", value.name)
        }
        ui.popups.menu(
            listOf(
                order("lines", "srv.files.sort.name", FileSort.NAME), order("clock", "srv.files.sort.date", FileSort.DATE), order("disk", "srv.files.sort.size", FileSort.SIZE),
                MenuItem("eye", L("srv.files.hidden"), checked = hidden, gap = true) { hidden = !hidden; ui.state.keep("srv.files.hidden", if (hidden) "1" else "0") },
                MenuItem("star", L("srv.files.places")) { ui.popups.menu((if (isMac(ui.card.os)) MAC_PLACES else PLACES).map { (path, icon) -> MenuItem(icon, path) { go(path) } }) },
                MenuItem("copy", L("srv.files.copyPath")) { copyText(context, folder); ui.say(L("srv.files.copied")) },
                MenuItem("rotate", L("dash.menu.refresh")) { reload() },
            ),
        )
    }

    fun transfer(entry: FileEntry, from: String, to: String, move: Boolean, mode: String) {
        ui.run {
            try {
                ui.act("POST", if (move) "files/move" else "files/copy", json(TransferBody(FilePath.child(from, entry.name), to, mode, mode == "overwrite")), 600)
                load.reload()
                ui.say(L(if (move) "srv.files.moved" else "srv.files.copiedTo", to))
            } catch (e: LinagerError.Exists) {
                ui.popups.menu(
                    listOf(
                        MenuItem("copy", L("srv.files.clash.keep")) { transfer(entry, from, to, move, "keep") },
                        MenuItem("alert", L("srv.files.clash.replace"), destructive = true) { transfer(entry, from, to, move, "overwrite") },
                        MenuItem("x", L("common.cancel")) {},
                    ),
                    PopAnchor.CENTER, L("srv.files.clash.title", entry.name),
                )
            }
        }
    }

    // packing and unpacking: one at a time, with the progress where the uploads show theirs; `taken` is asked when a name is there
    fun zip(words: String, action: String, body: String, said: (ArchiveResult) -> String, taken: () -> Unit) {
        if (ui.transfer != null) return
        ui.transfer = words to 0f
        ui.archiving = ui.run {
            var clash = false
            try {
                val result = ui.model.page { it.archive(ui.id, action, body) { part -> ui.transfer = words to part } }
                ui.say(said(result) + if (result.skipped > 0) " · " + L("srv.files.zip.skipped", result.skipped) else "")
            } catch (e: LinagerError.Exists) {
                clash = true
            } catch (e: LinagerError) {
                ui.say(errorText(e))
            } catch (e: CancellationException) {
                ui.say(L("srv.files.zip.cancelled"))
                throw e
            } finally {
                ui.transfer = null
                ui.archiving = null
                reload()
            }
            if (clash) taken()
        }
    }

    fun compress(from: String, entries: List<FileEntry>, name: String) = zip(
        L("srv.files.zip.packing", name), "compress", json(CompressBody(from, entries.map { it.name }, name)),
        { L("srv.files.zip.packed", it.name ?: name) }, { ui.say(L("srv.files.zip.exists")) },
    )

    fun extract(from: String, entry: FileEntry, into: String, mode: String) {
        zip(
            L("srv.files.zip.unpacking", entry.name), "extract", json(ExtractBody(FilePath.child(from, entry.name), into, mode, mode == "replace")),
            { r -> r.name?.let { L("srv.files.zip.unpackedTo", it) } ?: L("srv.files.zip.unpacked", entry.name) },
        ) {
            // something of the archive is already in the folder: nothing was written yet
            ui.popups.menu(
                listOf(
                    MenuItem("arrowr", L("srv.files.zip.clash.skip")) { extract(from, entry, into, "skip") },
                    MenuItem("copy", L("srv.files.clash.keep")) { extract(from, entry, into, "keep") },
                    MenuItem("alert", L("srv.files.clash.replace"), destructive = true) { extract(from, entry, into, "replace") },
                    MenuItem("x", L("common.cancel")) {},
                ),
                PopAnchor.CENTER, L("srv.files.zip.clash.title"),
            )
        }
    }

    Box(Modifier.fillMaxSize()) {
        Column {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Crumbs(folder, ::go, Modifier.weight(1f))
                IconButton("plus") { addMenu() }
                IconButton("more") { moreMenu() }
            }
            InlineSearch(query, L("srv.files.search")) { query = it }
            SectionList(load) {
                if (entries.isEmpty()) item { Column { EmptyNote(if (query.isEmpty()) "folder" else "search", L(if (query.isEmpty()) "srv.files.empty" else "ui.noResults")) } }
                items(entries, key = { it.name }) { e ->
                    SwipeRow(e.name, ui.selection, multi = true, icon = "check") {
                        val path = FilePath.child(folder, e.name)
                        ManageRecord(
                            e.name, meta(e),
                            onClick = { if (e.isFolder) go(path) else if (e.isEditable) edit(path) else open(path, false) },
                            lead = { Box(Modifier.width(28.dp), contentAlignment = Alignment.Center) { Icon(fileIcon(e), 22, if (e.isFolder) theme.accentT else theme.mute) } },
                        ) { if (e.isFolder) Icon("right", 16, theme.mute) }
                    }
                }
                if (entries.isNotEmpty()) item {
                    val skipped = if (hidden) 0 else list?.entries.orEmpty().count { it.name.startsWith(".") }
                    PageNote(if (skipped > 0) L("srv.files.countHidden", entries.size, skipped) else L("srv.files.count", entries.size))
                }
            }
        }

        val moving = ui.transfer
        if (!ui.selection.on && moving != null) {
            Row(
                Modifier.align(Alignment.BottomCenter).navigationBarsPadding().padding(start = 20.dp, end = 20.dp, bottom = (20 + dockLift(ui)).dp)
                    .shadow(14.dp, Capsule).background(theme.pop, Capsule).border(1.dp, theme.line, Capsule).padding(horizontal = 18.dp, vertical = 13.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                val part = moving.second
                if (part != null) Txt("${(part * 100).toInt()}%", 13f, theme.accentT, weight = FontWeight.Medium, lines = 1) else Txt("…", 16f, theme.accentT, weight = FontWeight.Bold)
                Txt(moving.first, 14f, theme.fg, Modifier.weight(1f, fill = false), lines = 1)
                if (ui.archiving != null) IconButton("x") { ui.archiving?.cancel() }
            }
        }

        fun picked(ids: List<String>) = entries.filter { it.name in ids }
        fun one(ids: List<String>, run: (FileEntry) -> Unit) {
            val e = picked(ids).firstOrNull() ?: return
            ui.selection.end()
            run(e)
        }
        fun many(ids: List<String>, run: (List<FileEntry>) -> Unit) {
            val found = picked(ids)
            if (found.isEmpty()) return
            ui.selection.end()
            run(found)
        }
        // "Extract" is there only for one zip archive; it opens a menu of its own: here, or into a folder
        val archive = picked(ui.selection.ids.toList()).singleOrNull()?.takeIf { it.type == "file" && Zip.isArchive(it.name) }
        val zipActions = listOfNotNull(
            PanelAction("box", L("srv.files.zip.compress")) { ids ->
                many(ids) { found ->
                    val packed = found.filter { it.type == "file" || it.type == "dir" }
                    if (packed.isNotEmpty()) {
                        val offered = Zip.offered(packed.map { it.name to it.isFolder }, folder, list?.entries.orEmpty().map { it.name })
                        sheet = FileSheet.NewZip(folder, packed, offered)
                    }
                }
            },
            archive?.let {
                PanelAction("folder", L("srv.files.zip.extract"), single = true) { ids ->
                    one(ids) { entry ->
                        val from = folder
                        ui.popups.menu(
                            listOf(
                                MenuItem("folder", L("srv.files.zip.here")) { extract(from, entry, "here", "fail") },
                                MenuItem("foldernew", L("srv.files.zip.to", Zip.folderOf(entry.name))) { extract(from, entry, "folder", "fail") },
                            ),
                            PopAnchor.CENTER, entry.name,
                        )
                    }
                }
            },
        )
        ActionPanel(
            ui.selection, ui.popups,
            listOf(
                PanelAction("pencil", L("srv.files.rename"), single = true) { ids -> one(ids) { sheet = FileSheet.Rename(it) } },
                PanelAction("arrowr", L("srv.files.moveTo")) { ids -> many(ids) { sheet = FileSheet.Pick(folder, it, true) } },
                PanelAction("trash", L("srv.files.delete"), true) { ids ->
                    many(ids) { gone ->
                        val from = folder
                        val title = if (gone.size == 1) L(if (gone[0].isFolder) "srv.files.deleteFolder.title" else "srv.files.delete.title", gone[0].name)
                        else L("srv.files.deleteMany.title", gone.size)
                        ui.popups.ask(title, L(if (gone.any { it.isFolder }) "srv.files.deleteFolder.text" else "srv.files.delete.text"), L("srv.files.delete")) {
                            ui.run {
                                for (e in gone) {
                                    try {
                                        ui.act("POST", "files/delete", json(DeleteBody(FilePath.child(from, e.name))), 600)
                                    } catch (error: LinagerError) {
                                        ui.say(errorText(error))
                                    }
                                }
                                load.reload()
                            }
                        }
                    }
                },
            ),
            listOf(
                PanelAction("copy", L("srv.files.copyTo")) { ids -> many(ids) { sheet = FileSheet.Pick(folder, it, false) } },
            ) + zipActions + listOf(
                PanelAction("lock", L("srv.files.permissions"), single = true) { ids -> one(ids) { sheet = FileSheet.Permissions(FilePath.child(folder, it.name)) } },
                PanelAction("pencil", L("srv.files.edit"), single = true) { ids -> one(ids) { if (it.isEditable) edit(FilePath.child(folder, it.name)) else ui.say(L("srv.edit.notText")) } },
                PanelAction("share", L("srv.files.share"), single = true) { ids -> one(ids) { if (!it.isFolder) open(FilePath.child(folder, it.name), true) } },
                PanelAction("download", L("droid.files.save"), single = true) { ids ->
                    one(ids) {
                        if (!it.isFolder) {
                            saving = FilePath.child(folder, it.name)
                            lock?.pick()
                            save.launch(it.name)
                        }
                    }
                },
                PanelAction("copy", L("srv.files.copyPath")) { ids ->
                    many(ids) { found ->
                        copyText(context, found.joinToString("\n") { FilePath.child(folder, it.name) })
                        ui.say(L("srv.files.copied"))
                    }
                },
            ),
            lift = dockLift(ui),
        )
    }

    val close = { sheet = null }
    when (val open = sheet) {
        null -> {}
        FileSheet.NewFile -> NameSheetOf(L("srv.files.newFile"), "", L("srv.files.create"), close) { name ->
            val path = FilePath.child(folder, name)
            ui.run {
                ui.act("POST", "files/create", json(PathBody(path)))
                load.reload()
                edit(path)
            }
        }
        FileSheet.NewFolder -> NameSheetOf(L("srv.files.newFolder"), "", L("srv.files.create"), close) { name ->
            val path = FilePath.child(folder, name)
            ui.run {
                ui.act("POST", "files/mkdir", json(PathBody(path)))
                load.reload()
            }
        }
        is FileSheet.Rename -> NameSheetOf(L("srv.files.rename.title", open.entry.name), open.entry.name, L("srv.files.rename"), close) { name ->
            if (name != open.entry.name) {
                val path = FilePath.child(folder, open.entry.name)
                ui.run {
                    ui.act("POST", "files/rename", json(RenameBody(path, name)))
                    load.reload()
                }
            }
        }
        is FileSheet.NewZip -> NameSheetOf(L("srv.files.zip.compress"), open.offered, L("srv.files.zip.pack"), close) { name ->
            compress(open.folder, open.entries, Zip.withExtension(name))
        }
        is FileSheet.Permissions -> PermissionsSheet(ui, open.path, close) { reload() }
        is FileSheet.Pick -> FolderPickerSheet(
            ui, if (open.entries.size == 1) open.entries[0].name else L("srv.files.nItems", open.entries.size), open.move, open.folder, close,
        ) { to -> open.entries.forEach { transfer(it, open.folder, to, open.move, "fail") } }
    }
    ui.state.editor?.takeIf { it.serverId == ui.id }?.let { draft -> key(draft) { EditorSheet(ui, draft) { reload() } } }
}
