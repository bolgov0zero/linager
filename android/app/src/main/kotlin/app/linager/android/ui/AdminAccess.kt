package app.linager.android.ui

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlinx.coroutines.launch

// "Access to the server" (ios/App/Admin/AccessPage.swift): who may reach the port of the application. The lists are a draft until they are
// applied; the server judges the draft and refuses one that would lock the person out.

private enum class AccessTab(val wire: String) { LIST("list"), LOG("log") }

private sealed interface AccessSheet {
    data object Add : AccessSheet
    data class Entry(val cidr: String) : AccessSheet
    data object Test : AccessSheet
    data object Apply : AccessSheet
    data class Event(val id: Long) : AccessSheet
}

private fun modeTitle(mode: String) = L("acc.mode.$mode")

private fun reasonText(code: String): String {
    val key = "acc.reason.$code"
    return L(key).takeIf { it != key } ?: code
}

private fun accessProblem(p: AccessProblem): String = when (p.code) {
    "white_empty" -> L("acc.problem.white_empty")
    "lockout" -> L("acc.problem.lockout", p.ip, reasonText(p.reason))
    "host_unresolved" -> L("acc.problem.host_unresolved", p.host)
    else -> p.code
}

/** What is known of a name of a list, and whether it needs a look. */
private fun hostLine(h: AccessHost?): Pair<String, Boolean> {
    if (h == null || h.checkedAt <= 0) return L("acc.host.never") + (h?.error?.takeIf { it.isNotEmpty() }?.let { " ($it)" } ?: "") to true
    val ago = formatDuration(maxOf(60, System.currentTimeMillis() / 1000 - h.checkedAt), Strings.ru, 1)
    if (h.expired) return L("acc.host.expired", ago) to true
    if (h.failing) return L("acc.host.failing", ago) to true
    return L("acc.host.ok", h.ips.joinToString(", "), ago) to false
}

private fun eventTitle(event: String) = L(
    when (event) {
        "login.ok" -> "acc.ev.login"
        "login.fail" -> "acc.ev.fail"
        "denied" -> "acc.ev.denied"
        else -> "acc.ev.page"
    },
)

private fun eventTone(event: String) = when (event) {
    "login.ok" -> BadgeTone.OK
    "login.fail" -> BadgeTone.BAD
    "denied" -> BadgeTone.WARN
    else -> BadgeTone.MUTE
}

