package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.input.OutputTransformation
import androidx.compose.foundation.text.input.TextFieldState
import androidx.compose.foundation.text.input.rememberTextFieldState
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.linager.android.core.*

// The sheets of the files (ios/App/Server/FileSheets.swift): a name, the editor, the permissions, the folder to move into.

@Composable
fun NameSheetOf(title: String, start: String, button: String, close: () -> Unit, run: (String) -> Unit) {
    var text by remember { mutableStateOf(start) }
    val name = text.trim()
    val valid = name.isNotEmpty() && '/' !in name && name != "." && name != ".."
    SheetFrame(title, close) {
        Field(L("srv.files.name"), text, { text = it }, mono = true, first = true)
        Box(Modifier.padding(horizontal = 20.dp, vertical = 8.dp)) {
            PrimaryButton(button, enabled = valid) {
                close()
                run(name)
            }
        }
    }
}

@Composable
fun EditorSheet(ui: ServerUi, draft: EditorDraft, saved: () -> Unit) {
    var failure by remember { mutableStateOf<LinagerError?>(null) }
    var saving by remember { mutableStateOf(false) }
    var note by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableIntStateOf(0) }
    val keyboard = LocalSoftwareKeyboardController.current

    suspend fun read(): FileContent = ui.get("files/content?path=${queryValue(draft.path)}")
    LaunchedEffect(attempt) {
        if (draft.loaded) return@LaunchedEffect
        failure = null
        try {
            val file = read()
            draft.text = file.content
            draft.original = file.content
            draft.mtime = file.mtime
            draft.loaded = true
        } catch (e: LinagerError) {
            failure = e
        }
    }
    LaunchedEffect(note) {
        if (note != null) {
            kotlinx.coroutines.delay(2000)
            note = null
        }
    }
    fun save(over: Boolean) {
        if (saving) return
        saving = true
        val text = draft.text
        ui.run(failed = {
            saving = false
            if (it is LinagerError.FileChanged) {
                ui.popups.ask(L("srv.edit.conflict.title"), L("srv.edit.conflict.text"), L("srv.edit.overwrite")) { save(true) }
            } else note = errorText(it)
        }) {
            val version = if (over) read().mtime else draft.mtime
            draft.mtime = ui.send<FileSaved>("PUT", "files/content", json(SaveBody(draft.path, text, version))).mtime
            draft.original = text
            saving = false
            note = L("srv.edit.saved")
            saved()
        }
    }
    fun close() {
        if (draft.dirty) ui.popups.ask(L("srv.edit.discard.title"), L("srv.edit.discard.text"), L("srv.edit.discard")) { ui.state.editor = null }
        else ui.state.editor = null
    }
    SheetWindow(::close) {
        Column(Modifier.fillMaxSize().background(theme.bg).statusBarsPadding().navigationBarsPadding().imePadding()) {
            Row(Modifier.padding(horizontal = 8.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                IconButton("x", onClick = ::close)
                Column(Modifier.weight(1f)) {
                    Txt(FilePath.name(draft.path), 18f, theme.fg, weight = FontWeight.Bold, lines = 1)
                    Txt(FilePath.parent(draft.path), 12.5f, theme.mute, lines = 1)
                }
                val on = draft.dirty && !saving
                Box(
                    Modifier.height(36.dp).background(if (on) theme.accent else theme.chip, Capsule).press(Capsule, enabled = on) { save(false) }.padding(horizontal = 16.dp),
                    contentAlignment = Alignment.Center,
                ) { Txt(L("common.save"), 15.5f, if (on) theme.onAccent else theme.mute, weight = FontWeight.Medium, lines = 1) }
            }
            Box(Modifier.weight(1f).fillMaxWidth()) {
                val problem = failure
                if (draft.loaded) {
                    val state = rememberTextFieldState(draft.text)
                    LaunchedEffect(state) { snapshotFlow { state.text.toString() }.collect { draft.text = it } }
                    var wrap by remember { mutableStateOf(ui.state.recall("editor.wrap", "1") == "1") }
                    Column(Modifier.fillMaxSize()) {
                        CodeField(state, draft.path, wrap, Modifier.weight(1f).fillMaxWidth())
                        Row(Modifier.fillMaxWidth().background(theme.chip).padding(horizontal = 8.dp), verticalAlignment = Alignment.CenterVertically) {
                            IconButton("arrowr") {
                                state.edit {
                                    val at = selection.min
                                    replace(at, selection.max, "\t")
                                    selection = androidx.compose.ui.text.TextRange(at + 1)
                                }
                            }
                            Txt(L("srv.edit.lines", draft.text.count { it == '\n' } + 1), 12f, theme.mute, Modifier.weight(1f), align = TextAlign.Center, lines = 1)
                            Chip(L("srv.edit.wrap"), wrap) {
                                wrap = !wrap
                                ui.state.keep("editor.wrap", if (wrap) "1" else "0")
                            }
                            IconButton("down") { keyboard?.hide() }
                        }
                    }
                } else if (problem != null) {
                    Column {
                        val key = when (problem) {
                            LinagerError.NotText -> "srv.edit.notText"
                            LinagerError.TooLarge -> "srv.edit.tooLarge"
                            else -> "srv.files.failed"
                        }
                        EmptyNote("file", L(key), if (key == "srv.files.failed") errorText(problem) else null)
                        if (key == "srv.files.failed") Row(Modifier.padding(horizontal = 80.dp, vertical = 20.dp)) { ShortButton(L("common.retry")) { attempt++ } }
                    }
                } else Txt("…", 24f, theme.mute, Modifier.align(Alignment.Center))
                note?.let {
                    Box(Modifier.align(Alignment.BottomCenter).padding(bottom = 60.dp, start = 24.dp, end = 24.dp).background(theme.fg, Capsule).padding(horizontal = 16.dp, vertical = 10.dp)) {
                        Txt(it, 13.5f, theme.bg, align = TextAlign.Center)
                    }
                }
            }
        }
    }
}

