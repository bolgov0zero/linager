package app.linager.android.ui

import app.linager.android.core.KeyExchange
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.*
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*

/** The page of a server: one section on the whole screen. The sections are in the menu. */
@Composable
fun ServerPage(state: ShellState, card: ServerCard) {
    val shown = if (state.pageSection in state.sections(card)) state.pageSection else ServerSection.OVERVIEW
    val scope = LocalAppScope.current
    val ui = remember(card.id) { ServerUi(state, card.id, scope) }
    // what is picked or asked in one section is not carried to another
    remember(shown) {
        ui.selection.end()
        ui.popups.hide()
    }
    // the page keeps itself fresh: every 15 seconds; the chart of the last hour hardly changes within a minute
    LaunchedEffect(card.id) {
        var round = 0
        while (true) {
            state.load(card.id, chart = round % 4 == 0)
            round++
            delay(15_000)
        }
    }
    Column(Modifier.fillMaxSize()) {
        ScreenHeader(state, null, showsServer = false, title = {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                LevelDot(levelOf(card), size = 10)
                Txt(card.name, 30f, theme.fg, Modifier.weight(1f, fill = false), weight = FontWeight.Bold, tracking = -0.6f, lines = 1, shrink = 0.7f)
                Txt(L(shown.key), 14f, theme.mute, lines = 1)
            }
        }) {
            if (ui.selection.multi) IconButton("check", on = true) { ui.selection.end() }
        }
        Box(Modifier.fillMaxSize()) {
            key(shown) {
                when (shown) {
                    ServerSection.OVERVIEW -> PullRefresh({ state.model.refresh(); state.load(card.id, chart = true) }) { Overview(ui, card) }
                    ServerSection.METRICS -> MetricsPage(ui)
                    ServerSection.SERVICES -> ServicesPage(ui)
                    ServerSection.PROCESSES -> ProcessesPage(ui)
                    ServerSection.LOGS -> LogsPage(ui)
                    ServerSection.UPDATES -> UpdatesPage(ui)
                    ServerSection.FILES -> FilesPage(ui)
                    ServerSection.DISK -> DiskPage(ui)
                    ServerSection.NETWORK -> NetworkPage(ui)
                    ServerSection.MANAGE -> WinManagePage(ui)
                    ServerSection.FIREWALL -> FirewallPage(ui)
                    ServerSection.SECURITY -> SecurityPage(ui)
                    ServerSection.USERS -> UsersPage(ui)
                    ServerSection.DOCKER -> DockerPage(ui)
                    ServerSection.VIRT -> VirtPage(ui)
                }
            }
        }
    }
    ui.popups.Layer()
}

private suspend fun ShellState.load(id: String, chart: Boolean) {
    try {
        val fresh = model.page { it.serverDetail(id) }
        if (pageId != id) return
        detail = fresh
        pageFailure = null
        // the chart is a gentle extra: when it cannot be had the overview stays as it is
        if (chart || network.isEmpty()) {
            val history = model.page { it.history(id) }
            if (pageId == id) network = history.points
        }
    } catch (e: LinagerError) {
        if (pageId == id && detail == null) pageFailure = e
    }
}

@Composable
fun PageBlock(title: String, content: @Composable ColumnScope.() -> Unit) {
    Column(Modifier.fillMaxWidth()) {
        Caption(title, Modifier.padding(start = 20.dp, end = 20.dp, top = 22.dp, bottom = 6.dp))
        content()
    }
}

