package app.linager.android.ui

import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlinx.coroutines.launch

// The accounts of a server, Linux and Windows (ios/App/Server/HostUsersSection.swift, WinUsersSection.swift).

private data class Account(
    val name: String, val desc: String, val rights: String?, val danger: Boolean = false, val off: String = "", val sessions: Int = 0, val system: Boolean,
)

private data class OpenSession(val id: String, val user: String, val sub: String, val end: (() -> Unit)?)

private enum class AccountFilter(val key: String) {
    PEOPLE("srv.usr.f.people"), ADMINS("srv.usr.f.admins"), SYSTEM("srv.usr.f.system");

    fun passes(a: Account) = when (this) {
        PEOPLE -> !a.system
        ADMINS -> a.rights != null && !a.system
        SYSTEM -> a.system
    }
}

private sealed interface UserSheet {
    data class User(val name: String) : UserSheet
    data object Add : UserSheet
    data class Edit(val name: String) : UserSheet
    data class Password(val name: String) : UserSheet
    data class Delete(val name: String) : UserSheet
}

@Composable
private fun AccountList(
    ui: ServerUi, accounts: List<Account>, sessions: List<OpenSession>, filter: AccountFilter, pick: (AccountFilter) -> Unit, canAdd: Boolean,
    add: () -> Unit, open: (String) -> Unit,
) {
    if (sessions.isNotEmpty()) {
        Column(
            Modifier.padding(horizontal = 12.dp, vertical = 6.dp).fillMaxWidth().border(1.dp, theme.line, rounded(24)).padding(14.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            sessions.forEach { s ->
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    StateDot(theme.ok)
                    Column(Modifier.weight(1f)) {
                        Txt(s.user, 15.5f, theme.fg, weight = FontWeight.Medium, lines = 1)
                        Txt(s.sub, 12.5f, theme.mute, lines = 1)
                    }
                    if (s.end != null) {
                        Box(Modifier.height(32.dp).press(Capsule, onClick = s.end).padding(horizontal = 10.dp), contentAlignment = Alignment.Center) {
                            Txt(L("srv.usr.end"), 13.5f, theme.critT, weight = FontWeight.Medium, lines = 1)
                        }
                    }
                }
            }
        }
    }
    TopActions { PageButton(L("users.add"), "userplus", primary = true, enabled = canAdd) { ui.selection.end(); add() } }
    Row(Modifier.padding(horizontal = 14.dp, vertical = 6.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        AccountFilter.entries.forEach { f ->
            Chip(L(f.key), filter == f, count = accounts.count { f.passes(it) }) {
                ui.selection.end()
                pick(f)
            }
        }
    }
    val shown = accounts.filter { filter.passes(it) }
    if (shown.isEmpty()) Txt(L("users.empty"), 14f, theme.mute, Modifier.fillMaxWidth().padding(top = 30.dp), align = TextAlign.Center)
    shown.forEach { a ->
        key(a.name) {
            SwipeRow(a.name, ui.selection, swipes = !a.system) {
                Row(
                    Modifier.fillMaxWidth().press(rounded(14)) { open(a.name) }.padding(horizontal = 20.dp, vertical = 8.dp),
                    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    Avatar(a.name.take(1).uppercase(), off = a.off.isNotEmpty() || a.system)
                    Column(Modifier.weight(1f)) {
                        Txt(a.name, 15.5f, if (a.off.isEmpty()) theme.fg else theme.mute, weight = FontWeight.Medium, lines = 1)
                        Row {
                            if (a.off.isNotEmpty()) Txt(a.off + if (a.desc.isEmpty()) "" else " · ", 12.5f, theme.warnT, lines = 1)
                            Txt(a.desc, 12.5f, theme.mute, lines = 1)
                        }
                    }
                    Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(3.dp)) {
                        TextBadge(a.rights ?: L("srv.usr.plain"), if (a.rights == null) BadgeTone.MUTE else if (a.danger) BadgeTone.BAD else BadgeTone.WARN)
                        if (a.sessions > 0) Txt(if (a.sessions > 1) L("srv.usr.sessionsN", a.sessions) else L("srv.usr.online"), 11.5f, theme.mute, lines = 1)
                    }
                }
            }
        }
    }
}

