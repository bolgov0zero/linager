package app.linager.android.ui

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.RectangleShape
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.linager.android.core.*

/** A tap with a soft press and no ripple. */
@Composable
fun Modifier.press(shape: Shape = RectangleShape, enabled: Boolean = true, onClick: () -> Unit): Modifier {
    val source = remember { MutableInteractionSource() }
    val pressed by source.collectIsPressedAsState()
    val fill by animateColorAsState(if (pressed) theme.hover else Color.Transparent, label = "press")
    return clip(shape).background(fill).clickable(source, indication = null, enabled = enabled, onClick = onClick)
}

fun rounded(radius: Int) = RoundedCornerShape(radius.dp)

val Capsule = CircleShape

@Composable
fun tint(level: Level) = when (level) {
    Level.OK -> theme.ok
    Level.WARN -> theme.warn
    Level.CRIT -> theme.crit
    Level.OFF -> theme.off
}

fun levelWord(level: Level) = L(
    when (level) {
        Level.OK -> "st.ok"
        Level.WARN -> "st.warn"
        Level.CRIT -> "st.crit"
        Level.OFF -> "st.off"
    },
)

/** The dot of the state of a server, with its halo (the offline one has none). */
@Composable
fun LevelDot(level: Level, size: Int = 8) {
    val color = tint(level)
    Box(Modifier.size((size + 6).dp), contentAlignment = Alignment.Center) {
        if (level != Level.OFF) Box(Modifier.fillMaxSize().background(color.copy(alpha = 0.2f), CircleShape))
        Box(Modifier.size(size.dp).background(color, CircleShape))
    }
}

@Composable
private fun Letter(text: String, color: Color, fill: Color, edge: Color, mono: Boolean) {
    Box(
        Modifier.height(18.dp).widthIn(min = 18.dp).background(fill, rounded(4)).border(1.dp, edge, rounded(4)).padding(horizontal = 5.dp),
        contentAlignment = Alignment.Center,
    ) { Txt(text, 11f, color, weight = FontWeight.Bold, mono = mono, lines = 1) }
}

/** "L", "W" or "M": the system of a server. */
@Composable
fun OsMark(card: ServerCard) {
    val win = isWindows(card.os)
    val mac = isMac(card.os)
    val base = if (win) theme.accent else if (mac) theme.fg else theme.ok
    Letter(
        if (win) "W" else if (mac) "M" else "L", if (win) theme.accentT else if (mac) theme.fg else theme.okT,
        base.copy(alpha = if (win) 0.12f else 0.10f), base.copy(alpha = if (win) 0.45f else 0.40f), mono = true,
    )
}

private val tagColors = mapOf(
    "gray" to 0xFF8A919D, "slate" to 0xFF64748B, "stone" to 0xFF8D7B68, "red" to 0xFFE5484D, "rose" to 0xFFE5486F, "pink" to 0xFFE0568F,
    "orange" to 0xFFF0803C, "amber" to 0xFFE5A00D, "yellow" to 0xFFD4B106, "lime" to 0xFF84B82A, "green" to 0xFF3FA356, "emerald" to 0xFF14A77A,
    "teal" to 0xFF0E9AA7, "cyan" to 0xFF1FA3D1, "sky" to 0xFF4A9CF0, "blue" to 0xFF3B6FE6,
)

@Composable
fun TagMark(tag: Tag) {
    val c = Color(tagColors[tag.color] ?: tagColors.getValue("gray"))
    Letter(tag.name.trim().take(1).uppercase().ifEmpty { "?" }, c, c.copy(alpha = 0.18f), c.copy(alpha = 0.38f), mono = false)
}

@Composable
fun CardMarks(card: ServerCard) {
    Row(horizontalArrangement = Arrangement.spacedBy(4.dp), verticalAlignment = Alignment.CenterVertically) {
        OsMark(card)
        card.tags.take(3).forEach { TagMark(it) }
    }
}

