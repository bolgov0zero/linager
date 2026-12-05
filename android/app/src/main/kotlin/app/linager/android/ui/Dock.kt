package app.linager.android.ui

import androidx.activity.compose.BackHandler
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.customActions
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.launch
import kotlin.math.roundToInt

/**
 * The button of the minimized terminals at the lower right corner, and the list that comes out of it: a round button for each with the name of
 * the server beside it. A tap brings it back, a swipe to the left closes it (ios/App/Connections/ConnectionDock.swift; the drop that tears off
 * there is here a button that turns red).
 */
@Composable
fun ConnectionDock(state: ShellState) {
    val items = state.connections.minimized
    var open by remember { mutableStateOf(false) }
    if (items.isEmpty()) {
        open = false
        return
    }
    val out by animateFloatAsState(if (open) 1f else 0f, snapSpring(), label = "dock")
    BackHandler(open) { open = false }
    Box(Modifier.fillMaxSize()) {
        if (open) Box(Modifier.fillMaxSize().background(Color.Black.copy(alpha = 0.46f * out.coerceIn(0f, 1f))).pointerInput(Unit) { detectTapGestures { open = false } })
        Column(
            Modifier.align(Alignment.BottomEnd).navigationBarsPadding().padding(end = 20.dp, bottom = 20.dp),
            horizontalAlignment = Alignment.End,
        ) {
            if (open) {
                Column(
                    Modifier.heightIn(max = 480.dp).verticalScroll(rememberScrollState(), reverseScrolling = true).padding(bottom = 12.dp)
                        .graphicsLayer {
                            alpha = out.coerceIn(0f, 1f)
                            translationY = (1 - out) * 40.dp.toPx()
                        },
                    horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    items.forEach { terminal ->
                        key(terminal) {
                            DockRow(
                                terminal,
                                restore = {
                                    open = false
                                    state.restore(terminal)
                                },
                                drop = { state.connections.close(terminal) },
                            )
                        }
                    }
                }
            }
            val lost = items.any { it.lost }
            Box(Modifier.padding(end = 0.dp)) {
                Box(
                    Modifier.size(56.dp).shadow(14.dp, CircleShape).background(theme.accent, CircleShape)
                        .semantics { contentDescription = L("dock.title") + ", " + items.size }
                        .press(CircleShape) { open = !open },
                    contentAlignment = Alignment.Center,
                ) { Icon(if (open) "down" else "layers", 25, theme.onAccent) }
                if (!open) {
                    Box(
                        Modifier.align(Alignment.TopEnd).offset(3.dp, (-3).dp).heightIn(min = 21.dp).widthIn(min = 21.dp)
                            .background(theme.pop, Capsule).border(1.dp, theme.line, Capsule).padding(horizontal = 5.dp),
                        contentAlignment = Alignment.Center,
                    ) { Txt("${items.size}", 12f, theme.fg, weight = FontWeight.Bold) }
                }
                if (lost) Box(Modifier.align(Alignment.TopStart).size(11.dp).background(theme.crit, CircleShape))
            }
        }
    }
}

@Composable
private fun DockRow(terminal: LiveConnection, restore: () -> Unit, drop: () -> Unit) {
    val scope = rememberCoroutineScope()
    val pull = remember { Animatable(0f) }
    val density = LocalDensity.current
    val tear = with(density) { 72.dp.toPx() }
    val close by rememberUpdatedState(drop)
    val lost = terminal.lost
    val note = terminal.note
    val torn = -pull.value >= tear
    val heat = (-pull.value / tear).coerceIn(0f, 1f)
    Row(
        Modifier.height(52.dp).offset { IntOffset(pull.value.roundToInt(), 0) }
            .semantics {
                contentDescription = L(terminal.kind) + ", " + terminal.title + if (note.isEmpty()) "" else ", $note"
                customActions = listOf(CustomAccessibilityAction(L("dock.close")) { close(); true })
            }
            .pointerInput(terminal) {
                var way = 0f
                detectHorizontalDragGestures(
                    onDragStart = { way = 0f },
                    onDragEnd = {
                        scope.launch {
                            if (-way * 0.6f >= tear) {
                                pull.animateTo(-tear * 2.5f)
                                close()
                            } else {
                                pull.animateTo(0f, snapSpring())
                            }
                        }
                    },
                    onDragCancel = { scope.launch { pull.animateTo(0f, snapSpring()) } },
                ) { change, amount ->
                    way = minOf(0f, way + amount)
                    // the pull is tight: the button makes a part of the way of the finger
                    scope.launch { pull.snapTo(way * 0.6f) }
                    change.consume()
                }
            }
            .pointerInput(terminal) { detectTapGestures { restore() } },
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Column(
            Modifier.widthIn(max = 240.dp).heightIn(min = 36.dp).shadow(8.dp, Capsule).background(theme.pop, Capsule).border(1.dp, theme.line, Capsule)
                .padding(horizontal = 14.dp, vertical = 5.dp),
            horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.Center,
        ) {
            Txt(terminal.title, 15f, theme.fg, weight = FontWeight.Medium, lines = 1)
            if (note.isNotEmpty()) Txt(note, 11.5f, if (lost) theme.critT else theme.mute, lines = 1, align = TextAlign.End)
        }
        Box(Modifier.size(52.dp)) {
            Box(
                Modifier.fillMaxSize().shadow(10.dp, CircleShape).background(lerp(theme.pop, theme.crit, heat), CircleShape).border(1.dp, theme.line, CircleShape),
                contentAlignment = Alignment.Center,
            ) { Icon(if (torn) "x" else terminal.icon, 23, if (heat > 0.5f) Color.White else theme.accentT) }
            if (lost) Box(Modifier.align(Alignment.TopEnd).size(11.dp).background(theme.crit, CircleShape))
        }
    }
}
