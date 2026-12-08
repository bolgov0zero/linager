package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import java.util.Locale
import kotlinx.coroutines.launch

// "Updates" of the server and its agents (ios/App/Updates).

private enum class UpdatesTab(val wire: String) { AGENTS("agents"), CACHE("cache"), HISTORY("history") }

private sealed interface UpdatesSheet {
    data object Notes : UpdatesSheet
    data object ConfirmServer : UpdatesSheet
    data object ServerRun : UpdatesSheet
    data class Rollout(val ids: List<String>) : UpdatesSheet
    data class Agent(val id: String) : UpdatesSheet
    data class History(val id: Long) : UpdatesSheet
}

private fun serverStep(id: String) = if (id in listOf("verify", "backup", "stop", "replace", "migrate", "start")) L("upd.step.$id") else id

private fun agentStep(id: String?) =
    L("upd.astep." + (id?.takeIf { it in listOf("download", "verify", "backup", "replace", "restart", "offline", "reconnect", "confirm") } ?: "wait"))

private fun historyTitle(h: UpdateHistory): String {
    val from = if (h.from.isEmpty()) "" else versionLabel(h.from) + " → "
    return L(if (h.kind == "server") "upd.history.server" else "upd.history.agents") + " " + from + versionLabel(h.to)
}

private fun historyStatus(status: String) = L(
    when (status) {
        "success" -> "upd.history.success"
        "rolled_back" -> "upd.history.rolledBack"
        else -> "upd.history.failed"
    },
)

private fun historyTone(status: String) = if (status == "success") BadgeTone.OK else if (status == "rolled_back") BadgeTone.BAD else BadgeTone.WARN

@Composable
fun AdminUpdatesPage(state: ShellState) {
    val model = state.admin.updates
    val scope = LocalAppScope.current
    val context = LocalContext.current
    val selection = remember { Selection() }
    val popups = remember { Popups() }
    var tab by remember { mutableStateOf(UpdatesTab.AGENTS) }
    var sheet by remember { mutableStateOf<UpdatesSheet?>(null) }
    LaunchedEffect(model) { model.load() }
    DisposableEffect(model) { onDispose { model.stopAsking() } }
    selection.keep(model.agents.map { it.id })

    AdminScroll(overlay = {
        ActionPanel(
            selection, popups,
            main = listOf(PanelAction("update", L("upd.panel.update")) { ids ->
                val ready = ids.mapNotNull(model::agent).filter { it.canUpdate }.map { it.id }
                selection.end()
                if (ready.isEmpty()) state.say(L("upd.panel.none")) else sheet = UpdatesSheet.Rollout(ready)
            }),
            more = listOf(
                PanelAction("info", L("upd.panel.details"), single = true) { ids ->
                    selection.end()
                    ids.firstOrNull()?.let { sheet = UpdatesSheet.Agent(it) }
                },
                PanelAction("copy", L("ctx.copyName")) { ids ->
                    copyText(context, ids.mapNotNull { model.agent(it)?.name }.joinToString("\n"))
                    selection.end()
                    state.say(L("common.copied"))
                },
            ),
        )
    }) {
        val info = model.info
        if (info == null) {
            Waiting(model.loading, model.error, "upd.error.title", "upd.error.text") { scope.launch { model.load() } }
            return@AdminScroll
        }
        ServerCard(state, model, info) { sheet = it }
        ErrorLine(model.error)
        Row(Modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            UpdatesTab.entries.forEach { t ->
                val n = when (t) {
                    UpdatesTab.AGENTS -> info.agents.size
                    UpdatesTab.CACHE -> info.cache.size
                    UpdatesTab.HISTORY -> info.history.size
                }
                Chip(L("upd.tab.${t.wire}"), tab == t, count = n) {
                    tab = t
                    selection.end()
                }
            }
        }
        when (tab) {
            UpdatesTab.AGENTS -> Agents(model, info, selection) { sheet = it }
            UpdatesTab.CACHE -> Cache(model, info, popups)
            UpdatesTab.HISTORY -> {
                SectionCaption(L("upd.history.title"))
                if (info.history.isEmpty()) Nothing(L("upd.history.empty"))
                info.history.forEach { h ->
                    key(h.id) {
                        ManageRecord(historyTitle(h), stamp(h.ts), onClick = { sheet = UpdatesSheet.History(h.id) }, lead = { RecordSign(if (h.kind == "server") "server" else "sparkles") }) {
                            TextBadge(historyStatus(h.status), historyTone(h.status))
                        }
                    }
                }
            }
        }
    }
    sheet?.let { shown -> key(shown) { UpdatesSheets(state, model, shown, { sheet = null }) { sheet = it } } }
    popups.Layer()
}