@Composable
fun toneColors(tone: ChipTone): Pair<Color, Color> = when (tone) {
    ChipTone.MUTE -> theme.chipFg to theme.fg.copy(alpha = 0.07f)
    ChipTone.INFO -> theme.accentT to theme.accentSoft
    ChipTone.WARN -> theme.warnT to theme.warnS
    ChipTone.CRIT -> theme.critT to theme.critS
}

fun chipWords(chip: Chip): String = if (chip.n != null) L(chip.id.key, chip.n) else L(chip.id.key)

@Composable
fun StateChip(chip: Chip) {
    val (fg, bg) = toneColors(chip.tone)
    val offline = chip.id == ChipId.OFFLINE
    Row(
        Modifier.height(18.dp).background(bg, rounded(5)).padding(horizontal = if (offline) 6.dp else 4.dp),
        horizontalArrangement = Arrangement.spacedBy(3.dp), verticalAlignment = Alignment.CenterVertically,
    ) {
        chip.id.icon?.let { Icon(it, 11, fg) }
        if (offline) Txt(L("b.offline"), 11.5f, fg, weight = FontWeight.Medium, lines = 1)
        else chip.n?.let { Txt("$it", 12f, fg, mono = true, weight = FontWeight.Bold, lines = 1) }
    }
}

@Composable
fun StateChips(chips: List<Chip>, max: Int = 3) {
    val rest = chips.drop(max)
    Row(horizontalArrangement = Arrangement.spacedBy(4.dp), verticalAlignment = Alignment.CenterVertically) {
        chips.take(max).forEach { StateChip(it) }
        if (rest.isNotEmpty()) {
            val (fg, bg) = toneColors(rest.maxOf { it.tone })
            Box(Modifier.height(18.dp).background(bg, rounded(5)).padding(horizontal = 4.dp), contentAlignment = Alignment.Center) {
                Txt("+${rest.size}", 12f, fg, mono = true, lines = 1)
            }
        }
    }
}

enum class BadgeTone { MUTE, OK, WARN, BAD, INFO }

@Composable
fun TextBadge(text: String, tone: BadgeTone = BadgeTone.MUTE) {
    val (fg, bg) = when (tone) {
        BadgeTone.MUTE -> theme.chipFg to theme.chip
        BadgeTone.OK -> theme.okT to theme.okS
        BadgeTone.WARN -> theme.warnT to theme.warnS
        BadgeTone.BAD -> theme.critT to theme.critS
        BadgeTone.INFO -> theme.accentT to theme.accentSoft
    }
    Box(Modifier.height(20.dp).background(bg, rounded(5)).padding(horizontal = 7.dp), contentAlignment = Alignment.Center) {
        Txt(text, 11.5f, fg, weight = FontWeight.Medium, lines = 1)
    }
}

/** A thin bar: grey while the value is in order, amber from 75 and red from 90. */
@Composable
fun MeterBar(value: Double, modifier: Modifier = Modifier, height: Dp = 3.dp, track: Color = theme.track) {
    val color = when (meter(value)) {
        MeterLevel.OK -> theme.bar
        MeterLevel.WARN -> theme.warn
        MeterLevel.CRIT -> theme.crit
    }
    val part = (value / 100).toFloat().coerceIn(0f, 1f)
    Box(
        modifier.fillMaxWidth().height(height).drawBehind {
            val r = CornerRadius(size.height / 2)
            drawRoundRect(track, cornerRadius = r)
            drawRoundRect(color, size = Size(size.width * part, size.height), cornerRadius = r)
        },
    )
}

/** The small caption over a block. */
@Composable
fun Caption(text: String, modifier: Modifier = Modifier) {
    Txt(text.uppercase(), 11f, theme.mute, modifier, tracking = 1f, lines = 1)
}

