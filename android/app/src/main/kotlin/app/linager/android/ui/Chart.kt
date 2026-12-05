package app.linager.android.ui

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.RoundRect
import androidx.compose.ui.geometry.toRect
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.PathEffect
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.clipPath
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.layout
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.dp
import app.linager.android.core.MetricStats
import app.linager.android.core.monotoneSlopes
import kotlin.math.abs
import kotlin.math.roundToInt

// The one chart of the application, in the metrics and in the overview (ios/App/Server/MetricsSection.swift, MetricChart).

/** One line of a chart: its points as (time, value) and its colour. */
class Line(val points: List<Pair<Long, Double>>, val color: Color)

private val PLOT = 130.dp

private fun smooth(xs: FloatArray, ys: FloatArray): Path {
    val path = Path()
    if (xs.isEmpty()) return path
    val slopes = monotoneSlopes(xs, ys)
    path.moveTo(xs[0], ys[0])
    for (i in 1 until xs.size) {
        val third = (xs[i] - xs[i - 1]) / 3
        path.cubicTo(xs[i - 1] + third, ys[i - 1] + third * slopes[i - 1], xs[i] - third, ys[i] - third * slopes[i], xs[i], ys[i])
    }
    return path
}

/**
 * A card with a chart over a period. A finger that holds or is drawn along the plot brings up the time and the values of the nearest point,
 * a tap leaves them there until the next tap; every chart that shares `shared` shows the same moment. `lines` come first to last: the first
 * one is filled under.
 */
