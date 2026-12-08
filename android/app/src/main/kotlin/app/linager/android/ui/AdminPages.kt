package app.linager.android.ui

import app.linager.android.core.KeyExchange
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectDragGestures
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.zIndex
import app.linager.android.core.*
import kotlin.math.roundToInt
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

// "Snippets", "Devices" and the "Journal" of the server (ios/App/Admin: SnippetsPage, DevicesPage, JournalPage).

// snippets

@Composable
fun AdminSnippetsPage(state: ShellState) {
    val model = state.admin.snippets
    val scope = LocalAppScope.current
    val context = LocalContext.current
    val selection = remember { Selection() }
    val popups = remember { Popups() }
    // null: no sheet; a snippet with no id yet is a new one
    var edit by remember { mutableStateOf<Snippet?>(null) }
    LaunchedEffect(model) { model.load() }
    DisposableEffect(model) { onDispose { model.ordering = false } }
    selection.keep(model.items.map { it.id.toString() })
    fun picked(ids: List<String>) = model.items.filter { it.id.toString() in ids }
    fun delete(list: List<Snippet>) {
        popups.ask(L(if (list.size > 1) "snip.delete.many" else "snip.delete.title", list.size), L("snip.delete.text"), L("common.delete")) {
            scope.launch {
                state.say(if (model.delete(list.map { it.id })) L("snip.deleted") else model.error?.let(::problemText).orEmpty())
            }
        }
    }

    AdminScroll(overlay = {
        ActionPanel(
            selection, popups,
            main = listOf(
                PanelAction("pencil", L("snip.edit.short"), single = true) { ids ->
                    selection.end()
                    edit = picked(ids).firstOrNull()
                },
                PanelAction("copy", L("common.copy")) { ids ->
                    copyText(context, picked(ids).joinToString("\n") { it.command })
                    selection.end()
                    state.say(L("common.copied"))
                },
                PanelAction("trash", L("common.delete"), destructive = true) { ids ->
                    val list = picked(ids)
                    selection.end()
                    if (list.isNotEmpty()) delete(list)
                },
            ),
        )
    }) {
        TopActions {
            PageButton(L("snip.add"), "plus", primary = true) { edit = Snippet(0) }
            if (model.items.size > 1) {
                PageButton(if (model.ordering) "" else L("snip.order"), if (model.ordering) "check" else null, fixed = true) {
                    selection.end()
                    model.ordering = !model.ordering
                }
            }
        }
        PageNote(L("snip.hint"))
        ErrorLine(model.error)
        when {
            model.items.isEmpty() && !model.loaded -> Txt("…", 28f, theme.mute, Modifier.padding(top = 60.dp, start = 20.dp))
            model.items.isEmpty() -> Nothing(L("snip.empty"))
            model.ordering -> {
                PageNote(L("snip.order.hint"))
                ReorderRows(model.items, { it.id }, { from, to -> scope.launch { model.move(from, to) } }) { SnippetRow(it) }
            }
            else -> model.items.forEach { s ->
                key(s.id) { SwipeRow(s.id.toString(), selection, multi = true) { SnippetRow(s) { edit = s } } }
            }
        }
    }
    edit?.let { s ->
        key(s.id) {
            SnippetSheet(state, s, { edit = null }) {
                edit = null
                delete(listOf(s))
            }
        }
    }
    popups.Layer()
}

@Composable
private fun SnippetRow(s: Snippet, open: (() -> Unit)? = null) {
    ManageRecord(s.name, s.command.replace("\n", " "), onClick = open, lead = { RecordSign("code") })
}