@Composable
private fun Overview(ui: ServerUi, card: ServerCard) {
    val state = ui.state
    val context = LocalContext.current
    val scope = LocalAppScope.current
    val detail = state.detail?.takeIf { it.id == card.id }
    val s = detail?.sample
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).navigationBarsPadding().padding(bottom = 60.dp)) {
        if (!card.online) {
            Row(
                Modifier.padding(start = 20.dp, end = 20.dp, top = 10.dp).fillMaxWidth().background(theme.critS, rounded(16)).padding(14.dp),
                horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon("alert", 18, theme.critT)
                Txt(offlineText(card), 14f, theme.critT)
            }
        }
        Tiles(ui, card)

        if (card.online && s != null) {
            PageBlock(L("srv.load")) {
                MeterRow(L("m.cpu"), percent(s.cpu), s.cpu)
                val memory = if (s.memTotal > 0) " · ${size(s.memUsed)} / ${size(s.memTotal)}" else ""
                MeterRow(L("m.ram"), percent(s.memPct) + memory, s.memPct)
                // every file system of the server
                if (s.disks.isEmpty()) MeterRow(L("m.disk"), percent(s.diskPct), s.diskPct)
                else s.disks.forEach { MeterRow(L("m.disk"), "${percent(it.pct)} · ${it.mount}", it.pct) }
                Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically) {
                    Txt(L("m.net"), 13f, theme.mute)
                    Txt("↓ ${rate(s.rxBps)}   ↑ ${rate(s.txBps)}", 15f, theme.fg, Modifier.weight(1f), weight = FontWeight.Medium, lines = 1, align = TextAlign.End)
                }
                if (state.network.size > 1) {
                    // the last hour in a card with a popover, as the charts of the metrics
                    var shared by remember(card.id) { mutableStateOf<Long?>(null) }
                    val rx = Line(state.network.map { it.ts to it.rxAvg }, theme.accent)
                    val tx = Line(state.network.map { it.ts to it.txAvg }, theme.warn)
                    MetricChart(
                        L("srv.net"), { rate(it) }, rateTop(rx, tx), listOf(rx, tx), long = false, shared = shared, pick = { shared = it },
                        legend = listOf(L("srv.net.rx"), L("srv.net.tx")), axis = 56,
                    )
                }
            }
        } else if (card.online && detail == null) {
            val failure = state.pageFailure
            if (failure != null) Txt(errorText(failure), 14f, theme.critT, Modifier.padding(20.dp))
            else Txt("…", 24f, theme.mute, Modifier.fillMaxWidth().padding(top = 30.dp), align = TextAlign.Center)
        }

        PageBlock(L("srv.system")) {
            val system = detail?.system
            FactRow(L("srv.os"), shortOs(system?.os?.ifEmpty { null } ?: card.os))
            if (system != null) {
                if (system.kernel.isNotEmpty()) FactRow(L("srv.kernel"), system.kernel)
                if (system.arch.isNotEmpty()) FactRow(L("srv.arch"), system.arch)
                if (system.cpuModel.isNotEmpty()) FactRow(L("srv.cpu"), system.cpuModel)
            }
            FactRow(L("srv.address"), card.address, mono = true)
            if (s != null && card.online) FactRow(L("srv.uptime"), formatDuration(s.uptime, Strings.ru))
            val agent = detail?.agentVersion?.ifEmpty { null } ?: card.agentVersion
            if (agent.isNotEmpty()) FactRow(L("srv.agent"), agent)
            val kex = detail?.kex.orEmpty()
            if (kex.isNotEmpty() && card.online) {
                val hybrid = KeyExchange.isHybrid(kex)
                FactRow(L("srv.link"), if (hybrid) L("kex.hybrid") else L("kex.classic", KeyExchange.name(kex)), color = if (hybrid) theme.fg else theme.warnT)
            }
            state.folders.firstOrNull { it.id == card.folderId }?.let { FactRow(L("srv.folder"), it.name) }
            if (s != null && card.online) {
                if (s.load.size >= 3) {
                    FactRow(L(if (s.hostLoad) "srv.loadAvgHost" else "srv.loadAvg"), s.load.take(3).joinToString(" · ") { String.format(java.util.Locale.US, "%.2f", it) })
                }
                if (s.procs > 0) FactRow(L("srv.procs"), "${s.procs}")
                if (s.swapTotal > 0) FactRow(L("srv.swap"), "${size(s.swapUsed)} / ${size(s.swapTotal)}")
            }
        }

        val chips = chipsFor(card, state.model.agentFlags[card.id])
        PageBlock(L("srv.attention")) {
            if (chips.isEmpty()) StateLine({ TextBadge(L("srv.ok"), BadgeTone.OK) }, L("srv.allGood"))
            else chips.forEach { StateLine({ StateChip(it) }, chipWords(it)) }
        }

        val web = state.model.webResources.filter { it.serverId == card.id }
        if (web.isNotEmpty()) {
            PageBlock(L("srv.web")) {
                web.forEach { Box(Modifier.padding(horizontal = 8.dp).press(rounded(14)) { state.openWeb(it, context, scope) }) { WebRow(it, false) } }
            }
        }
        if (card.tags.isNotEmpty()) PageBlock(L("srv.tags")) {
            Row(Modifier.padding(horizontal = 20.dp, vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                card.tags.forEach { tag ->
                    Row(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalAlignment = Alignment.CenterVertically) {
                        TagMark(tag)
                        Txt(tag.name, 13.5f, theme.fg2)
                    }
                }
            }
        }
        val note = detail?.note.orEmpty()
        if (note.isNotEmpty()) {
            PageBlock(L("srv.note")) { Txt(note.replace(Regex("(?m)^[-*] "), "•  "), 14.5f, theme.fg, Modifier.padding(horizontal = 20.dp)) }
        }
    }
}

private fun percent(v: Double) = "${Math.round(v)}%"

private fun size(bytes: Long) = formatBytes(bytes, 1000, Strings.ru)