@Composable
fun MetricChart(
    title: String, text: (Double) -> String, top: Double, lines: List<Line>, long: Boolean, shared: Long?, pick: (Long?) -> Unit,
    stats: MetricStats? = null, legend: List<String> = emptyList(), axis: Int = 34,
) {
    val points = lines.firstOrNull()?.points.orEmpty()
    if (points.size < 2) return
    val from = points.first().first
    val to = maxOf(points.last().first, from + 1)
    val grid = theme.line
    val mute = theme.mute
    val at = shared?.let { t -> points.indices.minByOrNull { abs(points[it].first - t) } }
    val current by rememberUpdatedState(at)
    val choose by rememberUpdatedState(pick)
    val data by rememberUpdatedState(points)

    Column(
        Modifier.padding(start = 14.dp, end = 14.dp, top = 12.dp).fillMaxWidth().background(theme.pop, rounded(22)).border(1.dp, theme.line, rounded(22)).padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Txt(title, 13f, theme.mute, lines = 1)
            legend.forEachIndexed { i, name ->
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    Box(Modifier.size(7.dp).background(lines[i].color, CircleShape))
                    Txt(name, 12f, theme.mute, lines = 1)
                }
            }
            Box(Modifier.weight(1f), contentAlignment = Alignment.CenterEnd) {
                if (stats != null) Txt(L("srv.stats", text(stats.avg), text(stats.max)), 12f, theme.mute, lines = 1, shrink = 0.8f)
            }
        }
        Txt(text(points.last().second), 24f, theme.fg, weight = FontWeight.Bold, lines = 1)
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            BoxWithConstraints(Modifier.weight(1f).height(PLOT)) {
                val width = constraints.maxWidth.toFloat()
                val side = with(androidx.compose.ui.platform.LocalDensity.current) { 3.dp.toPx() }
                fun x(ts: Long) = side + (width - 2 * side) * (ts - from) / (to - from)
                Canvas(
                    Modifier.fillMaxSize().pointerInput(from, to) {
                        fun moment(px: Float) = from + (((px - side) / (size.width - 2 * side)).coerceIn(0f, 1f) * (to - from)).toLong()
                        fun nearest(t: Long) = data.indices.minByOrNull { abs(data[it].first - t) }
                        awaitEachGesture {
                            val down = awaitFirstDown(requireUnconsumed = false)
                            var scrub = false
                            var tap = false
                            // a hold or a drag along the plot follows the finger; a move up or down is the page's
                            val decided = withTimeoutOrNull(220L) {
                                while (true) {
                                    val change = awaitPointerEvent().changes.firstOrNull { it.id == down.id } ?: break
                                    if (change.isConsumed) break
                                    if (!change.pressed) {
                                        tap = true
                                        change.consume()
                                        break
                                    }
                                    val dx = abs(change.position.x - down.position.x)
                                    val dy = abs(change.position.y - down.position.y)
                                    if (dy > viewConfiguration.touchSlop && dy >= dx) break
                                    if (dx > viewConfiguration.touchSlop) {
                                        scrub = true
                                        change.consume()
                                        break
                                    }
                                }
                                true
                            }
                            if (decided == null) scrub = true
                            if (tap) {
                                val moment = moment(down.position.x)
                                choose(if (current != null && current == nearest(moment)) null else moment)
                            }
                            if (!scrub) return@awaitEachGesture
                            choose(moment(down.position.x))
                            while (true) {
                                val change = awaitPointerEvent().changes.firstOrNull { it.id == down.id } ?: break
                                change.consume()
                                if (!change.pressed) break
                                choose(moment(change.position.x))
                            }
                            choose(null)
                        }
                    },
                ) {
                    val radius = CornerRadius(10.dp.toPx())
                    val frame = Path().apply { addRoundRect(RoundRect(size.toRect(), radius)) }
                    val pad = 2.dp.toPx()
                    fun y(v: Double) = (size.height - pad - (v / top).coerceIn(0.0, 1.0) * (size.height - 2 * pad)).toFloat()
                    clipPath(frame) {
                        for (part in listOf(1 / 6f, 0.5f, 5 / 6f)) drawLine(grid, Offset(size.width * part, 0f), Offset(size.width * part, size.height), 0.5.dp.toPx())
                        drawLine(grid, Offset(0f, size.height / 2), Offset(size.width, size.height / 2), 0.5.dp.toPx())
                        lines.forEachIndexed { i, line ->
                            // two points of one second would break the curve
                            val kept = line.points.distinctBy { it.first }
                            if (kept.isEmpty()) return@forEachIndexed
                            val xs = FloatArray(kept.size) { x(kept[it].first) }
                            val ys = FloatArray(kept.size) { y(kept[it].second) }
                            val path = smooth(xs, ys)
                            if (i == 0) {
                                val area = Path().apply {
                                    addPath(path)
                                    lineTo(xs.last(), size.height)
                                    lineTo(xs.first(), size.height)
                                    close()
                                }
                                drawPath(area, line.color.copy(alpha = 0.12f))
                            }
                            drawPath(path, line.color, style = Stroke(1.8.dp.toPx(), cap = StrokeCap.Round, join = StrokeJoin.Round))
                        }
                    }
                    drawRoundRect(grid, cornerRadius = radius, style = Stroke(1.dp.toPx()))
                    if (at != null) {
                        val px = x(points[at].first)
                        drawLine(mute.copy(alpha = 0.7f), Offset(px, 0f), Offset(px, size.height), 1.dp.toPx(), pathEffect = PathEffect.dashPathEffect(floatArrayOf(3.dp.toPx(), 3.dp.toPx())))
                    }
                }
                if (at != null) {
                    // the popover stands over the plot, above the dashed line, and does not leave the chart
                    Box(
                        Modifier.layout { measurable, _ ->
                            val popover = measurable.measure(Constraints())
                            layout(0, 0) {
                                val left = (x(points[at].first) - popover.width / 2f).roundToInt()
                                popover.place(left.coerceAtMost(width.roundToInt() - popover.width).coerceAtLeast(0), -popover.height - 4.dp.roundToPx())
                            }
                        },
                    ) {
                        Column(
                            Modifier.shadow(10.dp, rounded(16), ambientColor = theme.shadow, spotColor = theme.shadow).background(theme.pop, rounded(16))
                                .border(1.dp, theme.line, rounded(16)).padding(horizontal = 12.dp, vertical = 8.dp),
                            verticalArrangement = Arrangement.spacedBy(4.dp),
                        ) {
                            Txt(if (long) dateTime(points[at].first) else clock(points[at].first, "HH:mm"), 11.5f, theme.mute, lines = 1)
                            lines.forEachIndexed { i, line ->
                                val point = line.points.minByOrNull { abs(it.first - points[at].first) } ?: return@forEachIndexed
                                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                                    Box(Modifier.size(8.dp).background(line.color, CircleShape))
                                    legend.getOrNull(i)?.let { Txt(it, 12.5f, theme.fg2, lines = 1) }
                                    Txt(text(point.second), 14f, theme.fg, weight = FontWeight.Medium, lines = 1)
                                }
                            }
                        }
                    }
                }
            }
            Column(Modifier.width(axis.dp).height(PLOT), verticalArrangement = Arrangement.SpaceBetween) {
                listOf(top, top / 2, 0.0).forEach { Txt(text(it), 10.5f, theme.mute, lines = 1, shrink = 0.8f) }
            }
        }
        Row(Modifier.padding(end = (axis + 6).dp)) {
            listOf(1.0 / 6, 0.5, 5.0 / 6).forEach { part ->
                Txt(clock(from + ((to - from) * part).toLong(), if (long) "d MMM" else "HH:mm"), 10.5f, theme.mute, Modifier.weight(1f), lines = 1, align = TextAlign.Center)
            }
        }
    }
}

/** The top of a chart of rates: a little over the highest value, and not under a kilobyte. */
fun rateTop(vararg lines: Line): Double = maxOf(1024.0, (lines.flatMap { it.points }.maxOfOrNull { it.second } ?: 0.0) * 1.15)
