package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlinx.coroutines.launch

// A new user, or the role and the access of one (ios/App/Admin/AccessFlow.swift). A new user goes through the steps of the role in
// order; an existing one opens at the check of everything (a line for each step with what it holds) and opens any of them from there.
// The rules are in core/AccessRules.kt.

private fun roleName(role: UserRole) = L("role.${role.wire}")
private fun stepTitle(s: AccessStep) = if (s == AccessStep.QUICK_SUPPORT) "Quick Support" else L("acx.step.${s.wire}")
private fun stepIcon(s: AccessStep) = when (s) {
    AccessStep.USER -> "user"
    AccessStep.SECTIONS -> "grid"
    AccessStep.DEVICES -> "computer"
    AccessStep.MODULES -> "layers"
    AccessStep.WEB -> "waypoints"
    AccessStep.QUICK_SUPPORT -> "buoy"
    AccessStep.REVIEW -> "check"
}
private fun <T> flipped(list: List<T>, value: T) = if (value in list) list - value else list + value

private data class Summary(val text: String, val bad: Boolean = false)
private data class Warning(val step: AccessStep, val text: String, val stop: Boolean = false)

@Composable
fun AccessFlowSheet(state: ShellState, user: UserRow?, close: () -> Unit, start: AccessStep? = null) {
    val model = state.admin.users
    val scope = LocalAppScope.current
    val isNew = user == null
    // what was read when the sheet opened: the list may be read again under it
    val before = remember { if (user == null) AccessDraft() else AccessDraft.of(user.userRole, user.access) }
    val beforeName = remember { user?.name?.trim().orEmpty() }
    val beforeNotify = remember { user?.notify ?: false }
    var draft by remember { mutableStateOf(before) }
    var name by remember { mutableStateOf(user?.name.orEmpty()) }
    var login by remember { mutableStateOf(user?.login.orEmpty()) }
    var password by remember { mutableStateOf("") }
    var notify by remember { mutableStateOf(beforeNotify) }
    var step by remember {
        mutableStateOf(
            if (user == null || user.userRole == UserRole.ADMIN) AccessStep.USER else start?.takeIf { it in AccessStep.flow(user.userRole) } ?: AccessStep.REVIEW,
        )
    }
    var problem by remember { mutableStateOf<String?>(null) }
    var open by remember { mutableStateOf(emptySet<Long>()) }
    var query by remember { mutableStateOf("") }
    var byTags by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { model.loadTags() }

    val flow = AccessStep.flow(draft.role)
    val single = flow.size == 1
    val index = flow.indexOf(step).coerceAtLeast(0)
    val tree = DeviceTree(state.folders, state.cards)
    val seen = tree.visible(draft)
    val taken = isNew && model.users.any { it.login == login }
    val userOk = name.trim().isNotEmpty() && (!isNew || (UserForm.loginValid(login) && !taken && UserForm.passwordValid(password)))
    val valid = userOk && !draft.needsConnection
    val changed = draft != before || name.trim() != beforeName || notify != beforeNotify

    fun go(s: AccessStep) {
        problem = null
        query = ""
        step = s
    }

    fun save() {
        scope.launch {
            val done = if (user == null) model.create(login, name.trim(), password, draft.role, draft.access, notify && draft.role != UserRole.AUDITOR)
            else model.saveAccess(user, name.trim(), draft.role, notify, draft.access)
            if (done) {
                state.say(L(if (user == null) "users.toast.created" else "users.toast.saved"))
                close()
            } else problem = model.error?.let(::problemText)
        }
    }

    fun summary(s: AccessStep): Summary = when (s) {
        AccessStep.USER -> Summary(listOf(roleName(draft.role), login).filter { it.isNotEmpty() }.joinToString(" · "))
        AccessStep.SECTIONS -> Summary(L(if (draft.devices) "acx.sum.both" else "acx.sum.console"))
        AccessStep.DEVICES -> {
            val how = listOfNotNull(
                draft.groups.size.takeIf { it > 0 }?.let { L("acx.sum.folders", it) },
                draft.servers.size.takeIf { it > 0 }?.let { L("acx.sum.single", it) },
                draft.tags.size.takeIf { it > 0 }?.let { L("acx.sum.tags", it) },
            )
            if (how.isEmpty() && seen.isEmpty()) Summary(L("acx.sum.none"), true) else Summary((listOf(L("acx.total.devices", seen.size)) + how).joinToString(" · "))
        }
        AccessStep.MODULES -> {
            val list = draft.effectiveModules
            val first = list.take(3).joinToString(", ") { L("admod.$it") }
            if (draft.needsConnection) Summary(L("acx.sum.needConnect"), true) else Summary(if (list.size > 3) L("acx.sum.more", first, list.size - 3) else first)
        }
        AccessStep.WEB -> Summary(if (draft.web.isEmpty()) L("acx.sum.noWeb") else L("acx.sum.web", draft.web.size))
        AccessStep.QUICK_SUPPORT -> when {
            !draft.quickSupport -> Summary(L("qs.access.off"))
            draft.qsTags.isEmpty() -> Summary(L("acx.sum.qsNoTags"), true)
            else -> Summary(L("acx.sum.qsOn", draft.qsTags.size))
        }
        AccessStep.REVIEW -> Summary(L("acx.sum.review"))
    }

    fun stepChanged(s: AccessStep): Boolean {
        fun <T> differ(a: List<T>, b: List<T>) = a.toSet() != b.toSet()
        return when (s) {
            AccessStep.USER -> name.trim() != beforeName || draft.role != before.role || notify != beforeNotify
            AccessStep.SECTIONS -> draft.devices != before.devices
            AccessStep.DEVICES -> differ(draft.groups, before.groups) || differ(draft.servers, before.servers) || differ(draft.tags, before.tags)
            AccessStep.MODULES -> differ(draft.modules, before.modules)
            AccessStep.WEB -> differ(draft.web, before.web)
            AccessStep.QUICK_SUPPORT -> draft.quickSupport != before.quickSupport || differ(draft.qsTags, before.qsTags)
            AccessStep.REVIEW -> false
        }
    }

    val title = when {
        step == AccessStep.REVIEW && !isNew -> L("users.access.title")
        single -> L(if (isNew) "users.new" else "users.access.title")
        else -> stepTitle(step)
    }
    val who = listOf(name.trim(), login).filter { it.isNotEmpty() }.joinToString(" · ")
    val subtitle = if (isNew && !single) L("acx.stepOf", index + 1, flow.size) + (if (who.isEmpty()) "" else " · $who") else who
    val total = if (step != AccessStep.DEVICES && step != AccessStep.MODULES) null
    else L("acx.total.devices", seen.size) + (if (draft.role == UserRole.OPERATOR) " · " + L("acx.total.modules", draft.effectiveModules.size) else "")
    val back: (() -> Unit)? = if (!isNew && !single && step != AccessStep.REVIEW) ({ go(AccessStep.REVIEW) }) else null
    val blocked = (step == AccessStep.USER && !userOk) || ((step == AccessStep.MODULES || step == AccessStep.REVIEW) && draft.needsConnection)

    SheetFrame(title, close, subtitle, large = true, back = back, note = total, footer = {
        when {
            isNew && !single -> {
                ShortButton(L(if (index > 0) "acx.back" else "common.cancel")) { if (index > 0) go(flow[index - 1]) else close() }
                if (step == AccessStep.REVIEW) ShortButton(L("users.create"), primary = true, busy = model.working, enabled = valid) { save() }
                else ShortButton(L("acx.next"), primary = true, enabled = !blocked) { go(flow[index + 1]) }
            }
            // a check and no word: back to the lines of everything
            !isNew && !single && step != AccessStep.REVIEW -> ShortButton("", "check", primary = true, enabled = !blocked) { go(AccessStep.REVIEW) }
            else -> {
                ShortButton(L("common.cancel"), onClick = close)
                ShortButton(L(if (isNew) "users.create" else "acx.save"), primary = true, busy = model.working, enabled = valid && (isNew || changed)) { save() }
            }
        }
    }) {
        if (isNew && !single) Row(Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, bottom = 10.dp), horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            flow.forEachIndexed { n, s ->
                val fill = if (n > index) theme.track else if (n < index && summary(s).bad) theme.warnT else theme.accent
                Box(Modifier.weight(1f).height(4.dp).background(fill, Capsule))
            }
        }
        when (step) {
            AccessStep.USER -> {
                Field(L("users.name"), name, { name = it })
                if (isNew) {
                    Field(L("users.login"), login, { login = it }, mono = true)
                    if (login.isNotEmpty() && (taken || !UserForm.loginValid(login))) InlineError(L(if (taken) "users.err.taken" else "users.err.login"))
                    Field(L("users.password"), password, { password = it }, secure = true)
                }
                Caption(L("users.role"), Modifier.padding(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 6.dp))
                UserRole.entries.forEach { r -> ChoiceCard(roleName(r), L("acx.roleShort.${r.wire}"), draft.role == r) { draft = draft.copy(role = r) } }
                PageNote(L("users.roleHint.${draft.role.wire}"))
                if (!isNew && before.role == UserRole.OPERATOR && draft.role != UserRole.OPERATOR) NoteBlock(L("acx.roleDrop"), NoteTone.WARN, "alert")
                if (draft.role != UserRole.AUDITOR) {
                    SwitchLine(L("users.notify"), notify) { notify = !notify }
                    PageNote(L("users.notify.hint"))
                }
            }

            AccessStep.SECTIONS -> {
                SectionLine("terminal", L("sec.console"), L("acx.sec.console")) { TextBadge(L("acx.sec.always")) }
                SectionLine("computer", L("sec.servers"), L("acx.sec.devices"), { draft = draft.copy(devices = !draft.devices) }) { PillSwitch(draft.devices) }
                NoteBlock(L(if (draft.devices) "acx.sec.pageOn" else "acx.sec.pageOff"))
                PageNote(L("acx.sec.webNote"))
            }

            AccessStep.DEVICES -> {
                Row(Modifier.padding(horizontal = 16.dp, vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    Chip(L("acx.dev.tree"), !byTags, draft.groups.size + draft.servers.size) { byTags = false }
                    Chip(L("users.tags"), byTags, draft.tags.size) { byTags = true }
                }
                if (byTags) {
                    if (model.tags.isEmpty()) Nothing(L("users.tags.none"))
                    model.tags.forEach { t ->
                        PickRow(t.name, t.id in draft.tags, sub = L("acx.total.devices", state.cards.count { c -> c.tags.any { it.id == t.id } })) { draft = draft.copy(tags = flipped(draft.tags, t.id)) }
                    }
                    PageNote(L("acx.dev.tagsHint"))
                } else {
                    InlineSearch(query, L("acx.dev.search")) { query = it }
                    val rows = tree.rows(open, query, L("list.noFolder"))
                    if (rows.isEmpty()) Nothing(L("ui.noResults"))
                    rows.forEach { row ->
                        when (row) {
                            is DeviceTreeRow.Branch -> key("f${row.id}") {
                                FolderLine(row, tree.state(draft, row.id), { open = if (row.id in open) open - row.id else open + row.id }) { draft = tree.toggle(draft, row.id) }
                            }
                            is DeviceTreeRow.Device -> key(row.card.id) {
                                val why = tree.why(draft, row.card)
                                val sub = when (why) {
                                    is DeviceVisibility.ByFolder -> L("acx.dev.byFolder")
                                    is DeviceVisibility.ByTag -> L("acx.dev.byTag", model.tags.firstOrNull { it.id == why.tag }?.name ?: "#${why.tag}")
                                    else -> row.card.address
                                }
                                val fixed = why != null && why != DeviceVisibility.Own
                                DeviceLine(row, sub, why != null || row.card.id in draft.servers, fixed) { draft = draft.copy(servers = flipped(draft.servers, row.card.id)) }
                            }
                        }
                    }
                    PageNote(L("acx.dev.folderHint"))
                }
            }

            AccessStep.MODULES -> {
                if (draft.needsConnection) NoteBlock(L("acx.mod.needConnect"), NoteTone.WARN, "alert")
                (if (draft.devices) AdminModules.groups else AdminModules.consoleGroups).forEach { (group, modules) ->
                    SectionCaption(L("admod.group.$group") + (if (group == "connect") " · " + L("acx.mod.required") else ""))
                    modules.forEach { m ->
                        PickRow(L("admod.$m"), m in draft.modules, sub = if (m in AdminModules.root) L("admod.root") else null) { draft = draft.copy(modules = flipped(draft.modules, m)) }
                    }
                }
                if (!draft.devices) NoteBlock(L("acx.mod.pageOnly"))
                if (AdminModules.hasRoot(draft.effectiveModules)) NoteBlock(L("admod.rootWarn"), NoteTone.WARN, "alert")
            }

            AccessStep.WEB -> {
                PageNote(L("users.web.hint"))
                if (state.model.webResources.isEmpty()) Nothing(L("users.web.none"))
                state.model.webResources.forEach { w -> PickRow(w.name, w.id in draft.web, sub = w.address) { draft = draft.copy(web = flipped(draft.web, w.id)) } }
            }

            AccessStep.QUICK_SUPPORT -> {
                PickRow(L("qs.access.allow"), draft.quickSupport, sub = L("qs.access.allowHint")) { draft = draft.copy(quickSupport = !draft.quickSupport) }
                if (draft.quickSupport) {
                    NoteBlock(L("qs.access.warn"), NoteTone.WARN, "alert")
                    SectionCaption(L("users.tags"))
                    if (model.qsTags.isEmpty()) Nothing(L("qs.access.noTags"))
                    model.qsTags.forEach { t -> PickRow(t.name, t.id in draft.qsTags) { draft = draft.copy(qsTags = flipped(draft.qsTags, t.id)) } }
                }
            }

            AccessStep.REVIEW -> {
                val warnings = buildList {
                    if (draft.role == UserRole.ADMIN) return@buildList
                    if (draft.needsConnection) add(Warning(AccessStep.MODULES, L("acx.mod.needConnect"), true))
                    val other = draft.role == UserRole.OPERATOR && (draft.web.isNotEmpty() || (draft.quickSupport && draft.qsTags.isNotEmpty()))
                    if (seen.isEmpty() && !other) add(Warning(AccessStep.DEVICES, L("acx.warn.noDevices")))
                    if (draft.role == UserRole.OPERATOR && draft.quickSupport && draft.qsTags.isEmpty()) add(Warning(AccessStep.QUICK_SUPPORT, L("acx.warn.qs")))
                }
                warnings.forEach { w -> Box(Modifier.press(rounded(16)) { go(w.step) }) { NoteBlock(w.text, NoteTone.WARN, "alert") } }
                flow.filter { it != AccessStep.REVIEW }.forEach { s ->
                    val sum = summary(s)
                    Row(
                        Modifier.fillMaxWidth().press { go(s) }.heightIn(min = 56.dp).padding(horizontal = 20.dp, vertical = 6.dp),
                        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
                    ) {
                        Tile34(stepIcon(s), sum.bad)
                        Column(Modifier.weight(1f)) {
                            Txt(stepTitle(s), 15f, theme.fg)
                            Txt(sum.text, 12.5f, if (sum.bad) theme.warnT else theme.mute, lines = 2)
                        }
                        if (!isNew && stepChanged(s)) Box(Modifier.size(7.dp).background(theme.accent, Capsule))
                        Icon("right", 14, theme.mute)
                    }
                }
            }
        }
        InlineError(problem)
    }
}

