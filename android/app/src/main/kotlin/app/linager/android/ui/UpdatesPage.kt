package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

// The updates of apt and of Windows Update (ios/App/Server/StreamSections.swift).

/** A run of updates as it goes: what its stream says becomes the state of every package. */
class UpdateRun(val title: String, private val windows: Boolean = false) {
    var progress by mutableStateOf(UpdateProgress())
        private set
    /** Null while it runs; the words of the failure, or an empty text when it is done. */
    var failed by mutableStateOf<String?>(null)
        private set
    var finished by mutableStateOf(false)
        private set
    val running get() = !finished && failed == null

    suspend fun consume(ui: ServerUi, stream: ServerStream) {
        val parser = AptStreamParser()
        val windowsParser = WinUpdateStreamParser()
        try {
            ui.follow(stream) { piece ->
                if (windows) {
                    windowsParser.feed(piece).forEach { progress = progress.apply(it) }
                    if (piece.lineSequence().any { it.trim() == "Nothing was downloaded." }) progress = progress.copy(error = "Nothing was downloaded.")
                } else {
                    val (text, events) = parser.feed(piece)
                    events.forEach { progress = progress.apply(it) }
                    progress = progress.note(text)
                }
            }
        } catch (e: LinagerError) {
            failed = errorText(e)
            return
        }
        if (progress.hasFailure) {
            val named = progress.order.firstOrNull { progress.states[it] == PackageState.ERROR }?.let { progress.messages[it] ?: it }
            failed = progress.error.ifEmpty { named ?: L("srv.upd.failed") }
        } else finished = true
    }
}

@Composable
private fun RunHeader(run: UpdateRun, dismiss: () -> Unit) {
    val p = run.progress
    Column(Modifier.padding(horizontal = 20.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            val text = when {
                run.running -> when (p.stage) {
                    "download" -> if (p.pct >= 0) L("srv.upd.stage.download", p.pct) else L("srv.upd.stage.downloadNoPct")
                    "install" -> if (p.pct >= 0) L("srv.upd.stage.install", p.pct) else L("srv.upd.stage.installNoPct")
                    else -> run.title
                }
                run.finished -> if (p.total > 0) L("srv.upd.updated", p.done) else L("srv.upd.checkedNow")
                else -> if (p.done > 0) L("srv.upd.partly", p.done, p.total) else L("srv.upd.failed")
            }
            if (!run.running) Icon(if (run.finished) "check" else "x", 20, if (run.finished) theme.okT else theme.critT)
            Txt(text, 15f, theme.fg, Modifier.weight(1f), weight = FontWeight.Medium)
            if (run.running) {
                if (p.total > 0) Txt(L("srv.upd.count", p.done, p.total), 14f, theme.mute, lines = 1)
            } else {
                Box(Modifier.size(48.dp, 34.dp).background(theme.accentSoft, Capsule).press(Capsule, onClick = dismiss), contentAlignment = Alignment.Center) {
                    Icon("check", 18, theme.accentT)
                }
            }
        }
        if (run.running && p.pct >= 0) MeterBar(p.pct.toDouble(), height = 4.dp)
        run.failed?.let { SelectionContainer { Txt(it, 12.5f, theme.mute) } }
    }
}

@Composable
private fun StateMark(state: PackageState) {
    when (state) {
        PackageState.QUEUED -> Icon("clock", 20, theme.mute)
        PackageState.RUNNING -> Txt("…", 18f, theme.accentT, weight = FontWeight.Bold)
        PackageState.DONE -> Icon("check", 20, theme.okT)
        PackageState.ERROR -> Icon("x", 20, theme.critT)
        PackageState.SKIPPED -> Icon("minus", 20, theme.mute)
    }
}

private fun stateText(s: PackageState) = L("srv.upd.state.${s.name.lowercase()}")

@Composable
private fun JobRow(title: String, sub: String, error: Boolean, security: Boolean, state: PackageState) {
    Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Txt(title, 16f, theme.fg, Modifier.weight(1f, fill = false), weight = FontWeight.Medium, lines = 2)
                if (security) Icon("shield", 14, theme.warnT)
            }
            Txt(sub, 12.5f, if (error) theme.critT else theme.mute, lines = 2)
        }
        StateMark(state)
    }
}

