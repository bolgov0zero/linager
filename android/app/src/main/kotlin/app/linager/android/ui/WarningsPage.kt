package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlinx.coroutines.launch

/** The warnings: which problems of a device put it among the "Problem" ones. One setting of the server for every client. */
@Composable
fun ColumnScope.AdminWarningsPage(state: ShellState) {
    val model = state.admin.warnings
    val scope = rememberCoroutineScope()
    LaunchedEffect(model) { model.load() }
    AdminScroll(overlay = {
        if (model.dirty) Row(
            Modifier.align(Alignment.BottomCenter).navigationBarsPadding().padding(horizontal = 12.dp, vertical = 14.dp).fillMaxWidth()
                .background(theme.pop, Capsule).border(1.dp, theme.line, Capsule).padding(8.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            ShortButton(L("common.cancel")) { model.revert() }
            ShortButton(L("common.save"), primary = true, busy = model.working) { scope.launch { if (model.save()) state.say(L("warn.saved")) } }
        }
    }) {
        PageNote(L("warn.lead"))
        Row(
            Modifier.padding(horizontal = 20.dp, vertical = 4.dp).background(theme.accentSoft, Capsule).padding(horizontal = 12.dp, vertical = 7.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Icon("layers", 14, theme.accentT)
            Txt(L("warn.scope"), 12.5f, theme.accentT, lines = 1)
        }
        ErrorLine(model.error)
        if (!model.loaded) {
            if (model.error == null) Txt("…", 28f, theme.mute, Modifier.padding(start = 20.dp, top = 40.dp))
            return@AdminScroll
        }
        // how many devices would be "problem" ones with this choice, and which
        val hit = state.cards.filter { c -> WarnKind.trouble(c, state.model.agentFlags[c.id]).any { it in model.chosen } }
        Column(
            Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 10.dp).background(theme.chip.copy(alpha = 0.5f), rounded(18)).padding(14.dp),
            verticalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Row(verticalAlignment = Alignment.Bottom, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Txt("${hit.size}", 30f, if (hit.isEmpty()) theme.okT else theme.warnT, weight = FontWeight.Bold)
                Txt(L("warn.of", state.cards.size), 14f, theme.mute, Modifier.padding(bottom = 4.dp))
            }
            Txt(if (hit.isEmpty()) L("warn.nobody") else hit.take(8).joinToString(", ") { it.name } + if (hit.size > 8) ", …" else "", 12.5f, theme.fg2)
        }
        Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            ShortButton(L("warn.all"), enabled = model.chosen.size < WarnKind.entries.size) { model.chosen = WarnKind.entries.toSet() }
            ShortButton(L("warn.none"), enabled = model.chosen.isNotEmpty()) { model.chosen = emptySet() }
        }
        WarnKind.entries.groupBy { it.group }.forEach { (group, kinds) ->
            SectionCaption(L("warn.group.$group"))
            kinds.forEach { kind ->
                WarnRow(kind, kind in model.chosen) { if (!model.working) model.chosen = if (kind in model.chosen) model.chosen - kind else model.chosen + kind }
            }
        }
    }
}

@Composable
private fun WarnRow(kind: WarnKind, on: Boolean, flip: () -> Unit) {
    val (fg, bg) = when (kind) {
        WarnKind.CPU, WarnKind.MEM, WarnKind.DISK -> theme.accentT to theme.accentSoft
        WarnKind.SVC -> theme.critT to theme.critS
        WarnKind.OFF -> theme.chipFg to theme.chip
        else -> theme.warnT to theme.warnS
    }
    Row(
        Modifier.fillMaxWidth().press(onClick = flip).heightIn(min = 56.dp).padding(horizontal = 20.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Box(Modifier.size(34.dp).background(bg, rounded(11)), contentAlignment = Alignment.Center) { Icon(kind.icon, 18, fg) }
        Column(Modifier.weight(1f)) {
            Txt(L("warn.k.${kind.id}"), 15f, theme.fg)
            Txt(L("warn.k.${kind.id}.hint"), 12.5f, theme.mute)
        }
        Box(
            Modifier.size(24.dp).background(if (on) theme.accent else Color.Transparent, rounded(8)).border(2.dp, if (on) theme.accent else theme.fg.copy(alpha = 0.2f), rounded(8)),
            contentAlignment = Alignment.Center,
        ) { if (on) Icon("check", 14, theme.onAccent) }
    }
}
