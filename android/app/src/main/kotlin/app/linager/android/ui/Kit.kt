package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.launch

// The shared pieces of the pages of a server and their sheets (ios/App/Server/ServerKit.swift, ManageSupport.swift, Admin/AdminUI.swift).

private val sheetShape = RoundedCornerShape(topStart = 30.dp, topEnd = 30.dp)

/** A sheet with a title, a content that scrolls and the buttons under it. `large` takes nearly the whole screen. */
@Composable
fun SheetFrame(
    title: String, close: () -> Unit, subtitle: String? = null, closable: Boolean = true, large: Boolean = false, scrolls: Boolean = true,
    footer: (@Composable RowScope.() -> Unit)? = null, back: (() -> Unit)? = null, note: String? = null, content: @Composable ColumnScope.() -> Unit,
) {
    SheetWindow(if (closable) close else ({})) {
        Column(
            Modifier.fillMaxWidth().statusBarsPadding().padding(top = 8.dp).then(if (large) Modifier.fillMaxHeight() else Modifier)
                .background(theme.bg, sheetShape).pointerInput(Unit) { detectTapGestures { } }.navigationBarsPadding().imePadding(),
        ) {
            Row(Modifier.padding(start = 20.dp, end = 10.dp, top = 14.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                if (back != null) IconButton("left", onClick = back)
                Txt(title, 21f, theme.fg, Modifier.weight(1f).heightIn(min = 30.dp).padding(top = 4.dp), weight = FontWeight.Bold, lines = 2)
                if (closable) IconButton("x", onClick = close)
            }
            if (!subtitle.isNullOrEmpty()) Txt(subtitle, 13.5f, theme.mute, Modifier.padding(horizontal = 20.dp), lines = 3)
            val body = Modifier.fillMaxWidth().weight(1f, fill = large)
            Column(if (scrolls) body.verticalScroll(rememberScrollState()).padding(vertical = 8.dp) else body.padding(top = 8.dp), content = content)
            if (note != null) {
                Box(Modifier.fillMaxWidth().height(1.dp).background(theme.line))
                Txt(note, 12.5f, theme.mute, Modifier.padding(horizontal = 20.dp).padding(top = 8.dp), lines = 2)
            }
            if (footer != null) {
                Row(Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 16.dp), horizontalArrangement = Arrangement.spacedBy(10.dp), content = footer)
            } else Spacer(Modifier.height(14.dp))
        }
    }
}

@Composable
fun RowScope.ShortButton(
    title: String, icon: String? = null, primary: Boolean = false, danger: Boolean = false, busy: Boolean = false, enabled: Boolean = true,
    fixed: Boolean = false, onClick: () -> Unit,
) {
    val fill = if (primary && danger) theme.crit else if (primary) theme.accent else if (danger) theme.critS else theme.chip
    val ink = if (primary) theme.onAccent else if (danger) theme.critT else theme.fg
    Row(
        (if (fixed) Modifier.widthIn(min = 52.dp) else Modifier.weight(1f)).height(48.dp).alpha(if (enabled) 1f else 0.45f).background(fill, Capsule)
            .press(Capsule, enabled = enabled && !busy, onClick = onClick).padding(horizontal = 14.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally),
    ) {
        if (busy) Txt("…", 16f, ink) else if (icon != null) Icon(icon, 18, ink)
        if (title.isNotEmpty()) Txt(title, 15.5f, ink, weight = FontWeight.Medium, lines = 1, shrink = 0.8f)
    }
}

