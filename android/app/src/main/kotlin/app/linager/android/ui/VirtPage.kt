package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlin.math.roundToInt

// Virtual machines of a hypervisor (ios/App/Server/VirtSection.swift): the machines by node, a swipe picks one for the panel of actions, a tap opens
// its sheet with the load, the facts and the actions, and the tree of its snapshots.

private sealed interface VirtSheet {
    data class Machine(val id: String, val tab: String) : VirtSheet
    data class NewSnapshot(val id: String) : VirtSheet
    data class Rollback(val id: String, val snapshot: VirtSnapshot) : VirtSheet
}

private fun stateText(m: VirtMachine) = when {
    m.isBusy -> L("virt.busy." + m.task?.action.orEmpty())
    m.state == "stopped" && m.isContainer -> L("virt.state.stoppedLxc")
    else -> L("virt.state." + m.state)
}

private val teal = Color(0xFF0E9AA7)

/** VM and LXC look alike and differ in colour only. */
@Composable
private fun KindBadge(m: VirtMachine) {
    Box(Modifier.width(38.dp).height(20.dp).background(if (m.isContainer) theme.accentSoft else teal.copy(alpha = 0.15f), rounded(5)), contentAlignment = Alignment.Center) {
        Txt(if (m.isContainer) "LXC" else L("virt.kind.vm"), 11.5f, if (m.isContainer) theme.accentT else teal, weight = FontWeight.Medium, lines = 1)
    }
}

private fun detailLine(m: VirtMachine) = when {
    m.state == "running" -> L("virt.row.load", m.cpu.roundToInt(), sizeText(m.mem), sizeText(m.maxMem))
    m.disk > 0 -> L("virt.row.size", sizeText(m.maxMem), sizeText(m.disk))
    else -> L("virt.row.memory", sizeText(m.maxMem))
}