@Composable
private fun ServerCard(state: ShellState, model: UpdatesModel, info: UpdatesInfo, open: (UpdatesSheet) -> Unit) {
    val scope = LocalAppScope.current
    val s = info.server
    val run = info.server.run
    InfoCard(
        "server", L("upd.server"), versionLabel(s.current) + " · " + L(if (info.channel == "beta") "upd.channel.beta" else "upd.channel.stable"),
        trailing = {
            when {
                model.run.isRunning -> TextBadge(L("upd.state.running"), BadgeTone.INFO)
                s.hasNewer -> TextBadge("↑ " + versionLabel(s.available), BadgeTone.INFO)
                else -> TextBadge(L("upd.state.current"), BadgeTone.OK)
            }
        },
    ) {
        CardLine("clock", if (s.checkedAt > 0) L("upd.checked", agoText(s.checkedAt)) else L("upd.neverChecked"))
        CardLine("shield", L("upd.signature"))
        CardLine("layers", if (s.migrations.pending > 0) L("upd.migrations.pending", s.migrations.pending) else L("upd.migrations.ok"))
        if (s.checkError.isNotEmpty()) FormNote(s.checkError, theme.warnT)
        model.recentOutcome(System.currentTimeMillis() / 1000)?.let { r ->
            when (r.state) {
                "done" -> Note(L("upd.outcome.done", versionLabel(r.to)), BadgeTone.OK, "check")
                "rolled_back" -> Note(L("upd.outcome.rolledBack", versionLabel(r.to), versionLabel(r.from)), BadgeTone.BAD, "alert")
                else -> Note(L("upd.outcome.failed", versionLabel(r.to)) + (if (r.error.isEmpty()) "" else " " + r.error), BadgeTone.BAD, "alert")
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            val check = {
                scope.launch {
                    model.check()
                    val i = model.info
                    if (model.error == null && i != null) state.say(if (i.server.hasNewer) L("upd.found", versionLabel(i.server.available)) else L("upd.latest"))
                }
                Unit
            }
            if (s.hasNewer && !model.run.isRunning) {
                ShortButton(L("upd.update.to", versionLabel(s.available)), "update", primary = true, enabled = s.canUpdate && !model.working) { open(UpdatesSheet.ConfirmServer) }
                ShortButton("", "rotate", busy = model.checking, fixed = true, onClick = check)
                ShortButton("", "file", fixed = true) { open(UpdatesSheet.Notes) }
            } else {
                ShortButton(L(if (model.checking) "upd.checking" else "upd.check"), "rotate", busy = model.checking, enabled = !model.run.isRunning, onClick = check)
            }
        }
        if (model.run.isRunning || run.isRunning) {
            Row(Modifier.fillMaxWidth().press(rounded(12)) { open(UpdatesSheet.ServerRun) }.padding(vertical = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                Txt(L("upd.run.open"), 14f, theme.accentT, Modifier.weight(1f), weight = FontWeight.Medium)
                Icon("right", 14, theme.accentT)
            }
        }
    }
}

/** A word about how something went, in its colour. */
@Composable
private fun Note(text: String, tone: BadgeTone, icon: String) {
    val (fg, bg) = when (tone) {
        BadgeTone.OK -> theme.okT to theme.okS
        BadgeTone.WARN -> theme.warnT to theme.warnS
        BadgeTone.BAD -> theme.critT to theme.critS
        else -> theme.accentT to theme.accentSoft
    }
    Row(Modifier.fillMaxWidth().background(bg, rounded(16)).padding(14.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Icon(icon, 18, fg)
        Txt(text, 13.5f, fg)
    }
}

@Composable
private fun ColumnScope.Agents(model: UpdatesModel, info: UpdatesInfo, selection: Selection, open: (UpdatesSheet) -> Unit) {
    val scope = LocalAppScope.current
    if (info.rolloutRunning || info.agentsBusy.isNotEmpty()) {
        val busy = info.agentsBusy.size
        val done = info.agents.count { it.status == "current" && it.version == info.agentsTarget }
        Column(Modifier.padding(horizontal = 20.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Row {
                Txt(L("upd.rollout.running", busy), 14f, theme.accentT, Modifier.weight(1f), weight = FontWeight.Medium)
                if (done + busy > 0) Txt("$done/${done + busy}", 13f, theme.accentT, weight = FontWeight.Medium)
            }
            if (done + busy > 0) Progress(done.toFloat() / (done + busy), Modifier.fillMaxWidth())
        }
    } else if (info.agentsToUpdate.isNotEmpty() && !info.server.hasNewer) {
        NoteBlock(L("upd.behind", versionLabel(info.agentsTarget), info.agentsToUpdate.size))
    }
    val ready = info.agentsToUpdate
    BlockTitle(L("upd.agents"), if (ready.isNotEmpty() && !info.rolloutRunning) L("upd.updateAll", ready.size) else null) { open(UpdatesSheet.Rollout(ready.map { it.id })) }
    Row(Modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        listOf(AgentFilter.ALL to ("upd.filter.all" to info.agents.size), AgentFilter.NEED to ("upd.filter.need" to info.agents.count(AgentFilter.NEED::passes)), AgentFilter.PROBLEMS to ("upd.filter.problems" to info.agentsWithProblems.size))
            .forEach { (f, look) ->
                Chip(L(look.first), model.filter == f, count = look.second) {
                    selection.end()
                    model.filter = f
                }
            }
    }
    if (model.agents.isEmpty()) Nothing(L("upd.agents.empty"))
    model.agents.forEach { a ->
        key(a.id) { SwipeRow(a.id, selection, swipes = a.canUpdate, multi = true) { AgentRow(a, info.agentsTarget) { open(UpdatesSheet.Agent(a.id)) } } }
    }
    SectionCaption(L("upd.params"))
    SegBar(listOf("stable" to L("upd.channel.stable.cap"), "beta" to L("upd.channel.beta.cap")), info.channel) { scope.launch { model.setChannel(it) } }
    PageNote(L("upd.channel.hint"))
}

@Composable
private fun Progress(part: Float, modifier: Modifier) {
    Box(modifier.height(4.dp).background(theme.track, Capsule)) {
        Box(Modifier.fillMaxWidth(part.coerceIn(0f, 1f)).fillMaxHeight().background(theme.accent, Capsule))
    }
}

@Composable
private fun AgentRow(a: UpdateAgent, target: String, open: () -> Unit) {
    val to = versionLabel(a.target ?: target)
    val sub = when {
        a.status == "current" -> L("upd.row.current", versionLabel(a.version))
        a.status == "available" && !a.online -> L("upd.row.offline", versionLabel(a.version))
        a.status == "available" && a.manual -> L("upd.row.manual", versionLabel(a.version))
        a.status == "available" || a.status == "queued" -> "${versionLabel(a.version)} → $to"
        a.status == "failed" -> a.message.ifEmpty { L("upd.row.failed") }
        a.status == "rollback" -> L("upd.row.rollback")
        a.status == "unsupported" -> L("upd.row.unsupported", versionLabel(a.version))
        else -> a.message.ifEmpty { agentStep(a.stepId) }
    }
    val dot = if (!a.online) theme.off else if (a.status == "failed") theme.crit else if (a.isBusy) theme.warn else theme.ok
    ManageRecord(a.name, sub, onClick = open, off = !a.online, lead = { Box(Modifier.size(8.dp).background(dot, CircleShape)) }) {
        when {
            a.status == "current" -> TextBadge(versionLabel(a.version), BadgeTone.OK)
            a.status == "available" && !a.online -> TextBadge(L("upd.badge.offline"))
            a.status == "available" && a.manual -> TextBadge(L("upd.badge.manual"), BadgeTone.WARN)
            a.status == "available" -> TextBadge("↑ $to", BadgeTone.INFO)
            a.status == "failed" -> TextBadge(L("upd.badge.failed"), BadgeTone.BAD)
            a.status == "queued" -> TextBadge(L("upd.badge.queued"))
            a.status == "rollback" -> TextBadge(L("upd.badge.rollback"), BadgeTone.WARN)
            a.status == "unsupported" -> TextBadge(L("upd.badge.unsupported"))
            a.progress > 0 -> Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Txt("${Math.round(a.progress * 100)}%", 12.5f, theme.accentT, weight = FontWeight.Medium)
                Progress(a.progress, Modifier.width(64.dp))
            }
            else -> Txt("…", 16f, theme.accentT)
        }
        if (a.isWindows) TextBadge("W", BadgeTone.INFO) else if (a.isMac) TextBadge("M", BadgeTone.MUTE) else TextBadge("L", BadgeTone.OK)
    }
}

@Composable
private fun ColumnScope.Cache(model: UpdatesModel, info: UpdatesInfo, popups: Popups) {
    val scope = LocalAppScope.current
    SectionCaption(L("upd.cache.title"))
    PageNote(L("upd.cache.hint"))
    if (info.cache.isEmpty()) Nothing(L("upd.cache.empty"))
    info.cache.forEach { c ->
        val sub = formatBytes(c.size, 1000, Strings.ru) + (if (c.downloadedAt > 0) " · " + stamp(c.downloadedAt) else "")
        ManageRecord(versionLabel(c.version), sub, lead = { RecordSign("download") }) {
            if (c.version == info.server.current) TextBadge(L("upd.cache.current"), BadgeTone.OK)
            TextBadge(L(if (c.verified) "upd.cache.verified" else "upd.cache.unverified"), if (c.verified) BadgeTone.OK else BadgeTone.WARN)
        }
    }
    val newer = info.server.available
    if (newer != null && info.cache.none { it.version == newer && it.downloaded }) {
        TopActions { PageButton(L("upd.cache.prefetch", versionLabel(newer)), "download", busy = model.working) { scope.launch { model.prefetch() } } }
    }
    if (info.cachePrunable > 0) {
        TopActions {
            PageButton(L("upd.cache.prune", info.cachePrunable), "trash", busy = model.working) {
                popups.ask(L("upd.cache.prune.title"), L("upd.cache.prune.text"), L("upd.cache.prune.do")) { scope.launch { model.prune() } }
            }
        }
    }
}

@Composable
private fun Point(icon: String, text: String) {
    Row(Modifier.padding(horizontal = 20.dp, vertical = 7.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Icon(icon, 18, theme.accentT, Modifier.padding(top = 2.dp))
        Txt(text, 14.5f, theme.fg)
    }
}

@Composable
private fun StepRow(stateOf: String, title: String, detail: String = "", right: String = "") {
    Row(Modifier.padding(horizontal = 20.dp, vertical = 7.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        val mark = Modifier.size(22.dp)
        when (stateOf) {
            "done" -> Box(mark.background(theme.okS, CircleShape), contentAlignment = Alignment.Center) { Icon("check", 14, theme.okT) }
            "failed" -> Box(mark.background(theme.critS, CircleShape), contentAlignment = Alignment.Center) { Icon("x", 14, theme.critT) }
            "running" -> Box(mark.background(theme.accentSoft, CircleShape), contentAlignment = Alignment.Center) { Txt("…", 14f, theme.accentT) }
            else -> Box(mark.border(2.dp, theme.fg.copy(alpha = 0.16f), CircleShape))
        }
        Column(Modifier.weight(1f)) {
            Txt(title, 15f, if (stateOf == "pending") theme.mute else theme.fg)
            if (detail.isNotEmpty()) Txt(detail, 12.5f, if (stateOf == "failed") theme.critT else theme.mute)
        }
        if (right.isNotEmpty()) Txt(right, 12.5f, theme.mute, mono = true)
    }
}

@Composable
private fun UpdatesSheets(state: ShellState, model: UpdatesModel, shown: UpdatesSheet, close: () -> Unit, open: (UpdatesSheet) -> Unit) {
    val scope = LocalAppScope.current
    val info = model.info
    val server = info?.server
    when (shown) {
        UpdatesSheet.Notes -> SheetFrame(L("upd.notes.title"), close, versionLabel(server?.notesVersion ?: server?.available), large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
            if (server?.notes.isNullOrEmpty()) PageNote(L("upd.notes.empty"))
            server?.notes?.forEach { line ->
                Row(Modifier.padding(horizontal = 20.dp, vertical = 6.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Box(Modifier.padding(top = 7.dp).size(6.dp).background(theme.accent, CircleShape))
                    Txt(line, 14.5f, theme.fg)
                }
            }
        }
        UpdatesSheet.ConfirmServer -> SheetFrame(L("upd.confirm.title"), close, server?.let { "${versionLabel(it.current)} → ${versionLabel(it.available)}" }, large = true, footer = {
            ShortButton(L("common.cancel"), onClick = close)
            ShortButton(L("upd.confirm.do"), primary = true, busy = model.working, enabled = server?.canUpdate == true) {
                scope.launch { if (model.updateServer()) open(UpdatesSheet.ServerRun) }
            }
        }) {
            Point("disk", L("upd.confirm.backup"))
            Point("rotate", L("upd.confirm.restart"))
            Point("shield", L("upd.confirm.rollback"))
            Point("file", L("upd.confirm.audit"))
            server?.migrations?.pending?.takeIf { it > 0 }?.let { Point("layers", L("upd.migrations.pending", it)) }
            ErrorLine(model.error)
        }
        UpdatesSheet.ServerRun -> {
            val run = model.run
            val running = run.isRunning || (model.reconnecting && !run.hasOutcome)
            val title = if (running) L("upd.run.title") else when (run.state) {
                "done" -> L("upd.run.done")
                "failed", "rolled_back" -> L("upd.run.failed")
                else -> L("upd.run.title")
            }
            SheetFrame(
                title, close, if (run.to.isEmpty()) null else "${versionLabel(run.from)} → ${versionLabel(run.to)}", closable = !running, large = true,
                footer = if (running) null else ({ ShortButton(L("common.close"), primary = true, onClick = close) }),
            ) {
                val steps = run.steps.ifEmpty { listOf("verify", "backup", "stop", "replace", "migrate", "start").map { UpdateStep(it, "pending") } }
                steps.forEach { step ->
                    val took = if (step.state == "done" && step.finishedMs > step.startedMs && step.startedMs > 0) String.format(Locale.US, "%.1f s", (step.finishedMs - step.startedMs) / 1000.0) else ""
                    StepRow(step.state, serverStep(step.id), right = took)
                }
                if (model.reconnecting && running) NoteBlock(L("upd.run.reconnecting"))
                when (run.state) {
                    "done" -> NoteBlock(L("upd.outcome.done", versionLabel(run.to)), NoteTone.OK, "check")
                    "rolled_back" -> NoteBlock(L("upd.outcome.rolledBack", versionLabel(run.to), versionLabel(run.from)), NoteTone.WARN, "alert")
                    "failed" -> NoteBlock(L("upd.outcome.failed", versionLabel(run.to)) + (if (run.error.isEmpty()) "" else " " + run.error), NoteTone.WARN, "alert")
                }
            }
        }
        is UpdatesSheet.Rollout -> {
            val n = shown.ids.size
            SheetFrame(L("upd.rollout.title", n), close, info?.let { "→ " + versionLabel(it.agentsTarget) }, large = true, footer = {
                ShortButton(L("common.cancel"), onClick = close)
                ShortButton(L("upd.rollout.do", n), primary = true, busy = model.working, enabled = n > 0) { scope.launch { if (model.updateAgents(shown.ids)) close() } }
            }) {
                if (n > 1) {
                    SectionCaption(L("upd.rollout.order"))
                    RolloutMode.entries.forEach { m -> ChoiceCard(L("upd.mode.${m.wire}"), L("upd.mode.${m.wire}.hint"), model.mode == m) { model.mode = m } }
                    SwitchLine(L("upd.rollout.stop"), model.stopOnError) { model.stopOnError = !model.stopOnError }
                }
                PageNote(L("upd.rollout.hint"))
                ErrorLine(model.error)
            }
        }
        is UpdatesSheet.Agent -> {
            val a = model.agent(shown.id) ?: return
            SheetFrame(a.name, close, a.address.ifEmpty { null }, large = true, footer = {
                if (a.canUpdate) ShortButton(L("upd.panel.update"), primary = true) { open(UpdatesSheet.Rollout(listOf(a.id))) }
                else ShortButton(L("common.close"), onClick = close)
            }) {
                val stateText = when (a.status) {
                    "current" -> L("upd.row.current", versionLabel(a.version))
                    "available" -> L(if (a.online) "upd.badge.new" else "upd.badge.offline")
                    "failed", "queued", "rollback", "unsupported" -> L("upd.badge.${a.status}")
                    else -> agentStep(a.stepId)
                }
                FactRow(L("upd.agent.system"), a.os.ifEmpty { "—" })
                FactRow(L("upd.agent.version"), versionLabel(a.version), mono = true)
                FactRow(L("upd.agent.target"), versionLabel(a.target ?: info?.agentsTarget), mono = true)
                FactRow(L("upd.agent.state"), stateText, color = if (a.status == "failed") theme.critT else theme.fg)
                if (a.steps.isNotEmpty()) {
                    SectionCaption(L("upd.agent.steps"))
                    a.steps.forEach { step -> StepRow(step.state, agentStep(step.id), step.detail) }
                }
                if (a.message.isNotEmpty() && a.status == "failed") NoteBlock(a.message, NoteTone.WARN, "alert")
                if (a.rollbackAt > 0) NoteBlock(L("upd.agent.rollbackAt", logTime(a.rollbackAt)))
                if (a.manual) NoteBlock(L("upd.agent.manual"), NoteTone.WARN)
                if (!a.online && a.status == "available") NoteBlock(L("upd.agent.offline"), NoteTone.WARN)
            }
        }
        is UpdatesSheet.History -> {
            val h = info?.history?.firstOrNull { it.id == shown.id } ?: return
            SheetFrame(historyTitle(h), close, stamp(h.ts), large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
                Row(Modifier.padding(horizontal = 20.dp, vertical = 6.dp)) { TextBadge(historyStatus(h.status), historyTone(h.status)) }
                if (h.detail.isNotEmpty()) SelectionContainer { Txt(h.detail, 12.5f, theme.fg2, Modifier.padding(horizontal = 20.dp, vertical = 8.dp), mono = true) }
            }
        }
    }
}
