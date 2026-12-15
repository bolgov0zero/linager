package app.linager.android.ui

import android.view.HapticFeedbackConstants
import androidx.activity.compose.BackHandler
import androidx.compose.animation.core.Animatable
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.awaitHorizontalTouchSlopOrCancellation
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.gestures.horizontalDrag
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.positionChange
import androidx.compose.ui.input.pointer.util.VelocityTracker
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import kotlinx.coroutines.launch
import kotlin.math.roundToInt

// The popups of the application (ios/App/UI/PopMenu.swift) and the picking of records with a swipe (ios/App/UI/SwipeRow.swift).

/** A line of a menu. */
data class MenuItem(
    val icon: String, val title: String, val subtitle: String? = null, val checked: Boolean = false, val destructive: Boolean = false,
    val enabled: Boolean = true, val gap: Boolean = false,
    /** A word at the end of the line ("sign-in needed"). */
    val badge: String? = null,
    val run: () -> Unit,
)

enum class PopAnchor { TOP, TOP_CENTER, BOTTOM, CENTER }

private data class Popup(val anchor: PopAnchor, val title: String?, val message: String?, val items: List<MenuItem>, val width: Dp? = null)

/** The one popover of a screen: a menu, a question, a word to the person. A dialog, so it stands over an open sheet too. */
class Popups {
    private var current by mutableStateOf<Popup?>(null)
    val isOpen get() = current != null

    fun menu(items: List<MenuItem>, anchor: PopAnchor = PopAnchor.TOP, title: String? = null, width: Dp? = null) {
        current = Popup(anchor, title, null, items, width)
    }

    /** A question with two ways out. */
    fun ask(title: String, message: String? = null, button: String, destructive: Boolean = true, run: () -> Unit) {
        current = Popup(
            PopAnchor.CENTER, title, message,
            listOf(MenuItem(if (destructive) "alert" else "check", button, destructive = destructive, run = run), MenuItem("x", L("common.cancel")) {}),
        )
    }

    fun inform(title: String, message: String? = null, button: String = L("common.close"), run: () -> Unit = {}) {
        current = Popup(PopAnchor.CENTER, title, message, listOf(MenuItem("check", button, run = run)))
    }

    fun hide() {
        current = null
    }

    @Composable
    fun Layer() {
        val popup = current ?: return
        Dialog(::hide, DialogProperties(usePlatformDefaultWidth = false)) {
            Box(
                Modifier.fillMaxSize().pointerInput(Unit) { detectTapGestures { hide() } }.padding(horizontal = 12.dp, vertical = 8.dp),
                contentAlignment = when (popup.anchor) {
                    PopAnchor.TOP -> Alignment.TopEnd
                    PopAnchor.TOP_CENTER -> Alignment.TopCenter
                    PopAnchor.BOTTOM -> Alignment.BottomEnd
                    PopAnchor.CENTER -> Alignment.Center
                },
            ) {
                Column(
                    Modifier.padding(top = if (popup.anchor == PopAnchor.TOP || popup.anchor == PopAnchor.TOP_CENTER) 48.dp else 0.dp, bottom = if (popup.anchor == PopAnchor.BOTTOM) 80.dp else 0.dp)
                        .width(popup.width ?: if (popup.message != null) 300.dp else 264.dp).heightIn(max = 520.dp).shadow(20.dp, rounded(28))
                        .background(theme.pop, rounded(28)).border(1.dp, theme.line, rounded(28)).pointerInput(Unit) { detectTapGestures { } }
                        .verticalScroll(rememberScrollState()).padding(horizontal = 8.dp, vertical = 10.dp),
                ) {
                    if (popup.title != null) {
                        Column(Modifier.padding(start = 14.dp, end = 14.dp, top = 8.dp, bottom = 10.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                            Txt(popup.title, 18f, theme.fg, weight = FontWeight.Bold)
                            if (popup.message != null) Txt(popup.message, 14f, theme.mute)
                        }
                    }
                    popup.items.forEach { item ->
                        if (item.gap) Spacer(Modifier.height(8.dp))
                        PopRow(item) { hide(); item.run() }
                    }
                }
            }
        }
    }
}

@Composable
internal fun PopRow(item: MenuItem, run: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().heightIn(min = 48.dp).press(rounded(16), enabled = item.enabled, onClick = run).padding(horizontal = 14.dp, vertical = 4.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Icon(item.icon, 22, if (!item.enabled) theme.mute else if (item.destructive) theme.critT else theme.accentT)
        Column(Modifier.weight(1f)) {
            Txt(item.title, 17f, if (item.enabled) theme.fg else theme.mute, lines = 2)
            if (item.subtitle != null) Txt(item.subtitle, 12.5f, theme.mute, mono = true, lines = 1)
        }
        if (item.badge != null) TextBadge(item.badge, BadgeTone.WARN)
        if (item.checked) Icon("check", 20, theme.accentT)
    }
}

/** What is picked in a list. A pick of one record ends with a tap elsewhere; a pick of several goes on with taps. */
class Selection {
    var on by mutableStateOf(false)
        private set
    var multi by mutableStateOf(false)
        private set
    var ids by mutableStateOf(emptyList<String>())
        private set

    operator fun contains(id: String) = on && id in ids

    fun begin(id: String, multi: Boolean = false) {
        this.multi = multi
        ids = listOf(id)
        on = true
    }

