package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlin.math.abs
import kotlin.math.roundToInt
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

// Settings, Server health (ios/App/Admin/ServerHealthPage.swift): the machine the Linager server runs on. The tabs stand over what scrolls, the charts
// are those of the metrics of a server, with the same tooltip.

private fun issueTitle(i: HealthIssue) = when (i.key) {
    "disk" -> L("health.issue.disk", L("health.disk." + i.subject.ifEmpty { "database" }), i.value.roundToInt())
    "memory" -> L("health.issue.memory", i.value.roundToInt())
    "cpu" -> L("health.issue.cpu", i.value.roundToInt())
    "pool" -> L("health.issue.pool", i.subject.removePrefix("linager-"), i.value.roundToInt())
    else -> L("health.issue.paused")
}

private fun issueDetail(i: HealthIssue) = when (i.key) {
    "pool" -> L("health.issue.pool.limit", i.limit.roundToInt())
    "metrics_paused" -> L("health.issue.paused.detail")
    else -> L("health.issue.limit", i.limit.roundToInt())
}

private fun growth(g: Long?) = if (g == null) L("health.db.growUnknown") else L("health.db.grow", (if (g >= 0) "+" else "−") + sizeText(abs(g)))

/** 0 fine, 1 a warning, 2 critical. */
private fun diskLevel(d: HealthDisk, t: HealthThresholds) = if (d.freePercent < 5) 2 else if (d.freePercent < t.diskFree) 1 else 0

@Composable
fun AdminHealthPage(state: ShellState) {
    val model = state.admin.health
    // the page asks by itself while it is looked at
    LaunchedEffect(model, model.period) {
        while (true) {
            model.load()
            delay(30_000)
        }
    }
    val h = model.health
    Column(Modifier.fillMaxSize()) {
        SegBar(listOf("load" to L("health.tab.load"), "db" to L("health.tab.db"), "limits" to L("health.limits")), model.tab) { model.tab = it }
        AdminScroll {
            model.error?.let { InlineError(problemText(it)) }
            if (h == null) {
                if (model.error == null) Txt("…", 24f, theme.mute, Modifier.padding(40.dp))
                return@AdminScroll
            }
            if (h.issues.isNotEmpty()) Issues(h.issues)
            when (model.tab) {
                "db" -> Database(h)
                "limits" -> Limits(model, h)
                else -> Load(model, h)
            }
        }
    }
}

/** One compact card; a tap on a line shows its small text. */
@Composable
private fun Issues(list: List<HealthIssue>) {
    var opened by remember { mutableStateOf("") }
    val crit = list.any { it.level == "crit" }
    Column(Modifier.padding(horizontal = 16.dp, vertical = 8.dp).fillMaxWidth().clip(rounded(18)).background(if (crit) theme.critS else theme.warnS)) {
        list.forEachIndexed { n, i ->
            val id = i.key + "/" + i.subject
            val ink = if (i.level == "crit") theme.critT else theme.warnT
            if (n > 0) Box(Modifier.fillMaxWidth().height(1.dp).background(theme.line))
            Row(Modifier.fillMaxWidth().press { opened = if (opened == id) "" else id }.padding(horizontal = 13.dp, vertical = 9.dp), horizontalArrangement = Arrangement.spacedBy(9.dp)) {
                Icon(if (i.level == "crit") "alert" else "info", 16, ink)
                Column(Modifier.weight(1f)) {
                    Txt(issueTitle(i), 13.5f, ink, weight = FontWeight.Medium, lines = if (opened == id) 3 else 1)
                    if (opened == id) Txt(issueDetail(i), 12.5f, ink)
                }
                Icon(if (opened == id) "up" else "down", 16, ink)
            }
        }
    }
}

@Composable
private fun RowScope.Tile(icon: String, title: String, value: String, sub: String, percent: Double, level: Int) {
    val ink = if (level == 2) theme.critT else if (level == 1) theme.warnT else theme.fg
    val edge = if (level == 2) theme.crit.copy(alpha = 0.5f) else if (level == 1) theme.warn.copy(alpha = 0.5f) else theme.line
    Column(Modifier.weight(1f).background(theme.fg.copy(alpha = 0.04f), rounded(22)).border(1.dp, edge, rounded(22)).padding(horizontal = 14.dp, vertical = 12.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(7.dp)) {
            Icon(icon, 15, theme.mute)
            Txt(title.uppercase(), 11f, theme.mute, lines = 1, tracking = 0.9f, shrink = 0.8f)
        }
        Txt(value, 24f, ink, weight = FontWeight.Bold, lines = 1, shrink = 0.6f)
        Txt(sub, 12.5f, theme.mute, lines = 1, shrink = 0.8f)
        MeterBar(percent, Modifier.padding(top = 6.dp))
    }
}

