package app.linager.android.ui

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.horizontalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.compose.ui.Alignment
import androidx.compose.ui.text.font.FontWeight
import app.linager.android.core.*
import kotlinx.coroutines.launch

// "Users" of the server (ios/App/Admin/UsersPage.swift).

private sealed interface UsersSheet {
    data class User(val id: Long) : UsersSheet
    data class Access(val id: Long) : UsersSheet
    data class Password(val id: Long) : UsersSheet
    data object New : UsersSheet
}

private fun roleTitle(role: UserRole) = L("role.${role.wire}")

private fun accessSummary(u: UserRow): String = when (u.userRole) {
    UserRole.ADMIN -> L("users.full")
    UserRole.OPERATOR -> L("users.accessOp", u.access?.reach ?: 0, u.access?.agentModules?.size ?: 0) + (if (u.access?.quickSupport == true) " · Quick Support" else "") +
        (if (u.access?.devices == false) " · " + L("acx.sum.console") else "")
    UserRole.AUDITOR -> L("users.accessAud", u.access?.reach ?: 0)
}

@Composable
fun AdminUsersPage(state: ShellState) {
    val model = state.admin.users
    val scope = LocalAppScope.current
    val selection = remember { Selection() }
    val popups = remember { Popups() }
    var sheet by remember { mutableStateOf<UsersSheet?>(null) }
    LaunchedEffect(model) { model.load() }
    selection.keep(model.shown.map { it.id.toString() })

    fun run(done: String, block: suspend () -> Boolean) {
        scope.launch { state.say(if (block()) done else model.error?.let(::problemText).orEmpty()) }
    }
    fun picked(ids: List<String>) = ids.mapNotNull { id -> id.toLongOrNull()?.let(model::user) }

    AdminScroll(overlay = {
        ActionPanel(
            selection, popups,
            main = listOf(
                PanelAction("shield", L("users.panel.access"), single = true) { ids ->
                    selection.end()
                    picked(ids).firstOrNull()?.let { sheet = UsersSheet.Access(it.id) }
                },
                PanelAction("power", L("users.act.disable")) { ids ->
                    val list = picked(ids).filter { !it.current }
                    selection.end()
                    if (list.isEmpty()) return@PanelAction
                    if (list.all { it.disabled }) run(L("users.toast.enabledMany", list.size)) { model.setDisabled(list.map { it.id }, false) }
                    else popups.ask(L("users.disable.many", list.size), L("users.disable.textMany"), L("users.act.disable")) {
                        run(L("users.toast.disabledMany", list.size)) { model.setDisabled(list.map { it.id }, true) }
                    }
                },
                PanelAction("trash", L("common.delete"), destructive = true) { ids ->
                    val list = picked(ids).filter { !it.current }
                    selection.end()
                    if (list.isEmpty()) return@PanelAction
                    popups.ask(L("users.delete.many", list.size), L("users.delete.textMany"), L("common.delete")) {
                        run(L("users.toast.deletedMany", list.size)) { model.delete(list.map { it.id }) }
                    }
                },
            ),
            more = listOf(
                PanelAction("key", L("users.act.pw"), single = true) { ids ->
                    selection.end()
                    picked(ids).firstOrNull()?.let { sheet = UsersSheet.Password(it.id) }
                },
                PanelAction("lock", L("users.act.2fa")) { ids ->
                    val list = picked(ids).filter { it.totpEnabled && !it.current }
                    selection.end()
                    if (list.isEmpty()) state.say(L("users.2fa.none"))
                    else popups.ask(L("users.2fa.title"), L("users.2fa.textMany"), L("users.act.2fa")) { run(L("users.toast.2fa")) { model.reset2fa(list.map { it.id }) } }
                },
            ),
        )
    }) {
        TopActions { PageButton(L("users.add"), "userplus", primary = true) { sheet = UsersSheet.New } }
        PageNote(L("users.hint"))
        Row(Modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            listOf(null, UserRole.ADMIN, UserRole.OPERATOR, UserRole.AUDITOR).forEach { role ->
                Chip(L("users.filter.${role?.wire ?: "all"}"), model.filter == role, count = model.users.count { role == null || it.userRole == role }) {
                    selection.end()
                    model.filter = role
                }
            }
        }
        ErrorLine(model.error)
        if (!model.loaded) Txt("…", 28f, theme.mute, Modifier.padding(top = 60.dp, start = 20.dp))
        else if (model.shown.isEmpty()) Nothing(L("users.empty"))
        else model.shown.forEach { u ->
            key(u.id) {
                SwipeRow(u.id.toString(), selection, swipes = !u.current, multi = true) {
                    ManageRecord(
                        u.displayName + (if (u.current) " · " + L("users.you") else ""), u.login,
                        (if (u.disabled) L("users.disabled") + " · " else "") + accessSummary(u), onClick = { sheet = UsersSheet.User(u.id) }, off = u.disabled,
                        lead = { Avatar(u.initials, off = u.disabled) },
                    ) {
                        Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(4.dp)) {
                            TextBadge(roleTitle(u.userRole), if (u.userRole == UserRole.ADMIN) BadgeTone.MUTE else BadgeTone.INFO)
                            TextBadge(L(if (u.totpEnabled) "users.2fa.on" else "users.2fa.off"), if (u.totpEnabled) BadgeTone.OK else BadgeTone.MUTE)
                        }
                    }
                }
            }
        }
        FootNote(L("users.foot"))
    }

    val close = { sheet = null }
    when (val s = sheet) {
        is UsersSheet.User -> model.user(s.id)?.let { u -> UserSheet(model, u, popups, close, { sheet = it }) { done, block -> run(done, block) } }
        is UsersSheet.Access -> model.user(s.id)?.let { AccessFlowSheet(state, it, close) }
        is UsersSheet.Password -> model.user(s.id)?.let { PasswordSheet(state, it, close) }
        UsersSheet.New -> AccessFlowSheet(state, null, close)
        null -> {}
    }
    popups.Layer()
}

