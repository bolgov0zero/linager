package app.linager.android.ui

import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale

private val PERIODS = listOf("1h" to "srv.p.1h", "24h" to "srv.p.24h", "7d" to "srv.p.7d", "30d" to "srv.p.30d")

private fun locale() = Locale.forLanguageTag(Strings.language)

fun clock(ts: Long, pattern: String): String =
    DateTimeFormatter.ofPattern(pattern, locale()).withZone(ZoneId.systemDefault()).format(Instant.ofEpochSecond(ts))

/** A day and a time, as the language of the application writes them. */
fun dateTime(ts: Long): String =
    DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM, FormatStyle.SHORT).withLocale(locale()).withZone(ZoneId.systemDefault()).format(Instant.ofEpochSecond(ts))

@Composable
fun MetricsPage(ui: ServerUi) {
    var period by remember { mutableStateOf(ui.state.recall("srv.period", "24h")) }
    // the points of one period are not drawn under the name of another
    val load = loading(30, period) { ui.get<Metrics>("metrics?period=$period") }
    var shared by remember(period) { mutableStateOf<Long?>(null) }
    SectionScroll(load) {
        val h = load.data!!
        ToolChips(PERIODS.map { it.first to L(it.second) }, period) {
            period = it
            ui.state.keep("srv.period", it)
        }
        if (h.points.size < 2) {
            EmptyNote("chart", L("srv.metrics.none"))
            return@SectionScroll
        }
        val long = period == "7d" || period == "30d"
        val percent = { v: Double -> "${Math.round(v)}%" }
        val pick = { t: Long? -> shared = t }
        MetricChart(L("m.cpu"), percent, 100.0, listOf(Line(h.points.map { it.ts to it.cpuAvg }, theme.accent)), long, shared, pick, h.stats["cpu"])
        MetricChart(L("m.ram"), percent, 100.0, listOf(Line(h.points.map { it.ts to it.memAvg }, theme.ok)), long, shared, pick, h.stats["mem"])
        val rx = Line(h.points.map { it.ts to it.rxAvg }, theme.accent)
        val tx = Line(h.points.map { it.ts to it.txAvg }, theme.warn)
        MetricChart(L("srv.net"), { rate(it) }, rateTop(rx, tx), listOf(rx, tx), long, shared, pick, h.stats["rx"], listOf(L("srv.net.rx"), L("srv.net.tx")), axis = 56)
        MetricChart(L("m.disk"), percent, 100.0, listOf(Line(h.points.map { it.ts to it.diskAvg }, theme.warn)), long, shared, pick, h.stats["disk"])
        if (h.events.isNotEmpty()) {
            BlockTitle(L("srv.events"))
            h.events.takeLast(12).reversed().forEach { e ->
                val (icon, tint) = when (e.kind) {
                    "reboot" -> "power" to theme.warnT
                    "service_failed" -> "alert" to theme.critT
                    "offline" -> "alert" to theme.mute
                    else -> "check" to theme.okT
                }
                Row(Modifier.padding(horizontal = 20.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Icon(icon, 20, tint)
                    Column {
                        Txt(eventText(e), 15f, theme.fg, lines = 2)
                        Txt(dateTime(e.ts), 12.5f, theme.mute, lines = 1)
                    }
                }
            }
        }
    }
}

private fun eventText(e: MetricEvent): String = when (e.kind) {
    "online" -> L("srv.ev.online")
    "offline" -> L("srv.ev.offline")
    "reboot" -> L("srv.ev.reboot")
    "service_failed" -> e.message.filter { it.isDigit() }.toIntOrNull()?.let { L("srv.ev.failed", it) } ?: L("srv.ev.failedAny")
    else -> e.message.ifEmpty { e.kind }
}