@Composable
fun AdminAccessPage(state: ShellState) {
    val model = state.admin.access
    val scope = LocalAppScope.current
    val context = LocalContext.current
    val selection = remember { Selection() }
    val popups = remember { Popups() }
    var tab by remember { mutableStateOf(AccessTab.LIST) }
    var sheet by remember { mutableStateOf<AccessSheet?>(null) }
    LaunchedEffect(model) { model.load() }
    val draft = model.draft
    selection.keep(draft.rules.map { it.cidr })

    AdminScroll(overlay = {
        ActionPanel(
            selection, popups,
            main = listOf(
                PanelAction("trash", L("common.delete"), destructive = true) { ids ->
                    selection.end()
                    model.remove(ids)
                    state.say(L("acc.toast.removed"))
                },
                PanelAction("copy", L("common.copy")) { ids ->
                    copyText(context, ids.joinToString("\n"))
                    selection.end()
                    state.say(L("common.copied"))
                },
            ),
        )
        if (!selection.on && model.dirty) {
            DraftBar(L("acc.dirty"), model.working, { model.revert() }, { sheet = AccessSheet.Apply }, Modifier.align(Alignment.BottomCenter), L("acc.revert"), L("acc.apply"))
        }
    }) {
        val now = model.state
        if (now == null) {
            Waiting(model.loading, model.error, "acc.error.title", "acc.error.text") { scope.launch { model.load() } }
            return@AdminScroll
        }
        Row(Modifier.padding(horizontal = 16.dp, vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            AccessTab.entries.forEach { t ->
                Chip(L("acc.tab.${t.wire}"), tab == t, count = if (t == AccessTab.LOG) now.denied24h else null) {
                    selection.end()
                    tab = t
                }
            }
        }
        ErrorLine(model.error)
        if (tab == AccessTab.LOG) {
            AccessLogList(model) { sheet = AccessSheet.Event(it) }
            return@AdminScroll
        }
        InfoCard("shieldok", L("acc.port"), L("acc.lead"))
        SegBar(listOf("off", "white", "black").map { it to modeTitle(it) }, draft.mode) {
            selection.end()
            model.setMode(it)
        }
        PageNote(L("acc.mode.${draft.mode}.hint"))
        model.you?.let { you ->
            NoteBlock(L("acc.you", you.ip, L(if (you.allowed) "acc.allowed" else "acc.denied"), reasonText(you.reason)), if (you.allowed) NoteTone.OK else NoteTone.WARN, if (you.allowed) "check" else "alert")
        }
        model.problems.forEach { NoteBlock(accessProblem(it), NoteTone.WARN, "alert") }
        if (draft.mode == "off") {
            Nothing(L("acc.off.note"))
        } else {
            SectionCaption(L("acc.list.title", modeTitle(draft.mode), draft.rules.size))
            if (draft.rules.isEmpty()) Nothing(L("acc.list.empty"))
            val hosts = model.hosts
            draft.rules.forEach { rule ->
                key(rule.cidr) {
                    SwipeRow(rule.cidr, selection, multi = true) {
                        val isHost = AccessAddress.isHost(rule.cidr)
                        val line = if (isHost) hostLine(hosts[rule.cidr]) else rule.note.ifEmpty { L("acc.noNote") } to false
                        ManageRecord(rule.cidr, line.first, mono = true, onClick = { sheet = AccessSheet.Entry(rule.cidr) }, lead = { Icon(if (isHost) "globe" else "shield", 18, theme.fg2) }) {
                            if (isHost) TextBadge("DDNS", BadgeTone.INFO)
                            if (line.second) Icon("alert", 16, theme.warnT)
                        }
                    }
                }
            }
            TopActions {
                PageButton(L("acc.add"), "plus") { sheet = AccessSheet.Add }
                if (draft.mode == "white") PageButton(L("acc.rfc")) { state.say(L(if (model.addPrivateNetworks(L("acc.rfc.note"))) "acc.toast.rfc" else "acc.toast.rfcHave")) }
            }
            // how often the server asks DNS about the names of the list: a part of the draft, applied with it
            SectionCaption(L("droid.acc.interval"))
            Row(Modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                LOOKUP_STEPS.forEach { seconds -> Chip(L("droid.acc.int.$seconds"), draft.interval == seconds) { model.setInterval(seconds) } }
            }
            PageNote(L("droid.acc.interval.hint"))
        }
        TopActions { PageButton(L("acc.test"), "search") { sheet = AccessSheet.Test } }
        FootNote(L("acc.foot"))
    }

    val close = { sheet = null }
    when (val s = sheet) {
        AccessSheet.Add -> AddSheet(state, model, close)
        is AccessSheet.Entry -> key(s.cidr) { EntrySheet(state, model, s.cidr, close) }
        AccessSheet.Test -> TestSheet(model, close)
        AccessSheet.Apply -> ApplySheet(state, model, close)
        is AccessSheet.Event -> model.log.firstOrNull { it.id == s.id }?.let { row ->
            EventSheet(row, close) { mode ->
                if (model.addFromLog(row.clientIp, mode)) {
                    tab = AccessTab.LIST
                    state.say(L("acc.toast.logAdded", row.clientIp))
                } else state.say(L("acc.toast.logHave"))
                close()
            }
        }
        null -> {}
    }
    popups.Layer()
}

@Composable
private fun ColumnScope.AccessLogList(model: AccessModel, open: (Long) -> Unit) {
    val scope = LocalAppScope.current
    LaunchedEffect(model.logFilter) { model.loadLog() }
    val denied = model.state?.denied24h ?: 0
    PageNote(if (denied > 0) L("acc.log.denied", denied) else L("acc.log.none"))
    Row(Modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 16.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        AccessLogFilter.entries.forEach { f -> Chip(L("acc.log.f.${f.wire}"), model.logFilter == f) { model.logFilter = f } }
    }
    if (model.log.isEmpty()) Nothing(L(if (model.logLoaded) "acc.log.empty" else "common.loading"))
    model.log.forEach { r ->
        key(r.id) {
            ManageRecord(
                r.clientIp, listOf(logTime(r.ts), r.login).filter { it.isNotEmpty() }.joinToString(" · "), mono = true, onClick = { open(r.id) },
                lead = { Icon(if (r.event == "login.ok") "check" else if (r.event == "login.fail") "lock" else "shield", 18, theme.fg2) },
            ) { TextBadge(eventTitle(r.event), eventTone(r.event)) }
        }
    }
    FootNote(L("acc.log.foot"))
}

@Composable
private fun AddSheet(state: ShellState, model: AccessModel, close: () -> Unit) {
    val scope = LocalAppScope.current
    var address by remember { mutableStateOf("") }
    var note by remember { mutableStateOf("") }
    var problem by remember { mutableStateOf<String?>(null) }
    SheetFrame(L("acc.add.title"), close, modeTitle(model.draft.mode), large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("acc.add"), primary = true, busy = model.working) {
            scope.launch {
                val refused = model.add(address, note.trim())
                if (refused != null) problem = problemText(refused)
                else {
                    state.say(L("acc.toast.draft"))
                    close()
                }
            }
        }
    }) {
        Field(L("acc.add.address"), address, { address = it }, mono = true, prompt = "1.2.3.4, 1.2.3.0/24, my.duckdns.org", first = true)
        Field(L("acc.add.note"), note, { note = it })
        InlineError(problem)
        PageNote(L("acc.add.hostNote"))
    }
}

