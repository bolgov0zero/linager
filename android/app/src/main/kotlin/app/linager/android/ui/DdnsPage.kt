package app.linager.android.ui

import android.Manifest
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.provider.Settings
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.linager.android.LinagerApp
import app.linager.android.core.*
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import java.time.Instant
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

// Settings, "DDNS" (docs/design/ios/ddns.html, variant A): the address of the phone at DuckDNS, so that the name in the list of "Access to the server"
// follows it. The card shows the state and the address, the history what was sent, the bar the time of the last call and the button.

private fun clock(millis: Long): String =
    DateTimeFormatter.ofLocalizedTime(FormatStyle.SHORT).format(Instant.ofEpochMilli(millis).atZone(ZoneId.systemDefault()))

private fun ddnsAgoText(millis: Long, now: Long): String {
    val (unit, n) = ddnsAgo(maxOf(0L, (now - millis) / 1000))
    return if (unit == "now") L("droid.ddns.ago.now") else L("droid.ddns.ago.$unit", n)
}

/** The words of the state of the page, and the colour they are written in. */
@Composable
private fun stateLook(model: DdnsModel): Pair<String, Color> = when (model.state) {
    DdnsState.OK -> L("droid.ddns.state.ok") to theme.okT
    DdnsState.ERROR -> L("droid.ddns.state.error") to theme.critT
    DdnsState.WAITING -> L("droid.ddns.state.waiting") to theme.mute
    DdnsState.UNSET -> L("droid.ddns.state.unset") to theme.mute
}

