package app.linager.android.ui

import androidx.compose.animation.core.Animatable
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.CustomAccessibilityAction
import androidx.compose.ui.semantics.customActions
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlinx.coroutines.launch
import kotlin.math.roundToInt

/** The snippets of the server in a popover: a tap types the command and runs it, a swipe to the left only types it. */
@Composable
fun SnippetList(session: TerminalSession, close: () -> Unit) {
    var list by remember { mutableStateOf<List<Snippet>?>(null) }
    var failed by remember { mutableStateOf(false) }
    var attempt by remember { mutableIntStateOf(0) }
    LaunchedEffect(attempt) {
        failed = false
        try {
            list = session.snippets()
        } catch (e: LinagerError) {
            failed = true
        }
    }
    Column(Modifier.fillMaxWidth().heightIn(max = 420.dp).verticalScroll(rememberScrollState())) {
        val found = list
        when {
            failed -> Column(Modifier.fillMaxWidth().padding(16.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Txt(L("term.snippets.failed"), 15f, theme.mute, align = TextAlign.Center)
                Txt(L("common.retry"), 15f, theme.accentT, Modifier.press(Capsule) { attempt++ }.padding(8.dp), weight = FontWeight.Medium)
            }
            found == null -> Txt("…", 24f, theme.mute, Modifier.fillMaxWidth().padding(28.dp), align = TextAlign.Center)
            found.isEmpty() -> Column(Modifier.fillMaxWidth().padding(14.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Txt(L("term.snippets.none"), 16f, theme.fg, weight = FontWeight.Medium, align = TextAlign.Center)
                Txt(L("term.snippets.noneHint"), 13f, theme.mute, align = TextAlign.Center)
            }
            else -> {
                found.forEach { snippet ->
                    SnippetRow(snippet, run = { close(); session.run(snippet, paste = false) }, paste = { close(); session.run(snippet, paste = true) })
                }
                Txt(L("term.snippets.hint"), 12.5f, theme.mute, Modifier.padding(horizontal = 14.dp, vertical = 8.dp))
            }
        }
    }
}

@Composable
private fun SnippetRow(snippet: Snippet, run: () -> Unit, paste: () -> Unit) {
    val scope = rememberCoroutineScope()
    val offset = remember { Animatable(0f) }
    val reach = with(LocalDensity.current) { 56.dp.toPx() }
    val swipe by rememberUpdatedState(paste)
    Box(Modifier.fillMaxWidth().clip(rounded(16))) {
        Box(Modifier.matchParentSize().alpha(if (offset.value < 0f) 1f else 0f).background(theme.accent), contentAlignment = Alignment.CenterEnd) {
            Icon("paste", 22, theme.onAccent, Modifier.padding(end = 18.dp))
        }
        Row(
            Modifier.offset { IntOffset(offset.value.roundToInt(), 0) }.fillMaxWidth().background(theme.pop, rounded(16))
                .pointerInput(snippet.id) {
                    var way = 0f
                    detectHorizontalDragGestures(
                        onDragStart = { way = 0f },
                        onDragEnd = {
                            if (way <= -reach * 0.7f) swipe()
                            scope.launch { offset.animateTo(0f, snapSpring()) }
                        },
                        onDragCancel = { scope.launch { offset.animateTo(0f, snapSpring()) } },
                    ) { change, amount ->
                        way = minOf(0f, way + amount)
                        // past the reach the row goes on slowly
                        scope.launch { offset.snapTo(if (way > -reach) way else -reach + (way + reach) * 0.25f) }
                        change.consume()
                    }
                }
                .semantics { customActions = listOf(CustomAccessibilityAction(L("key.paste")) { swipe(); true }) }
                .press(rounded(16), onClick = run).heightIn(min = 48.dp).padding(horizontal = 14.dp, vertical = 4.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp),
        ) {
            Icon("code", 22, theme.accentT)
            Column(Modifier.weight(1f)) {
                Txt(snippet.name, 17f, theme.fg, lines = 1)
                Txt(snippet.command.replace('\n', ' '), 12.5f, theme.mute, mono = true, lines = 1)
            }
        }
    }
}