/** The ways to connect and the restart. */
@Composable
private fun Tiles(ui: ServerUi, card: ServerCard) {
    val state = ui.state
    val restart = rememberRestart(state)
    val session = state.model.session
    val context = LocalContext.current
    val scope = LocalAppScope.current
    // what the account may not do and the server does not have is not shown
    val tiles = buildList {
        if (session?.can("terminal") == true) add(Triple("terminal", "kind.terminal", ConnectKind.TERMINAL))
        if (session?.can("desktop") == true && ConnectKind.RDP.offers(card)) add(Triple("monitor", "kind.rdp", ConnectKind.RDP))
        if (session?.can("assistant") == true && ConnectKind.ASSISTANT.offers(card)) add(Triple("buoy", "kind.assistant", ConnectKind.ASSISTANT))
        if (state.isAdmin) add(Triple("power", "srv.reboot.tile", null))
    }
    if (tiles.isEmpty()) return
    Row(Modifier.padding(start = 20.dp, end = 20.dp, top = 14.dp).fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        tiles.forEach { (icon, key, kind) ->
            val first = kind == ConnectKind.TERMINAL
            val color = if (first) theme.accentT else if (kind == null) theme.critT else theme.fg2
            Column(
                Modifier.weight(1f).height(54.dp).alpha(if (card.online) 1f else 0.45f)
                    .background(if (first) theme.accentSoft else theme.chip, rounded(14)).press(rounded(14), enabled = card.online) { when (kind) {
                        ConnectKind.TERMINAL -> state.openTerminal(card, context, scope)
                        null -> restart(card)
                        ConnectKind.ASSISTANT -> state.openAssistant(card, context, scope)
                        ConnectKind.RDP -> state.openRdp(card)
                    }
                },
                horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center,
            ) {
                Icon(icon, 19, color)
                Spacer(Modifier.height(3.dp))
                Txt(L(key), 11.5f, color, lines = 1)
            }
        }
        // the tiles keep the width of a quarter, as on the iPhone
        repeat(4 - tiles.size) { Spacer(Modifier.weight(1f)) }
    }
}

/**
 * The restart of a server: it is confirmed with the face or the finger of the person, or with the name of the server typed
 * (ios/App/Shell/Danger.swift).
 */
@Composable
fun rememberRestart(state: ShellState): (ServerCard) -> Unit {
    val unlocker = LocalLock.current?.second
    val scope = LocalAppScope.current
    var naming by remember { mutableStateOf<ServerCard?>(null) }
    fun restart(card: ServerCard) {
        scope.launch {
            try {
                state.model.page { it.call("POST", serverPath(card.id, "reboot"), json(Confirmed())) }
                state.say(L("srv.danger.rebooting", card.name))
            } catch (e: LinagerError) {
                state.say(errorText(e))
            }
        }
    }
    naming?.let { card -> NameSheet(card, { naming = null }) { restart(card) } }
    return { card ->
        if (unlocker == null) naming = card
        else unlocker.presence(L("danger.reason.reboot", card.name)) {
            if (it == Presence.CONFIRMED) restart(card) else if (it == Presence.NEEDS_NAME) naming = card
        }
    }
}

/** The name of the server is typed where the phone cannot ask for a face or a finger. */
@Composable
private fun NameSheet(card: ServerCard, close: () -> Unit, confirm: () -> Unit) {
    var typed by remember { mutableStateOf("") }
    val matches = typed.trim() == card.name
    SheetFrame(L("srv.danger.reboot"), close) {
        Txt(L("danger.reboot.text", card.name), 15f, theme.fg2, Modifier.padding(horizontal = 20.dp))
        Field("", typed, { typed = it }, prompt = card.name, mono = true, first = true)
        Txt(L("danger.typeName", card.name), 12.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 4.dp))
        Box(Modifier.padding(horizontal = 20.dp, vertical = 10.dp)) {
            PrimaryButton(L("srv.danger.reboot.do"), enabled = matches, danger = true) {
                close()
                confirm()
            }
        }
    }
}

@Composable
private fun MeterRow(title: String, value: String, v: Double) {
    Column(Modifier.padding(horizontal = 20.dp, vertical = 9.dp), verticalArrangement = Arrangement.spacedBy(7.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Txt(title, 13f, theme.mute, lines = 1)
            Txt(value, 15f, theme.fg, Modifier.weight(1f), weight = FontWeight.Medium, lines = 1, align = TextAlign.End)
        }
        MeterBar(v, height = 4.dp)
    }
}

@Composable
private fun StateLine(badge: @Composable () -> Unit, text: String) {
    Row(Modifier.padding(horizontal = 20.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Box(Modifier.width(60.dp)) { badge() }
        Txt(text, 14.5f, theme.fg)
    }
}