    fun toggle(id: String) {
        ids = if (id in ids) ids - id else ids + id
    }

    fun select(all: List<String>) {
        ids = all
    }

    /** The records that went from the list leave the pick too. */
    fun keep(present: Collection<String>) {
        if (!on) return
        val rest = ids.filter { it in present }
        if (rest.size == ids.size) return
        ids = rest
        if (rest.isEmpty() && !multi) end()
    }

    fun end() {
        on = false
        multi = false
        ids = emptyList()
    }
}

/**
 * A record that a swipe to the left picks (or does the one thing of it). The swipe to the right is left to the drawer. While a pick is on, a tap
 * adds or takes away the record of a pick of several, and ends a pick of one.
 */
@Composable
fun SwipeRow(
    id: String, selection: Selection, modifier: Modifier = Modifier, icon: String = "cog", swipes: Boolean = true, multi: Boolean = false,
    shape: androidx.compose.ui.graphics.Shape = rounded(14), action: (() -> Unit)? = null, content: @Composable () -> Unit,
) {
    val scope = rememberCoroutineScope()
    val view = LocalView.current
    val dx = remember { Animatable(0f) }
    val picked = id in selection
    val fire by rememberUpdatedState(action ?: { selection.begin(id, multi) })
    val gesture = if (!swipes || selection.on) Modifier else Modifier.pointerInput(id) {
        val reach = 56.dp.toPx()
        val speed = VelocityTracker()
        awaitEachGesture {
            val down = awaitFirstDown(requireUnconsumed = false)
            var way = 0f
            val start = awaitHorizontalTouchSlopOrCancellation(down.id) { change, over ->
                if (over < 0) {
                    way = over
                    change.consume()
                }
            } ?: return@awaitEachGesture
            speed.resetTracking()
            var crossed = false
            fun move() {
                val x = way.coerceAtMost(0f)
                val shown = if (x > -reach) x else -reach + (x + reach) * 0.25f
                scope.launch { dx.snapTo(shown) }
                val now = x <= -reach * 0.7f
                if (now != crossed) {
                    crossed = now
                    if (now) view.performHapticFeedback(HapticFeedbackConstants.CLOCK_TICK)
                }
            }
            move()
            val done = horizontalDrag(start.id) { change ->
                way += change.positionChange().x
                speed.addPosition(change.uptimeMillis, change.position)
                change.consume()
                move()
            }
            val go = done && (way <= -reach * 0.7f || speed.calculateVelocity().x < -520.dp.toPx())
            scope.launch {
                dx.animateTo(0f, drawerSpring())
                if (go) fire()
            }
        }
    }
    Box(modifier.then(gesture)) {
        if (dx.value < -0.5f) {
            Box(Modifier.matchParentSize().background(theme.accent, shape), contentAlignment = Alignment.CenterEnd) {
                Icon(icon, 22, theme.onAccent, Modifier.padding(end = 18.dp))
            }
        }
        Box(Modifier.offset { IntOffset(dx.value.roundToInt(), 0) }.background(if (picked) theme.sel else if (dx.value < -0.5f) theme.bg else androidx.compose.ui.graphics.Color.Transparent, shape)) {
            content()
            if (selection.on) {
                Box(Modifier.matchParentSize().pointerInput(selection.multi, id) { detectTapGestures { if (selection.multi) selection.toggle(id) else selection.end() } })
            }
        }
    }
}

/** What can be done with the picked: `single` is only for one record. */
data class PanelAction(val icon: String, val title: String, val destructive: Boolean = false, val single: Boolean = false, val run: (List<String>) -> Unit)

/** The capsule of actions at the bottom, while records are picked. */
@Composable
fun BoxScope.ActionPanel(selection: Selection, popups: Popups, main: List<PanelAction>, more: List<PanelAction> = emptyList(), lift: Int = 0) {
    if (!selection.on) return
    BackHandler { selection.end() }
    val ids = selection.ids
    Row(
        Modifier.align(Alignment.BottomCenter).navigationBarsPadding().padding(bottom = (20 + lift).dp).shadow(14.dp, Capsule)
            .background(theme.pop, Capsule).border(1.dp, theme.line, Capsule).pointerInput(Unit) { detectTapGestures { } }.padding(6.dp),
        horizontalArrangement = Arrangement.spacedBy(2.dp), verticalAlignment = Alignment.CenterVertically,
    ) {
        main.forEach { a ->
            val off = ids.isEmpty() || (a.single && ids.size != 1)
            Box(Modifier.size(44.dp).alpha(if (off) 0.35f else 1f).press(Capsule, enabled = !off) { a.run(ids) }, contentAlignment = Alignment.Center) {
                Icon(a.icon, 22, if (a.destructive) theme.critT else theme.accentT)
            }
        }
        if (more.isNotEmpty()) {
            Box(
                Modifier.size(44.dp).alpha(if (ids.isEmpty()) 0.35f else 1f).press(Capsule, enabled = ids.isNotEmpty()) {
                    popups.menu(more.map { a -> MenuItem(a.icon, a.title, destructive = a.destructive, enabled = !(a.single && ids.size != 1)) { a.run(ids) } }, PopAnchor.BOTTOM)
                },
                contentAlignment = Alignment.Center,
            ) { Icon("more", 22, theme.fg) }
        }
    }
}