@Composable
fun FactRow(title: String, value: String, mono: Boolean = false, color: Color = theme.fg, modifier: Modifier = Modifier) {
    Row(modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
        Txt(title, 14.5f, theme.mute, lines = 1)
        Spacer(Modifier.width(16.dp))
        Txt(value, 14.5f, color, Modifier.weight(1f), mono = mono, lines = 1, align = TextAlign.End)
    }
}

@Composable
fun IconButton(icon: String, on: Boolean = false, onClick: () -> Unit) {
    Box(
        Modifier.size(44.dp).background(if (on) theme.accentSoft else Color.Transparent, CircleShape).press(CircleShape, onClick = onClick),
        contentAlignment = Alignment.Center,
    ) { Icon(icon, 22, if (on) theme.accentT else theme.fg2) }
}

@Composable
fun ColumnScope.EmptyNote(icon: String, title: String, text: String? = null) {
    Column(
        Modifier.fillMaxWidth().padding(start = 30.dp, end = 30.dp, top = 70.dp),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Icon(icon, 40, theme.mute)
        Txt(title, 18f, theme.fg, weight = FontWeight.Bold, align = TextAlign.Center)
        if (text != null) Txt(text, 14f, theme.mute, align = TextAlign.Center)
    }
}

/** The search of a list: a pill under the head. */
@Composable
fun SearchBar(text: String, prompt: String, change: (String) -> Unit, close: () -> Unit) {
    val focus = remember { FocusRequester() }
    LaunchedEffect(Unit) { focus.requestFocus() }
    Row(
        Modifier.padding(start = 14.dp, end = 14.dp, bottom = 6.dp).height(44.dp).background(theme.chip, Capsule).padding(horizontal = 14.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Icon("search", 18, theme.mute)
        Box(Modifier.weight(1f)) {
            if (text.isEmpty()) Txt(prompt, 16f, theme.mute, lines = 1)
            BasicTextField(
                text, change, Modifier.fillMaxWidth().focusRequester(focus), singleLine = true,
                textStyle = TextStyle(color = theme.fg, fontSize = 16.sp, fontFamily = Ubuntu), cursorBrush = SolidColor(theme.accent),
            )
        }
        Txt(L("common.cancel"), 15f, theme.accentT, Modifier.press(onClick = close), lines = 1)
    }
}

/** The switch: a track and a white knob. */
@Composable
fun PillSwitch(on: Boolean) {
    val x by animateDpAsState(if (on) 21.dp else 3.dp, snapSpring(), label = "knob")
    val track by animateColorAsState(if (on) theme.accent else theme.track, label = "track")
    Box(Modifier.size(46.dp, 28.dp).background(track, Capsule)) {
        Box(Modifier.offset(x, 3.dp).size(22.dp).shadow(2.dp, CircleShape).background(Color.White, CircleShape))
    }
}

@Composable
fun LinkRow(title: String, value: String = "", onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().press(rounded(14), onClick = onClick).padding(horizontal = 20.dp, vertical = 13.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Txt(title, 15.5f, theme.fg, lines = 1)
        Txt(value, 14f, theme.mute, Modifier.weight(1f), lines = 1, align = TextAlign.End)
        Icon("right", 16, theme.mute)
    }
}

/** The one transient message of the application: a pill near the bottom that goes by itself. */
@Composable
fun BoxScope.ToastLayer(toast: Pair<Int, String>?, bottom: Dp, done: () -> Unit) {
    var shown by remember { mutableStateOf("") }
    LaunchedEffect(toast) {
        if (toast != null) {
            shown = toast.second
            kotlinx.coroutines.delay(2200)
            done()
        }
    }
    val alpha by animateFloatAsState(if (toast != null) 1f else 0f, label = "toast")
    if (alpha > 0f) {
        Box(
            Modifier.align(Alignment.BottomCenter).padding(bottom = bottom + 96.dp, start = 24.dp, end = 24.dp).alpha(alpha)
                .background(theme.fg, Capsule).padding(horizontal = 16.dp, vertical = 10.dp),
        ) { Txt(shown, 13.5f, theme.bg, align = TextAlign.Center) }
    }
}