/** A field of a sheet: its name over a box. */
@Composable
fun Field(
    title: String, value: String, change: (String) -> Unit, modifier: Modifier = Modifier, prompt: String = "", mono: Boolean = false,
    secure: Boolean = false, lines: Int = 1, number: Boolean = false, first: Boolean = false,
) {
    var focused by remember { mutableStateOf(false) }
    // the one field of a short sheet takes the keyboard at once
    val request = remember { FocusRequester() }
    if (first) LaunchedEffect(Unit) {
        kotlinx.coroutines.delay(150)
        request.requestFocus()
    }
    Column(modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 6.dp), verticalArrangement = Arrangement.spacedBy(5.dp)) {
        if (title.isNotEmpty()) Txt(title, 12f, theme.mute, Modifier.padding(horizontal = 2.dp))
        Box(
            Modifier.fillMaxWidth().background(theme.chip, rounded(15)).border(1.dp, if (focused) theme.accent else theme.line, rounded(15))
                .padding(horizontal = 14.dp, vertical = 13.dp),
        ) {
            if (value.isEmpty() && prompt.isNotEmpty()) Txt(prompt, 15.5f, theme.mute, mono = mono, lines = lines)
            BasicTextField(
                value, change, Modifier.fillMaxWidth().focusRequester(request).onFocusChanged { focused = it.isFocused }, singleLine = lines == 1, minLines = lines,
                maxLines = if (lines == 1) 1 else lines + 4,
                textStyle = TextStyle(color = theme.fg, fontSize = 15.5.sp, fontFamily = if (mono) UbuntuMono else Ubuntu),
                cursorBrush = SolidColor(theme.accent),
                visualTransformation = if (secure) PasswordVisualTransformation() else VisualTransformation.None,
                keyboardOptions = KeyboardOptions(
                    capitalization = KeyboardCapitalization.None, autoCorrectEnabled = false,
                    keyboardType = if (secure) KeyboardType.Password else if (number) KeyboardType.Number else KeyboardType.Ascii.takeIf { mono } ?: KeyboardType.Text,
                ),
            )
        }
    }
}