@Composable
private fun Tile34(icon: String, warn: Boolean = false) {
    Box(Modifier.size(34.dp).background(if (warn) theme.warnS else theme.chip, rounded(11)), contentAlignment = Alignment.Center) {
        Icon(icon, 18, if (warn) theme.warnT else theme.fg2)
    }
}

@Composable
private fun SectionLine(icon: String, title: String, sub: String, click: (() -> Unit)? = null, trailing: @Composable () -> Unit) {
    val base = Modifier.fillMaxWidth()
    Row(
        (if (click != null) base.press(onClick = click) else base).heightIn(min = 64.dp).padding(horizontal = 20.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Tile34(icon)
        Column(Modifier.weight(1f)) {
            Txt(title, 15f, theme.fg)
            Txt(sub, 12.5f, theme.mute)
        }
        trailing()
    }
}

/** The box of a choice: ticked, partly (a line), or empty; dimmed when it is decided elsewhere. */
@Composable
private fun ChoiceBox(on: Boolean, mixed: Boolean, dimmed: Boolean) {
    Box(Modifier.alpha(if (dimmed) 0.45f else 1f)) {
        if (mixed && !on) Box(Modifier.size(24.dp).background(theme.accent, rounded(8)), contentAlignment = Alignment.Center) { Icon("minus", 14, theme.onAccent) }
        else CheckBox(on)
    }
}

@Composable
private fun FolderLine(row: DeviceTreeRow.Branch, choice: FolderChoice, fold: () -> Unit, pick: () -> Unit) {
    val sub = when {
        choice.whole && row.id != LOOSE_FOLDER -> L("acx.dev.whole")
        choice.visible > 0 -> L("acx.dev.part", choice.visible, choice.total)
        choice.total > 0 -> L("acx.total.devices", choice.total)
        else -> L("acx.dev.empty")
    }
    val fixed = choice.inherited || (row.id == LOOSE_FOLDER && choice.total == 0)
    Row(Modifier.fillMaxWidth().padding(start = (12 + row.depth * 18).dp, end = 10.dp).heightIn(min = 46.dp), verticalAlignment = Alignment.CenterVertically) {
        Row(Modifier.weight(1f).press(onClick = fold).padding(vertical = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Box(Modifier.size(22.dp, 34.dp), contentAlignment = Alignment.Center) { Box(Modifier.rotate(if (row.open) 90f else 0f)) { Icon("right", 14, theme.mute) } }
            Column {
                Txt(row.name, 15f, theme.fg, weight = FontWeight.Medium, lines = 1)
                Txt(sub, 12.5f, if (choice.whole || choice.visible > 0) theme.accentT else theme.mute, lines = 1)
            }
        }
        val box = Modifier.size(44.dp)
        Box(if (fixed) box else box.press(Capsule, onClick = pick), contentAlignment = Alignment.Center) { ChoiceBox(choice.whole, choice.mixed, choice.inherited) }
    }
}

@Composable
private fun DeviceLine(row: DeviceTreeRow.Device, sub: String, on: Boolean, fixed: Boolean, pick: () -> Unit) {
    val base = Modifier.fillMaxWidth()
    Row(
        (if (fixed) base else base.press(onClick = pick)).padding(start = (42 + row.depth * 18).dp, end = 10.dp).heightIn(min = 46.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Column(Modifier.weight(1f)) {
            Txt(row.card.name, 15f, theme.fg, lines = 1)
            Txt(sub, 12.5f, if (fixed) theme.accentT else theme.mute, lines = 1)
        }
        Box(Modifier.size(44.dp), contentAlignment = Alignment.Center) { ChoiceBox(on, false, fixed) }
    }
}