@Composable
private fun EntrySheet(state: ShellState, model: AccessModel, cidr: String, close: () -> Unit) {
    val scope = LocalAppScope.current
    var note by remember { mutableStateOf(model.draft.rules.firstOrNull { it.cidr == cidr }?.note.orEmpty()) }
    val isHost = AccessAddress.isHost(cidr)
    val host = model.hosts[cidr]
    SheetFrame(cidr, close, L(if (isHost) "acc.entry.host" else "acc.entry.addr"), large = true, footer = {
        ShortButton("", "trash", danger = true, fixed = true) {
            model.remove(listOf(cidr))
            state.say(L("acc.toast.removed"))
            close()
        }
        if (isHost) ShortButton(L("acc.host.refresh"), "rotate") { scope.launch { model.refreshHost(cidr) } }
        ShortButton(L("common.save"), primary = true) {
            model.setNote(cidr, note.trim())
            close()
        }
    }) {
        if (isHost) {
            FactRow(L("acc.f.now"), host?.ips?.takeIf { it.isNotEmpty() }?.joinToString(", ") ?: "—", mono = true)
            FactRow(L("acc.f.checked"), if ((host?.checkedAt ?: 0) > 0) agoText(host!!.checkedAt) else L("acc.host.never"))
            NoteBlock(L("acc.host.note"))
        }
        Field(L("acc.add.note"), note, { note = it })
    }
}

@Composable
private fun TestSheet(model: AccessModel, close: () -> Unit) {
    val scope = LocalAppScope.current
    var ip by remember { mutableStateOf("") }
    var verdict by remember { mutableStateOf<AccessVerdict?>(null) }
    var problem by remember { mutableStateOf<String?>(null) }
    var busy by remember { mutableStateOf(false) }
    SheetFrame(L("acc.test.title"), close, L("acc.test.sub"), large = true, footer = {
        ShortButton(L("common.close"), onClick = close)
        ShortButton(L("acc.test.go"), primary = true, busy = busy) {
            val a = ip.trim()
            val kind = AccessAddress.kind(a)
            if (kind == null || kind == AddressKind.HOST || '/' in a) problem = L("acc.test.err")
            else {
                problem = null
                busy = true
                scope.launch {
                    verdict = model.test(a)
                    if (verdict == null) problem = model.error?.let(::problemText)
                    busy = false
                }
            }
        }
    }) {
        Field(L("acc.test.field"), ip, { ip = it }, mono = true, prompt = "203.0.113.7", first = true)
        verdict?.let { v ->
            NoteBlock(L("acc.test.result", v.ip, L(if (v.allowed) "acc.allowed" else "acc.denied"), reasonText(v.reason)), if (v.allowed) NoteTone.OK else NoteTone.WARN, if (v.allowed) "check" else "alert")
        }
        InlineError(problem)
    }
}

@Composable
private fun ApplySheet(state: ShellState, model: AccessModel, close: () -> Unit) {
    val scope = LocalAppScope.current
    var problem by remember { mutableStateOf<String?>(null) }
    val blocked = model.problems.isNotEmpty()
    SheetFrame(L(if (blocked) "acc.apply.cannot" else "acc.apply.title"), close, large = true, footer = {
        if (blocked) ShortButton(L("common.close"), primary = true, onClick = close)
        else {
            ShortButton(L("common.cancel"), onClick = close)
            ShortButton(L("common.confirm"), primary = true, busy = model.working) {
                scope.launch {
                    if (model.apply()) {
                        state.say(L("acc.toast.applied"))
                        close()
                    } else problem = model.error?.let(::problemText)
                }
            }
        }
    }) {
        if (blocked) {
            model.problems.forEach { NoteBlock(accessProblem(it), NoteTone.WARN, "alert") }
            PageNote(L("acc.apply.cannot.note"))
        } else {
            Txt(L("acc.apply.text", modeTitle(model.draft.mode), model.draft.rules.size, model.you?.ip ?: "—"), 14.5f, theme.fg, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
            Txt("linager access reset", 13f, theme.fg2, Modifier.padding(horizontal = 20.dp), mono = true)
            PageNote(L("acc.apply.audit"))
            InlineError(problem)
        }
    }
}

@Composable
private fun EventSheet(row: AccessLogRow, close: () -> Unit, put: (String) -> Unit) {
    SheetFrame(row.clientIp, close, listOf(logTime(row.ts), row.login).filter { it.isNotEmpty() }.joinToString(" · "), footer = {
        ShortButton(L("acc.toWhite")) { put("white") }
        ShortButton(L("acc.toBlack")) { put("black") }
    }) {
        FactRow(L("acc.f.event"), eventTitle(row.event), color = if (row.event == "login.fail") theme.critT else if (row.event == "denied") theme.warnT else theme.fg)
        if (row.reason.isNotEmpty()) FactRow(L("acc.f.reason"), reasonText(row.reason))
        PageNote(L("acc.event.note"))
    }
}