/** What a sheet that saves does with its button: the words of a failure stay under the fields. */
private class Saving(private val scope: kotlinx.coroutines.CoroutineScope, private val close: () -> Unit) {
    var working by mutableStateOf(false)
    var error by mutableStateOf<String?>(null)

    fun go(action: suspend () -> String?) {
        working = true
        scope.launch {
            error = action()
            working = false
            if (error == null) close()
        }
    }
}

@Composable
private fun saving(close: () -> Unit): Saving {
    val scope = rememberCoroutineScope()
    return remember { Saving(scope, close) }
}

@Composable
private fun PasswordSheet(name: String, minimum: Int, close: () -> Unit, save: suspend (String) -> String?) {
    var first by remember { mutableStateOf("") }
    var second by remember { mutableStateOf("") }
    val saving = saving(close)
    val valid = first.length in minimum..128 && first == second
    SheetFrame(L("srv.usr.pw.title"), close, name, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.usr.pw.change"), primary = true, busy = saving.working, enabled = valid) { saving.go { save(first) } }
    }) {
        Field(L("srv.usr.f.password"), first, { first = it }, secure = true)
        Field(L("srv.usr.pw.again"), second, { second = it }, secure = true)
        if (minimum > 1) PageNote(L("srv.usr.pw.rule", minimum))
        InlineError(if (second.isNotEmpty() && first != second) L("srv.usr.pw.differ") else saving.error)
    }
}

/** The account goes when its name has been typed. */
@Composable
private fun DeleteSheet(name: String, home: String?, close: () -> Unit, delete: suspend (Boolean) -> String?) {
    var removeHome by remember { mutableStateOf(false) }
    var typed by remember { mutableStateOf("") }
    val saving = saving(close)
    SheetFrame(L("srv.usr.del.title", name), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("common.delete"), primary = true, danger = true, busy = saving.working, enabled = typed == name) { saving.go { delete(removeHome) } }
    }) {
        PageNote(L("srv.usr.del.text"))
        if (home != null) {
            SwitchLine(L("srv.usr.del.home"), removeHome) { removeHome = !removeHome }
            Txt(home, 12.5f, theme.mute, Modifier.padding(horizontal = 20.dp), mono = true)
        }
        Field(L("srv.usr.del.type"), typed, { typed = it }, prompt = name, mono = true)
        InlineError(saving.error)
    }
}

private fun <T> List<T>.toggled(item: T) = if (item in this) this - item else this + item

@Composable
fun UsersPage(ui: ServerUi) {
    if (ui.windows) WinUsersPage(ui) else HostUsersPage(ui)
}

private fun rightsOf(u: HostUser): String? = when (u.sudo) {
    "pw" -> "sudo"
    "nopw" -> L("srv.usr.sudo.nopwBadge")
    "root" -> "root"
    else -> null
}

private val SUDO = listOf("none" to "srv.usr.sudo.none", "pw" to "srv.usr.sudo.pw", "nopw" to "srv.usr.sudo.nopw")