@Composable
private fun SnippetSheet(state: ShellState, snippet: Snippet, close: () -> Unit, delete: () -> Unit) {
    val model = state.admin.snippets
    val scope = LocalAppScope.current
    val existing = snippet.id > 0
    var name by remember { mutableStateOf(snippet.name) }
    var command by remember { mutableStateOf(snippet.command) }
    var problem by remember { mutableStateOf<String?>(null) }
    SheetFrame(L(if (existing) "snip.edit" else "snip.new"), close, large = true, footer = {
        if (existing) ShortButton("", "trash", danger = true, fixed = true, onClick = delete)
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("common.save"), primary = true, busy = model.working) {
            val n = name.trim()
            val c = command.trim()
            problem = if (n.isEmpty()) L("snip.err.name") else if (c.isEmpty()) L("snip.err.command") else null
            if (problem == null) scope.launch {
                if (model.save(snippet.id.takeIf { existing }, n, c)) {
                    state.say(L("snip.saved"))
                    close()
                } else problem = model.error?.let(::problemText)
            }
        }
    }) {
        Field(L("snip.name"), name, { name = it }, first = !existing)
        Field(L("snip.command"), command, { command = it }, mono = true, lines = 4, prompt = "sudo systemctl restart nginx")
        InlineError(problem)
    }
}

/** Rows that are put in order by dragging the handle at their right. */
@Composable
fun <T> ReorderRows(items: List<T>, id: (T) -> Any, move: (Int, Int) -> Unit, row: @Composable (T) -> Unit) {
    var dragged by remember { mutableStateOf<Any?>(null) }
    var offset by remember { mutableFloatStateOf(0f) }
    var height by remember { mutableIntStateOf(0) }
    val current by rememberUpdatedState(items)
    val moved by rememberUpdatedState(move)
    val from = items.indexOfFirst { id(it) == dragged }
    val to = if (from < 0) -1 else Reorder.target(from, offset, height.toFloat(), items.size)
    items.forEachIndexed { index, item ->
        val mine = id(item)
        key(mine) {
            val isDragged = mine == dragged
            // the rows between the place and the aim step aside
            val aside = when {
                isDragged -> offset.roundToInt()
                from < 0 -> 0
                index in (from + 1)..to -> -height
                index in to until from -> height
                else -> 0
            }
            Row(
                Modifier.fillMaxWidth().zIndex(if (isDragged) 1f else 0f).offset { IntOffset(0, aside) }.onSizeChanged { height = it.height }
                    .then(if (isDragged) Modifier.shadow(10.dp, rounded(14)).background(theme.pop, rounded(14)) else Modifier),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(Modifier.weight(1f)) { row(item) }
                Box(
                    Modifier.padding(end = 8.dp).size(48.dp).semantics { contentDescription = L("snip.order") }.pointerInput(mine) {
                        detectDragGestures(
                            onDragStart = {
                                dragged = mine
                                offset = 0f
                            },
                            onDragEnd = {
                                val start = current.indexOfFirst { id(it) == mine }
                                val aim = Reorder.target(start, offset, height.toFloat(), current.size)
                                dragged = null
                                offset = 0f
                                if (start >= 0 && aim != start) moved(start, aim)
                            },
                            onDragCancel = {
                                dragged = null
                                offset = 0f
                            },
                        ) { change, amount ->
                            offset += amount.y
                            change.consume()
                        }
                    },
                    contentAlignment = Alignment.Center,
                ) { Icon("menu", 20, theme.mute) }
            }
        }
    }
}

// devices

private fun platformName(platform: String) = L("dev.platform." + (if (platform in listOf("ios", "android", "windows", "macos", "linux")) platform else "other"))