@Composable
fun InlineError(text: String?) {
    if (text.isNullOrEmpty()) return
    Row(Modifier.padding(horizontal = 20.dp, vertical = 6.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Icon("alert", 16, theme.critT, Modifier.padding(top = 1.dp))
        Txt(text, 13f, theme.critT)
    }
}

@Composable
fun <V> SegBar(options: List<Pair<V, String>>, selected: V, modifier: Modifier = Modifier, enabled: Boolean = true, pick: (V) -> Unit) {
    Row(
        modifier.padding(horizontal = 20.dp, vertical = 6.dp).fillMaxWidth().alpha(if (enabled) 1f else 0.5f).background(theme.chip, Capsule).padding(4.dp),
        horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        options.forEach { (value, title) ->
            val on = value == selected
            Box(
                Modifier.weight(1f).height(34.dp).background(if (on) theme.accentSoft else Color.Transparent, Capsule)
                    .press(Capsule, enabled = enabled) { pick(value) },
                contentAlignment = Alignment.Center,
            ) { Txt(title, 13.5f, if (on) theme.accentT else theme.chipFg, weight = if (on) FontWeight.Medium else FontWeight.Normal, lines = 1, shrink = 0.8f) }
        }
    }
}

/** The pills over a list that pick what it shows. */
@Composable
fun <V> ToolChips(options: List<Pair<V, String>>, selected: V, modifier: Modifier = Modifier, pick: (V) -> Unit) {
    Row(modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 14.dp, vertical = 6.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        options.forEach { (value, title) -> Chip(title, value == selected) { pick(value) } }
    }
}

@Composable
fun Chip(title: String, on: Boolean, count: Int? = null, icon: String? = null, onClick: () -> Unit) {
    Row(
        Modifier.height(34.dp).background(if (on) theme.accentSoft else theme.chip, Capsule).press(Capsule, onClick = onClick).padding(horizontal = 13.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp),
    ) {
        if (icon != null) Icon(icon, 16, if (on) theme.accentT else theme.chipFg)
        Txt(title, 13.5f, if (on) theme.accentT else theme.chipFg, lines = 1)
        if (count != null) Txt("$count", 13f, (if (on) theme.accentT else theme.chipFg).copy(alpha = 0.7f), lines = 1)
    }
}

@Composable
fun SwitchLine(title: String, on: Boolean, enabled: Boolean = true, sub: String? = null, flip: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().alpha(if (enabled) 1f else 0.5f).press(enabled = enabled, onClick = flip).padding(horizontal = 20.dp, vertical = 11.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Column(Modifier.weight(1f)) {
            Txt(title, 15.5f, theme.fg)
            if (sub != null) Txt(sub, 12.5f, theme.mute)
        }
        PillSwitch(on)
    }
}

/** A box to tick with a title. */
@Composable
fun PickRow(title: String, on: Boolean, sub: String? = null, mono: Boolean = false, pick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().press(onClick = pick).padding(horizontal = 20.dp, vertical = 9.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        CheckBox(on)
        Column {
            Txt(title, 15f, theme.fg, lines = 1)
            if (!sub.isNullOrEmpty()) Txt(sub, 12.5f, theme.mute, mono = mono, lines = 1)
        }
    }
}

@Composable
fun CheckBox(on: Boolean) {
    Box(
        Modifier.size(24.dp).background(if (on) theme.accent else Color.Transparent, rounded(8))
            .border(2.dp, if (on) theme.accent else theme.fg.copy(alpha = 0.2f), rounded(8)),
        contentAlignment = Alignment.Center,
    ) { if (on) Icon("check", 14, theme.onAccent) }
}

/** The title of a block with a link at its end. */
@Composable
fun BlockTitle(title: String, link: String? = null, action: () -> Unit = {}) {
    Row(Modifier.fillMaxWidth().padding(start = 20.dp, end = 14.dp, top = 20.dp, bottom = 4.dp), verticalAlignment = Alignment.CenterVertically) {
        Caption(title, Modifier.weight(1f))
        if (link != null) {
            Box(Modifier.press(Capsule, onClick = action).padding(horizontal = 6.dp, vertical = 4.dp)) { Txt(link, 13.5f, theme.accentT, weight = FontWeight.Medium, lines = 1) }
        }
    }
}

@Composable
fun InfoCard(
    icon: String, title: String, sub: String? = null, mono: Boolean = false, trailing: (@Composable () -> Unit)? = null,
    onClick: (() -> Unit)? = null, content: (@Composable ColumnScope.() -> Unit)? = null,
) {
    Column(
        Modifier.padding(horizontal = 12.dp, vertical = 5.dp).fillMaxWidth().border(1.dp, theme.line, rounded(24))
            .then(if (onClick != null) Modifier.press(rounded(24), onClick = onClick) else Modifier).padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Icon(icon, 22, theme.accentT)
            Column(Modifier.weight(1f)) {
                Txt(title, 16.5f, theme.fg, weight = FontWeight.Bold, mono = mono, lines = 2, shrink = 0.8f)
                if (!sub.isNullOrEmpty()) Txt(sub, 12.5f, theme.mute, lines = 4)
            }
            trailing?.invoke()
        }
        content?.invoke(this)
    }
}

@Composable
fun CardLine(icon: String, text: String, mono: Boolean = false) {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Icon(icon, 16, theme.mute)
        SelectionContainer { Txt(text, if (mono) 13f else 13.5f, theme.fg2, mono = mono, lines = 1) }
    }
}

@Composable
fun RecordSign(icon: String, tint: Color = theme.fg2) {
    Box(Modifier.size(36.dp).background(theme.chip, rounded(12)), contentAlignment = Alignment.Center) { Icon(icon, 18, tint) }
}

/** A record of a list of a page: what stands at its left, up to three lines, what stands at its right. */
@Composable
fun ManageRecord(
    title: String, sub: String? = null, third: String? = null, mono: Boolean = false, onClick: (() -> Unit)? = null, off: Boolean = false,
    lead: (@Composable () -> Unit)? = null, trail: (@Composable RowScope.() -> Unit)? = null,
) {
    Row(
        Modifier.fillMaxWidth().then(if (onClick != null) Modifier.press(rounded(14), onClick = onClick) else Modifier)
            .heightIn(min = 52.dp).padding(horizontal = 20.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        lead?.invoke()
        Column(Modifier.weight(1f)) {
            Txt(title, if (mono) 15.5f else 16f, if (off) theme.mute else theme.fg, weight = FontWeight.Medium, mono = mono, lines = 1)
            if (!sub.isNullOrEmpty()) Txt(sub, 12.5f, theme.mute, lines = 1)
            if (!third.isNullOrEmpty()) Txt(third, 12f, theme.mute.copy(alpha = 0.85f), lines = 1)
        }
        if (trail != null) Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp), content = trail)
    }
}

