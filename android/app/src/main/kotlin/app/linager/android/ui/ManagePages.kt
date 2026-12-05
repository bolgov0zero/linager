package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.linager.android.core.*

// Services and processes (ios/App/Server/ManageSections.swift).

fun copyText(context: android.content.Context, text: String) {
    val board = context.getSystemService(android.content.ClipboardManager::class.java)
    board.setPrimaryClip(android.content.ClipData.newPlainText("Linager", text))
}

@Composable
fun StateDot(color: androidx.compose.ui.graphics.Color) {
    Box(Modifier.size(9.dp).background(color, CircleShape))
}

private fun actionTitle(action: String) = L("srv.svc.act.$action")

private fun ServerUi.serviceAction(list: List<ServiceUnit>, action: String, confirm: Boolean, done: Load<*>) {
    run {
        val worked = mutableListOf<String>()
        for (u in list) {
            try {
                act("POST", "services/${pathPart(u.name)}/$action", json(ConfirmFlag(confirm)))
                worked += u.shortName
            } catch (e: LinagerError.ConfirmRequired) {
                popups.ask(L("srv.svc.confirm", actionTitle(action), u.shortName), L("srv.svc.dangerous"), actionTitle(action)) {
                    serviceAction(listOf(u), action, true, done)
                }
            } catch (e: LinagerError) {
                say(errorText(e))
            }
        }
        if (worked.isNotEmpty()) say(L("srv.svc.done", actionTitle(action), worked.joinToString(", ")))
        done.reload()
    }
}

