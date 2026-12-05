package app.linager.android.ui

import android.view.HapticFeedbackConstants
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.gestures.snapping.SnapPosition
import androidx.compose.foundation.gestures.snapping.rememberSnapFlingBehavior
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

// The extra keyboard (ios/App/Terminal/ExtraKeyboard.swift): the bar over the keyboard (three blocks of four keys that scroll sideways, and two
// buttons that stand still) and the full set of the keys that takes the place of the keyboard. The sizes are the ones of the iPhone.

val KEY_BAR_HEIGHT = 46.dp

/** The presets are named by the application, the rest by the person. */
fun blockTitle(block: KeyboardBlock): String = if (KeyboardCatalog.isPreset(block.id)) L("kbd.preset." + block.id) else block.name

/** The name of a key for the screen reader. */
private fun keyName(id: String): String = when {
    id in setOf("esc", "tab", "ctrl", "alt", "win", "home", "end", "pgup", "pgdn", "ins", "del", "left", "right", "up", "down", "enter", "bksp", "copy", "paste", "shift", "stab", "ab", "af") -> L("key.$id")
    KeyboardCatalog.face(id) is KeyFace.Word && id.length == 2 && id[0] == 'c' -> "Ctrl+" + id.drop(1).uppercase()
    id.length == 1 -> id
    else -> id.uppercase()
}

/** The glyph of a key. `compact` is the small one of the lists. */
@Composable
fun KeyGlyph(id: String, color: Color, compact: Boolean = false) {
    when (val face = KeyboardCatalog.face(id)) {
        is KeyFace.Word -> Txt(face.text, if (compact) 11.5f else 14f, color, weight = FontWeight.Medium, lines = 1, shrink = 0.7f)
        is KeyFace.Mono -> Txt(face.text, if (compact) 13f else 17f, color, weight = FontWeight.Bold, mono = true, lines = 1)
        is KeyFace.Glyph -> Icon(face.icon, if (compact) 14 else 18, color)
        null -> Txt("?", 14f, color, weight = FontWeight.Medium, lines = 1)
    }
}

/** One key. A key the screen cannot send is dimmed; arrows and the deleting keys repeat while held. */
@Composable
fun ExtraKey(
    id: String, active: Boolean, available: Boolean, press: () -> Unit, modifier: Modifier = Modifier, height: Dp = 38.dp,
    radius: Int = 10, field: Boolean = false,
) {
    var pressed by remember { mutableStateOf(false) }
    val view = LocalView.current
    val run by rememberUpdatedState(press)
    val fill = when {
        active -> theme.accent
        pressed -> theme.keyPress
        field -> theme.keyBlock
        else -> Color.Transparent
    }
    val fire = {
        view.performHapticFeedback(HapticFeedbackConstants.KEYBOARD_TAP)
        run()
    }
    Box(
        modifier.height(height).alpha(if (available) 1f else 0.35f).background(fill, rounded(radius))
            .semantics(mergeDescendants = true) {
                contentDescription = keyName(id)
                if (available) onClick { fire(); true }
            }
            .pointerInput(id, available) {
                if (!available) return@pointerInput
                coroutineScope {
                    detectTapGestures(onPress = {
                        pressed = true
                        var repeated = false
                        val repeat = if (id in KeyboardCatalog.repeating) launch {
                            delay(450)
                            while (true) {
                                repeated = true
                                fire()
                                delay(80)
                            }
                        } else null
                        // false: the finger went on to scroll the bar
                        val released = tryAwaitRelease()
                        repeat?.cancel()
                        pressed = false
                        if (released && !repeated) fire()
                    })
                }
            },
        contentAlignment = Alignment.Center,
    ) { KeyGlyph(id, if (active) theme.onAccent else theme.fg) }
}

/** What the bar shows and does. */
class KeyHost(
    val isActive: (String) -> Boolean,
    val isAvailable: (String) -> Boolean,
    val press: (String) -> Unit,
)

