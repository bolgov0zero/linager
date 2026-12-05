package app.linager.android.ui

import androidx.compose.animation.core.Animatable
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.util.VelocityTracker
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import kotlin.math.roundToInt

private enum class Drag { OPEN, CLOSE, DEEPER, BACK }

/** The width of the icons of a menu that may be open as its icons alone. */
val RAIL = 62.dp

/** How much of the menu is uncovered, for what in it follows the finger: 0 for the icons alone, 1 for the whole menu. */
data class Reveal(val whole: Float = 1f)

val LocalReveal = compositionLocalOf { Reveal() }

/**
 * The main block and the menu under it, as ios/App/UI/Drawer.swift: the menu is at the right, the block slides aside to the left (70% of the width)
 * and uncovers it. A drag to the left opens it, to the right (or a tap on what is left of the block) closes it; a drag to the right while it is
 * closed goes back. A menu with a rail opens as its icons first, a longer pull shows the whole of it. On the page of a server one more drag to the
 * left slides its sections away.
 */
@Composable
fun Drawer(state: ShellState, menu: @Composable () -> Unit, main: @Composable () -> Unit) {
    BoxWithConstraints(Modifier.fillMaxSize().background(theme.menu)) {
        val density = LocalDensity.current
        val width = constraints.maxWidth.toFloat()
        val full = width * 0.70f
        val rail = with(density) { RAIL.toPx() }
        val backAt = with(density) { 100.dp.toPx() }
        val shortPull = with(density) { 14.dp.toPx() }
        val scope = rememberCoroutineScope()

        fun rest() = if (!state.menuOpen) 0f else if (state.menuCompact && state.hasRail) rail else full

        val shift = remember { Animatable(0f) }
        val away = remember { Animatable(0f) }
        var dragging by remember { mutableStateOf(false) }
        LaunchedEffect(state.menuOpen, state.menuCompact, full, dragging) {
            if (!dragging) shift.animateTo(rest(), drawerSpring())
        }

        val gestures = Modifier.pointerInput(full) {
            val speed = VelocityTracker()
            var way = 0f
            var from = 0f
            var kind: Drag? = null

            fun finish(cancelled: Boolean) {
                val v = if (cancelled) 0f else speed.calculateVelocity().x
                val was = kind
                kind = null
                dragging = false
                when (was) {
                    Drag.OPEN -> {
                        val pulled = from - way - v * 0.08f
                        if (state.hasRail) {
                            // the icons come at a short pull, the whole menu has to be pulled out
                            val reach = from - way
                            state.menuOpen = reach >= shortPull
                            state.menuCompact = state.menuOpen && reach < full * 0.8f
                        } else {
                            state.menuOpen = pulled > full / 2
                            state.menuCompact = false
                        }
                    }
                    Drag.CLOSE -> if (way + v * 0.14f > from / 2) state.menuOpen = false
                    Drag.DEEPER -> scope.launch {
                        val gone = -(way + v * 0.14f) / full > 0.5f
                        val slide = Animatable(state.serverSlide)
                        slide.animateTo(if (gone) 1f else 0f, drawerSpring()) { state.serverSlide = value }
                        if (gone) {
                            state.pageId = null
                            state.menuCompact = false
                        }
                    }
                    Drag.BACK -> scope.launch {
                        if (way + v * 0.14f > backAt) {
                            away.animateTo(width, drawerSpring())
                            state.back()
                            away.snapTo(0f)
                        } else {
                            away.animateTo(0f, drawerSpring())
                        }
                    }
                    null -> {}
                }
            }

            detectHorizontalDragGestures(
                onDragStart = {
                    way = 0f
                    kind = null
                    speed.resetTracking()
                },
                onDragEnd = { finish(false) },
                onDragCancel = { finish(true) },
            ) { change, amount ->
                way += amount
                speed.addPosition(change.uptimeMillis, change.position)
                if (kind == null && way != 0f) {
                    from = rest()
                    kind = when {
                        !state.menuOpen -> if (way < 0) Drag.OPEN else if (state.canGoBack) Drag.BACK else null
                        way > 0 -> Drag.CLOSE
                        state.menuCompact -> Drag.OPEN
                        state.pageId != null -> Drag.DEEPER
                        else -> null
                    }
                    dragging = kind == Drag.OPEN || kind == Drag.CLOSE
                }
                when (kind) {
                    Drag.OPEN, Drag.CLOSE -> scope.launch { shift.snapTo((from - way).coerceIn(0f, full)) }
                    Drag.DEEPER -> state.serverSlide = (-way / full).coerceIn(0f, 1f)
                    Drag.BACK -> scope.launch { away.snapTo(way.coerceAtLeast(0f)) }
                    null -> {}
                }
                change.consume()
            }
        }

        val x = shift.value
        val progress = (x / full).coerceIn(0f, 1f)
        val corner = if (state.hasRail) (x / rail).coerceIn(0f, 1f) else progress

        Box(Modifier.fillMaxSize().then(gestures)) {
            // the menu is not drawn while it is covered: nothing of it takes a tap or is read aloud then
            if (x > 0.5f) {
                val menuWidth = with(density) { full.toDp() }
                // a menu with a rail travels with the edge of the block; the other one comes a little to meet the finger
                val place = if (state.hasRail) width - x else width - full + (1 - progress) * with(density) { 34.dp.toPx() }
                CompositionLocalProvider(LocalReveal provides Reveal(((x - rail) / (full - rail)).coerceIn(0f, 1f).takeIf { state.hasRail } ?: 1f)) {
                    Box(
                        Modifier.offset { IntOffset(place.roundToInt(), 0) }.requiredWidth(menuWidth).align(androidx.compose.ui.Alignment.TopStart)
                            .fillMaxHeight().alpha(if (state.hasRail) 1f else 0.25f + 0.75f * progress),
                    ) { menu() }
                }
            }
            val shape = RoundedCornerShape((30 * corner).dp)
            Box(
                Modifier.fillMaxSize().offset { IntOffset(-x.roundToInt(), 0) }
                    .shadow((22 * corner).dp, shape, ambientColor = theme.shadow, spotColor = theme.shadow).clip(shape).background(theme.bg),
            ) {
                CompositionLocalProvider(LocalBackAway provides away.value) { main() }
                if (x > 0.5f) {
                    Box(Modifier.fillMaxSize().pointerInput(Unit) { detectTapGestures { state.menuOpen = false } })
                }
            }
        }
    }
}

/** How far the page is dragged to the right on the way back, in pixels. */
val LocalBackAway = compositionLocalOf { 0f }

/** A page that the swipe to the right sends away, over the screen it lies on. */
@Composable
fun BackPage(content: @Composable () -> Unit) {
    val away = LocalBackAway.current
    Box(
        Modifier.fillMaxSize().offset { IntOffset(away.roundToInt(), 0) }
            .shadow(if (away > 0) 18.dp else 0.dp, ambientColor = theme.shadow, spotColor = theme.shadow).background(theme.bg)
            // the screen under the page takes no touch
            .pointerInput(Unit) { detectTapGestures { } },
    ) { content() }
}
