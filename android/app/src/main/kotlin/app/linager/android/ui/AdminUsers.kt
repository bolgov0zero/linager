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
    UserRole.OPERATOR -> L("users.accessOp", u.access?.reach ?: 0, u.access?.agentModules?.size ?: 0) + (if (u.access?.quickSupport == true) " · Quick Support" else "")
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
        is UsersSheet.Access -> model.user(s.id)?.let { AccessSheet(state, it, close) }
        is UsersSheet.Password -> model.user(s.id)?.let { PasswordSheet(state, it, close) }
        UsersSheet.New -> NewUserSheet(state, close) { sheet = it }
        null -> {}
    }
    popups.Layer()
}

@Composable
private fun UserSheet(model: UsersModel, u: UserRow, popups: Popups, close: () -> Unit, open: (UsersSheet) -> Unit, run: (String, suspend () -> Boolean) -> Unit) {
    SheetFrame(u.displayName, close, "${u.login} · ${roleTitle(u.userRole)}", large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
        FactRow(L("users.f.2fa"), L(if (u.totpEnabled) "users.on" else "users.off"))
        FactRow(L("users.f.access"), accessSummary(u))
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
private fun RoleCards(role: UserRole, pick: (UserRole) -> Unit) {
    Caption(L("users.role"), Modifier.padding(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 6.dp))
    UserRole.entries.forEach { ChoiceCard(roleTitle(it), L("users.roleHint.${it.wire}"), role == it) { pick(it) } }
}

@Composable
private fun NewUserSheet(state: ShellState, close: () -> Unit, open: (UsersSheet) -> Unit) {
    val model = state.admin.users
    val scope = LocalAppScope.current
    var name by remember { mutableStateOf("") }
    var login by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var role by remember { mutableStateOf(UserRole.OPERATOR) }
    var problem by remember { mutableStateOf<String?>(null) }
    fun create() {
        val n = name.trim()
        val l = login.trim()
        problem = when {
            n.isEmpty() -> L("users.err.name")
            !UserForm.loginValid(l) -> L("users.err.login")
            model.users.any { it.login == l } -> L("users.err.taken")
            !UserForm.passwordValid(password) -> L("users.err.password")
            else -> null
        }
        if (problem != null) return
        scope.launch {
            val id = model.create(l, n, password, role)
            if (id == null) {
                problem = model.error?.let(::problemText)
                return@launch
            }
            state.say(L("users.toast.created"))
            // an operator and an auditor are given what they may reach right away
            if (role == UserRole.ADMIN) close() else open(UsersSheet.Access(id))
        }
    }
    SheetFrame(L("users.new"), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("users.create"), primary = true, busy = model.working) { create() }
    }) {
        Field(L("users.name"), name, { name = it })
        Field(L("users.login"), login, { login = it }, mono = true)
        Field(L("users.password"), password, { password = it }, secure = true)
        RoleCards(role) { role = it }
        InlineError(problem)
        if (role != UserRole.ADMIN) PageNote(L("users.new.access"))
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

private enum class Step { MAIN, SERVERS, TAGS, WEB, MODULES, QUICK }

private fun <T> toggled(list: List<T>, value: T) = if (value in list) list - value else list + value

@Composable
private fun AccessSheet(state: ShellState, user: UserRow, close: () -> Unit) {
    val model = state.admin.users
    val scope = LocalAppScope.current
    var step by remember { mutableStateOf(Step.MAIN) }
    // what was read when the sheet opened: the list may be read again under it
    var name by remember { mutableStateOf(user.name) }
    var role by remember { mutableStateOf(user.userRole) }
    var notify by remember { mutableStateOf(user.notify) }
    var access by remember { mutableStateOf(user.access ?: UserAccess()) }
    var problem by remember { mutableStateOf<String?>(null) }
    LaunchedEffect(Unit) { model.loadTags() }

    @Composable
    fun choices(title: String, hint: String, count: Int, content: @Composable ColumnScope.() -> Unit) {
        SheetFrame(title, { step = Step.MAIN }, hint, large = true, footer = {
            ShortButton(if (count > 0) "$count" else "", "check", primary = true) { step = Step.MAIN }
        }, content = content)
    }

    when (step) {
        Step.MAIN -> SheetFrame(L("users.access.title"), close, user.login, large = true, footer = {
            ShortButton(L("common.cancel"), onClick = close)
            ShortButton(L("users.apply"), primary = true, busy = model.working) {
                val n = name.trim()
                if (n.isEmpty()) problem = L("users.err.name")
                else scope.launch {
                    if (model.saveAccess(user, n, role, notify, access)) {
                        state.say(L("users.toast.saved"))
                        close()
                    } else problem = model.error?.let(::problemText)
                }
            }
        }) {
            Field(L("users.name"), name, { name = it })
            RoleCards(role) { role = it }
            if (role != UserRole.ADMIN) {
                Caption(L("users.accessCap"), Modifier.padding(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 2.dp))
                ActionRow("computer", L("users.servers"), trailing = "${access.servers.size + access.groups.size}") { step = Step.SERVERS }
                ActionRow("tag", L("users.tags"), trailing = "${access.tags.size}") { step = Step.TAGS }
                if (role == UserRole.OPERATOR) {
                    ActionRow("waypoints", L("users.web"), trailing = "${access.web.size}") { step = Step.WEB }
                    ActionRow("layers", L("users.modules"), trailing = "${access.agentModules.size}") { step = Step.MODULES }
                    ActionRow("buoy", "Quick Support", trailing = if (access.quickSupport) "${access.qsTags.size}" else L("qs.access.off")) { step = Step.QUICK }
                }
            }
            if (role != UserRole.AUDITOR) {
                SwitchLine(L("users.notify"), notify) { notify = !notify }
                PageNote(L("users.notify.hint"))
            }
            InlineError(problem)
        }
        Step.SERVERS -> choices(L("users.servers"), L("users.servers.hint"), access.servers.size + access.groups.size) {
            val folders = state.folders
            if (folders.isNotEmpty()) {
                SectionCaption(L("users.folders"))
                folders.forEach { f ->
                    PickRow(f.name, f.id in access.groups, sub = folders.firstOrNull { it.id == f.parentId }?.name) { access = access.copy(groups = toggled(access.groups, f.id)) }
                }
            }
            SectionCaption(L("users.servers.cap"))
            state.cards.sortedBy { it.name.lowercase() }.forEach { c ->
                PickRow(c.name, c.id in access.servers, sub = folders.firstOrNull { it.id == c.folderId }?.name) { access = access.copy(servers = toggled(access.servers, c.id)) }
            }
        }
        Step.TAGS -> choices(L("users.tags"), L("users.tags.hint"), access.tags.size) {
            if (model.tags.isEmpty()) Nothing(L("users.tags.none"))
            model.tags.forEach { t -> PickRow(t.name, t.id in access.tags) { access = access.copy(tags = toggled(access.tags, t.id)) } }
        }
        Step.WEB -> choices(L("users.web"), L("users.web.hint"), access.web.size) {
            if (state.model.webResources.isEmpty()) Nothing(L("users.web.none"))
            state.model.webResources.forEach { w -> PickRow(w.name, w.id in access.web, sub = w.address) { access = access.copy(web = toggled(access.web, w.id)) } }
        }
        Step.MODULES -> choices(L("users.modules"), L("users.modules.hint"), access.agentModules.size) {
            AdminModules.groups.forEach { (group, modules) ->
                SectionCaption(L("admod.group.$group"))
                modules.forEach { m ->
                    PickRow(L("admod.$m"), m in access.modules, sub = if (m in AdminModules.root) L("admod.root") else null) { access = access.copy(modules = toggled(access.modules, m)) }
                }
            }
            if (AdminModules.hasRoot(access.modules)) NoteBlock(L("admod.rootWarn"), NoteTone.WARN, "alert")
        }
        Step.QUICK -> choices("Quick Support", L("qs.access.hint"), access.qsTags.size) {
            PickRow(L("qs.access.allow"), access.quickSupport, sub = L("qs.access.allowHint")) { access = access.withQuickSupport(!access.quickSupport) }
            if (access.quickSupport) {
                NoteBlock(L("qs.access.warn"), NoteTone.WARN, "alert")
                SectionCaption(L("users.tags"))
                if (model.qsTags.isEmpty()) Nothing(L("qs.access.noTags"))
                model.qsTags.forEach { t -> PickRow(t.name, t.id in access.qsTags) { access = access.copy(qsTags = toggled(access.qsTags, t.id)) } }
            }
        }
    }
}