@Composable
private fun HostUsersPage(ui: ServerUi) {
    val context = LocalContext.current
    val appScope = LocalAppScope.current
    var ssh by remember { mutableStateOf(emptyList<SecSession>()) }
    var filter by remember { mutableStateOf(AccountFilter.PEOPLE) }
    var sheet by remember { mutableStateOf<UserSheet?>(null) }
    val card = ui.card
    val hasSecurity = ServerSection.SECURITY in ui.state.sections(card)
    val load = loading(30) {
        if (hasSecurity && card.online) {
            // the sign-ins over SSH are a gentle extra
            ssh = try {
                ui.get<SecState>("security").sessions
            } catch (e: LinagerError) {
                emptyList()
            }
        }
        ui.get<HostUsers>("users")
    }
    val data = load.data
    val users = data?.users.orEmpty()
    ui.selection.keep(users.map { it.name })
    fun user(name: String) = users.firstOrNull { it.name == name }
    fun onlyAdmin(u: HostUser) = u.isAdmin && data?.isLastAdmin(u.name) == true
    fun path(name: String) = "users/${pathPart(name)}"

    fun act(done: String, method: String, tail: String, body: String) = ui.run {
        try {
            ui.act(method, tail, body)
            ui.say(done)
        } finally {
            load.reload()
        }
    }
    suspend fun change(done: String, method: String, tail: String, body: String): String? = try {
        ui.act(method, tail, body)
        ui.say(done)
        load.reload()
        null
    } catch (e: LinagerError) {
        load.reload()
        errorText(e)
    }
    fun askLock(u: HostUser) {
        val lock = !u.locked
        ui.popups.ask(L(if (lock) "srv.usr.lock.ask" else "srv.usr.unlock.ask", u.name), L(if (lock) "srv.usr.lock.text" else "srv.usr.unlock.text"), L(if (lock) "srv.usr.lock" else "srv.usr.unlock"), destructive = lock) {
            act(L(if (lock) "srv.usr.lock.done" else "srv.usr.unlock.done", u.name), "PUT", path(u.name), json(UserPatch(locked = lock)))
        }
    }
    fun askKill(u: HostUser) = ui.popups.ask(L("srv.usr.end.ask", u.name), L("srv.usr.end.text"), L("srv.usr.end")) {
        act(L("srv.usr.end.done"), "POST", path(u.name) + "/kill", json(Confirmed()))
    }
    fun askEnd(s: SecSession) {
        ui.selection.end()
        ui.popups.ask(L("srv.usr.end.ask", s.user), L("srv.usr.end.text"), L("srv.usr.end")) {
            act(L("srv.usr.end.done"), "POST", "security/terminate", json(EndSession(s.id)))
        }
    }

    val sessions = buildList {
        ssh.forEach { s ->
            val since = if (s.since > 0) clock(s.since, "d MMM, HH:mm") else ""
            add(OpenSession(s.id, s.user, listOf("SSH", s.ip, since).filter { it.isNotEmpty() }.joinToString(" · "), if (card.online) ({ askEnd(s) }) else null))
        }
        users.filter { u -> u.sessions > 0 && ssh.none { it.user == u.name } }.forEach { u ->
            add(OpenSession("user:" + u.name, u.name, L("srv.usr.sessionsN", u.sessions), if (card.online && u.human) ({ askKill(u) }) else null))
        }
    }
    val accounts = users.map { u ->
        Account(
            u.name, u.gecos.ifEmpty { if (u.human) "" else L("srv.usr.systemAccount") }, rightsOf(u), danger = u.sudo == "nopw" || u.sudo == "root",
            off = if (u.human && u.locked) L("srv.usr.locked") else "", sessions = u.sessions, system = !u.human,
        )
    }

    Box(Modifier.fillMaxSize()) {
        SectionScroll(load) { AccountList(ui, accounts, sessions, filter, { filter = it }, card.online, { sheet = UserSheet.Add }) { sheet = UserSheet.User(it) } }
        val u = ui.selection.ids.firstOrNull()?.let(::user)
        fun with(run: (HostUser) -> Unit): (List<String>) -> Unit = {
            ui.selection.end()
            if (u != null) run(u)
        }
        val actions = buildList {
            add(PanelAction("pencil", L("srv.usr.edit"), run = with { sheet = UserSheet.Edit(it.name) }))
            add(PanelAction("key", L("srv.usr.pw.title"), run = with { sheet = UserSheet.Password(it.name) }))
            if (u != null && (u.locked || !onlyAdmin(u))) add(PanelAction("lock", L(if (u.locked) "srv.usr.unlock" else "srv.usr.lock"), run = with { askLock(it) }))
            if (u?.protected != true) add(PanelAction("trash", L("common.delete"), true, run = with { sheet = UserSheet.Delete(it.name) }))
        }
        ActionPanel(
            ui.selection, ui.popups, actions,
            listOf(
                PanelAction("copy", L("ctx.copyName")) {
                    copyText(context, u?.name.orEmpty())
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            ),
            lift = dockLift(ui),
        )
    }

    val close = { sheet = null }
    when (val open = sheet) {
        null -> {}
        is UserSheet.User -> {
            val u = user(open.name)
            if (u != null) SheetFrame(u.name, close, u.gecos, large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
                SheetFact(L("srv.usr.f.rights"), rightsOf(u) ?: L("srv.usr.plain"), badge = if (rightsOf(u) == null) BadgeTone.MUTE else BadgeTone.WARN)
                if (u.groups.isNotEmpty()) SheetFact(L("srv.usr.f.groups"), u.groups.joinToString(", "))
                val last = if (u.lastLogin > 0) dateTime(u.lastLogin) + (if (u.lastFrom.isNotEmpty()) " · ${u.lastFrom}" else "") else "—"
                SheetFact(L("srv.usr.f.lastLogin"), last)
                u.uid?.let { SheetFact("UID", "$it", mono = true) }
                if (u.shell.isNotEmpty()) SheetFact(L("srv.usr.f.shell"), u.shell, mono = true)
                if (u.home.isNotEmpty()) SheetFact(L("srv.usr.f.home"), u.home, mono = true)
                if (!u.human) NoteBlock(L("srv.usr.systemNote"))
                if (u.human && u.locked) NoteBlock(L("srv.usr.lockedNote"), NoteTone.WARN, "lock")
                if (u.human) {
                    ActionRow("pencil", L("srv.usr.edit"), L("srv.usr.edit.sub")) { sheet = UserSheet.Edit(u.name) }
                    ActionRow("key", L("srv.usr.pw.title")) { sheet = UserSheet.Password(u.name) }
                }
                if (ui.model.session?.can("terminal") == true && card.online && !u.noShell) {
                    ActionRow("terminal", L("srv.usr.terminal")) {
                        close()
                        ui.state.openTerminalAs(card, context, appScope, u.name)
                    }
                }
                if (u.human) {
                    if (u.locked || !onlyAdmin(u)) {
                        ActionRow("lock", L(if (u.locked) "srv.usr.unlock" else "srv.usr.lock"), L(if (u.locked) "srv.usr.unlock.sub" else "srv.usr.lock.sub")) {
                            close()
                            askLock(u)
                        }
                    }
                    if (u.sessions > 0) ActionRow("x", L("srv.usr.kill")) { close(); askKill(u) }
                    if (!u.protected) ActionRow("trash", L("common.delete"), danger = true) { sheet = UserSheet.Delete(u.name) }
                }
            }
        }
        UserSheet.Add -> HostAddSheet(data ?: HostUsers(), close) { add ->
            try {
                val answer = ui.send<Added>("POST", "users", json(add))
                ui.say(if (answer.warnings.isEmpty()) L("srv.usr.add.done", add.name) else L("srv.usr.add.doneWarn", add.name, answer.warnings.joinToString("; ")))
                load.reload()
                null
            } catch (e: LinagerError) {
                errorText(e)
            }
        }
        is UserSheet.Edit -> {
            val u = user(open.name)
            if (u != null && data != null) key(u.name) {
                HostEditSheet(remember { u }, data, close) { sudo, groups -> change(L("srv.usr.saved", u.name), "PUT", path(u.name), json(UserPatch(groups = groups, sudo = sudo))) }
            }
        }
        is UserSheet.Password -> key(open.name) {
            PasswordSheet(open.name, 8, close) { password -> change(L("srv.usr.pw.done", open.name), "POST", path(open.name) + "/password", json(PasswordBody(password))) }
        }
        is UserSheet.Delete -> key(open.name) {
            DeleteSheet(open.name, remember { user(open.name)?.home?.ifEmpty { null } ?: "/home/${open.name}" }, close) { removeHome ->
                change(L("srv.usr.del.done", open.name), "POST", path(open.name) + "/delete", json(RemoveHome(removeHome)))
            }
        }
    }
}

@Composable
private fun HostAddSheet(info: HostUsers, close: () -> Unit, create: suspend (HostUserAdd) -> String?) {
    var name by remember { mutableStateOf("") }
    var gecos by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var sshKey by remember { mutableStateOf("") }
    var sudo by remember { mutableStateOf("none") }
    var groups by remember { mutableStateOf(emptyList<String>()) }
    val saving = saving(close)
    val nameValid = Regex("^[a-z_][a-z0-9_-]{0,31}$").matches(name)
    val taken = info.users.any { it.name == name }
    val passwordValid = password.isEmpty() || password.length in 8..128
    SheetFrame(L("srv.usr.add.title"), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.usr.add.create"), primary = true, busy = saving.working, enabled = nameValid && !taken && passwordValid) {
            val shell = if ("/bin/bash" in info.shells) "/bin/bash" else info.shells.firstOrNull() ?: "/bin/bash"
            val add = HostUserAdd(name, gecos.trim(), shell, "", groups, sudo, password, sshKey.trim())
            saving.go { create(add) }
        }
    }) {
        Field(L("srv.usr.f.login"), name, { name = it }, mono = true)
        InlineError(if (name.isNotEmpty() && !nameValid) L("srv.usr.add.loginRule") else if (taken) L("srv.usr.add.taken") else null)
        Field(L("srv.usr.f.gecos"), gecos, { gecos = it })
        Field(L("srv.usr.f.password"), password, { password = it }, secure = true)
        PageNote(L("srv.usr.add.pwHint"))
        Field(L("srv.usr.f.key"), sshKey, { sshKey = it }, prompt = "ssh-ed25519 AAAA…", mono = true, lines = 2)
        Caption(L("srv.usr.f.sudo"), Modifier.padding(start = 20.dp, top = 8.dp))
        SegBar(SUDO.map { it.first to L(it.second) }, sudo) { sudo = it }
        if (sudo == "nopw") NoteBlock(L("srv.usr.sudo.nopwHint"), NoteTone.WARN, "alert")
        if (info.groups.isNotEmpty()) {
            BlockTitle(L("srv.usr.f.groups"))
            info.groups.forEach { g -> PickRow(g, g in groups) { groups = groups.toggled(g) } }
        }
        InlineError(saving.error)
    }
}