/** The three buttons of the head: check, install all, install the security ones. */
@Composable
private fun HeadButtons(check: Boolean, all: Boolean, security: Boolean, onCheck: () -> Unit, onAll: () -> Unit, onSecurity: () -> Unit) {
    Row(Modifier.padding(horizontal = 16.dp, vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        HeadButton("rotate", L("srv.upd.check.s"), check, onCheck)
        HeadButton("update", L("srv.upd.installAll.s"), all, onAll)
        HeadButton("shield", L("srv.upd.installSecurity.s"), security, onSecurity)
    }
}

/** Smaller than the other buttons: three of them stand in a row with their words. */
@Composable
private fun RowScope.HeadButton(icon: String, title: String, enabled: Boolean, onClick: () -> Unit) {
    Row(
        Modifier.weight(1f).height(42.dp).alpha(if (enabled) 1f else 0.45f).background(theme.chip, Capsule).press(Capsule, enabled = enabled, onClick = onClick)
            .padding(horizontal = 6.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp, Alignment.CenterHorizontally),
    ) {
        Icon(icon, 16, theme.fg)
        Txt(title, 12.5f, theme.fg, weight = FontWeight.Medium, lines = 1, shrink = 0.75f)
    }
}

@Composable
private fun WarnLine(icon: String, text: String) {
    Row(Modifier.padding(horizontal = 20.dp, vertical = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Icon(icon, 18, theme.warnT)
        Txt(text, 14f, theme.warnT)
    }
}

private fun LazyListScope.upToDate() = item {
    Row(Modifier.padding(horizontal = 20.dp, vertical = 14.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Icon("check", 20, theme.okT)
        Txt(L("srv.upd.uptodate"), 15f, theme.fg)
    }
}

@Composable
fun UpdatesPage(ui: ServerUi) {
    if (ui.windows) WinUpdatesPage(ui) else if (isMac(ui.card.os)) MacUpdatesPage(ui) else AptPage(ui)
}

@Composable
private fun AptPage(ui: ServerUi) {
    val context = LocalContext.current
    // the stream of a run is cut when the page is left; the job goes on at the agent, the page picks it up again
    val scope = rememberCoroutineScope()
    var current by remember { mutableStateOf<UpdateRun?>(null) }
    var task by remember { mutableStateOf<Job?>(null) }
    val load = remember { Load<AptList>() }

    fun start(title: String, stream: ServerStream) {
        val run = UpdateRun(title)
        current = run
        task?.cancel()
        task = scope.launch {
            run.consume(ui, stream)
            load.reload()
            if (run.finished && run.progress.total == 0) {
                delay(2000)
                if (current === run) current = null
            }
        }
    }
    refresh(load, 10) {
        val fresh = ui.get<AptList>("apt")
        if (fresh.busy && current == null && task == null) start(L("srv.upd.working"), ServerStream.Apt("update"))
        fresh
    }
    val card = ui.card
    val list = load.data
    val busy = current?.running == true || list?.busy == true
    ui.selection.keep(list?.packages.orEmpty().map { it.name })

    fun ask(title: String, stream: ServerStream) {
        if (busy) return
        ui.popups.ask(title, L("srv.upd.confirmText"), L("srv.upd.install"), destructive = false) { start(title, stream) }
    }
    Box(Modifier.fillMaxSize()) {
        SectionList(load) {
            val apt = load.data ?: return@SectionList
            val run = current
            val order = run?.progress?.order.orEmpty()
            item {
                if (run != null) RunHeader(run) { current = null }
                else Txt(
                    if (apt.lastCheck > 0) L("srv.upd.checked", clock(apt.lastCheck, "d MMM, HH:mm")) else L("srv.upd.neverChecked"),
                    14f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 10.dp),
                )
                if (apt.securityCount > 0 && run == null) WarnLine("shield", L("srv.upd.security", apt.securityCount))
                if (apt.rebootRequired) WarnLine("power", L("srv.upd.rebootNeeded"))
                HeadButtons(
                    check = card.online && !busy, all = card.online && !busy && apt.counted.isNotEmpty(), security = card.online && !busy && apt.securityCount > 0,
                    onCheck = { if (!busy) start(L("srv.upd.checking"), ServerStream.Apt("update")) },
                    onAll = { ask(L("srv.upd.installing"), ServerStream.Apt("upgrade")) },
                    onSecurity = { ask(L("srv.upd.installing"), ServerStream.Apt("security")) },
                )
            }
            if (run != null && order.isNotEmpty()) {
                item { BlockTitle(L("srv.upd.thisRun", order.size)) }
                items(order, key = { "run:$it" }) { name ->
                    val p = apt.packages.firstOrNull { it.name == name } ?: run.progress.info[name] ?: AptPackage(name)
                    val state = run.progress.states[name] ?: PackageState.QUEUED
                    val message = run.progress.messages[name].takeIf { state == PackageState.ERROR }
                    JobRow(name, message ?: if (p.candidate.isNotEmpty()) "${p.current} → ${p.candidate}" else stateText(state), message != null, p.security, state)
                }
            }
            val rest = apt.packages.filter { it.name !in order }
            if (rest.isEmpty() && order.isEmpty()) upToDate()
            else if (rest.isNotEmpty()) {
                item { BlockTitle(L("srv.upd.packages", rest.count { !it.ignored })) }
                items(rest, key = { it.name }) { p ->
                    SwipeRow(p.name, ui.selection, swipes = card.online && !busy, multi = true, icon = "check") {
                        ManageRecord(p.name, "${p.current} → ${p.candidate}", off = p.ignored) {
                            if (p.security) TextBadge(L("srv.upd.securityBadge"), BadgeTone.WARN)
                            if (p.reboot) Icon("power", 16, theme.mute)
                            if (p.ignored) Txt(L("srv.upd.ignored"), 12.5f, theme.mute, lines = 1)
                        }
                    }
                }
            }
        }
        val all = list?.packages.orEmpty()
        ActionPanel(
            ui.selection, ui.popups,
            listOf(
                PanelAction("update", L("srv.upd.install")) { ids ->
                    val names = all.map { it.name }.filter { it in ids }
                    if (names.isNotEmpty()) {
                        ui.selection.end()
                        ask(L("srv.upd.installOne", names.singleOrNull() ?: "${names.size}"), ServerStream.Apt("packages", names))
                    }
                },
            ),
            listOf(
                PanelAction("copy", L("ctx.copyName")) { ids ->
                    copyText(context, ids.joinToString("\n"))
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            ),
            lift = dockLift(ui),
        )
    }
}

/** The updates of a Mac: a list only. macOS installs an update with the password of the owner, at the Mac itself. */
@Composable
private fun MacUpdatesPage(ui: ServerUi) {
    val scope = rememberCoroutineScope()
    var searching by remember { mutableStateOf(false) }
    var force by remember { mutableStateOf(false) }
    val load = remember { Load<MacUpdateList>() }
    // the Mac asks the servers of Apple: it is asked when the page opens and when the person asks, not on a timer
    load.fetch = {
        searching = true
        try {
            ui.send<MacUpdateList>("POST", "win/macupdate/list", """{"force":$force}""", 200)
        } finally {
            searching = false
        }
    }
    LaunchedEffect(Unit) { load.reload() }
    SectionList(load) {
        val found = load.data ?: return@SectionList
        item {
            Txt(L("srv.mac.byHand"), 13f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 10.dp))
            Row(Modifier.padding(horizontal = 16.dp, vertical = 8.dp)) {
                HeadButton("rotate", L("srv.upd.check.s"), ui.card.online && !searching) {
                    force = true
                    scope.launch { load.reload() }
                }
            }
        }
        if (found.updates.isEmpty()) upToDate()
        else {
            item { BlockTitle(L("srv.upd.packages", found.updates.size)) }
            items(found.updates, key = { it.label }) { u ->
                ManageRecord(u.title, u.version) { if (u.restart) Icon("power", 16, theme.mute) }
            }
        }
    }
}

@Composable
private fun WinUpdatesPage(ui: ServerUi) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var current by remember { mutableStateOf<UpdateRun?>(null) }
    var task by remember { mutableStateOf<Job?>(null) }
    var searching by remember { mutableStateOf(false) }
    val load = remember { Load<WinUpdateList>() }
    // Windows takes minutes to look for updates: it is asked when the page opens and when the person asks, not on a timer
    load.fetch = {
        searching = true
        try {
            ui.send<WinUpdateList>("POST", "win/winupdate/list", "{}", 400)
        } finally {
            searching = false
        }
    }
    val search: () -> Unit = {
        if (!searching) scope.launch {
            load.reload()
        }
    }
    LaunchedEffect(Unit) { load.reload() }
    val card = ui.card
    val list = load.data
    val busy = searching || current?.running == true
    ui.selection.keep(list?.updates.orEmpty().map { it.id })

    fun install(ids: List<String>) {
        val run = UpdateRun(L("srv.upd.installing"), windows = true)
        current = run
        task?.cancel()
        task = scope.launch {
            val all = ids.size == load.data?.updates?.size
            run.consume(ui, ServerStream.WinUpdate(if (all) emptyList() else ids))
            load.reload()
        }
    }
    fun ask(title: String, ids: List<String>) {
        if (busy || ids.isEmpty()) return
        ui.popups.ask(title, L("srv.win.confirmText", ids.size), L("srv.upd.install"), destructive = false) { install(ids) }
    }
    Box(Modifier.fillMaxSize()) {
        SectionList(load) {
            val found = load.data ?: return@SectionList
            val run = current
            val order = run?.progress?.order.orEmpty()
            item {
                if (run != null) RunHeader(run) { current = null }
                else Txt(
                    if (searching) L("srv.win.searching") else L("srv.win.found", found.updates.size, found.securityCount),
                    14f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 10.dp),
                )
                if (found.rebootPending) WarnLine("power", L("srv.upd.rebootNeeded"))
                HeadButtons(
                    check = card.online && !busy, all = card.online && !busy && found.updates.isNotEmpty(), security = card.online && !busy && found.securityCount > 0,
                    onCheck = search,
                    onAll = { ask(L("srv.upd.installAll"), found.updates.map { it.id }) },
                    onSecurity = { ask(L("srv.upd.installSecurity"), found.updates.filter { it.security }.map { it.id }) },
                )
            }
            if (run != null && order.isNotEmpty()) {
                item { BlockTitle(L("srv.upd.thisRun", order.size)) }
                items(order, key = { "run:$it" }) { title ->
                    val state = run.progress.states[title] ?: PackageState.QUEUED
                    val update = found.updates.firstOrNull { it.title == title }
                    val message = run.progress.messages[title].takeIf { state == PackageState.ERROR }
                    val sub = if (message != null) L("srv.win.result", message)
                    else if (state == PackageState.QUEUED || state == PackageState.RUNNING) stateText(state) else update?.kb?.ifEmpty { null } ?: stateText(state)
                    JobRow(title, sub, message != null, update?.security == true, state)
                }
            }
            val rest = found.updates.filter { it.title !in order }
            if (rest.isEmpty() && order.isEmpty()) upToDate()
            else if (rest.isNotEmpty()) {
                item { BlockTitle(L("srv.upd.packages", rest.size)) }
                items(rest, key = { it.id }) { u ->
                    SwipeRow(u.id, ui.selection, swipes = card.online && !busy, multi = true, icon = "check") {
                        val sub = listOf(u.kb, sizeText(u.size), if (u.downloaded) L("srv.win.downloaded") else "").filter { it.isNotEmpty() && it != "—" }
                        ManageRecord(u.title, sub.joinToString(" · ")) {
                            if (u.security) TextBadge(L("srv.upd.securityBadge"), BadgeTone.WARN)
                            if (u.needReboot) Icon("power", 16, theme.mute)
                        }
                    }
                }
            }
        }
        val all = list?.updates.orEmpty()
        ActionPanel(
            ui.selection, ui.popups,
            listOf(
                PanelAction("update", L("srv.upd.install")) { ids ->
                    val items = all.filter { it.id in ids }
                    if (items.isNotEmpty()) {
                        ui.selection.end()
                        ask(L("srv.upd.installOne", items.singleOrNull()?.let { it.kb.ifEmpty { it.title } } ?: "${items.size}"), items.map { it.id })
                    }
                },
            ),
            listOf(
                PanelAction("copy", L("ctx.copyName")) { ids ->
                    copyText(context, all.filter { it.id in ids }.joinToString("\n") { it.title })
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            ),
            lift = dockLift(ui),
        )
    }
}