/** The text of the editor: highlighted by the name of the file; long lines wrap or scroll sideways. */
@Composable
private fun CodeField(state: TextFieldState, path: String, wrap: Boolean, modifier: Modifier) {
    val language = remember(path) { Highlight.languageFor(path) }
    val comment = theme.mute
    val string = theme.okT
    val number = theme.warnT
    val keyword = theme.accentT
    val key = theme.critT
    val colored = remember(language, comment, string, number, keyword, key) {
        if (language == null) null else {
            var seen = ""
            var tokens = emptyList<Token>()
            OutputTransformation {
                val text = asCharSequence().toString()
                if (text != seen) {
                    seen = text
                    tokens = Highlight.tokens(text, language)
                }
                tokens.forEach {
                    val color = when (it.kind) {
                        TokenKind.COMMENT -> comment
                        TokenKind.STRING -> string
                        TokenKind.NUMBER -> number
                        TokenKind.KEYWORD -> keyword
                        TokenKind.KEY -> key
                    }
                    addStyle(SpanStyle(color = color), it.start, it.end)
                }
            }
        }
    }
    val side = rememberScrollState()
    BoxWithConstraints(modifier) {
        val full = maxWidth
        Box(Modifier.fillMaxSize().then(if (wrap) Modifier else Modifier.horizontalScroll(side))) {
            BasicTextField(
                state,
                Modifier.fillMaxHeight().then(if (wrap) Modifier.width(full) else Modifier.widthIn(min = full)).padding(horizontal = 14.dp),
                textStyle = TextStyle(color = theme.fg, fontSize = 13.sp, fontFamily = UbuntuMono), cursorBrush = SolidColor(theme.accent),
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.None, autoCorrectEnabled = false, keyboardType = KeyboardType.Text),
                scrollState = rememberScrollState(), outputTransformation = colored,
            )
        }
    }
}