@Composable
fun AdminDevicesPage(state: ShellState) {
    val model = state.admin.devices
    val scope = LocalAppScope.current
    val selection = remember { Selection() }
    val popups = remember { Popups() }
    var device by remember { mutableStateOf<Long?>(null) }
    var enabling by remember { mutableStateOf(false) }
    // the page asks by itself while it is looked at: a request may come at any moment
    LaunchedEffect(model) {
        model.load()
        while (true) {
            delay(10_000)
            model.load(quiet = true)
        }
    }
    val now = model.state
    selection.keep(now?.others?.map { it.id.toString() }.orEmpty())
    fun run(done: String, block: suspend () -> Boolean) {
        scope.launch { state.say(if (block()) done else model.error?.let(::problemText).orEmpty()) }
    }
    fun picked(ids: List<String>) = ids.mapNotNull { id -> id.toLongOrNull()?.let(model::device) }

    AdminScroll(overlay = {
        ActionPanel(
            selection, popups,
            main = listOf(
                PanelAction("check", L("dev.approve")) { ids ->
                    val list = picked(ids).filter { it.status != "approved" }
                    selection.end()
                    if (list.isEmpty()) state.say(L("dev.none.approve")) else run(L("dev.toast.approvedMany", list.size)) { model.approve(list.map { it.id }) }
                },
                PanelAction("x", L("dev.deny")) { ids ->
                    val list = picked(ids)
                    selection.end()
                    // the phone in the hand cannot refuse itself
                    if (list.any { it.current }) state.say(L("dev.err.self")) else run(L("dev.toast.deniedMany", list.size)) { model.deny(list.map { it.id }) }
                },
                PanelAction("trash", L("common.delete"), destructive = true) { ids ->
                    val list = picked(ids)
                    selection.end()
                    if (list.isEmpty()) return@PanelAction
                    popups.ask(
                        L(if (list.size > 1) "dev.delete.many" else "dev.delete.title", list.size),
                        L(if (list.any { it.current }) "dev.delete.self" else "dev.delete.textMany"), L("common.delete"),
                    ) { run(L("dev.toast.removedMany", list.size)) { model.remove(list.map { it.id }) } }
                },
            ),
            more = listOf(PanelAction("pencil", L("dev.name.short"), single = true) { ids ->
                selection.end()
                device = picked(ids).firstOrNull()?.id
            }),
        )
    }) {
        if (now == null) {
            Waiting(model.loading, model.error, "dev.error.title", "dev.error.text") { scope.launch { model.load() } }
            return@AdminScroll
        }
        fun toggle() {
            if (now.enabled) popups.ask(L("dev.gate.offTitle"), L("dev.gate.offText"), L("dev.gate.turnOff")) { run(L("dev.toast.gateOff")) { model.setGate(false) } }
            else if (!now.canEnable) model.error = Problem.Words("dev.cannotEnable")
            else enabling = true
        }
        InfoCard("phone", L("dev.gate"), L(if (now.enabled) "dev.gate.on" else "dev.gate.off"), trailing = { Box(Modifier.press(Capsule, onClick = ::toggle)) { PillSwitch(now.enabled) } })
        ErrorLine(model.error)
        if (now.waiting.isNotEmpty()) {
            SectionCaption(L("dev.waiting", now.waiting.size))
            now.waiting.forEach { d ->
                key(d.id) {
                    DeviceRecord(d, waiting = true) { device = d.id }
                    Row(Modifier.padding(horizontal = 20.dp, vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        val title = d.title(platformName(d.platform))
                        ShortButton(L("dev.approve"), "check", primary = true) { run(L("dev.toast.approved", title)) { model.approve(listOf(d.id)) } }
                        ShortButton(L("dev.deny")) { run(L("dev.toast.denied", title)) { model.deny(listOf(d.id)) } }
                    }
                }
            }
        }
        SectionCaption(L("dev.all", now.others.size))
        if (now.others.isEmpty()) Nothing(L("dev.empty"))
        now.others.forEach { d -> key(d.id) { SwipeRow(d.id.toString(), selection, multi = true) { DeviceRecord(d) { device = d.id } } } }
        PageNote(L("dev.hint"))
        PageNote(L("dev.recovery"))
        SelectionContainer {
            Txt("linager server devices list\nlinager server devices approve <id>\nlinager server devices off", 12.5f, theme.fg2, Modifier.padding(horizontal = 20.dp), mono = true)
        }
        FootNote(L("dev.foot"))
    }
    device?.let { id ->
        val d = model.device(id)
        if (d != null) key(id) { DeviceSheet(state, d, popups) { device = null } }
    }
    if (enabling) EnableGateSheet(state) { enabling = false }
    popups.Layer()
}

@Composable
private fun DeviceRecord(d: DeviceRow, waiting: Boolean = false, open: () -> Unit) {
    val second = listOf(if (d.current) L("dev.thisOne") else "", d.user, d.osVersion, seenText(d.lastSeen)).filter { it.isNotEmpty() }.joinToString(" · ")
    ManageRecord(
        d.title(platformName(d.platform)), second, if (waiting) d.lastIp else null, onClick = open, off = d.isDenied,
        lead = { Avatar(icon = if (d.isMobile) "phone" else "laptop", off = d.isDenied, tint = if (waiting) theme.warnT else null) },
    ) { if (d.isDenied) TextBadge(L("dev.status.denied"), BadgeTone.BAD) }
}

@Composable
private fun DeviceSheet(state: ShellState, d: DeviceRow, popups: Popups, close: () -> Unit) {
    val model = state.admin.devices
    val scope = LocalAppScope.current
    var name by remember { mutableStateOf(d.label) }
    var problem by remember { mutableStateOf<String?>(null) }
    val title = d.title(platformName(d.platform))
    fun act(done: String?, block: suspend () -> Boolean) {
        scope.launch {
            if (block()) {
                if (done != null) state.say(done)
                close()
            } else problem = model.error?.let(::problemText)
        }
    }
    SheetFrame(title, close, listOf(d.model, d.user).filter { it.isNotEmpty() }.joinToString(" · "), large = true, footer = {
        ShortButton("", "trash", danger = true, fixed = true) {
            close()
            popups.ask(L("dev.delete.title"), L(if (d.current) "dev.delete.self" else "dev.delete.text", title), L("common.delete")) {
                scope.launch { state.say(if (model.remove(listOf(d.id))) L("dev.toast.removed", title) else model.error?.let(::problemText).orEmpty()) }
            }
        }
        if (d.isPending) {
            ShortButton(L("dev.deny")) { act(null) { model.deny(listOf(d.id)) } }
            ShortButton(L("dev.approve"), primary = true) { act(null) { model.approve(listOf(d.id)) } }
        } else {
            if (d.isDenied) ShortButton(L("dev.approve")) { act(null) { model.approve(listOf(d.id)) } }
            ShortButton(L("common.save"), primary = true, busy = model.working) { act(L("dev.toast.named")) { model.rename(d.id, name.trim()) } }
        }
    }) {
        FactRow(L("dev.f.status"), L("dev.status.${if (d.isPending) "pending" else d.status}"), color = if (d.isDenied) theme.critT else if (d.isPending) theme.warnT else theme.okT)
        FactRow(L("dev.f.user"), d.user)
        FactRow(L("dev.f.app"), d.versions.ifEmpty { "—" })
        FactRow(L("dev.f.platform"), platformName(d.platform))
        FactRow(L("dev.f.ip"), d.lastIp.ifEmpty { "—" }, mono = true)
        FactRow(L("dev.f.seen"), seenText(d.lastSeen))
        if (d.kex.isNotEmpty()) {
            val hybrid = KeyExchange.isHybrid(d.kex)
            FactRow(L("dev.f.link"), if (hybrid) L("kex.hybrid") else L("kex.classic", KeyExchange.name(d.kex)), color = if (hybrid) theme.fg else theme.warnT)
        }
        if (d.current) NoteBlock(L("dev.thisNote"))
        Field(L("dev.name"), name, { name = it }, prompt = d.model)
        InlineError(problem)
    }
}

@Composable
private fun EnableGateSheet(state: ShellState, close: () -> Unit) {
    val model = state.admin.devices
    val scope = LocalAppScope.current
    var cut by remember { mutableStateOf(false) }
    var problem by remember { mutableStateOf<String?>(null) }
    SheetFrame(L("dev.enable.title"), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("dev.enable.do"), primary = true, busy = model.working) {
            scope.launch {
                if (model.setGate(true, keepSessions = !cut)) {
                    state.say(L(if (cut) "dev.toast.gateOnCut" else "dev.toast.gateOn"))
                    close()
                } else problem = model.error?.let(::problemText)
            }
        }
    }) {
        Txt(L("dev.enable.text"), 14.5f, theme.fg, Modifier.padding(start = 20.dp, end = 20.dp, bottom = 12.dp))
        ChoiceCard(L("dev.enable.keep"), L("dev.enable.keep.hint"), !cut) { cut = false }
        ChoiceCard(L("dev.enable.cut"), L("dev.enable.cut.hint"), cut) { cut = true }
        InlineError(problem)
    }
}