/** Two blocks are seen upright and the third is scrolled to (the blocks stop at their edges); a wide screen shows all three. */
@OptIn(ExperimentalFoundationApi::class)
@Composable
fun ExtraKeyBar(blocks: List<KeyboardBlock>, host: KeyHost, fullOpen: Boolean, toggleFull: () -> Unit, hide: () -> Unit) {
    val gap = 5.dp
    val button = 36.dp
    Column(Modifier.fillMaxWidth().height(KEY_BAR_HEIGHT).background(theme.keyboard)) {
        Box(Modifier.fillMaxWidth().height(1.dp).background(theme.line))
        BoxWithConstraints(Modifier.fillMaxSize()) {
            val side = if (maxWidth > 600.dp) maxWidth * 0.13f else 6.dp
            val room = (maxWidth - side * 2 - button * 2 - gap * 2).coerceAtLeast(0.dp)
            val all = room >= 128.dp * 3 + gap * 2
            val block = if (all) (room - gap * 2) / 3 else (room - gap) / 2
            val list = rememberLazyListState()
            Row(
                Modifier.fillMaxSize().padding(horizontal = side), verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(gap),
            ) {
                LazyRow(
                    Modifier.width(room), state = list, userScrollEnabled = !all, horizontalArrangement = Arrangement.spacedBy(gap),
                    flingBehavior = rememberSnapFlingBehavior(list, SnapPosition.Start),
                ) {
                    items(blocks, key = { it.id }) { b ->
                        Row(Modifier.width(block).background(theme.keyBlock, rounded(12)).padding(horizontal = 2.dp)) {
                            b.keys.forEach { id ->
                                ExtraKey(id, host.isActive(id), host.isAvailable(id), { host.press(id) }, Modifier.weight(1f))
                            }
                        }
                    }
                }
                BarButton(if (fullOpen) "kbd" else "grid", fullOpen, L(if (fullOpen) "kbd.all.hide" else "kbd.all.show"), toggleFull)
                BarButton("down", false, L("key.hide"), hide)
            }
        }
    }
}

@Composable
private fun BarButton(icon: String, on: Boolean, label: String, press: () -> Unit) {
    val view = LocalView.current
    Box(
        Modifier.size(36.dp, 38.dp).background(if (on) theme.accent else theme.keyBlock, rounded(12))
            .semantics { contentDescription = label }
            .press(rounded(12)) {
                view.performHapticFeedback(HapticFeedbackConstants.KEYBOARD_TAP)
                press()
            },
        contentAlignment = Alignment.Center,
    ) { Icon(icon, 20, if (on) theme.onAccent else theme.fg2) }
}

/** Every key the screen can send, by groups, 8 in a row, in the place of the keyboard. */
@Composable
fun FullKeySet(host: KeyHost, height: Dp) {
    Box(Modifier.fillMaxWidth().height(height).background(theme.keyboard)) {
        Column(
            Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(start = 10.dp, end = 10.dp, bottom = 52.dp),
        ) {
            KeyboardCatalog.categories.forEach { category ->
                val keys = category.keys.filter(host.isAvailable)
                if (keys.isNotEmpty()) {
                    Caption(L("kbd.cat." + category.id), Modifier.padding(start = 4.dp, end = 4.dp, top = 12.dp, bottom = 6.dp))
                    Column(verticalArrangement = Arrangement.spacedBy(5.dp)) {
                        keys.chunked(8).forEach { row ->
                            Row(horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                                row.forEach { id ->
                                    ExtraKey(id, host.isActive(id), true, { host.press(id) }, Modifier.weight(1f), height = 42.dp, field = true)
                                }
                                repeat(8 - row.size) { Spacer(Modifier.weight(1f)) }
                            }
                        }
                    }
                }
            }
        }
        Box(Modifier.align(Alignment.BottomCenter).fillMaxWidth().height(44.dp).background(Brush.verticalGradient(listOf(theme.keyboard.copy(alpha = 0f), theme.keyboard))))
    }
}