@Composable
private fun HostEditSheet(user: HostUser, info: HostUsers, close: () -> Unit, save: suspend (String?, List<String>?) -> String?) {
    val startSudo = remember { if (user.sudo == "root") "none" else user.sudo }
    val startGroups = remember { info.groups.filter { it in user.groups } }
    var sudo by remember { mutableStateOf(startSudo) }
    var groups by remember { mutableStateOf(startGroups) }
    val saving = saving(close)
    val groupsChanged = groups.toSet() != startGroups.toSet()
    val blocked = startSudo != "none" && sudo == "none" && info.isLastAdmin(user.name)
    SheetFrame(L("srv.usr.edit.title", user.name), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("common.save"), primary = true, busy = saving.working, enabled = !blocked && (sudo != startSudo || groupsChanged)) {
            saving.go { save(sudo.takeIf { it != startSudo }, groups.takeIf { groupsChanged }) }
        }
    }) {
        Caption(L("srv.usr.f.sudo"), Modifier.padding(start = 20.dp))
        SegBar(SUDO.map { it.first to L(it.second) }, sudo) { sudo = it }
        if (sudo == "nopw") NoteBlock(L("srv.usr.sudo.nopwHint"), NoteTone.WARN, "alert")
        if (blocked) NoteBlock(L("srv.usr.lastAdmin"), NoteTone.WARN, "alert")
        if (info.groups.isNotEmpty()) {
            BlockTitle(L("srv.usr.f.groups"))
            info.groups.forEach { g -> PickRow(g, g in groups) { groups = groups.toggled(g) } }
        }
        InlineError(saving.error)
    }
}