@Composable
fun NavRow(icon: String, title: String, sub: String? = null, badge: String? = null, tone: BadgeTone = BadgeTone.MUTE, onClick: () -> Unit) {
    ManageRecord(title, sub, onClick = onClick, lead = { RecordSign(icon) }) {
        if (badge != null) TextBadge(badge, tone)
        Icon("right", 14, theme.mute)
    }
}

@Composable
fun ActionRow(icon: String, title: String, sub: String? = null, danger: Boolean = false, enabled: Boolean = true, trailing: String? = null, onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().alpha(if (enabled) 1f else 0.45f).press(rounded(14), enabled = enabled, onClick = onClick).heightIn(min = 48.dp)
            .padding(horizontal = 20.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Icon(icon, 18, if (danger) theme.critT else theme.fg2)
        Column(Modifier.weight(1f)) {
            Txt(title, 15f, if (danger) theme.critT else theme.fg)
            if (sub != null) Txt(sub, 12.5f, if (danger) theme.critT else theme.mute)
        }
        if (trailing != null) TextBadge(trailing)
        if (trailing == null && !danger) Icon("right", 14, theme.mute)
    }
}

enum class NoteTone { INFO, WARN, OK }

@Composable
fun NoteBlock(text: String, tone: NoteTone = NoteTone.INFO, icon: String = "info") {
    val (fg, bg) = when (tone) {
        NoteTone.INFO -> theme.accentT to theme.accentSoft
        NoteTone.WARN -> theme.warnT to theme.warnS
        NoteTone.OK -> theme.okT to theme.okS
    }
    Row(
        Modifier.padding(horizontal = 16.dp, vertical = 6.dp).fillMaxWidth().background(bg, rounded(16)).padding(14.dp),
        horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Icon(icon, 18, fg)
        Txt(text, 13.5f, fg)
    }
}

@Composable
fun SheetFact(title: String, value: String, mono: Boolean = false, badge: BadgeTone? = null) {
    Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(16.dp)) {
        Txt(title, 14.5f, theme.mute, lines = 1)
        Box(Modifier.weight(1f), contentAlignment = Alignment.CenterEnd) {
            if (badge != null) TextBadge(value, badge)
            else SelectionContainer { Txt(value, if (mono) 14f else 14.5f, theme.fg, mono = mono, align = TextAlign.End) }
        }
    }
}

/** A square or a circle with letters or an icon, as the sign of an account. */
@Composable
fun Avatar(text: String = "", icon: String? = null, off: Boolean = false, tint: Color? = null, size: Int = 40) {
    val fg = tint ?: if (off) theme.mute else theme.accentT
    val bg = tint?.copy(alpha = 0.14f) ?: if (off) theme.chip else theme.accentSoft
    Box(Modifier.size(size.dp).background(bg, Capsule), contentAlignment = Alignment.Center) {
        if (icon != null) Icon(icon, size / 2, fg) else Txt(text, size * 0.35f, fg, weight = FontWeight.Medium, lines = 1)
    }
}