@Composable
fun PermissionsSheet(ui: ServerUi, path: String, close: () -> Unit, done: () -> Unit) {
    var stat by remember { mutableStateOf<FileStat?>(null) }
    var failure by remember { mutableStateOf<LinagerError?>(null) }
    var mode by remember { mutableStateOf(FileMode()) }
    var octal by remember { mutableStateOf("") }
    var owner by remember { mutableStateOf("") }
    var group by remember { mutableStateOf("") }
    var recursive by remember { mutableStateOf(false) }
    var saving by remember { mutableStateOf(false) }
    var note by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableIntStateOf(0) }
    LaunchedEffect(attempt) {
        failure = null
        try {
            val s = ui.get<FileStat>("files/stat?path=${queryValue(path)}")
            mode = FileMode.of(s.mode) ?: FileMode()
            octal = mode.octal
            owner = s.owner
            group = s.group
            stat = s
        } catch (e: LinagerError) {
            failure = e
        }
    }
    fun set(next: FileMode) {
        mode = next
        octal = next.octal
    }
    val s = stat
    val folder = s?.isFolder == true
    val changedMode = s != null && FileMode.of(s.mode) != mode
    val changedOwner = s != null && (s.owner != owner || s.group != group)
    val can = s != null && !s.protected && (changedMode || changedOwner || (recursive && folder)) && !saving && owner.isNotBlank() && group.isNotBlank()
    fun apply() {
        if (saving) return
        saving = true
        note = null
        val all = recursive && folder
        ui.run(failed = { saving = false; note = errorText(it) }) {
            if (changedMode || all) ui.act("POST", "files/chmod", json(ChmodBody(path, mode.octal, all)), 600)
            if (changedOwner || all) ui.act("POST", "files/chown", json(ChownBody(path, owner.trim(), group.trim(), all)), 600)
            saving = false
            done()
            close()
        }
    }
    SheetFrame(L("srv.perm.title"), close, FilePath.name(path), large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.perm.apply"), primary = true, busy = saving, enabled = can) {
            if (mode.isDangerous && changedMode) ui.popups.ask(L("srv.perm.danger.title"), L("srv.perm.danger.text", mode.octal), L("srv.perm.apply")) { apply() }
            else apply()
        }
    }) {
        val problem = failure
        if (s == null) {
            PageStatus(problem) { attempt++ }
            return@SheetFrame
        }
        val open = !s.protected
        SheetFact(L("srv.perm.current"), s.modeStr, mono = true)
        if (s.protected) NoteBlock(L("srv.perm.protected"), NoteTone.WARN, "alert")
        BlockTitle(L("srv.perm.access"))
        Row(Modifier.padding(horizontal = 20.dp)) {
            Spacer(Modifier.weight(1.3f))
            listOf("srv.perm.read", "srv.perm.write", "srv.perm.exec").forEach { Txt(L(it), 12.5f, theme.mute, Modifier.weight(1f), weight = FontWeight.Medium, lines = 1, align = TextAlign.Center) }
        }
        listOf(2 to "srv.perm.owner", 1 to "srv.perm.group", 0 to "srv.perm.others").forEach { (who, name) ->
            Row(Modifier.padding(horizontal = 20.dp), verticalAlignment = Alignment.CenterVertically) {
                Txt(L(name), 15f, theme.fg, Modifier.weight(1.3f), lines = 1)
                listOf(4, 2, 1).forEach { what ->
                    Box(Modifier.weight(1f).height(42.dp).press(rounded(12), enabled = open) { set(mode.with(what, who, !mode.has(what, who))) }, contentAlignment = Alignment.Center) {
                        PillSwitch(mode.has(what, who))
                    }
                }
            }
        }
        BlockTitle(L("srv.perm.special"))
        listOf(FileMode.SETUID to "srv.perm.setuid", FileMode.SETGID to "srv.perm.setgid", FileMode.STICKY to "srv.perm.sticky").forEach { (bit, name) ->
            SwitchLine(L(name), mode.has(bit), enabled = open) { set(mode.with(bit, !mode.has(bit))) }
        }
        PageNote(L("srv.perm.specialHint"))
        BlockTitle(L("srv.perm.octal"))
        Field("", octal, { text ->
            if (!open) return@Field
            octal = text
            if (text.trim().length >= 3) FileMode.of(text)?.let { mode = it }
        }, prompt = "0644", mono = true, number = true)
        SheetFact(L("srv.perm.symbolic"), mode.symbolic, mono = true)
        BlockTitle(L("srv.perm.ownership"))
        Field(L("srv.perm.owner"), owner, { if (open) owner = it }, mono = true)
        Field(L("srv.perm.group"), group, { if (open) group = it }, mono = true)
        if (folder && open) {
            SwitchLine(L("srv.perm.recursive"), recursive) { recursive = !recursive }
            PageNote(L("srv.perm.recursiveHint"))
        }
        InlineError(note)
    }
}

@Composable
fun FolderPickerSheet(ui: ServerUi, subject: String, move: Boolean, start: String, close: () -> Unit, choose: (String) -> Unit) {
    var folder by remember { mutableStateOf(start) }
    val load = remember(folder) { Load<FileList>() }
    LaunchedEffect(load) {
        load.fetch = { ui.folder(folder) }
        load.reload()
    }
    SheetFrame(subject, close, L(if (move) "srv.pick.moveTo" else "srv.pick.copyTo"), large = true, scrolls = false, footer = {
        ShortButton(L(if (move) "srv.pick.moveHere" else "srv.pick.copyHere", if (folder == "/") "/" else FilePath.name(folder)), primary = true) {
            close()
            choose(folder)
        }
    }) {
        Crumbs(folder, { folder = it }, Modifier.fillMaxWidth().padding(bottom = 6.dp))
        val folders = load.data?.arranged(FileSort.NAME, hidden = false).orEmpty().filter { it.isFolder }
        SectionList(load) {
            if (folders.isEmpty()) item { Column { EmptyNote("folder", L("srv.pick.empty")) } }
            items(folders.size, key = { folders[it].name }) { i ->
                val e = folders[i]
                ManageRecord(e.name, onClick = { folder = FilePath.child(folder, e.name) }, lead = { Icon("folder", 20, theme.accentT) }) { Icon("right", 16, theme.mute) }
            }
        }
    }
}