private fun sessionState(state: String) = when (state.lowercase()) {
    "active" -> L("srv.winses.active")
    "disconnected" -> L("srv.winses.disconnected")
    "connected" -> L("srv.winses.connected")
    "idle" -> L("srv.winses.idle")
    else -> state.lowercase()
}

fun winSessionText(s: WinSession): String {
    val kind = when (s.type) {
        "console" -> L("srv.winses.console")
        "rdp" -> if (s.client.isEmpty()) "RDP" else "RDP ${s.client}"
        else -> L("srv.winses.other")
    }
    return listOf(kind, sessionState(s.state)).filter { it.isNotEmpty() }.joinToString(" · ")
}

@Composable
private fun WinUsersPage(ui: ServerUi) {
    val context = LocalContext.current
    val load = loading(30) { ui.send<WinUsers>("POST", "win/users/state", "{}") }
    var filter by remember { mutableStateOf(AccountFilter.PEOPLE) }
    var sheet by remember { mutableStateOf<UserSheet?>(null) }
    val data = load.data
    val users = data?.users.orEmpty()
    val card = ui.card
    ui.selection.keep(users.map { it.name })
    fun user(name: String) = users.firstOrNull { it.name == name }
    val adminGroup = data?.groups?.firstOrNull { it in ADMIN_GROUPS }

    suspend fun change(done: String, action: String, body: String): String? = try {
        ui.act("POST", "win/users/$action", body)
        ui.say(done)
        load.reload()
        null
    } catch (e: LinagerError) {
        errorText(e)
    }
    fun act(done: String, action: String, body: String) = ui.run {
        try {
            ui.act("POST", "win/users/$action", body)
            ui.say(done)
        } finally {
            load.reload()
        }
    }
    fun askEnabled(u: WinUser) {
        val enable = !u.enabled
        ui.popups.ask(
            L(if (enable) "srv.usr.enable.ask" else "srv.usr.disable.ask", u.name), if (enable) null else L("srv.usr.disable.text"),
            L(if (enable) "srv.usr.enable" else "srv.usr.disable"), destructive = !enable,
        ) { act(L(if (enable) "srv.usr.enable.done" else "srv.usr.disable.done", u.name), "update", json(WinUserPatch(u.name, enabled = enable))) }
    }
    fun askLogoff(s: WinSession) {
        ui.selection.end()
        ui.popups.ask(L("srv.usr.end.ask", s.user), L("srv.winses.endText"), L("srv.usr.end")) { act(L("srv.usr.end.done"), "logoff", json(SessionNumber(s.id))) }
    }

    val sessions = data?.sessions.orEmpty().filter { it.user.isNotEmpty() }.map { s ->
        OpenSession("${s.id}", s.user, winSessionText(s), if (card.online) ({ askLogoff(s) }) else null)
    }
    val accounts = users.map { u ->
        Account(
            u.name, u.fullName.ifEmpty { u.description.ifEmpty { if (u.builtin) L("srv.usr.builtin") else "" } }, if (u.isAdmin) L("srv.usr.admin") else null,
            off = if (!u.enabled) L("srv.usr.disabled") else "", sessions = data?.sessions.orEmpty().count { it.user.equals(u.name, ignoreCase = true) }, system = u.isSystem,
        )
    }

    Box(Modifier.fillMaxSize()) {
        SectionScroll(load) { AccountList(ui, accounts, sessions, filter, { filter = it }, card.online, { sheet = UserSheet.Add }) { sheet = UserSheet.User(it) } }
        val u = ui.selection.ids.firstOrNull()?.let(::user)
        fun with(run: (WinUser) -> Unit): (List<String>) -> Unit = {
            ui.selection.end()
            if (u != null) run(u)
        }
        val actions = buildList {
            add(PanelAction("pencil", L("srv.usr.edit"), run = with { sheet = UserSheet.Edit(it.name) }))
            add(PanelAction("key", L("srv.usr.pw.title"), run = with { sheet = UserSheet.Password(it.name) }))
            if (u != null && (!u.enabled || !u.builtin)) add(PanelAction("lock", L(if (!u.enabled) "srv.usr.enable" else "srv.usr.disable"), run = with { askEnabled(it) }))
            if (u?.builtin != true) add(PanelAction("trash", L("common.delete"), true, run = with { sheet = UserSheet.Delete(it.name) }))
        }
        ActionPanel(
            ui.selection, ui.popups, actions,
            listOf(
                PanelAction("copy", L("ctx.copyName")) {
                    copyText(context, u?.name.orEmpty())
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            ),
            lift = dockLift(ui),
        )
    }

    val close = { sheet = null }
    when (val open = sheet) {
        null -> {}
        is UserSheet.User -> {
            val u = user(open.name)
            if (u != null) SheetFrame(u.name, close, u.fullName, large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
                SheetFact(L("srv.usr.f.rights"), L(if (u.isAdmin) "srv.usr.admin" else "srv.usr.plain"), badge = if (u.isAdmin) BadgeTone.WARN else BadgeTone.MUTE)
                if (u.groups.isNotEmpty()) SheetFact(L("srv.usr.f.groups"), u.groups.joinToString(", "))
                SheetFact(L("srv.usr.f.lastLogin"), if (u.lastLogon > 0) dateTime(u.lastLogon) else "—")
                if (u.description.isNotEmpty()) SheetFact(L("srv.usr.f.gecos"), u.description)
                if (!u.enabled) NoteBlock(L("srv.usr.disabledNote"), NoteTone.WARN, "lock")
                ActionRow("pencil", L("srv.usr.edit"), L("srv.usr.edit.sub")) { sheet = UserSheet.Edit(u.name) }
                ActionRow("key", L("srv.usr.pw.title")) { sheet = UserSheet.Password(u.name) }
                if (!u.enabled || !u.builtin) {
                    ActionRow("lock", L(if (!u.enabled) "srv.usr.enable" else "srv.usr.disable"), if (!u.enabled) null else L("srv.usr.lock.sub")) {
                        close()
                        askEnabled(u)
                    }
                }
                if (!u.builtin) ActionRow("trash", L("common.delete"), danger = true) { sheet = UserSheet.Delete(u.name) }
            }
        }
        UserSheet.Add -> WinAddSheet(data?.groups.orEmpty(), adminGroup, users.map { it.name }, close) { add -> change(L("srv.usr.add.done", add.name), "add", json(add)) }
        is UserSheet.Edit -> {
            val u = user(open.name)
            if (u != null) key(u.name) {
                WinEditSheet(remember { u }, data?.groups.orEmpty(), adminGroup, close) { groups -> change(L("srv.usr.saved", u.name), "update", json(WinUserPatch(u.name, groups = groups))) }
            }
        }
        is UserSheet.Password -> key(open.name) {
            PasswordSheet(open.name, 1, close) { password -> change(L("srv.usr.pw.done", open.name), "passwd", json(WinUserName(open.name, password))) }
        }
        is UserSheet.Delete -> key(open.name) {
            DeleteSheet(open.name, null, close) { change(L("srv.usr.del.done", open.name), "delete", json(WinUserName(open.name))) }
        }
    }
}

@Composable
private fun WinAddSheet(groups: List<String>, adminGroup: String?, taken: List<String>, close: () -> Unit, create: suspend (WinUserAdd) -> String?) {
    var name by remember { mutableStateOf("") }
    var full by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var admin by remember { mutableStateOf(false) }
    var picked by remember { mutableStateOf(groups.filter { it == "Users" || it == "Пользователи" }) }
    val saving = saving(close)
    val login = name.trim()
    val exists = taken.any { it.equals(login, ignoreCase = true) }
    SheetFrame(L("srv.usr.add.title"), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.usr.add.create"), primary = true, busy = saving.working, enabled = login.isNotEmpty() && login.length <= 20 && !exists && password.isNotEmpty()) {
            val all = if (admin && adminGroup != null) picked + adminGroup else picked
            val add = WinUserAdd(login, full.trim(), password, all)
            saving.go { create(add) }
        }
    }) {
        Field(L("srv.usr.f.login"), name, { name = it }, mono = true)
        InlineError(if (login.length > 20) L("srv.usr.add.winLong") else if (exists) L("srv.usr.add.taken") else null)
        Field(L("srv.usr.f.fullName"), full, { full = it })
        Field(L("srv.usr.f.password"), password, { password = it }, secure = true)
        PageNote(L("srv.usr.add.winPwHint"))
        if (adminGroup != null) SwitchLine(L("srv.usr.adminRights"), admin) { admin = !admin }
        val others = groups.filter { it != adminGroup }
        if (others.isNotEmpty()) {
            BlockTitle(L("srv.usr.f.groups"))
            others.forEach { g -> PickRow(g, g in picked) { picked = picked.toggled(g) } }
        }
        InlineError(saving.error)
    }
}

@Composable
private fun WinEditSheet(user: WinUser, groups: List<String>, adminGroup: String?, close: () -> Unit, save: suspend (List<String>) -> String?) {
    var picked by remember { mutableStateOf(user.groups) }
    val saving = saving(close)
    SheetFrame(L("srv.usr.edit.title", user.name), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("common.save"), primary = true, busy = saving.working, enabled = picked.toSet() != user.groups.toSet()) { saving.go { save(picked) } }
    }) {
        if (adminGroup != null) SwitchLine(L("srv.usr.adminRights"), adminGroup in picked) { picked = picked.toggled(adminGroup) }
        val others = groups.filter { it != adminGroup }
        if (others.isNotEmpty()) {
            BlockTitle(L("srv.usr.f.groups"))
            others.forEach { g -> PickRow(g, g in picked) { picked = picked.toggled(g) } }
        }
        InlineError(saving.error)
    }
}