@Composable
private fun UserSheet(model: UsersModel, u: UserRow, popups: Popups, close: () -> Unit, open: (UsersSheet) -> Unit, run: (String, suspend () -> Boolean) -> Unit) {
    SheetFrame(u.displayName, close, "${u.login} · ${roleTitle(u.userRole)}", large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
        FactRow(L("users.f.2fa"), L(if (u.totpEnabled) "users.on" else "users.off"))
        FactRow(L("users.f.access"), accessSummary(u))
        if (u.userRole == UserRole.OPERATOR) FactRow(L("users.f.sections"), L(if (u.access?.devices == false) "acx.sum.console" else "acx.sum.both"))
        FactRow(L("users.f.notify"), if (u.userRole == UserRole.AUDITOR) "—" else L(if (u.notify) "users.notify.on" else "users.notify.off"))
        FactRow(L("users.f.created"), dayText(u.createdAt))
        if (u.disabled) NoteBlock(L("users.disabledNote"), NoteTone.WARN, "alert")
        if (u.current) {
            NoteBlock(L("users.selfNote"))
            return@SheetFrame
        }
        fun ask(title: String, message: String, button: String, block: () -> Unit) {
            close()
            popups.ask(title, message, button) { block() }
        }
        ActionRow("shield", L("users.act.access"), roleTitle(u.userRole)) { open(UsersSheet.Access(u.id)) }
        ActionRow("key", L("users.act.pw"), L("users.sessionsEnd")) { open(UsersSheet.Password(u.id)) }
        ActionRow("lock", L("users.act.2fa"), L("users.sessionsEnd"), enabled = u.totpEnabled) {
            ask(L("users.2fa.title"), L("users.2fa.text", u.login), L("users.act.2fa")) { run(L("users.toast.2fa")) { model.reset2fa(listOf(u.id)) } }
        }
        ActionRow("power", L(if (u.disabled) "users.act.enable" else "users.act.disable"), L(if (u.disabled) "users.act.enable.sub" else "users.act.disable.sub")) {
            if (u.disabled) {
                run(L("users.toast.enabled", u.login)) { model.setDisabled(listOf(u.id), false) }
                close()
            } else ask(L("users.disable.title"), L("users.disable.text", u.login), L("users.act.disable")) {
                run(L("users.toast.disabled", u.login)) { model.setDisabled(listOf(u.id), true) }
            }
        }
        ActionRow("trash", L("common.delete"), L("users.delete.sub"), danger = true) {
            ask(L("users.delete.title"), L("users.delete.text", u.login), L("common.delete")) { run(L("users.toast.deleted", u.login)) { model.delete(listOf(u.id)) } }
        }
    }
}

@Composable
private fun PasswordSheet(state: ShellState, user: UserRow, close: () -> Unit) {
    val model = state.admin.users
    val scope = LocalAppScope.current
    var password by remember { mutableStateOf("") }
    var problem by remember { mutableStateOf<String?>(null) }
    SheetFrame(L("users.pw.title"), close, user.login, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("users.act.pw"), primary = true, busy = model.working) {
            if (!UserForm.passwordValid(password)) problem = L("users.err.password")
            else scope.launch {
                if (model.setPassword(user.id, password)) {
                    state.say(L("users.toast.pw"))
                    close()
                } else problem = model.error?.let(::problemText)
            }
        }
    }) {
        Field(L("users.password"), password, { password = it }, secure = true, first = true)
        InlineError(problem)
        PageNote(L("users.pw.note"))
    }
}