// the journal

private fun actionName(action: String): String {
    val key = "audit.action.$action"
    return L(key).takeIf { it != key } ?: action
}

private fun resultName(result: String) = L("audit.result." + if (result == "ok" || result == "failed") result else "denied")

@Composable
fun AdminJournalPage(state: ShellState) {
    val model = state.admin.journal
    val scope = LocalAppScope.current
    var filters by remember { mutableStateOf(false) }
    var record by remember { mutableStateOf<Long?>(null) }
    // a change of what is looked for waits for the typing to rest
    LaunchedEffect(model.query) {
        if (model.loaded) delay(400)
        model.load(reset = true)
    }
    // the first page follows what happens on the server
    LaunchedEffect(model) {
        while (true) {
            delay(15_000)
            if (model.pages == 1 && !model.loading) model.load(reset = true)
        }
    }
    AdminScroll {
        InlineSearch(model.search, L("audit.search")) { model.search = it }
        Row(Modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            listOf("" to "audit.all", "ok" to "audit.result.ok", "failed" to "audit.result.failed").forEach { (value, name) ->
                Chip(L(name), model.result == value) { model.result = value }
            }
            val group = JOURNAL_GROUPS.firstOrNull { it.first == model.group }?.second
            Chip(if (group != null) L("audit.group.$group") else L("audit.filters"), model.group.isNotEmpty() || model.actor.isNotEmpty(), icon = "sliders") { filters = true }
        }
        ErrorLine(model.error)
        if (model.items.isEmpty()) {
            if (model.loaded) Nothing(L("audit.empty")) else Txt("…", 28f, theme.mute, Modifier.padding(top = 60.dp, start = 20.dp))
        }
        model.items.forEach { r ->
            key(r.id) {
                ManageRecord(
                    actionName(r.action), listOf(logTime(r.ts), r.actor, r.targetName).filter { it.isNotEmpty() }.joinToString(" · "), onClick = { record = r.id },
                    lead = { Icon(if (r.result == "ok") "check" else if (r.result == "failed") "alert" else "shield", 18, theme.fg2) },
                ) { if (r.result != "ok") TextBadge(resultName(r.result), if (r.result == "failed") BadgeTone.BAD else BadgeTone.WARN) }
            }
        }
        if (model.next > 0) {
            Row(Modifier.padding(horizontal = 20.dp, vertical = 10.dp)) { ShortButton(L("audit.more"), busy = model.loading) { scope.launch { model.load(reset = false) } } }
        }
    }
    if (filters) {
        SheetFrame(L("audit.filters"), { filters = false }, large = true, footer = {
            ShortButton(L("audit.reset")) {
                model.group = ""
                model.actor = ""
            }
            ShortButton(L("common.done"), "check", primary = true) { filters = false }
        }) {
            Field(L("audit.actor"), model.actor, { model.actor = it }, prompt = L("audit.actorPrompt"))
            SectionCaption(L("audit.group"))
            ChoiceCard(L("audit.all"), on = model.group.isEmpty()) { model.group = "" }
            JOURNAL_GROUPS.forEach { (value, name) -> ChoiceCard(L("audit.group.$name"), on = model.group == value) { model.group = value } }
        }
    }
    record?.let { id ->
        val r = model.record(id) ?: return@let
        val close = { record = null }
        SheetFrame(actionName(r.action), close, large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
            FactRow(L("audit.time"), stamp(r.ts))
            FactRow(L("audit.actor"), r.actor.ifEmpty { "—" })
            FactRow(L("audit.target"), r.targetName.ifEmpty { "—" })
            FactRow(L("audit.result"), resultName(r.result))
            FactRow(L("audit.ip"), r.clientIp.ifEmpty { "—" }, mono = true)
            if (r.remoteAddr.isNotEmpty() && r.remoteAddr != r.clientIp) FactRow(L("audit.remote"), r.remoteAddr, mono = true)
            FactRow(L("audit.code"), r.action, mono = true)
            if (r.detailsText.isNotEmpty()) {
                SelectionContainer {
                    Txt(r.detailsText, 12.5f, theme.fg2, Modifier.padding(horizontal = 20.dp, vertical = 8.dp).fillMaxWidth().background(theme.chip, rounded(12)).padding(12.dp), mono = true)
                }
            }
        }
    }
}
