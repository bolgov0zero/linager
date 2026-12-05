package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlinx.coroutines.launch

// The firewall of a server (ios/App/Server/FirewallSection.swift): the changes go to a draft; the apply is taken back without a word.

private data class RuleRef(val chain: String, val index: Int, val text: String) {
    val id get() = "$index\u0001$text"
}

private sealed interface FwSheet {
    data class Rule(val ref: RuleRef?) : FwSheet
    data object Ports : FwSheet
    data object Lists : FwSheet
    data class OneList(val name: String?) : FwSheet
    data object Journal : FwSheet
    data object Ruleset : FwSheet
    data object Apply : FwSheet
    data class Countdown(val change: PendingChange) : FwSheet
}

@Composable
private fun ActionMark(action: FwVerdict) {
    val (icon, colors) = when (action) {
        FwVerdict.ACCEPT -> "check" to (theme.okT to theme.okS)
        FwVerdict.DROP -> "x" to (theme.critT to theme.critS)
        FwVerdict.REJECT -> "minus" to (theme.warnT to theme.warnS)
        FwVerdict.OTHER -> "code" to (theme.chipFg to theme.chip)
    }
    Box(Modifier.size(32.dp).background(colors.second, rounded(11)), contentAlignment = Alignment.Center) { Icon(icon, 17, colors.first) }
}

