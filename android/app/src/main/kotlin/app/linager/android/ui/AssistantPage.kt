package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.AssistSettings
import app.linager.android.core.AssistVideoSupport
import app.linager.android.core.LinagerError
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch

/**
 * "Assistant" of the Settings (ios/App/Settings/AssistantPage.swift): how the screen of a computer is carried and at what quality. The
 * settings belong to the account: one set for every computer and every client. A choice is saved at once.
 */
@Composable
fun AssistantPage(state: ShellState) {
    val model = state.model
    val scope = rememberCoroutineScope()
    var settings by remember { mutableStateOf<AssistSettings?>(null) }
    var unavailable by remember { mutableStateOf(false) }
    var more by remember { mutableStateOf(false) }
    // the saves go one after another: the last choice wins
    var saving by remember { mutableStateOf<Job?>(null) }

    suspend fun load() {
        try {
            settings = model.assistantSettings()
            unavailable = false
        } catch (e: LinagerError) {
            unavailable = true // a server of an earlier version has no such page of settings
        }
    }
    LaunchedEffect(Unit) { load() }

    fun save(next: AssistSettings) {
        if (next == settings) return
        settings = next
        val before = saving
        saving = scope.launch {
            before?.join()
            try {
                model.saveAssistantSettings(next)
            } catch (e: LinagerError) {
                state.say(L("remote.settings.failed"))
                load()
            }
        }
    }

    val s = settings
    if (s == null) {
        if (unavailable) Box(Modifier.padding(horizontal = 20.dp, vertical = 20.dp)) { InlineError(L("assist.q.unavailable")) }
        return
    }
    Column(Modifier.fillMaxWidth()) {
        PageCaption("assist.q.method")
        Segments(listOf("tiles" to L("assist.q.tiles"), "vp9" to "VP9"), s.codec ?: "tiles") { save(s.copy(codec = it)) }
        if (s.codec == "vp9" && !AssistVideoSupport.vp9) Txt(L("assist.q.noVp9App"), 12.5f, theme.warnT, Modifier.padding(start = 20.dp, end = 20.dp, top = 12.dp))

        PageCaption("assist.q.quality")
        AssistSettings.Preset.entries.forEach { p ->
            val on = s.preset == p
            val key = p.name.lowercase()
            Row(
                Modifier.padding(start = 16.dp, end = 16.dp, bottom = 8.dp).fillMaxWidth().background(if (on) theme.accentSoft else theme.hover, rounded(14))
                    .press(rounded(14)) { save(s.with(p)) }.padding(horizontal = 14.dp, vertical = 13.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                Icon(if (p == AssistSettings.Preset.ECO) "leaf" else if (p == AssistSettings.Preset.NORMAL) "gauge" else "sparkles", 20, if (on) theme.accentT else theme.fg2)
                Column(Modifier.weight(1f)) {
                    Txt(L("assist.q.$key"), 15.5f, theme.fg)
                    Txt(L("assist.q.figure", figure(p.mbit), p.fps), 12.5f, theme.mute)
                }
                if (on) Icon("check", 18, theme.accentT) else Spacer(Modifier.size(18.dp))
            }
        }
        SwitchRow("assist.q.cursor", s.showCursor) { save(s.copy(showCursor = !s.showCursor)) }
        // a server of an earlier version says nothing of the effects
        if (s.effects != null) SwitchRow("assist.q.effects", s.effects == "off") { save(s.copy(effects = if (s.effects == "off") "on" else "off")) }
        IconRow("sliders", L("assist.q.more"), if (s.preset == null) L("assist.q.own") else "", if (more) "up" else "down") { more = !more }
        if (more) {
            PageCaption("assist.q.fps")
            Segments(AssistSettings.FPS_STEPS.map { it to "$it" }, s.fps) { save(s.copy(fps = it)) }
            PageCaption("assist.q.limit")
            // zero stands for "no limit"
            Segments(AssistSettings.MBIT_STEPS.map { it to figure(it) } + (0.0 to "∞"), if (s.nolimit) 0.0 else s.mbit) {
                save(if (it == 0.0) s.copy(nolimit = true) else s.copy(mbit = it, nolimit = false))
            }
            if (s.codec != "vp9") {
                PageCaption("assist.q.colors")
                Segments(AssistSettings.COLOR_MODES.map { it to L("assist.q.color.$it") }, s.colors) { save(s.copy(colors = it)) }
            }
            SwitchRow("assist.q.auto", s.auto) { save(s.copy(auto = !s.auto)) }
            IconRow("reset", L("assist.q.reset"), "", null) { save(s.with(AssistSettings.Preset.NORMAL).copy(auto = true, showCursor = false, effects = s.effects?.let { "on" })) }
        }
        Txt(L("assist.q.scope"), 12.5f, theme.mute, Modifier.padding(start = 20.dp, end = 20.dp, top = 12.dp))
    }
}

/** A figure of the traffic in the language of the phone: "0,5", "4". */
private fun figure(v: Double): String = java.text.NumberFormat.getInstance(java.util.Locale.getDefault()).format(v)

@Composable
private fun PageCaption(key: String) {
    Caption(L(key), Modifier.padding(start = 20.dp, end = 20.dp, top = 22.dp, bottom = 8.dp))
}

/** A choice of one of a few short words: a track with the chosen one raised (the SegBar of the iPhone). */
@Composable
private fun <V> Segments(options: List<Pair<V, String>>, selected: V, pick: (V) -> Unit) {
    Row(
        Modifier.padding(horizontal = 16.dp).fillMaxWidth().background(theme.chip, rounded(14)).padding(4.dp),
        horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        options.forEach { (value, label) ->
            val on = value == selected
            Box(
                Modifier.weight(1f).height(34.dp).background(if (on) theme.accentSoft else androidx.compose.ui.graphics.Color.Transparent, rounded(11))
                    .press(rounded(11)) { if (!on) pick(value) },
                contentAlignment = Alignment.Center,
            ) {
                Txt(label, 13.5f, if (on) theme.accentT else theme.chipFg, weight = if (on) FontWeight.Medium else FontWeight.Normal, lines = 1, align = TextAlign.Center)
            }
        }
    }
}

@Composable
private fun SwitchRow(key: String, on: Boolean, flip: () -> Unit) {
    Row(Modifier.fillMaxWidth().press(onClick = flip).padding(horizontal = 20.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Txt(L(key), 15.5f, theme.fg, Modifier.weight(1f))
        PillSwitch(on)
    }
}

@Composable
private fun IconRow(icon: String, title: String, value: String, chevron: String?, action: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().press(rounded(14), onClick = action).padding(horizontal = 20.dp, vertical = 13.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Icon(icon, 18, theme.fg2)
        Txt(title, 15.5f, theme.fg, Modifier.weight(1f), lines = 1)
        if (value.isNotEmpty()) Txt(value, 14f, theme.mute, lines = 1)
        if (chevron != null) Icon(chevron, 16, theme.mute)
    }
}