@Composable
private fun ColumnScope.Load(model: HealthModel, h: ServerHealth) {
    var shared by remember { mutableStateOf<Long?>(null) }
    val disk = h.databaseDisk
    Column(Modifier.padding(horizontal = 16.dp, vertical = 4.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Tile("cpu", L("health.cpu"), "${h.host.cpu.roundToInt()}%", L("health.cpu.sub", h.host.cores), h.host.cpu, if (h.host.cpu >= h.thresholds.cpu) 1 else 0)
            Tile("cpu", L("health.memory"), "${h.host.memPct.roundToInt()}%", L("health.of", sizeText(h.host.memUsed), sizeText(h.host.memTotal)), h.host.memPct,
                if (h.host.memPct >= 95) 2 else if (h.host.memPct >= h.thresholds.memory) 1 else 0)
        }
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Tile("disk", L("health.disk.database"), disk?.let { sizeText(it.free) } ?: "—", disk?.let { L("health.disk.freePct", it.freePercent.roundToInt()) } ?: "—",
                disk?.let { 100 - it.freePercent } ?: 0.0, disk?.let { diskLevel(it, h.thresholds) } ?: 0)
            Tile("layers", L("health.database"), sizeText(h.database.size), growth(h.database.growDay), 0.0, 0)
        }
    }
    SegBar(listOf("1h" to L("health.period.1h"), "24h" to L("health.period.24h")), model.period) { model.period = it }
    val long = model.period == "24h"
    if (h.history.ts.size >= 2) {
        fun stats(values: List<Double>) = MetricStats(values.minOrNull() ?: 0.0, if (values.isEmpty()) 0.0 else values.average(), 0.0, values.maxOrNull() ?: 0.0)
        MetricChart(L("health.cpu"), { "${it.roundToInt()}%" }, 100.0, listOf(Line(h.history.ts.zip(h.history.cpu), theme.accent)), long, shared, { shared = it }, stats(h.history.cpu))
        MetricChart(L("health.memory"), { "${it.roundToInt()}%" }, 100.0, listOf(Line(h.history.ts.zip(h.history.mem), theme.ok)), long, shared, { shared = it }, stats(h.history.mem))
    } else {
        FootNote(L("health.collecting"))
    }
    val disks = h.disks.orEmpty()
    if (disks.isNotEmpty()) {
        BlockTitle(L("health.disks"))
        disks.forEach { d ->
            Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 9.dp)) {
                Row {
                    Txt(L("health.disk." + d.key), 15f, theme.fg, Modifier.weight(1f), weight = FontWeight.Medium, lines = 1)
                    Txt(L("health.disk.left", sizeText(d.free)), 13f, theme.fg2, lines = 1)
                }
                Txt(d.path, 11.5f, theme.mute, mono = true, lines = 1)
                MeterBar(100 - d.freePercent, Modifier.padding(top = 6.dp), height = 4.dp)
            }
        }
    }
    FootNote(L("health.history.note"))
}