@Composable
fun VirtPage(ui: ServerUi) {
    val context = LocalContext.current
    var busyNow by remember { mutableStateOf(false) }
    var hyperV by remember { mutableStateOf(false) }
    // more often while something is being done
    val load = loading(if (busyNow) 2 else if (hyperV) 10 else 5, busyNow) { ui.get<VirtList>("virt") }
    var filter by remember { mutableStateOf("all") }
    var sheet by remember { mutableStateOf<VirtSheet?>(null) }
    val told = remember { mutableSetOf<String>() }
    val list = load.data
    val machines = list?.machines.orEmpty()
    val busy = machines.filter { it.isBusy }
    SideEffect {
        busyNow = busy.isNotEmpty()
        hyperV = list?.isHyperV == true
    }
    // how a task failed is told once
    LaunchedEffect(machines) {
        machines.forEach { m ->
            val error = m.task?.error.orEmpty()
            if (error.isNotEmpty() && told.add("${m.id}:${m.task?.since}")) ui.say("${m.name}: $error")
        }
    }
    ui.selection.keep(machines.map { it.id })
    val online = ui.card.online

    fun send(m: VirtMachine, action: VirtAction, force: Boolean = false) = ui.run {
        try {
            ui.act("POST", "virt/machines/${pathPart(m.id)}/${action.wire}", json(VirtBody(m.kind, m.node, m.name, force = force)))
            ui.say("${L("virt.act." + action.wire)}: ${m.name}")
        } finally {
            load.reload()
        }
    }
    fun request(m: VirtMachine, action: VirtAction, force: Boolean = false) {
        if (!action.needsAsk) {
            send(m, action, force)
            return
        }
        ui.popups.ask(L("virt.ask.title", L("virt.act." + action.wire), m.name), L("virt.ask." + action.wire), L("virt.act." + action.wire), destructive = action.isDanger) { send(m, action, force) }
    }

    Box(Modifier.fillMaxSize()) {
        Column(Modifier.fillMaxSize()) {
            // the choice of the kind stands over the list and does not move
            if (list != null && !list.isHyperV && list.available != false) {
                SegBar(listOf("all" to L("virt.filter.all"), "vm" to L("virt.filter.vm"), "lxc" to "LXC"), filter) { filter = it; ui.selection.end() }
            }
            SectionScroll(load) {
                val data = load.data!!
                if (data.available == false) {
                    EmptyNote("boxes", L("virt.disabled"))
                    return@SectionScroll
                }
                if (!online) NoteBlock(L("virt.offline"), NoteTone.WARN)
                busy.forEach { NoteBlock("${it.name}: ${stateText(it)}", icon = "rotate") }
                if (data.machines.isEmpty()) Txt(L("virt.none"), 14.5f, theme.mute, Modifier.padding(20.dp))
                data.nodes.forEach { node ->
                    val rows = data.machines.filter { it.node == node.name && (filter == "all" || it.kind == filter) }
                    if (node.online && rows.isEmpty()) return@forEach
                    Row(Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, top = 20.dp, bottom = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                        Caption(node.name, Modifier.weight(1f))
                        Txt(
                            if (node.online) L("virt.node.load", node.cpu.roundToInt(), if (node.maxMem > 0) (node.mem * 100.0 / node.maxMem).roundToInt() else 0) else L("virt.node.offline"),
                            12.5f, theme.mute, lines = 1,
                        )
                    }
                    if (!node.online) Txt(L("virt.node.offlineText"), 14.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
                    rows.forEach { m ->
                        key(m.id) {
                            SwipeRow(m.id, ui.selection, swipes = !m.isTemplate) {
                                val sub = listOf(
                                    if (data.isHyperV) "" else m.id, stateText(m),
                                    if (m.uptime > 0 && !m.isBusy) formatDuration(m.uptime, Strings.ru) else "",
                                ).filter { it.isNotEmpty() }.joinToString(" · ")
                                ManageRecord(m.name, sub, detailLine(m), onClick = { sheet = VirtSheet.Machine(m.id, "info") }, lead = {
                                    StateDot(when (m.state) { "running" -> theme.ok; "paused", "saved" -> theme.warn; else -> theme.off })
                                }) { KindBadge(m) }
                            }
                        }
                    }
                }
            }
        }
        val picked = machines.firstOrNull { it.id == ui.selection.ids.firstOrNull() }
        val acts = picked?.let { VirtAction.offered(list?.isHyperV == true, it.state, it.isContainer) }.orEmpty()
        val usable = picked != null && !picked.isBusy && online
        fun button(a: VirtAction) = PanelAction(a.icon, L("virt.act." + a.wire), a.isDanger) {
            ui.selection.end()
            if (usable && picked != null) request(picked, a)
        }
        ActionPanel(
            ui.selection, ui.popups,
            if (usable) acts.filter { it != VirtAction.PAUSE && it != VirtAction.SAVE }.map(::button) else emptyList(),
            acts.filter { usable && (it == VirtAction.PAUSE || it == VirtAction.SAVE) }.map(::button) + listOf(
                PanelAction("camera", L(if (list?.isHyperV == true) "virt.point.many" else "virt.snap.many")) {
                    ui.selection.end()
                    if (picked != null) sheet = VirtSheet.Machine(picked.id, "snaps")
                },
                PanelAction("copy", L("ctx.copyName")) {
                    copyText(context, picked?.name.orEmpty())
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            ),
            lift = dockLift(ui),
        )
    }

    val open = sheet ?: return
    val close = { sheet = null }
    val id = when (open) {
        is VirtSheet.Machine -> open.id
        is VirtSheet.NewSnapshot -> open.id
        is VirtSheet.Rollback -> open.id
    }
    val m = machines.firstOrNull { it.id == id } ?: return
    val hv = list?.isHyperV == true
    val info = remember(id) { mutableStateOf<VirtInfo?>(null) }
    val failure = remember(id) { mutableStateOf<String?>(null) }
    LaunchedEffect(id, m.state, m.isBusy) {
        while (true) {
            try {
                info.value = ui.get<VirtInfo>("virt/machines/${pathPart(id)}?kind=${m.kind}&node=${queryValue(m.node)}")
                failure.value = null
            } catch (e: LinagerError) {
                if (info.value == null) failure.value = errorText(e)
            }
            kotlinx.coroutines.delay(15_000)
        }
    }
    val data = info.value
    // the list does not always know of a pause: the details of the machine do
    val state = if (!m.isBusy && !m.isTemplate && data != null && data.state != "template") data.state else m.state
    val locked = !online || m.isBusy

    fun snapshotCall(done: String, tail: String, body: VirtBody) = ui.run {
        try {
            ui.act("POST", "virt/machines/${pathPart(m.id)}/$tail", json(body))
            ui.say(done)
        } finally {
            load.reload()
        }
    }

    when (open) {
        is VirtSheet.NewSnapshot -> {
            var name by remember { mutableStateOf("") }
            var text by remember { mutableStateOf("") }
            var memory by remember { mutableStateOf(false) }
            var error by remember { mutableStateOf<String?>(null) }
            SheetFrame(L(if (hv) "virt.point.new" else "virt.snap.new"), close, m.name, footer = {
                ShortButton(L("common.cancel")) { sheet = VirtSheet.Machine(m.id, "snaps") }
                ShortButton(L("virt.snap.create"), primary = true, enabled = !locked) {
                    val key = VirtRules.nameError(hv, data?.snapshots.orEmpty(), name)
                    if (key != null) {
                        error = L(key)
                    } else {
                        snapshotCall(L("virt.snap.done.create", name), "snapshots", VirtBody(m.kind, m.node, m.name, name = name, description = if (hv) "" else text, memory = memory))
                        sheet = VirtSheet.Machine(m.id, "snaps")
                    }
                }
            }) {
                Field(L("virt.snap.name"), name, { name = it; error = null }, mono = true, first = true)
                InlineError(error)
                if (!hv) Field(L("virt.description"), text, { text = it }, prompt = L("virt.snap.optional"))
                if (VirtRules.canKeepMemory(hv, m.isContainer, state)) SwitchLine(L("virt.snap.keepMemory"), memory) { memory = !memory }
            }
        }
        is VirtSheet.Rollback -> {
            var first by remember { mutableStateOf(true) }
            var start by remember { mutableStateOf(state == "running") }
            val s = open.snapshot
            SheetFrame(L("virt.rollback.title"), close, L("virt.rollback.sub", m.name, s.name), footer = {
                ShortButton(L("common.cancel")) { sheet = VirtSheet.Machine(m.id, "snaps") }
                ShortButton(L("virt.rollback"), primary = true, danger = true, enabled = !locked) {
                    snapshotCall(L("virt.snap.done.rollback", s.name), "snapshots/${pathPart(s.id)}/rollback", VirtBody(m.kind, m.node, m.name, first = first, start = !s.memory && start))
                    sheet = VirtSheet.Machine(m.id, "snaps")
                }
            }) {
                NoteBlock(L(if (s.memory) "virt.rollback.textMemory" else "virt.rollback.text", stamp(s.time)), NoteTone.WARN, "alert")
                SwitchLine(L(if (hv) "virt.point.rollback.first" else "virt.snap.rollback.first"), first) { first = !first }
                if (!s.memory) SwitchLine(L("virt.rollback.start"), start) { start = !start }
            }
        }
        is VirtSheet.Machine -> {
            var tab by remember(id) { mutableStateOf(open.tab) }
            val picked = remember(id) { Selection() }
            val popups = remember(id) { Popups() }
            val shown = if (m.isTemplate) "info" else tab
            val sub = listOf(stateText(m.copy(state = state)), if (m.uptime > 0 && !m.isBusy) formatDuration(m.uptime, Strings.ru) else "").filter { it.isNotEmpty() }.joinToString(" · ")
            val snapsTitle = L(if (hv) "virt.point.short" else "virt.snap.many") + (if (data?.canSnapshot == true) " · ${data.snapshots.size}" else "")
            val acts = VirtAction.offered(hv, state, m.isContainer)
            SheetFrame(m.name, close, sub, large = true, scrolls = false, footer = null) {
                if (!m.isTemplate) SegBar(listOf("info" to L("virt.tab.info"), "snaps" to snapsTitle), shown) { tab = it; picked.end() }
                Box(Modifier.weight(1f).fillMaxWidth()) {
                    Column(Modifier.fillMaxSize().pointerInput(Unit) { detectTapGestures { picked.end() } }.verticalScroll(rememberScrollState()).padding(bottom = if (picked.on) 90.dp else 8.dp)) {
                        InlineError(failure.value)
                        if (shown == "info") {
                            Overview(m, state, data, hv)
                        } else {
                            when {
                                data == null -> if (failure.value == null) Txt("…", 24f, theme.mute, Modifier.padding(30.dp))
                                !data.canSnapshot -> Txt(L("virt.snap.unsupported"), 14.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 12.dp))
                                data.snapshots.isEmpty() -> Txt(L(if (hv) "virt.point.none" else "virt.snap.none"), 14.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 12.dp))
                                else -> Column(Modifier.padding(horizontal = 12.dp, vertical = 4.dp)) { Branch(data, "", 0, picked) }
                            }
                        }
                    }
                    if (shown == "snaps") {
                        val s = data?.snapshots?.firstOrNull { it.id == picked.ids.firstOrNull() }
                        ActionPanel(
                            picked, popups,
                            if (s == null || locked) emptyList() else listOf(
                                PanelAction("enter", L("virt.rollback")) { picked.end(); sheet = VirtSheet.Rollback(m.id, s) },
                                PanelAction("trash", L("virt.delete"), true) {
                                    picked.end()
                                    // the question of the page lies under a sheet: the sheet goes down first
                                    sheet = null
                                    ui.popups.ask(L(if (hv) "virt.point.delete.title" else "virt.snap.delete.title", s.name), L(if (hv) "virt.point.delete.text" else "virt.snap.delete.text"), L("virt.delete")) {
                                        snapshotCall(L("virt.snap.done.delete", s.name), "snapshots/${pathPart(s.id)}/delete", VirtBody(m.kind, m.node, m.name))
                                    }
                                },
                            ),
                        )
                    }
                }
                // the actions of the state, two in a row; for the snapshots the button that makes one
                Column(Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    when {
                        shown == "snaps" -> if (!picked.on) Row {
                            ShortButton(L(if (hv) "virt.point.add" else "virt.snap.add"), "plus", primary = true, enabled = !locked && data?.canSnapshot == true) { sheet = VirtSheet.NewSnapshot(m.id) }
                        }
                        m.isBusy -> Row {
                            if (m.task?.action == "shutdown") ShortButton(L("virt.forceStop"), "square", danger = true, enabled = online) { sheet = null; request(m, VirtAction.STOP, force = true) }
                            else ShortButton(stateText(m), busy = true) {}
                        }
                        else -> acts.chunked(2).forEach { pair ->
                            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                pair.forEach { a ->
                                    val title = if (a == VirtAction.SHUTDOWN || a == VirtAction.SAVE) L("virt.act.short." + a.wire) else L("virt.act." + a.wire)
                                    ShortButton(title, a.icon, danger = a.isDanger, enabled = !locked) { sheet = null; request(m, a) }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun Overview(m: VirtMachine, state: String, info: VirtInfo?, hv: Boolean) {
    val running = state == "running"
    val memory = running || state == "paused"
    Row(Modifier.fillMaxWidth().height(IntrinsicSize.Min).padding(horizontal = 16.dp, vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Tile(L("virt.cpu"), if (running) "${m.cpu.roundToInt()}%" else "—", L("virt.cores", m.cores), if (running) m.cpu else 0.0)
        Tile(L("virt.memory"), if (memory) sizeText(m.mem) else "—", L("virt.ofSize", sizeText(m.maxMem)), if (memory) m.memoryPercent else 0.0)
        val disk = info?.disk?.takeIf { it > 0 } ?: m.disk
        Tile(L("virt.disks"), if (disk > 0) sizeText(disk) else "—", info?.storage?.ifEmpty { null } ?: if (hv) "VHDX" else " ", null)
    }
    val generation = info?.generation ?: 0
    SheetFact(
        L("virt.type"),
        if (hv && generation > 0) L("virt.type.hvGen", generation)
        else L(if (m.isContainer) "virt.type.lxc" else if (hv) "virt.type.hv" else "virt.type.qemu") + if (hv) "" else " · ${m.id}",
    )
    SheetFact(L(if (hv) "virt.host" else "virt.node"), m.node)
    SheetFact(L("virt.address"), info?.addresses?.joinToString("\n")?.ifEmpty { null } ?: "—", mono = true)
    SheetFact(L("virt.system"), info?.system?.ifEmpty { null } ?: "—")
    if (info != null && info.networks.isNotEmpty()) SheetFact(L("virt.network"), info.networks.joinToString("\n"))
    if (info != null) SheetFact(L("virt.autostart"), L(if (info.autostart) "virt.on" else "virt.off"))
    if (info != null && info.tags.isNotEmpty()) SheetFact(L("virt.tags"), info.tags.joinToString(", "))
    if (info != null && info.description.isNotEmpty()) SheetFact(L("virt.description"), info.description)
}

@Composable
private fun RowScope.Tile(title: String, value: String, sub: String, percent: Double?) {
    Column(Modifier.weight(1f).fillMaxHeight().background(theme.fg.copy(alpha = 0.05f), rounded(16)).padding(horizontal = 11.dp, vertical = 10.dp)) {
        Txt(title, 11.5f, theme.mute, lines = 1)
        Txt(value, 19f, theme.fg, weight = FontWeight.Bold, lines = 1, shrink = 0.6f)
        Txt(sub, 11.5f, theme.mute, lines = 1)
        if (percent != null) MeterBar(percent, Modifier.padding(top = 5.dp))
    }
}

/** The snapshots made after one another, joined by lines; "now" stands under the snapshot the running state was made after. */
@Composable
private fun ColumnScope.Branch(info: VirtInfo, parent: String, depth: Int, picked: Selection) {
    val kids = info.children(parent)
    val here = parent.isNotEmpty() && info.current == parent
    val count = kids.size + if (here) 1 else 0
    for (i in 0 until count) {
        val last = i == count - 1
        val line = theme.fg.copy(alpha = 0.24f)
        // the line down the side and across to the sign of the card
        Column(
            Modifier.fillMaxWidth().drawBehind {
                if (depth > 0) {
                    val x = -10.dp.toPx()
                    val y = 23.dp.toPx()
                    val stroke = 1.5.dp.toPx()
                    drawLine(line, Offset(x, 0f), Offset(x, if (last) y else size.height), stroke)
                    drawLine(line, Offset(x, y), Offset(2.dp.toPx(), y), stroke)
                }
            },
        ) {
            if (i < kids.size) {
                val s = kids[i]
                key(s.id) { SnapshotCard(s, picked) }
                Column(Modifier.fillMaxWidth().padding(start = 28.dp)) { Branch(info, s.id, depth + 1, picked) }
            } else {
                val name = info.snapshots.firstOrNull { it.id == parent }?.name.orEmpty()
                Row(
                    Modifier.fillMaxWidth().padding(bottom = 6.dp).background(theme.accentSoft, rounded(14)).border(1.dp, theme.accent.copy(alpha = 0.55f), rounded(14)).padding(8.dp),
                    horizontalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    Box(Modifier.size(30.dp).background(theme.accentSoft, rounded(10)), contentAlignment = Alignment.Center) { Icon("monitor", 17, theme.accentT) }
                    Column {
                        Txt(L("virt.now"), 16f, theme.accentT, weight = FontWeight.Medium, lines = 1)
                        Txt(L("virt.now.after", name), 12.5f, theme.mute, lines = 1)
                    }
                }
            }
        }
    }
}

@Composable
private fun SnapshotCard(s: VirtSnapshot, picked: Selection) {
    val mark = if (s.type.isNotEmpty()) " · " + L("virt.point.type." + s.type) else if (s.memory) " · " + L("virt.snap.withMemory") else ""
    Box(Modifier.padding(bottom = 6.dp)) {
        SwipeRow(s.id, picked) {
            Row(
                Modifier.fillMaxWidth().background(if (s.id in picked) Color.Transparent else theme.fg.copy(alpha = 0.04f), rounded(14)).padding(8.dp),
                horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                Box(Modifier.size(30.dp).background(theme.chip, rounded(10)), contentAlignment = Alignment.Center) { Icon("camera", 17, theme.fg2) }
                Column(Modifier.weight(1f)) {
                    Txt(s.name, 16f, theme.fg, weight = FontWeight.Medium, lines = 1)
                    Txt(stamp(s.time) + mark, 12.5f, theme.mute, lines = 1)
                    if (s.description.isNotEmpty()) Txt(s.description, 12f, theme.mute, lines = 1)
                }
            }
        }
    }
}