/** The search inside a page. */
@Composable
fun InlineSearch(text: String, prompt: String, change: (String) -> Unit) {
    Row(
        Modifier.padding(horizontal = 14.dp, vertical = 4.dp).fillMaxWidth().height(42.dp).background(theme.chip, Capsule).padding(horizontal = 14.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Icon("search", 18, theme.mute)
        Box(Modifier.weight(1f)) {
            if (text.isEmpty()) Txt(prompt, 15.5f, theme.mute, lines = 1)
            BasicTextField(
                text, change, Modifier.fillMaxWidth(), singleLine = true,
                textStyle = TextStyle(color = theme.fg, fontSize = 15.5.sp, fontFamily = Ubuntu), cursorBrush = SolidColor(theme.accent),
                keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.None, autoCorrectEnabled = false),
            )
        }
        if (text.isNotEmpty()) Box(Modifier.press(Capsule) { change("") }.padding(4.dp)) { Icon("x", 16, theme.mute) }
    }
}

@Composable
fun PageNote(text: String) {
    Txt(text, 13f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
}

/** The buttons over the content of a page. */
@Composable
fun TopActions(content: @Composable RowScope.() -> Unit) {
    Row(Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 4.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), content = content)
}

@Composable
fun RowScope.PageButton(title: String, icon: String? = null, primary: Boolean = false, busy: Boolean = false, fixed: Boolean = false, enabled: Boolean = true, onClick: () -> Unit) {
    ShortButton(title, icon, primary, busy = busy, enabled = enabled, fixed = fixed, onClick = onClick)
}

/** The bar of a draft of the network or the firewall, at the bottom of the page. */
@Composable
fun DraftBar(
    text: String, busy: Boolean, revert: () -> Unit, apply: () -> Unit, modifier: Modifier = Modifier,
    revertTitle: String = L("srv.draft.revert"), applyTitle: String = L("srv.draft.apply"),
) {
    Column(
        modifier.navigationBarsPadding().padding(12.dp).fillMaxWidth().shadow(14.dp, rounded(24)).background(theme.pop, rounded(24))
            .border(1.dp, theme.line, rounded(24)).pointerInput(Unit) { detectTapGestures { } }.padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Txt(text, 14f, theme.fg, weight = FontWeight.Medium, lines = 2)
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            ShortButton(revertTitle, enabled = !busy, onClick = revert)
            ShortButton(applyTitle, primary = true, busy = busy, onClick = apply)
        }
    }
}

/**
 * The wait after an apply of the network or the firewall: unless the person confirms in time, the agent takes the change back by itself. It
 * cannot be closed.
 */
@Composable
fun CountdownSheet(
    deadline: Double, what: String, confirm: suspend () -> String?, rollback: suspend () -> String?, expired: () -> Unit, close: () -> Unit,
) {
    var working by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    var left by remember { mutableIntStateOf(secondsLeft(deadline)) }
    val scope = rememberCoroutineScope()
    LaunchedEffect(deadline) {
        while (true) {
            left = secondsLeft(deadline)
            if (left == 0 && !working) {
                expired()
                close()
                break
            }
            kotlinx.coroutines.delay(250)
        }
    }
    fun run(action: suspend () -> String?) {
        working = true
        scope.launch {
            error = action()
            working = false
            if (error == null) close()
        }
    }
    SheetFrame(L("srv.apply.title"), {}, closable = false, footer = {
        ShortButton(L("srv.apply.rollback"), danger = true, enabled = !working) { run(rollback) }
        ShortButton(L("srv.apply.confirm"), primary = true, busy = working) { run(confirm) }
    }) {
        Row(Modifier.padding(horizontal = 20.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Txt("$left", 56f, if (left <= 10) theme.critT else theme.fg, Modifier.alignByBaseline(), weight = FontWeight.Bold, lines = 1)
            Txt(L("srv.apply.seconds"), 14f, theme.mute, Modifier.alignByBaseline(), lines = 1)
        }
        Txt(L("srv.apply.text", what), 14f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
        InlineError(error)
    }
}

private fun secondsLeft(deadline: Double) = kotlin.math.ceil(deadline - System.currentTimeMillis() / 1000.0).toInt().coerceAtLeast(0)

/** Words typed one after another: spaces, commas and semicolons part them. */
fun words(text: String): List<String> = text.split(Regex("[\\s,;]+")).filter { it.isNotEmpty() }