@Composable
private fun ColumnScope.Database(h: ServerHealth) {
    val parts = listOf(Triple("health.db.metrics", h.database.metrics, theme.accent), Triple("health.db.audit", h.database.audit, theme.accent.copy(alpha = 0.45f)), Triple("health.db.other", h.database.other, theme.off))
    BlockTitle("PostgreSQL " + h.database.version)
    Row(Modifier.padding(horizontal = 20.dp), verticalAlignment = Alignment.Bottom, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Txt(sizeText(h.database.size), 36f, theme.fg, weight = FontWeight.Bold, lines = 1)
        Txt(growth(h.database.growDay), 13f, theme.mute, Modifier.padding(bottom = 6.dp), lines = 1)
    }
    Row(Modifier.padding(horizontal = 20.dp, vertical = 6.dp).fillMaxWidth().height(9.dp).clip(Capsule).background(theme.track), horizontalArrangement = Arrangement.spacedBy(2.dp)) {
        parts.forEach { (_, size, color) ->
            val share = if (h.database.size > 0) size.toFloat() / h.database.size else 0f
            if (share > 0f) Box(Modifier.weight(share).fillMaxHeight().background(color))
        }
    }
    parts.forEach { (key, size, color) ->
        Row(Modifier.padding(horizontal = 20.dp, vertical = 5.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(9.dp)) {
            Box(Modifier.size(9.dp).background(color, rounded(3)))
            Txt(L(key), 14.5f, theme.fg, Modifier.weight(1f), lines = 1)
            Txt(sizeText(size), 14f, theme.mute, lines = 1)
        }
    }
    BlockTitle(L("health.connections", h.database.connections, h.database.maxConnections))
    h.pools.forEach { p ->
        Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 7.dp), verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f)) {
                Txt(p.name, 15f, theme.fg, mono = true, lines = 1)
                Txt(L("health.pool." + p.short), 12.5f, theme.mute, lines = 1)
            }
            Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Txt(L("health.of", "${p.used}", "${p.max}"), 13f, theme.fg2, lines = 1)
                if (p.waitsDay > 0) TextBadge(L("health.pool.waits", p.waitsDay), if (p.waitsHour > h.thresholds.poolWaits) BadgeTone.WARN else BadgeTone.MUTE)
            }
        }
    }
    BlockTitle(L("health.process"))
    SheetFact(L("health.proc.version"), h.process.version)
    SheetFact(L("health.proc.uptime"), formatDuration(h.process.uptime, Strings.ru))
    SheetFact(L("health.proc.cpu"), String.format(java.util.Locale.US, "%.1f%%", h.process.cpu))
    SheetFact(L("health.proc.rss"), sizeText(h.process.rss))
    SheetFact(L("health.proc.goroutines"), "${h.process.goroutines}")
    SheetFact(L("health.proc.files"), L("health.of", "${h.process.files}", "${h.process.filesMax}"))
    SheetFact(L("health.proc.agents"), L("health.of", "${h.agents.online}", "${h.agents.total}"))
    SheetFact(L("health.proc.windows"), "${h.windows}")
    SheetFact(L("health.proc.longest"), L("health.seconds", String.format(java.util.Locale.US, "%.1f", h.database.longestQuery)))
    SheetFact(L("health.proc.writing"), L(if (h.database.writing) "health.writing.on" else "health.writing.off"))
}

@Composable
private fun ColumnScope.Limits(model: HealthModel, h: ServerHealth) {
    val scope = LocalAppScope.current
    // what is typed; empty for a limit that was not touched
    val typed = remember { mutableStateMapOf<String, String>() }
    val saved = h.thresholds
    val rows = listOf(
        Triple("disk_free", saved.diskFree, "%"), Triple("memory", saved.memory, "%"), Triple("cpu", saved.cpu, "%"),
        Triple("cpu_minutes", saved.cpuMinutes, L("health.unit.min")), Triple("pool_waits", saved.poolWaits, L("health.unit.times")),
    )
    rows.forEach { (key, value, unit) ->
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f).padding(start = 20.dp, top = 8.dp, bottom = 8.dp)) {
                Txt(L("health.limit.$key"), 15f, theme.fg, weight = FontWeight.Medium)
                Txt(L("health.limit.$key.hint") + " ($unit)", 12.5f, theme.mute)
            }
            Field("", typed[key] ?: "$value", { v -> typed[key] = v.filter(Char::isDigit).take(4) }, Modifier.width(110.dp), number = true)
        }
    }
    SwitchLine(L("health.limit.problems"), saved.problems, enabled = !model.working) { scope.launch { model.save(saved.copy(problems = !saved.problems)) } }
    SwitchLine(L("health.limit.audit"), saved.audit, enabled = !model.working) { scope.launch { model.save(saved.copy(audit = !saved.audit)) } }
    if (typed.isNotEmpty()) {
        fun of(key: String, was: Int) = typed[key]?.toIntOrNull() ?: if (typed.containsKey(key)) 0 else was
        val next = saved.copy(diskFree = of("disk_free", saved.diskFree), memory = of("memory", saved.memory), cpu = of("cpu", saved.cpu),
            cpuMinutes = of("cpu_minutes", saved.cpuMinutes), poolWaits = of("pool_waits", saved.poolWaits))
        Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            ShortButton(L("common.cancel")) { typed.clear() }
            ShortButton(L("common.save"), primary = true, busy = model.working, enabled = next.isValid) { scope.launch { if (model.save(next)) typed.clear() } }
        }
    }
    FootNote(L("health.limits.note"))
}
