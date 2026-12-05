package app.linager.android.ui

import android.os.Build
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.nestedscroll.NestedScrollConnection
import androidx.compose.ui.input.nestedscroll.NestedScrollSource
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalView
import androidx.core.view.WindowCompat
import androidx.compose.ui.window.DialogWindowProvider
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Velocity
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import kotlinx.coroutines.launch

/** A window from the bottom over the whole screen; a tap above it or "back" closes it. The content is the sheet itself. */
@Composable
fun SheetWindow(close: () -> Unit, content: @Composable () -> Unit) {
    Dialog(close, DialogProperties(usePlatformDefaultWidth = false, decorFitsSystemWindows = false)) {
        BackHandler(onBack = close)
        // a dialog is a window of its own: the icons of the system follow the theme in it too
        val view = LocalView.current
        val light = !theme.dark
        SideEffect {
            (view.parent as? DialogWindowProvider)?.window?.let { window ->
                if (Build.VERSION.SDK_INT >= 29) window.isNavigationBarContrastEnforced = false
                val bars = WindowCompat.getInsetsController(window, view)
                bars.isAppearanceLightNavigationBars = light
                bars.isAppearanceLightStatusBars = light
            }
        }
        Box(Modifier.fillMaxSize().pointerInput(Unit) { detectTapGestures { close() } }, contentAlignment = Alignment.BottomCenter) { content() }
    }
}

/** A sheet with what it holds under each other. */
@Composable
fun Sheet(close: () -> Unit, content: @Composable ColumnScope.() -> Unit) {
    SheetWindow(close) {
        Column(
            Modifier.fillMaxWidth().heightIn(max = 640.dp).background(theme.bg, RoundedCornerShape(topStart = 30.dp, topEnd = 30.dp))
                .pointerInput(Unit) { detectTapGestures { } }.verticalScroll(rememberScrollState()).navigationBarsPadding().padding(24.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp), content = content,
        )
    }
}

/** The question before a dangerous action. */
@Composable
fun Confirm(title: String, message: String?, button: String, close: () -> Unit, run: () -> Unit) {
    Sheet(close) {
        Txt(title, 22f, theme.fg, weight = FontWeight.Bold)
        if (message != null) Txt(message, 14.5f, theme.fg2)
        PrimaryButton(button, danger = true) { close(); run() }
        TextButton(L("common.cancel"), theme.mute, close)
    }
}

@Composable
fun PrimaryButton(title: String, busy: Boolean = false, enabled: Boolean = true, danger: Boolean = false, onClick: () -> Unit) {
    val fill = if (!enabled) theme.chip else if (danger) theme.crit else theme.accent
    Box(
        Modifier.fillMaxWidth().height(52.dp).background(fill, Capsule).press(Capsule, enabled = enabled && !busy, onClick = onClick),
        contentAlignment = Alignment.Center,
    ) { Txt(title, 17f, if (enabled) theme.onAccent else theme.mute, weight = FontWeight.Medium, lines = 1) }
}

@Composable
fun SecondaryButton(title: String, icon: String? = null, onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().height(50.dp).background(theme.chip, Capsule).press(Capsule, onClick = onClick),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp, Alignment.CenterHorizontally),
    ) {
        if (icon != null) Icon(icon, 20, theme.fg)
        Txt(title, 16f, theme.fg, weight = FontWeight.Medium, lines = 1)
    }
}

@Composable
fun TextButton(title: String, color: Color, onClick: () -> Unit) {
    Box(Modifier.fillMaxWidth().height(44.dp).press(Capsule, onClick = onClick), contentAlignment = Alignment.Center) { Txt(title, 15.5f, color, lines = 1) }
}

/** A fingerprint of a certificate, as the other applications show it. */
@Composable
fun FingerprintView(fingerprint: String, modifier: Modifier = Modifier) {
    Box(modifier.fillMaxWidth().background(theme.chip, rounded(16)).padding(14.dp)) {
        SelectionContainer { Txt(fingerprint, 13f, theme.fg2, mono = true) }
    }
}

/** A drag down at the top of a list asks for it again. */
@Composable
fun PullRefresh(refresh: suspend () -> Unit, content: @Composable () -> Unit) {
    val scope = rememberCoroutineScope()
    var pulled by remember { mutableFloatStateOf(0f) }
    var busy by remember { mutableStateOf(false) }
    val reach = with(LocalDensity.current) { 72.dp.toPx() }
    val connection = remember {
        object : NestedScrollConnection {
            override fun onPreScroll(available: androidx.compose.ui.geometry.Offset, source: NestedScrollSource): androidx.compose.ui.geometry.Offset {
                if (available.y >= 0 || pulled <= 0f) return androidx.compose.ui.geometry.Offset.Zero
                val used = maxOf(available.y, -pulled)
                pulled += used
                return androidx.compose.ui.geometry.Offset(0f, used)
            }

            override fun onPostScroll(consumed: androidx.compose.ui.geometry.Offset, available: androidx.compose.ui.geometry.Offset, source: NestedScrollSource): androidx.compose.ui.geometry.Offset {
                if (source != NestedScrollSource.UserInput || available.y <= 0 || busy) return androidx.compose.ui.geometry.Offset.Zero
                pulled += available.y / 2
                return androidx.compose.ui.geometry.Offset(0f, available.y)
            }

            override suspend fun onPreFling(available: Velocity): Velocity {
                if (pulled >= reach && !busy) {
                    busy = true
                    scope.launch {
                        try { refresh() } finally { busy = false }
                    }
                }
                pulled = 0f
                return Velocity.Zero
            }
        }
    }
    Column(Modifier.fillMaxSize().nestedScroll(connection)) {
        val height = with(LocalDensity.current) { if (busy) 28.dp else pulled.coerceAtMost(reach).toDp() * 0.5f }
        if (height > 0.dp) {
            Box(Modifier.fillMaxWidth().height(height), contentAlignment = Alignment.Center) {
                Txt(if (busy) "…" else "↓", 18f, if (busy || pulled >= reach) theme.accentT else theme.mute, align = TextAlign.Center)
            }
        }
        content()
    }
}
