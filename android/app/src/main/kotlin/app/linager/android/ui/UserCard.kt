package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*

// The card of a user (ios/App/Admin/UserCard.swift): who it is, what they may reach (a line for each step of "Role and access", which
// opens at that step), how they sign in and what can be done with the account.

/** A long list of single devices is cut: "Role and access" has them all. */
private const val SINGLES = 8

private fun moduleIcon(m: String) = when (m) {
    "terminal" -> "terminal"
    "desktop" -> "monitor"
    "assistant" -> "buoy"
    "assistant_view" -> "eye"
    "files" -> "folder"
    "processes" -> "cpu"
    "services" -> "checks"
    "users" -> "users"
    "logs" -> "log"
    "apt" -> "update"
    "disk" -> "disk"
    "network" -> "network"
    "firewall" -> "shield"
    "security" -> "shieldok"
    "docker" -> "container"
    "virt" -> "boxes"
    else -> "layers"
}

@Composable
fun UserCardSheet(state: ShellState, user: UserRow, popups: Popups, close: () -> Unit, password: () -> Unit, edit: (AccessStep) -> Unit, run: (String, suspend () -> Boolean) -> Unit) {
    val model = state.admin.users
    LaunchedEffect(Unit) { model.loadTags() }
    val role = user.userRole
    val draft = AccessDraft.of(role, user.access)
    val tree = DeviceTree(state.folders, state.cards)
    val seen = tree.visible(draft).size
    fun open(step: AccessStep) {
        if (!user.current) edit(step)
    }
    fun ask(title: String, message: String, button: String, block: () -> Unit) {
        close()
        popups.ask(title, message, button) { block() }
    }

    SheetFrame(user.displayName, close, "${user.login} · ${dayText(user.createdAt)}", large = true, footer = {
        ShortButton(L("common.close"), onClick = close)
        if (!user.current) ShortButton(L("ucard.edit"), "pencil", primary = true) { open(AccessStep.REVIEW) }
    }) {
        Row(Modifier.padding(horizontal = 20.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            TextBadge(L("role.${role.wire}"), if (role == UserRole.ADMIN) BadgeTone.INFO else BadgeTone.MUTE)
            TextBadge(L(if (user.totpEnabled) "users.2fa.on" else "users.2fa.off"), if (user.totpEnabled) BadgeTone.OK else BadgeTone.MUTE)
            if (user.current) TextBadge(L("users.you"), BadgeTone.INFO)
            if (user.disabled) TextBadge(L("users.disabled"), BadgeTone.WARN)
        }
        if (role != UserRole.ADMIN) {
            val cells = mutableListOf(Triple(AccessStep.DEVICES, "$seen", L("acx.step.devices")))
            if (role == UserRole.OPERATOR) {
                cells += Triple(AccessStep.MODULES, "${draft.modules.size}", L("acx.step.modules"))
                cells += Triple(AccessStep.WEB, "${draft.web.size}", L("acx.step.web"))
            }
            Row(Modifier.padding(start = 16.dp, end = 16.dp, top = 10.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                cells.forEach { (step, value, label) ->
                    Column(
                        Modifier.weight(1f).background(theme.chip, rounded(14)).press(rounded(14)) { open(step) }.padding(vertical = 9.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        Txt(value, 19f, if (value == "0") theme.mute else theme.fg, weight = FontWeight.Bold)
                        Txt(label, 11f, theme.mute, lines = 1, align = TextAlign.Center)
                    }
                }
            }
        }
        if (user.disabled) NoteBlock(L("ucard.disabled"), NoteTone.WARN, "lock")

        Caption(L("ucard.access"), Modifier.padding(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 2.dp))
        if (role == UserRole.ADMIN) {
            NoteBlock(L("ucard.full"), NoteTone.INFO, "shieldok")
        } else {
            StepRow(AccessStep.SECTIONS, "grid", "", false, ::open) {
                Chips {
                    if (role == UserRole.OPERATOR) CardChip(L("sec.console"), "terminal", main = true)
                    if (role == UserRole.AUDITOR || draft.devices) CardChip(L("sec.servers"), "computer", main = true)
                }
            }
            val empty = draft.groups.isEmpty() && draft.tags.isEmpty() && draft.servers.isEmpty()
            StepRow(AccessStep.DEVICES, "computer", L("ucard.visible", seen), empty, ::open) {
                if (empty) Line(L("acx.sum.none"), warn = true)
                else Chips {
                    draft.groups.forEach { g ->
                        val inside = tree.subtree(g)
                        CardChip((state.folders.firstOrNull { it.id == g }?.name ?: "#$g") + " · " + state.cards.count { it.folderId in inside }, "folder")
                    }
                    draft.tags.forEach { t ->
                        val tag = model.tags.firstOrNull { it.id == t }
                        CardChip((tag?.name ?: "#$t") + " · " + state.cards.count { c -> c.tags.any { it.id == t } }, null, dot = tag?.color ?: "gray")
                    }
                    draft.servers.take(SINGLES).forEach { s -> CardChip(state.cards.firstOrNull { it.id == s }?.name ?: "…", "monitor") }
                    if (draft.servers.size > SINGLES) CardChip(L("ucard.more", draft.servers.size - SINGLES), null)
                }
            }
            if (role == UserRole.OPERATOR) {
                StepRow(AccessStep.MODULES, "layers", "", draft.needsConnection, ::open) {
                    if (draft.modules.isEmpty()) Line(L("acx.sum.needConnect"), warn = true)
                    else {
                        val connect = AdminModules.groups.flatMap { it.second }.filter { it in AdminModules.connect && it in draft.modules }
                        Chips {
                            connect.forEach { CardChip(L("admod.$it"), moduleIcon(it), main = true) }
                            draft.modules.filter { it !in AdminModules.connect }.forEach { CardChip(L("admod.$it"), moduleIcon(it)) }
                        }
                        if (draft.needsConnection) Line(L("acx.sum.needConnect"), warn = true)
                    }
                }
                StepRow(AccessStep.WEB, "waypoints", "", false, ::open) {
                    if (draft.web.isEmpty()) Line(L("acx.sum.noWeb"))
                    else Chips {
                        draft.web.forEach { w ->
                            val r = state.model.webResources.firstOrNull { it.id == w }
                            val icon = "wi-${r?.icon ?: "globe"}"
                            CardChip(r?.name ?: "#$w", if (Icons.has(icon)) icon else "wi-globe")
                        }
                    }
                }
                StepRow(AccessStep.QUICK_SUPPORT, "buoy", "", draft.quickSupport && draft.qsTags.isEmpty(), ::open) {
                    when {
                        !draft.quickSupport -> Line(L("qs.access.off"))
                        draft.qsTags.isEmpty() -> Line(L("ucard.qsNoTags"), warn = true)
                        else -> Chips {
                            draft.qsTags.forEach { t ->
                                val tag = model.qsTags.firstOrNull { it.id == t }
                                CardChip(tag?.name ?: "#$t", null, dot = tag?.color ?: "gray")
                            }
                        }
                    }
                }
            }
        }

        Caption(L("ucard.security"), Modifier.padding(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 2.dp))
        if (user.current) {
            NoteBlock(L("users.selfNote"))
            return@SheetFrame
        }
        ActionRow("key", L("users.act.pw"), L("users.sessionsEnd")) { password() }
        ActionRow("lock", L("users.act.2fa"), if (user.totpEnabled) L("ucard.totpOn", user.recoveryLeft) else L("ucard.totpOff"), enabled = user.totpEnabled) {
            ask(L("users.2fa.title"), L("users.2fa.text", user.login), L("users.act.2fa")) { run(L("users.toast.2fa")) { model.reset2fa(listOf(user.id)) } }
        }
        if (role != UserRole.AUDITOR) SwitchLine(L("users.notify"), user.notify) { run(L("users.toast.saved")) { model.setNotify(user.id, !user.notify) } }

        Caption(L("ucard.account"), Modifier.padding(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 2.dp))
        ActionRow("power", L(if (user.disabled) "users.act.enable" else "users.act.disable"), L(if (user.disabled) "users.act.enable.sub" else "users.act.disable.sub")) {
            if (user.disabled) run(L("users.toast.enabled", user.login)) { model.setDisabled(listOf(user.id), false) }
            else ask(L("users.disable.title"), L("users.disable.text", user.login), L("users.act.disable")) {
                run(L("users.toast.disabled", user.login)) { model.setDisabled(listOf(user.id), true) }
            }
        }
        ActionRow("trash", L("common.delete"), L("users.delete.sub"), danger = true) {
            ask(L("users.delete.title"), L("users.delete.text", user.login), L("common.delete")) { run(L("users.toast.deleted", user.login)) { model.delete(listOf(user.id)) } }
        }
    }
}

@Composable
private fun StepRow(step: AccessStep, icon: String, aside: String, warn: Boolean, open: (AccessStep) -> Unit, content: @Composable ColumnScope.() -> Unit) {
    Row(Modifier.fillMaxWidth().press { open(step) }.padding(horizontal = 20.dp, vertical = 8.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Box(Modifier.size(34.dp).background(if (warn) theme.warnS else theme.chip, rounded(11)), contentAlignment = Alignment.Center) {
            Icon(icon, 18, if (warn) theme.warnT else theme.fg2)
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Txt(if (step == AccessStep.QUICK_SUPPORT) "Quick Support" else L("acx.step.${step.wire}"), 15f, theme.fg)
                if (aside.isNotEmpty()) Txt(aside, 12f, theme.mute)
            }
            content()
        }
        Box(Modifier.padding(top = 10.dp)) { Icon("right", 14, theme.mute) }
    }
}

@Composable
private fun Line(text: String, warn: Boolean = false) = Txt(text, 12.5f, if (warn) theme.warnT else theme.mute)

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Chips(content: @Composable FlowRowScope.() -> Unit) =
    FlowRow(horizontalArrangement = Arrangement.spacedBy(5.dp), verticalArrangement = Arrangement.spacedBy(5.dp), content = content)

/** A chip of the card: an icon or the dot of a tag, and a word; the ways to connect stand out. */
@Composable
private fun CardChip(text: String, icon: String?, main: Boolean = false, dot: String? = null) {
    val ink = if (main) theme.accentT else theme.fg2
    Row(
        Modifier.height(24.dp).background(if (main) theme.accentSoft else theme.chip, rounded(8)).padding(horizontal = 8.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp),
    ) {
        if (icon != null) Icon(icon, 13, ink)
        if (dot != null) Box(Modifier.size(8.dp).background(Color(tagColors[dot] ?: tagColors.getValue("gray")), rounded(2)))
        Txt(text, 12f, ink, lines = 1)
    }
}