@Composable
fun DdnsPage(state: ShellState) {
    val app = LocalContext.current.applicationContext as LinagerApp
    val model = app.ddns
    val scope = LocalAppScope.current
    var sheet by remember { mutableStateOf(false) }
    var shown by remember { mutableStateOf(false) }
    // the "ago" words move on by themselves
    var now by remember { mutableLongStateOf(System.currentTimeMillis()) }
    LaunchedEffect(Unit) {
        while (true) {
            delay(15_000)
            now = System.currentTimeMillis()
        }
    }
    val context = LocalContext.current
    val background = backgroundLook(context, app.background)

    AdminScroll(overlay = { if (model.on) DdnsBar(model, now, Modifier.align(Alignment.BottomCenter)) { scope.launch { model.refresh(DdnsSource.MANUAL) } } }) {
        Row(Modifier.fillMaxWidth().press { scope.launch { model.turn(!model.on) } }.padding(horizontal = 20.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically) {
            Txt(L("droid.ddns.switch"), 15.5f, theme.fg, Modifier.weight(1f))
            PillSwitch(model.on)
        }
        if (!model.on) {
            Row(Modifier.padding(horizontal = 20.dp, vertical = 14.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Icon("globe", 18, theme.mute)
                Txt(L("droid.ddns.off"), 14f, theme.mute)
            }
            return@AdminScroll
        }
        DdnsCard(model) {
            copyText(context, model.name + ".duckdns.org")
            state.say(L("common.copied"))
        }
        model.failure?.let { failure ->
            Row(
                Modifier.padding(horizontal = 20.dp, vertical = 10.dp).fillMaxWidth().background(theme.critS, rounded(16)).padding(horizontal = 14.dp, vertical = 11.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(9.dp),
            ) {
                Icon("alert", 18, theme.critT)
                Txt(L(if (failure == DdnsFailure.REJECTED) "droid.ddns.err.rejected" else "droid.ddns.err.offline"), 14f, theme.critT)
            }
        }
        if (model.history.isNotEmpty()) {
            SectionCaption(L("droid.ddns.recent"))
            Column(Modifier.padding(horizontal = 20.dp)) {
                model.history.take(4).forEachIndexed { i, entry ->
                    if (i > 0) Box(Modifier.fillMaxWidth().height(1.dp).background(theme.line))
                    Row(Modifier.fillMaxWidth().padding(vertical = 9.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        Txt(clock(entry.t), 13f, theme.mute, Modifier.width(62.dp), lines = 1)
                        Txt(entry.ip.ifEmpty { "—" }, 14f, theme.fg, Modifier.weight(1f), mono = true, lines = 1)
                        Txt(L("droid.ddns.src.${DdnsSource.of(entry.source).wire}"), 12.5f, theme.mute, lines = 1)
                        Box(Modifier.size(8.dp).background(if (entry.changed) theme.accent else Color.Transparent, CircleShape))
                    }
                }
            }
        }
        SectionCaption(L("droid.ddns.account"))
        DdnsField(L("droid.ddns.name"), model.name, { model.rename(it) }, prompt = "myphone", suffix = ".duckdns.org", failed = model.failure == DdnsFailure.REJECTED)
        DdnsField(
            L("droid.ddns.token"), model.token, { model.retoken(it) }, prompt = "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx", mono = true, hidden = !shown,
            failed = model.failure == DdnsFailure.REJECTED, eye = { shown = !shown }, eyeOn = shown,
        )
        // the background work is told of only when it is not as it should be
        if (background != BackgroundLook.ON) {
            SectionCaption(L("droid.bg.caption"))
            Row(
                Modifier.fillMaxWidth().press(rounded(14)) { sheet = true }.padding(horizontal = 20.dp, vertical = 13.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                Txt(L("droid.bg.title"), 15.5f, theme.fg, lines = 1)
                Txt(L(background.row), 14f, theme.warnT, Modifier.weight(1f), lines = 1, align = TextAlign.End)
                Icon("right", 16, theme.mute)
            }
        }
    }
    if (sheet) BackgroundSheet(state, app) { sheet = false }
}

/** The card: the state, the address the phone has now and the name it is told for. */
@Composable
private fun DdnsCard(model: DdnsModel, copy: () -> Unit) {
    val (words, tone) = stateLook(model)
    val dot = when (model.state) {
        DdnsState.OK -> theme.ok
        DdnsState.ERROR -> theme.crit
        else -> theme.off
    }
    Column(Modifier.padding(start = 20.dp, end = 20.dp, top = 6.dp).fillMaxWidth().background(theme.chip, rounded(26)).padding(start = 18.dp, end = 18.dp, top = 18.dp, bottom = 16.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Box(Modifier.size(10.dp).background(dot, CircleShape))
            Txt(words, 14f, tone, weight = FontWeight.Medium, lines = 1)
        }
        Txt(if (model.state == DdnsState.UNSET || model.ip.isEmpty()) "—" else model.ip, 34f, theme.fg, Modifier.padding(top = 16.dp, bottom = 4.dp), mono = true, lines = 1, shrink = 0.5f)
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(7.dp)) {
            Icon("globe", 15, theme.fg2)
            Txt(if (model.name.isEmpty()) "—" else model.name + ".duckdns.org", 14f, theme.fg2, Modifier.weight(1f, fill = false), mono = true, lines = 1, shrink = 0.7f)
            if (model.name.isNotEmpty()) Box(Modifier.press(CircleShape, onClick = copy).padding(4.dp)) { Icon("copy", 15, theme.mute) }
        }
    }
}

/** The bar over the page: when the last call was and the round button that makes one. */
@Composable
private fun DdnsBar(model: DdnsModel, now: Long, modifier: Modifier, refresh: () -> Unit) {
    val spin by rememberInfiniteTransition(label = "spin").animateFloat(0f, 360f, infiniteRepeatable(tween(800, easing = LinearEasing), RepeatMode.Restart), label = "turn")
    val can = model.configured && !model.busy
    Row(
        modifier.navigationBarsPadding().padding(bottom = 20.dp).shadow(14.dp, Capsule).background(theme.pop, Capsule).border(1.dp, theme.line, Capsule)
            .pointerInput(Unit) { detectTapGestures { } }.padding(start = 18.dp, top = 6.dp, end = 6.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        val first = when {
            model.busy -> L("droid.ddns.busy")
            model.last > 0 -> ddnsAgoText(model.last, now)
            else -> L("droid.ddns.state.unset")
        }
        val second = when {
            model.failure != null -> L("droid.ddns.failed")
            !model.configured -> L("droid.ddns.fill")
            model.last > 0 -> L("droid.ddns.updated", clock(model.last))
            else -> L("droid.ddns.state.waiting")
        }
        Column {
            Txt(first, 15f, theme.fg, weight = FontWeight.Medium, lines = 1)
            Txt(second, 12f, theme.mute, lines = 1)
        }
        Box(Modifier.size(46.dp).alpha(if (can) 1f else 0.4f).background(theme.accent, CircleShape).press(CircleShape, enabled = can, onClick = refresh), contentAlignment = Alignment.Center) {
            Icon("rotate", 21, theme.onAccent, Modifier.rotate(if (model.busy) spin else 0f))
        }
    }
}

/** A field of the page: its name over a box, with a fixed ending (".duckdns.org") or the eye that shows what is hidden. */
@Composable
private fun DdnsField(
    title: String, value: String, change: (String) -> Unit, prompt: String, mono: Boolean = false, suffix: String? = null, hidden: Boolean = false,
    failed: Boolean = false, eye: (() -> Unit)? = null, eyeOn: Boolean = false,
) {
    var focused by remember { mutableStateOf(false) }
    Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 6.dp), verticalArrangement = Arrangement.spacedBy(5.dp)) {
        Txt(title, 12f, theme.mute, Modifier.padding(horizontal = 2.dp))
        Row(
            Modifier.fillMaxWidth().height(46.dp).background(theme.chip, rounded(15))
                .border(1.dp, if (focused) theme.accent else if (failed) theme.crit.copy(alpha = 0.6f) else theme.line, rounded(15)).padding(start = 14.dp, end = if (eye != null) 4.dp else 14.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Box(Modifier.weight(1f)) {
                if (value.isEmpty()) Txt(prompt, 15f, theme.mute, mono = mono, lines = 1)
                BasicTextField(
                    value, change, Modifier.fillMaxWidth().onFocusChanged { focused = it.isFocused }, singleLine = true,
                    textStyle = TextStyle(color = theme.fg, fontSize = (if (mono) 14.5 else 15.5).sp, fontFamily = if (mono) UbuntuMono else Ubuntu),
                    cursorBrush = SolidColor(theme.accent),
                    visualTransformation = if (hidden) PasswordVisualTransformation() else VisualTransformation.None,
                    keyboardOptions = KeyboardOptions(
                        capitalization = KeyboardCapitalization.None, autoCorrectEnabled = false,
                        keyboardType = if (hidden) KeyboardType.Password else KeyboardType.Ascii,
                    ),
                )
            }
            if (suffix != null) Txt(suffix, 14f, theme.mute, mono = true, lines = 1)
            if (eye != null) Box(Modifier.size(38.dp).press(rounded(12), onClick = eye), contentAlignment = Alignment.Center) { Icon(if (eyeOn) "eyeoff" else "eye", 19, if (eyeOn) theme.accentT else theme.mute) }
        }
    }
}

// ---- the background work: one switch for the connections and for DDNS ----

/** How the background work stands: allowed and on, turned off by the person, or on but the notifications are refused (the service is not seen then). */
enum class BackgroundLook(val title: String, val row: String) {
    ON("droid.bg.on", "droid.bg.row.on"), OFF("droid.bg.off", "droid.bg.row.off"), ASK("droid.bg.ask", "droid.bg.row.ask")
}

fun backgroundLook(context: Context, work: BackgroundWork): BackgroundLook = when {
    !work.wanted -> BackgroundLook.OFF
    Build.VERSION.SDK_INT >= 33 && context.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED -> BackgroundLook.ASK
    else -> BackgroundLook.ON
}

/** The window "Background work" (the same as on the iPhone, without the location: Android keeps the process with a service). */
@Composable
fun BackgroundSheet(state: ShellState, app: LinagerApp, close: () -> Unit) {
    val context = LocalContext.current
    val work = app.background
    val look = backgroundLook(context, work)
    val sessions = state.connections.all.size
    val address = app.ddns.active
    // the window is opened again after the person came back from the settings of Android
    SheetFrame(L("droid.bg.title"), close, large = true, footer = {
        val open = {
            runCatching {
                context.startActivity(Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE, context.packageName).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
            }
            Unit
        }
        ShortButton(L("droid.bg.openSettings"), primary = look == BackgroundLook.ASK, onClick = open)
    }) {
        Row(Modifier.padding(horizontal = 20.dp, vertical = 4.dp).fillMaxWidth().background(theme.chip, rounded(20)).padding(14.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            Box(Modifier.padding(start = 4.dp).size(12.dp).background(if (look == BackgroundLook.ON) theme.ok else if (look == BackgroundLook.ASK) theme.warn else theme.off, CircleShape))
            Column {
                Txt(L(look.title), 16f, theme.fg, weight = FontWeight.Medium)
                Txt(L(look.title + ".text"), 13f, theme.fg2)
            }
        }
        Row(Modifier.padding(horizontal = 20.dp, vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Tile(Modifier.weight(1f), "terminal", L("droid.bg.tile.conn"), if (sessions > 0) L("droid.bg.tile.conn.n", sessions) else L("droid.bg.tile.none"), look == BackgroundLook.ON && sessions > 0)
            Tile(Modifier.weight(1f), "globe", "DDNS", L(if (address) "droid.bg.tile.on" else "droid.bg.tile.off"), look == BackgroundLook.ON && address)
        }
        Row(Modifier.fillMaxWidth().press { work.set(!work.wanted) }.padding(horizontal = 20.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically) {
            Txt(L("droid.bg.keep"), 15.5f, theme.fg, Modifier.weight(1f))
            PillSwitch(work.wanted)
        }
        Column(Modifier.padding(horizontal = 20.dp, vertical = 6.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            listOf("terminal" to "droid.bg.p1", "shieldok" to "droid.bg.p2", "clock" to "droid.bg.p3", "info" to "droid.bg.p4").forEach { (icon, text) ->
                Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Icon(icon, 19, theme.accentT, Modifier.padding(top = 1.dp))
                    Txt(L(text), 14.5f, theme.fg)
                }
            }
        }
    }
}

@Composable
private fun Tile(modifier: Modifier, icon: String, name: String, value: String, active: Boolean) {
    Column(
        modifier.background(if (active) theme.okS else Color.Transparent, rounded(18)).border(1.dp, if (active) theme.ok.copy(alpha = 0.4f) else theme.line, rounded(18)).padding(horizontal = 14.dp, vertical = 11.dp),
        verticalArrangement = Arrangement.spacedBy(3.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Icon(icon, 15, if (active) theme.okT else theme.mute)
            Txt(name, 13f, if (active) theme.okT else theme.mute, lines = 1)
        }
        Txt(value, 15f, theme.fg, weight = FontWeight.Medium, lines = 1)
    }
}