@Composable
fun FirewallPage(ui: ServerUi) {
    val context = LocalContext.current
    val load = loading(5) { ui.get<FirewallInfo>("firewall") }
    var chain by remember { mutableStateOf("input") }
    var sheet by remember { mutableStateOf<FwSheet?>(null) }
    var working by remember { mutableStateOf(false) }
    val info = load.data
    val shown = remember(info) { info?.shown ?: FwDraft() }
    val sets = shown.sets
    fun now(): FwDraft = load.data?.shown ?: FwDraft()
    fun current(name: String) = now().chains.firstOrNull { it.name == name } ?: FwChain(name)
    val editable = ui.card.online && info?.pending == null
    val changes = remember(info) { info?.changes.orEmpty() }
    val rules = shown.chains.firstOrNull { it.name == chain }?.rules.orEmpty()
    ui.selection.keep(rules.mapIndexed { i, r -> RuleRef(chain, i, r.text).id })

    suspend fun commit(draft: FwDraft): String? {
        // the list follows at once; the answer of the server has the last word
        load.data = load.data?.copy(draft = draft)
        return try {
            ui.act("PUT", "firewall/draft", json(draft))
            load.reload()
            null
        } catch (e: LinagerError) {
            load.reload()
            errorText(e)
        }
    }
    suspend fun check(draft: FwDraft): String? {
        try {
            val answer = ui.send<FwCheck>("POST", "firewall/validate", json(draft))
            if (!answer.ok) return answer.error.ifEmpty { L("srv.fw.invalid") }
        } catch (e: LinagerError) {
            return errorText(e)
        }
        return commit(draft)
    }
    fun changed(name: String, change: (FwChain) -> FwChain): FwDraft = now().let { d -> d.copy(chains = d.chains.map { if (it.name == name) change(it) else it }) }
    fun tell(draft: FwDraft) = ui.run { commit(draft)?.let { ui.say(it) } }
    fun find(ref: RuleRef): Int? {
        val all = current(ref.chain).rules
        if (all.getOrNull(ref.index)?.text == ref.text) return ref.index
        return all.indexOfFirst { it.text == ref.text }.takeIf { it >= 0 }
    }
    suspend fun saveRule(target: String, ref: RuleRef?, text: String): String? {
        if (FwRules.isSystem(text)) return L("srv.fw.system")
        if (ref == null) return check(changed(target) { it.copy(rules = it.rules + FwRule(text)) })
        val at = find(ref) ?: return L("srv.fw.moved")
        return check(changed(target) { it.copy(rules = it.rules.toMutableList().apply { set(at, FwRule(text)) }) })
    }
    suspend fun addInput(texts: List<String>): String? {
        if (texts.any(FwRules::isSystem)) return L("srv.fw.system")
        return check(changed("input") { it.copy(rules = it.rules + texts.map { t -> FwRule(t) }) })
    }
    fun remove(ref: RuleRef) {
        val at = find(ref) ?: return
        tell(changed(ref.chain) { it.copy(rules = it.rules.filterIndexed { i, _ -> i != at }) })
    }
    fun move(ref: RuleRef, delta: Int) {
        val at = find(ref) ?: return
        val to = at + delta
        if (to !in current(ref.chain).rules.indices) return
        tell(changed(ref.chain) { c -> c.copy(rules = c.rules.toMutableList().apply { java.util.Collections.swap(this, at, to) }) })
    }
    fun askPolicy(c: FwChain) {
        val deny = c.policy != "drop"
        ui.popups.ask(
            L(if (deny) "srv.fw.policy.deny.ask" else "srv.fw.policy.allow.ask", c.name), L(if (deny) "srv.fw.policy.deny.text" else "srv.fw.policy.allow.text"),
            L("srv.fw.policy.change"), destructive = !deny,
        ) { tell(changed(c.name) { it.copy(policy = if (deny) "drop" else "accept") }) }
    }
    fun apply(confirm: Boolean) {
        working = true
        ui.run(failed = {
            working = false
            sheet = null
            if (it is LinagerError.Warnings) {
                ui.popups.ask(L("srv.fw.warn.title"), it.messages.joinToString("\n") { m -> "• $m" }, L("srv.fw.warn.apply")) { apply(true) }
            } else ui.say(errorText(it))
        }) {
            val change = ui.send<PendingChange>("POST", "firewall/apply", json(ConfirmFlag(confirm)))
            working = false
            sheet = FwSheet.Countdown(change)
            load.reload()
        }
    }
    suspend fun finish(tail: String, change: PendingChange, done: String): String? = try {
        ui.act("POST", tail, json(ChangeId(change.id)))
        ui.say(L(done))
        load.reload()
        null
    } catch (e: LinagerError) {
        errorText(e)
    }
    fun open(next: FwSheet) {
        ui.selection.end()
        sheet = next
    }

    Box(Modifier.fillMaxSize()) {
        SectionScroll(load) {
            val fw = load.data!!
            if (!fw.available) {
                EmptyNote("shieldok", L("srv.fw.none"))
                return@SectionScroll
            }
            SegBar(CHAINS.map { it to it }, chain) {
                ui.selection.end()
                chain = it
            }
            if (fw.ufwActive) NoteBlock(L("srv.fw.ufw"), NoteTone.WARN, "alert")
            val pending = fw.pending
            if (pending != null) {
                NoteBlock(L("srv.fw.pending"), NoteTone.WARN, "clock")
                TopActions { PageButton(L("srv.fw.pending.open"), "clock", primary = true) { sheet = FwSheet.Countdown(pending) } }
            }
            val c = shown.chains.firstOrNull { it.name == chain } ?: FwChain(chain)
            SwitchLine(L("srv.fw.denyAll"), c.policy == "drop", enabled = editable) { askPolicy(c) }
            TopActions { PageButton(L("srv.fw.add"), "plus", primary = true, enabled = editable) { open(FwSheet.Rule(null)) } }
            if (rules.isEmpty()) {
                Txt(L("srv.fw.noRules"), 14f, theme.mute, Modifier.fillMaxWidth().padding(top = 28.dp), align = TextAlign.Center)
            } else {
                rules.forEachIndexed { i, rule ->
                    val ref = RuleRef(chain, i, rule.text)
                    key(ref.id) {
                        val v = FwRules.parse(ref.text)
                        val raw = v.action == FwVerdict.OTHER || (v.what.isEmpty() && v.source.isEmpty() && v.extra.isNotEmpty())
                        val sub = listOf(v.source.ifEmpty { L("srv.fw.anySource") }, v.iface, v.comment, if (raw) "" else v.extra).filter { it.isNotEmpty() }.joinToString(" · ")
                        SwipeRow(ref.id, ui.selection, swipes = editable) {
                            ManageRecord(
                                if (raw) ref.text else v.what.ifEmpty { L("srv.fw.any") }, if (raw) v.comment else sub, mono = raw,
                                onClick = { if (editable) sheet = FwSheet.Rule(ref) }, lead = { ActionMark(v.action) },
                            ) { if (v.logged) Icon("info", 16, theme.mute) }
                        }
                    }
                }
            }
            TopActions {
                PageButton(L("srv.fw.ports"), "plug") { open(FwSheet.Ports) }
                PageButton(L("srv.fw.lists"), "lines") { open(FwSheet.Lists) }
            }
            TopActions {
                PageButton(L("srv.fw.journal"), "info") { open(FwSheet.Journal) }
                PageButton("nftables", "code") { open(FwSheet.Ruleset) }
            }
            if (fw.draft != null) Spacer(Modifier.height(60.dp))
        }

        val index = rules.indices.firstOrNull { RuleRef(chain, it, rules[it].text).id == ui.selection.ids.firstOrNull() }
        val picked = index?.let { RuleRef(chain, it, rules[it].text) }
        fun with(run: (RuleRef) -> Unit): (List<String>) -> Unit = {
            ui.selection.end()
            if (picked != null) run(picked)
        }
        val actions = buildList {
            add(PanelAction("pencil", L("srv.usr.edit"), run = with { sheet = FwSheet.Rule(it) }))
            if (index != null && index > 0) add(PanelAction("up", L("srv.fw.up"), run = with { move(it, -1) }))
            if (index != null && index < rules.lastIndex) add(PanelAction("down", L("srv.fw.down"), run = with { move(it, 1) }))
            add(
                PanelAction("copy", L("common.copy"), run = with {
                    copyText(context, it.text)
                    ui.say(L("common.copied"))
                }),
            )
            add(PanelAction("trash", L("common.delete"), true, run = with { ref -> ui.popups.ask(L("srv.fw.delete.ask"), L("srv.fw.delete.text"), L("common.delete")) { remove(ref) } }))
        }
        ActionPanel(ui.selection, ui.popups, actions, lift = dockLift(ui))
        if (!ui.selection.on && info?.draft != null && changes.isNotEmpty() && editable) {
            DraftBar(
                L("srv.fw.changes", changes.size), working,
                revert = {
                    ui.popups.ask(L("srv.fw.revert.ask"), L("srv.fw.revert.text"), L("srv.draft.revert")) {
                        ui.run {
                            try {
                                ui.act("DELETE", "firewall/draft")
                                load.data = load.data?.copy(draft = null)
                            } finally {
                                load.reload()
                            }
                        }
                    }
                },
                apply = { sheet = FwSheet.Apply },
                modifier = Modifier.align(Alignment.BottomCenter).padding(bottom = dockLift(ui).dp),
            )
        }
    }

    val close = { sheet = null }
    when (val open = sheet) {
        null -> {}
        is FwSheet.Rule -> key(open.ref?.id ?: "new") {
            val target = remember { open.ref?.chain ?: chain }
            FwRuleSheet(target, open.ref?.text, sets, { saveRule(target, open.ref, it) }, open.ref?.let { ref -> { remove(ref); close() } }, close)
        }
        FwSheet.Ports -> FwPortsSheet(ui, editable, ::addInput, close)
        FwSheet.Lists -> SheetFrame(L("srv.fw.lists.title"), close, large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
            if (sets.isEmpty()) Txt(L("srv.fw.lists.none"), 14f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
            sets.forEach { s -> ActionRow("lines", "@" + s.name, L("srv.fw.lists.count", if (s.family == "ipv6") "IPv6" else "IPv4", s.elements.size)) { sheet = FwSheet.OneList(s.name) } }
            if (editable) ActionRow("plus", L("srv.fw.lists.new")) { sheet = FwSheet.OneList(null) }
            NoteBlock(L("srv.fw.lists.help"))
        }
        is FwSheet.OneList -> key(open.name ?: "") {
            val existing = sets.firstOrNull { it.name == open.name }
            val texts = shown.chains.flatMap { c -> c.rules.map { it.text } }
            FwListSheet(
                existing, sets.map { it.name }, open.name?.let { FwRules.uses(it, texts) } ?: 0, editable,
                save = { set -> commit(now().let { d -> d.copy(sets = if (d.sets.any { it.name == set.name }) d.sets.map { if (it.name == set.name) set else it } else d.sets + set) }) },
                delete = { name -> commit(now().let { d -> d.copy(sets = d.sets.filter { it.name != name }) }) },
                close,
            )
        }
        FwSheet.Journal -> FwJournalSheet(ui, shown.chains.flatMap { it.rules }.count { FwRules.isLogged(it.text) }, close)
        FwSheet.Ruleset -> SheetFrame("nftables", close, large = true, scrolls = false, footer = {
            ShortButton(L("common.copy"), "copy") {
                copyText(context, info?.ruleset.orEmpty())
                ui.say(L("common.copied"))
            }
            ShortButton(L("common.close"), onClick = close)
        }) {
            Box(Modifier.fillMaxSize().padding(horizontal = 10.dp).background(theme.term, rounded(16)).verticalScroll(rememberScrollState()).horizontalScroll(rememberScrollState()).padding(14.dp)) {
                SelectionContainer { Txt(info?.ruleset.orEmpty(), 12f, theme.fg2, mono = true) }
            }
        }
        FwSheet.Apply -> SheetFrame(L("srv.fw.apply.title"), close, footer = {
            ShortButton(L("common.cancel"), enabled = !working, onClick = close)
            ShortButton(L("srv.draft.apply"), primary = true, busy = working) { apply(false) }
        }) {
            changes.forEach { Txt(it, 12.5f, theme.fg2, Modifier.padding(horizontal = 20.dp, vertical = 3.dp), mono = true) }
            Txt(L("srv.fw.apply.text"), 14f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
        }
        is FwSheet.Countdown -> key(open.change.id) {
            CountdownSheet(
                open.change.deadline, L("srv.fw.rulesWhat"),
                confirm = { finish("firewall/confirm", open.change, "srv.apply.confirmed") },
                rollback = { finish("firewall/rollback", open.change, "srv.apply.reverted") },
                expired = {
                    ui.say(L("srv.apply.rolledBack"))
                    ui.run { load.reload() }
                },
                close = close,
            )
        }
    }
}

@Composable
private fun FwRuleSheet(chain: String, ref: String?, lists: List<FwSet>, save: suspend (String) -> String?, delete: (() -> Unit)?, close: () -> Unit) {
    val form = remember { ref?.let { FwRules.form(it, lists) } }
    val raw = remember { ref != null && form == null }
    val start = form ?: FwRuleForm()
    var action by remember { mutableStateOf(start.action) }
    var proto by remember { mutableStateOf(start.proto) }
    var port by remember { mutableStateOf(start.port) }
    var source by remember { mutableStateOf(start.source) }
    var comment by remember { mutableStateOf(start.comment) }
    var line by remember { mutableStateOf(ref?.let(FwRules::stripLog).orEmpty()) }
    var log by remember { mutableStateOf(ref?.let(FwRules::isLogged) ?: false) }
    var working by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    val scope = rememberCoroutineScope()
    fun submit() {
        var text = FwRules.normalized(line)
        if (!raw) {
            val withPort = proto == FwProto.TCP || proto == FwProto.UDP
            val built = FwRules.build(FwRuleForm(proto, if (withPort) port else "", source, action, comment), lists)
            if (built.text == null) {
                error = L("srv.fw.err." + built.error)
                return
            }
            text = built.text
        }
        if (FwRules.canLog(text)) text = FwRules.setLogged(text, chain, log)
        working = true
        scope.launch {
            error = save(text)
            working = false
            if (error == null) close()
        }
    }
    SheetFrame(L(if (ref == null) "srv.fw.rule.new" else "srv.fw.rule"), close, L("srv.fw.chain", chain), large = true, footer = {
        if (delete != null) ShortButton("", "trash", danger = true, enabled = !working, fixed = true, onClick = delete)
        else ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.fw.toDraft"), primary = true, busy = working, enabled = !raw || line.isNotBlank()) { submit() }
    }) {
        if (raw) {
            NoteBlock(L("srv.fw.rule.raw"))
            Field(L("srv.fw.rule.line"), line, { line = it }, mono = true, lines = 3)
        } else {
            SegBar(listOf(FwVerdict.ACCEPT to L("srv.fw.accept"), FwVerdict.DROP to L("srv.fw.drop"), FwVerdict.REJECT to L("srv.fw.reject")), action) { action = it }
            Caption(L("srv.fw.f.proto"), Modifier.padding(start = 20.dp, top = 6.dp))
            SegBar(listOf(FwProto.TCP to "TCP", FwProto.UDP to "UDP", FwProto.ICMP to "ICMP", FwProto.ANY to L("srv.fw.f.anyProto")), proto) { proto = it }
            if (proto == FwProto.TCP || proto == FwProto.UDP) Field(L("srv.fw.f.port"), port, { port = it }, prompt = "22 / 80,443", mono = true)
            Field(L("srv.fw.f.source"), source, { source = it }, prompt = L("srv.fw.f.sourceHint"), mono = true)
            if (lists.isNotEmpty()) {
                ToolChips(lists.map { "@" + it.name to "@" + it.name }, source) { source = if (source == it) "" else it }
            }
            Field(L("srv.fw.f.comment"), comment, { comment = it })
        }
        if (!raw || FwRules.canLog(line)) SwitchLine(L("srv.fw.f.log"), log) { log = !log }
        InlineError(error)
    }
}

@Composable
private fun FwListSheet(
    existing: FwSet?, taken: List<String>, uses: Int, canEdit: Boolean, save: suspend (FwSet) -> String?, delete: suspend (String) -> String?, close: () -> Unit,
) {
    val first = remember { existing }
    var name by remember { mutableStateOf("") }
    var family by remember { mutableStateOf(first?.family ?: "ipv4") }
    var text by remember { mutableStateOf(first?.elements?.joinToString("\n").orEmpty()) }
    var working by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    val scope = rememberCoroutineScope()
    val listName = first?.name ?: name.trim()
    val nameValid = first != null || (FwRules.isListName(listName) && listName !in taken)
    fun run(action: suspend () -> String?) {
        working = true
        scope.launch {
            error = action()
            working = false
            if (error == null) close()
        }
    }
    SheetFrame(first?.let { "@" + it.name } ?: L("srv.fw.lists.new"), close, first?.let { if (uses > 0) L("srv.fw.lists.usedIn", uses) else L("srv.fw.lists.unused") }, large = true, footer = {
        if (first != null && uses == 0 && canEdit) ShortButton("", "trash", danger = true, enabled = !working, fixed = true) { run { delete(listName) } }
        else ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.fw.toDraft"), primary = true, busy = working, enabled = canEdit && nameValid) {
            val (items, bad) = FwRules.addresses(text, family)
            if (bad.isNotEmpty()) error = L("srv.fw.lists.badAddresses", bad.take(3).joinToString(", "))
            else run { save(FwSet(listName, family, items)) }
        }
    }) {
        if (first == null) {
            Field(L("srv.fw.lists.name"), name, { name = it }, mono = true)
            InlineError(if (listName.isNotEmpty() && !nameValid) L(if (listName in taken) "srv.fw.lists.exists" else "srv.fw.lists.badName") else null)
            SegBar(listOf("ipv4" to "IPv4", "ipv6" to "IPv6"), family) { family = it }
        }
        Field(L("srv.fw.lists.addresses"), text, { text = it }, prompt = if (family == "ipv6") "2001:db8::/32" else "198.51.100.7", mono = true, lines = 5)
        if (uses > 0) NoteBlock(L("srv.fw.lists.inUse"))
        InlineError(error)
    }
}

private fun stateText(p: FwListener) = when (p.firewall) {
    "open" -> L(if (p.risky) "srv.fw.st.openRisky" else "srv.fw.st.open")
    "allowed", "restricted", "blocked", "policy", "local", "docker" -> L("srv.fw.st." + p.firewall)
    else -> p.firewall
}

private fun tone(p: FwListener) = when (p.firewall) {
    "allowed", "restricted" -> BadgeTone.OK
    "open" -> if (p.risky) BadgeTone.BAD else BadgeTone.WARN
    else -> BadgeTone.MUTE
}

@Composable
private fun FwPortsSheet(ui: ServerUi, canEdit: Boolean, add: suspend (List<String>) -> String?, close: () -> Unit) {
    var ports by remember { mutableStateOf<List<FwListener>?>(null) }
    // the list; one port (its id); the restriction of one port
    var step by remember { mutableStateOf<Pair<String, String>>("list" to "") }
    var source by remember { mutableStateOf("") }
    var working by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    val scope = rememberCoroutineScope()
    LaunchedEffect(Unit) {
        try {
            ports = ui.get<FwPorts>("firewall/ports").listeners
        } catch (e: LinagerError) {
            error = errorText(e)
        }
    }
    fun go(name: String, id: String = "") {
        error = null
        step = name to id
    }
    fun submit(p: FwListener, allow: String) {
        val proto = if (p.proto == "udp") FwProto.UDP else FwProto.TCP
        val forms = buildList {
            if (allow.isNotEmpty()) add(FwRuleForm(proto, "${p.port}", allow, FwVerdict.ACCEPT))
            add(FwRuleForm(proto, "${p.port}", action = FwVerdict.DROP))
        }
        val texts = forms.map { form ->
            val built = FwRules.build(form)
            built.text ?: run {
                error = L("srv.fw.err." + built.error)
                return
            }
        }
        working = true
        scope.launch {
            error = add(texts)
            working = false
            if (error == null) {
                ui.say(L("srv.fw.ports.added"))
                close()
            }
        }
    }
    val port = ports?.firstOrNull { it.id == step.second }
    if (step.first == "list" || port == null) {
        SheetFrame(L("srv.fw.ports.title"), close, large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
            val list = ports
            if (list != null) {
                if (list.isEmpty()) Txt(L("srv.fw.ports.none"), 14f, theme.mute, Modifier.padding(horizontal = 20.dp))
                list.forEach { p -> ManageRecord("${p.port}/${p.proto}", p.process, mono = true, onClick = { go("port", p.id) }) { TextBadge(stateText(p), tone(p)) } }
            } else if (error != null) InlineError(error)
            else Txt("…", 24f, theme.mute, Modifier.fillMaxWidth().padding(top = 40.dp), align = TextAlign.Center)
        }
    } else if (step.first == "port") {
        SheetFrame(L("srv.fw.port", "${port.port}/${port.proto}"), close, large = true, footer = { ShortButton(L("common.back")) { go("list") } }) {
            SheetFact(L("srv.fw.ports.program"), port.process.ifEmpty { "—" })
            SheetFact(L("srv.fw.ports.listens"), port.addrs.joinToString(", "), mono = true)
            SheetFact(L("srv.fw.title"), stateText(port), badge = tone(port))
            port.conns?.let { SheetFact(L("srv.fw.ports.conns"), "$it") }
            if (canEdit && (port.proto == "tcp" || port.proto == "udp") && port.firewall != "local") {
                ActionRow("lock", L("srv.fw.ports.close"), L("srv.fw.ports.close.sub")) { submit(port, "") }
                ActionRow("shield", L("srv.fw.ports.restrict"), L("srv.fw.ports.restrict.sub")) { go("restrict", port.id) }
            }
            InlineError(error)
        }
    } else {
        SheetFrame(L("srv.fw.ports.restrict"), close, footer = {
            ShortButton(L("common.back")) { go("port", port.id) }
            ShortButton(L("srv.fw.toDraft"), primary = true, busy = working, enabled = source.isNotBlank()) { submit(port, source.trim()) }
        }) {
            Field(L("srv.fw.f.source"), source, { source = it }, prompt = "192.168.1.0/24", mono = true)
            InlineError(error)
        }
    }
}

@Composable
private fun FwJournalSheet(ui: ServerUi, logged: Int, close: () -> Unit) {
    val load = loading(5) { ui.get<FwLog>("firewall/log").events.sortedByDescending { it.time }.take(200) }
    SheetFrame(L("srv.fw.journal"), close, large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
        if (logged == 0) NoteBlock(L("srv.fw.journal.off"))
        val events = load.data
        val failure = load.failure
        if (events != null) {
            if (events.isEmpty() && logged > 0) Txt(L("srv.fw.journal.empty"), 14f, theme.mute, Modifier.padding(horizontal = 20.dp))
            events.forEach { e ->
                val port = if (e.dport > 0) L("srv.fw.journal.port", e.dport) else e.proto.uppercase()
                ManageRecord(
                    e.src.ifEmpty { "—" }, listOf(clock(e.time.toLong(), "HH:mm:ss"), port, e.chain).filter { it.isNotEmpty() }.joinToString(" · "), mono = true,
                    lead = { ActionMark(FwVerdict.entries.firstOrNull { it.word == e.action } ?: FwVerdict.OTHER) },
                )
            }
        } else if (failure != null) InlineError(errorText(failure))
        else Txt("…", 24f, theme.mute, Modifier.fillMaxWidth().padding(top = 40.dp), align = TextAlign.Center)
    }
}