@Composable
fun ServicesPage(ui: ServerUi) {
    val context = LocalContext.current
    val load = loading(5) { ui.get<ServiceList>("services").services }
    var query by remember { mutableStateOf("") }
    var filter by remember { mutableStateOf(ServiceFilter.ALL) }
    val all = load.data.orEmpty()
    val rows = remember(load.data, query, filter) { arrange(all, query, filter) }
    ui.selection.keep(all.map { it.name })
    Box(Modifier.fillMaxSize()) {
        SectionList(load) {
            item {
                ToolChips(
                    listOf(ServiceFilter.ALL to L("srv.svc.f.all"), ServiceFilter.RUNNING to L("srv.svc.f.running"), ServiceFilter.FAILED to L("srv.svc.f.failed"), ServiceFilter.STOPPED to L("srv.svc.f.stopped")),
                    filter,
                ) { filter = it }
                InlineSearch(query, L("srv.svc.search")) { query = it }
            }
            if (rows.isEmpty()) item { Column { EmptyNote("search", L("ui.noResults")) } }
            items(rows, key = { it.name }) { u ->
                SwipeRow(u.name, ui.selection) {
                    ManageRecord(
                        u.shortName, u.description, if (u.enabled == "enabled") L("srv.svc.autostart") else null,
                        lead = { StateDot(if (u.isFailed) theme.crit else if (u.isRunning) theme.ok else theme.off) },
                    ) {
                        val word = if (u.isFailed) "failed" else if (u.isRunning) "running" else if (u.active == "activating") "starting" else "stopped"
                        TextBadge(L("srv.svc.$word"), if (u.isFailed) BadgeTone.BAD else if (u.isRunning) BadgeTone.OK else BadgeTone.MUTE)
                    }
                }
            }
            if (rows.isNotEmpty()) item { PageNote(L("srv.svc.count", rows.size, all.count { it.isFailed })) }
        }
        fun request(ids: List<String>, action: String) {
            val list = all.filter { it.name in ids }
            if (list.isEmpty()) return
            ui.selection.end()
            if (action == "stop" || action == "disable") {
                ui.popups.ask(L("srv.svc.confirm", actionTitle(action), list.joinToString(", ") { it.shortName }), button = actionTitle(action)) {
                    ui.serviceAction(list, action, false, load)
                }
            } else ui.serviceAction(list, action, false, load)
        }
        fun act(icon: String, action: String, destructive: Boolean = false) = PanelAction(icon, actionTitle(action), destructive) { request(it, action) }
        ActionPanel(
            ui.selection, ui.popups, listOf(act("rotate", "restart"), act("square", "stop", true), act("play", "start")),
            listOf(
                act("zap", "enable"), act("power", "disable", true),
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

/** The panel of the picked stands over the button of the minimized terminals. */
fun dockLift(ui: ServerUi) = if (ui.state.connections.minimized.isEmpty()) 0 else 68

@Composable
fun ProcessesPage(ui: ServerUi) {
    val context = LocalContext.current
    var sort by remember { mutableStateOf(ui.state.recall("srv.proc.sort", "cpu")) }
    val load = loading(5, sort) { ui.get<ProcessList>("processes?sort=$sort&n=40") }
    val list = load.data?.processes.orEmpty()
    ui.selection.keep(list.map { "${it.pid}" })
    Box(Modifier.fillMaxSize()) {
        SectionList(load) {
            item {
                ToolChips(listOf("cpu" to L("srv.proc.cpu"), "mem" to L("srv.proc.mem"), "name" to L("srv.proc.name")), sort) {
                    sort = it
                    ui.state.keep("srv.proc.sort", it)
                }
            }
            items(list, key = { it.pid }) { p ->
                SwipeRow("${p.pid}", ui.selection) {
                    ManageRecord(
                        p.program.ifEmpty { "?" }, "PID ${p.pid} · ${p.user} · " + L("srv.proc.mem2", Math.round(p.memPct).toInt(), sizeText(p.rss)),
                        p.cmd.takeIf { it != p.program },
                    ) {
                        val color = when (meter(p.cpu)) {
                            MeterLevel.OK -> theme.fg2
                            MeterLevel.WARN -> theme.warnT
                            MeterLevel.CRIT -> theme.critT
                        }
                        Txt(String.format(java.util.Locale.US, "%.1f%%", p.cpu), 14.5f, color, weight = FontWeight.Medium, lines = 1)
                    }
                }
            }
            item { PageNote(L("srv.proc.count", list.size, load.data?.total ?: 0)) }
        }
        val windows = ui.windows
        fun ask(ids: List<String>, signal: String) {
            val items = list.filter { "${it.pid}" in ids && it.pid > 1 }
            if (items.isEmpty()) return
            ui.selection.end()
            val kill = signal == "KILL"
            val names = items.joinToString(", ") { "${it.program} (${it.pid})" }
            ui.popups.ask(
                L(if (kill) "srv.proc.confirmKill" else "srv.proc.confirmTerm", names, items.size),
                L(if (kill) (if (windows) "srv.proc.winKillText" else "srv.proc.killText") else (if (windows) "srv.proc.winTermText" else "srv.proc.termText")),
                L(if (kill) (if (windows) "srv.proc.winKill" else "srv.proc.kill") else "srv.proc.term"),
            ) {
                ui.run {
                    for (p in items) {
                        try {
                            ui.act("POST", "processes/${p.pid}/kill", json(SignalBody(signal)))
                            ui.say(L("srv.proc.done", p.program))
                        } catch (e: LinagerError) {
                            ui.say(errorText(e))
                        }
                    }
                    load.reload()
                }
            }
        }
        ActionPanel(
            ui.selection, ui.popups,
            listOf(
                PanelAction("x", L("srv.proc.term")) { ask(it, "TERM") },
                PanelAction("zap", L(if (windows) "srv.proc.winKill" else "srv.proc.kill"), true) { ask(it, "KILL") },
            ),
            listOf(
                PanelAction("copy", L("srv.proc.copy")) { ids ->
                    copyText(context, list.filter { "${it.pid}" in ids }.joinToString("\n") { it.cmd })
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            ),
            lift = dockLift(ui),
        )
    }
}

fun sizeText(n: Long): String = if (n > 0) formatBytes(n, 1000, Strings.ru) else "—"

@Composable
fun DiskPage(ui: ServerUi) {
    val load = loading(15) { ui.get<DiskState>("disk") }
    var busy by remember { mutableStateOf<String?>(null) }
    fun title(kind: String): String {
        val key = "srv.disk.k." + kind.split('-').mapIndexed { i, w -> if (i == 0) w else w.replaceFirstChar { it.uppercase() } }.joinToString("")
        return L(key).takeIf { it != key } ?: kind
    }
    SectionScroll(load) {
        val disk = load.data!!
        BlockTitle(L("srv.disk.fs"))
        disk.filesystems.forEach { fs ->
            Column(Modifier.padding(horizontal = 20.dp, vertical = 10.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Row(Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        Txt(fs.mount, 16f, theme.fg, Modifier.weight(1f, fill = false), weight = FontWeight.Medium, lines = 1)
                        Txt(fs.fs, 12.5f, theme.mute, lines = 1)
                    }
                    val color = when (meter(fs.pct)) {
                        MeterLevel.OK -> theme.fg
                        MeterLevel.WARN -> theme.warnT
                        MeterLevel.CRIT -> theme.critT
                    }
                    Txt("${Math.round(fs.pct)}%", 16f, color, weight = FontWeight.Medium, lines = 1)
                }
                MeterBar(fs.pct, height = 4.dp)
                Row {
                    Txt(L("srv.disk.usage", sizeText(fs.used), sizeText(fs.total)), 12.5f, theme.mute, Modifier.weight(1f), lines = 1)
                    Txt(L("srv.disk.free", sizeText(fs.avail)), 12.5f, theme.mute, lines = 1)
                }
                if (fs.daysLeft > 0) {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                        Icon("chart", 14, theme.warnT)
                        Txt(L("srv.disk.forecast", Math.round(fs.daysLeft).toInt(), sizeText(fs.perDay.toLong())), 12.5f, theme.warnT)
                    }
                }
            }
        }
        if (disk.cleanup.isNotEmpty()) {
            BlockTitle(L("srv.disk.cleanup"))
            disk.cleanup.forEach { item ->
                ManageRecord(title(item.kind), L("srv.disk.frees", sizeText(item.frees))) {
                    val enabled = item.frees > 0 && busy == null
                    if (busy == item.kind) Txt("…", 18f, theme.mute)
                    else Box(
                        Modifier.height(36.dp).alpha(if (enabled) 1f else 0.45f).background(theme.accentSoft, Capsule).press(Capsule, enabled = enabled) {
                            ui.popups.ask(L("srv.disk.confirm", title(item.kind)), L("srv.disk.confirmText", sizeText(item.frees)), L("srv.disk.clean")) {
                                ui.run(failed = { busy = null; ui.say(errorText(it)) }) {
                                    busy = item.kind
                                    val result = ui.send<DiskCleanResult>("POST", "disk/clean", json(DiskCleanRequest(item.kind)), 600)
                                    busy = null
                                    ui.say(L("srv.disk.freed", sizeText(result.freed)))
                                    load.reload()
                                }
                            }
                        }.padding(horizontal = 14.dp),
                        contentAlignment = Alignment.Center,
                    ) { Txt(L("srv.disk.clean"), 14f, theme.accentT, weight = FontWeight.Medium, lines = 1) }
                }
            }
            PageNote(L("srv.disk.cleanupText"))
        }
    }
}
