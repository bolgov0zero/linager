package app.linager.android.ui

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.background
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.linager.android.core.*
import kotlinx.coroutines.launch

// The network of a server (ios/App/Server/NetworkSection.swift). On Linux a change goes to a draft first; every apply waits for a word and
// is taken back by the agent without it.

private sealed interface NetSheet {
    data class Iface(val name: String) : NetSheet
    data class Edit(val name: String) : NetSheet
    data object Dns : NetSheet
    data object Routes : NetSheet
    data object Config : NetSheet
    data object Apply : NetSheet
    data class Countdown(val change: PendingChange) : NetSheet
}

private fun modeText(mode: String) = when (mode) {
    "static" -> L("srv.net.static")
    "dhcp" -> "DHCP"
    "manual" -> L("srv.net.manual")
    else -> "—"
}

private fun kindText(kind: String) = when (kind) {
    "physical" -> L("srv.net.physical")
    "virtual" -> L("srv.net.virtual")
    "loopback" -> "loopback"
    else -> ""
}

private fun describe(c: NetChange) = buildList {
    add(modeText(c.mode))
    if (c.mode != "dhcp") add(c.address.ifEmpty { "—" })
    if (c.mode != "dhcp" && c.gateway.isNotEmpty()) add("gw " + c.gateway)
    add("MTU ${c.mtu}")
    add(if (c.up) "UP" else "DOWN")
}.joinToString(" · ")

@Composable
private fun NicRow(up: Boolean, name: String, sub: String, address: String, mode: String, onClick: () -> Unit) {
    ManageRecord(name, sub, onClick = onClick, lead = { StateDot(if (up) theme.ok else theme.off) }) {
        Column(horizontalAlignment = Alignment.End) {
            Txt(address.ifEmpty { L("srv.net.noAddress") }, 13f, if (address.isEmpty()) theme.mute else theme.fg2, mono = address.isNotEmpty(), lines = 1)
            Txt(mode, 11.5f, theme.mute, lines = 1)
        }
    }
}

@Composable
fun NetworkPage(ui: ServerUi) {
    if (ui.windows) WinNetworkPage(ui) else LinuxNetworkPage(ui)
}

@Composable
private fun LinuxNetworkPage(ui: ServerUi) {
    val context = LocalContext.current
    val load = loading(5) { ui.get<NetworkInfo>("network") }
    var sheet by remember { mutableStateOf<NetSheet?>(null) }
    var working by remember { mutableStateOf(false) }
    val info = load.data
    val interfaces = info?.interfaces.orEmpty()
    val changes = info?.draft?.changes.orEmpty()
    val online = ui.card.online
    val editable = online && info?.editable == true && info.pending == null
    fun canEdit(i: NetInterface) = editable && i.editable
    ui.selection.keep(interfaces.map { it.name })

    suspend fun saveChange(change: NetChange): String? {
        val draft = NetDraft(changes.filter { it.iface != change.iface } + change.cleaned)
        return try {
            val checked = ui.send<NetCheck>("POST", "network/validate", json(draft))
            val errors = checked.errors.filter { it.iface == change.iface || it.iface.isEmpty() }
            if (errors.isNotEmpty()) errors.joinToString("\n") { it.message }
            else {
                ui.act("PUT", "network/draft", json(draft))
                load.reload()
                null
            }
        } catch (e: LinagerError) {
            errorText(e)
        }
    }
    fun askToggle(i: NetInterface) {
        val start = changes.firstOrNull { it.iface == i.name } ?: NetChange.of(i)
        val change = start.copy(up = !start.up)
        ui.popups.ask(L(if (change.up) "srv.net.turnOn.ask" else "srv.net.turnOff.ask", i.name), L("srv.net.toDraftNote"), L("srv.fw.toDraft"), destructive = false) {
            ui.run { saveChange(change)?.let { ui.say(it) } }
        }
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
            val change = ui.send<PendingChange>("POST", "network/apply", json(ConfirmFlag(confirm)))
            working = false
            sheet = NetSheet.Countdown(change)
            load.reload()
        }
    }
    /** DNS and the file of the configuration are applied at once, with the same wait for a word. */
    fun applyNow(tail: String, body: String) {
        ui.run {
            try {
                sheet = NetSheet.Countdown(ui.send<PendingChange>("POST", tail, body))
            } finally {
                load.reload()
            }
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

    Box(Modifier.fillMaxSize()) {
        SectionScroll(load) {
            val net = load.data!!
            val pending = net.pending
            if (pending != null) {
                NoteBlock(L("srv.fw.pending"), NoteTone.WARN, "clock")
                TopActions { PageButton(L("srv.fw.pending.open"), "clock", primary = true) { sheet = NetSheet.Countdown(pending) } }
            }
            val main = net.main
            if (main != null) {
                InfoCard(
                    "globe", main.addresses.firstOrNull() ?: L("srv.net.noAddress"), listOf(main.name, kindText(main.kind)).filter { it.isNotEmpty() }.joinToString(" · "),
                    mono = true,
                ) {
                    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                        CardLine("arrowr", L("srv.net.gatewayLine", main.gateway.ifEmpty { "—" }, modeText(main.mode)))
                        CardLine("globe", "DNS " + net.dns.nameservers.joinToString(", ").ifEmpty { "—" })
                        CardLine("plug", main.mac.ifEmpty { "—" }, mono = true)
                    }
                    val dns = net.dnsEditable && online && net.pending == null
                    if (dns || canEdit(main)) {
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            if (dns) PageButton("DNS") { ui.selection.end(); sheet = NetSheet.Dns }
                            if (canEdit(main)) PageButton(L("srv.usr.edit"), "pencil", primary = true) { ui.selection.end(); sheet = NetSheet.Edit(main.name) }
                        }
                    }
                }
            }
            val others = interfaces.filter { it.name != main?.name }
            if (others.isNotEmpty()) {
                BlockTitle(L("srv.net.others"))
                others.forEach { i ->
                    key(i.name) {
                        SwipeRow(i.name, ui.selection) {
                            NicRow(
                                i.up, i.name, kindText(i.kind) + if (changes.any { it.iface == i.name }) " · " + L("srv.net.inDraft") else "",
                                i.addresses.firstOrNull().orEmpty(), modeText(i.mode),
                            ) { sheet = NetSheet.Iface(i.name) }
                        }
                    }
                }
            }
            BlockTitle(L("srv.net.more"))
            val standard = net.routes.firstOrNull { it.dst == "default" }
            val routes = if (standard == null) "${net.routes.size}" else L("srv.net.routes.default", standard.gateway.ifEmpty { standard.dev })
            NavRow("arrowr", L("srv.net.routes"), routes) { ui.selection.end(); sheet = NetSheet.Routes }
            NavRow("code", L("srv.net.config"), net.backend) { ui.selection.end(); sheet = NetSheet.Config }
            if (changes.isNotEmpty()) Spacer(Modifier.height(60.dp))
        }
        val selected = interfaces.firstOrNull { it.name == ui.selection.ids.firstOrNull() }
        val actions = buildList {
            if (selected != null && canEdit(selected)) {
                add(PanelAction("pencil", L("srv.usr.edit")) { ui.selection.end(); sheet = NetSheet.Edit(selected.name) })
                add(PanelAction("power", L(if (selected.up) "srv.net.turnOff" else "srv.net.turnOn")) { ui.selection.end(); askToggle(selected) })
            }
            add(
                PanelAction("copy", L("srv.net.copyAddress")) {
                    copyText(context, selected?.addresses?.firstOrNull() ?: selected?.mac.orEmpty())
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            )
        }
        ActionPanel(ui.selection, ui.popups, actions, lift = dockLift(ui))
        if (!ui.selection.on && changes.isNotEmpty() && info?.pending == null && online) {
            DraftBar(
                L("srv.net.draft", changes.joinToString(", ") { it.iface }), working,
                revert = {
                    ui.popups.ask(L("srv.fw.revert.ask"), L("srv.fw.revert.text"), L("srv.draft.revert")) {
                        ui.run {
                            try {
                                ui.act("DELETE", "network/draft")
                            } finally {
                                load.reload()
                            }
                        }
                    }
                },
                apply = { sheet = NetSheet.Apply },
                modifier = Modifier.align(Alignment.BottomCenter).padding(bottom = dockLift(ui).dp),
            )
        }
    }

    val close = { sheet = null }
    when (val open = sheet) {
        null -> {}
        is NetSheet.Iface -> {
            val i = interfaces.firstOrNull { it.name == open.name }
            if (i != null) SheetFrame(i.name, close, kindText(i.kind), large = true, footer = {
                ShortButton(L("common.close"), onClick = close)
                if (canEdit(i)) ShortButton(L("srv.usr.edit"), "pencil", primary = true) { sheet = NetSheet.Edit(i.name) }
            }) {
                SheetFact(L("srv.dock.f.state"), L(if (i.up) "srv.net.up" else "srv.net.down"), badge = if (i.up) BadgeTone.OK else BadgeTone.MUTE)
                SheetFact(L("srv.net.mode"), modeText(i.mode))
                SheetFact("IP", i.addresses.joinToString("\n").ifEmpty { "—" }, mono = true)
                SheetFact(L("srv.net.gateway"), i.gateway.ifEmpty { "—" }, mono = true)
                SheetFact("MAC", i.mac.ifEmpty { "—" }, mono = true)
                SheetFact("MTU", "${i.mtu}", mono = true)
                SheetFact(L("srv.net.traffic"), "↓ ${sizeText(i.rxBytes)}  ↑ ${sizeText(i.txBytes)}")
                if (!i.editable) NoteBlock(L("srv.net.readonly"))
            }
        }
        is NetSheet.Edit -> {
            val i = interfaces.firstOrNull { it.name == open.name }
            if (i != null) key(i.name) { NetEditSheet(i, remember { changes.firstOrNull { it.iface == i.name } ?: NetChange.of(i) }, ::saveChange, close) }
        }
        NetSheet.Dns -> NetDnsSheet(info?.dns ?: NetDns(), close) { servers, search ->
            close()
            ui.popups.ask(L("srv.net.dns.ask"), L("srv.net.apply.text"), L("srv.draft.apply")) { applyNow("network/dns", json(DnsRequest(servers, search))) }
        }
        NetSheet.Routes -> SheetFrame(L("srv.net.routes"), close, footer = { ShortButton(L("common.close"), onClick = close) }) {
            info?.routes.orEmpty().forEach { r -> SheetFact(r.dst, listOf(r.gateway, r.dev).filter { it.isNotEmpty() }.joinToString(" · "), mono = true) }
        }
        NetSheet.Config -> if (info != null) NetConfigSheet(
            info.backend == "netplan", info.netplanFiles, info.configPreview, online && info.pending == null && (info.configEditable ?: info.editable), close,
        ) { text, file ->
            close()
            ui.popups.ask(L("srv.net.config.ask"), L("srv.net.apply.text"), L("srv.draft.apply")) { applyNow("network/config", json(NetConfigRequest(text, file))) }
        }
        NetSheet.Apply -> SheetFrame(L("srv.net.apply.title"), close, footer = {
            ShortButton(L("common.cancel"), enabled = !working, onClick = close)
            ShortButton(L("srv.draft.apply"), primary = true, busy = working) { apply(false) }
        }) {
            changes.forEach { c ->
                Column(Modifier.padding(horizontal = 20.dp, vertical = 5.dp)) {
                    Txt(c.iface, 15f, theme.fg, weight = FontWeight.Medium)
                    Txt(describe(c), 12.5f, theme.mute, mono = true)
                }
            }
            Txt(L("srv.net.apply.text"), 14f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
        }
        is NetSheet.Countdown -> key(open.change.id) {
            CountdownSheet(
                open.change.deadline, L("srv.net.what"),
                confirm = { finish("network/confirm", open.change, "srv.apply.confirmed") },
                rollback = { finish("network/rollback", open.change, "srv.apply.reverted") },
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
private fun NetEditSheet(i: NetInterface, start: NetChange, save: suspend (NetChange) -> String?, close: () -> Unit) {
    var change by remember { mutableStateOf(start) }
    var mtu by remember { mutableStateOf("${start.mtu}") }
    var working by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    val scope = rememberCoroutineScope()
    val result = change.copy(mtu = mtu.trim().toIntOrNull() ?: 0)
    SheetFrame(L("srv.net.edit.title", i.name), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.fw.toDraft"), primary = true, busy = working, enabled = result != start && result.mtu > 0) {
            working = true
            scope.launch {
                error = save(result)
                working = false
                if (error == null) close()
            }
        }
    }) {
        if (i.primary) NoteBlock(L("srv.net.primaryNote"), NoteTone.WARN, "alert")
        SegBar(listOf("static" to L("srv.net.static"), "dhcp" to "DHCP"), change.mode) { change = change.copy(mode = it) }
        if (change.mode != "dhcp") {
            Field(L("srv.net.address"), change.address, { change = change.copy(address = it) }, prompt = "192.168.1.40/24", mono = true)
            Field(L("srv.net.gateway"), change.gateway, { change = change.copy(gateway = it) }, prompt = "192.168.1.1", mono = true)
        }
        Field("MTU", mtu, { mtu = it }, mono = true, number = true)
        SwitchLine(L("srv.net.enabled"), change.up) { change = change.copy(up = !change.up) }
        InlineError(error)
    }
}

@Composable
private fun NetDnsSheet(dns: NetDns, close: () -> Unit, apply: (List<String>, List<String>) -> Unit) {
    var servers by remember { mutableStateOf(dns.nameservers.joinToString(", ")) }
    var search by remember { mutableStateOf(dns.search.joinToString(", ")) }
    SheetFrame("DNS", close, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.draft.apply"), primary = true, enabled = words(servers).isNotEmpty()) { apply(words(servers), words(search)) }
    }) {
        Field(L("srv.net.dns.servers"), servers, { servers = it }, prompt = "192.168.1.1, 1.1.1.1", mono = true)
        Field(L("srv.net.dns.search"), search, { search = it }, mono = true)
    }
}

/** A large text of a configuration: mono, its own scroll. */
@Composable
fun CodeBox(text: String, change: (String) -> Unit, editable: Boolean, modifier: Modifier = Modifier) {
    Box(modifier.padding(horizontal = 14.dp).background(theme.term, rounded(16)).padding(12.dp)) {
        BasicTextField(
            text, change, Modifier.fillMaxSize().verticalScroll(rememberScrollState()), readOnly = !editable,
            textStyle = TextStyle(color = theme.fg, fontSize = 13.sp, fontFamily = UbuntuMono), cursorBrush = SolidColor(theme.accent),
            keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.None, autoCorrectEnabled = false),
        )
    }
}

@Composable
private fun NetConfigSheet(netplan: Boolean, files: List<NetFile>, preview: String, canEdit: Boolean, close: () -> Unit, apply: (String, String?) -> Unit) {
    // what is typed stays while the page asks again behind the sheet
    val kept = remember { files }
    val shown = remember { preview }
    var file by remember { mutableStateOf(kept.lastOrNull()?.name.orEmpty()) }
    fun original() = if (netplan) kept.firstOrNull { it.name == file }?.text.orEmpty() else shown
    var text by remember { mutableStateOf(original()) }
    SheetFrame(L("srv.net.config"), close, if (netplan) file else null, large = true, scrolls = false, footer = {
        ShortButton(L(if (canEdit) "common.cancel" else "common.close"), onClick = close)
        if (canEdit) {
            ShortButton(L("srv.draft.apply"), primary = true, enabled = text != original() && text.isNotBlank()) {
                apply(text, if (netplan) file.ifEmpty { "90-linager.yaml" } else null)
            }
        }
    }) {
        if (netplan && kept.size > 1) {
            ToolChips(kept.map { it.name to it.name }, file) {
                file = it
                text = original()
            }
        }
        CodeBox(text, { text = it }, canEdit, Modifier.weight(1f).fillMaxWidth())
        if (canEdit) Txt(L("srv.net.apply.text"), 12.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
    }
}

private sealed interface WinNetSheet {
    data class Adapter(val index: Int) : WinNetSheet
    data class Edit(val index: Int) : WinNetSheet
    data class Countdown(val change: PendingChange) : WinNetSheet
}

@Composable
private fun WinNetworkPage(ui: ServerUi) {
    val context = LocalContext.current
    val load = loading(15) { ui.send<WinNet>("POST", "win/network/state", "{}") }
    var sheet by remember { mutableStateOf<WinNetSheet?>(null) }
    val data = load.data
    val adapters = data?.adapters.orEmpty()
    val editable = ui.card.online && data?.pending == null
    ui.selection.keep(adapters.map { "${it.index}" })
    fun mode(a: WinAdapter) = if (a.dhcp) "DHCP" else L("srv.net.static")
    fun gateway(a: WinAdapter) = if (a.hasGateway) a.gateway else "—"
    fun askApply(request: WinApply) {
        sheet = null
        ui.popups.ask(L("srv.net.apply.title"), L("srv.net.apply.text"), L("srv.draft.apply")) {
            ui.run(failed = {
                // the change of the address of the main adapter may cut the way before the answer comes back
                ui.say(if (it is LinagerError.Server && it.status < 500) errorText(it) else L("srv.net.lost"))
                ui.run { load.reload() }
            }) {
                sheet = WinNetSheet.Countdown(ui.send<PendingChange>("POST", "win/network/apply", json(request)))
            }
        }
    }
    suspend fun finish(action: String, change: PendingChange, done: String): String? = try {
        ui.act("POST", "win/network/$action", json(ChangeId(change.id)))
        ui.say(L(done))
        load.reload()
        null
    } catch (e: LinagerError) {
        errorText(e)
    }

    Box(Modifier.fillMaxSize()) {
        SectionScroll(load) {
            val net = load.data!!
            val pending = net.pending
            if (pending != null) {
                NoteBlock(L("srv.fw.pending"), NoteTone.WARN, "clock")
                TopActions { PageButton(L("srv.fw.pending.open"), "clock", primary = true) { sheet = WinNetSheet.Countdown(pending) } }
            }
            val main = net.main
            if (main == null) {
                EmptyNote("globe", L("srv.net.noAdapters"))
                return@SectionScroll
            }
            InfoCard(
                "globe", main.ipv4.firstOrNull() ?: L("srv.net.noAddress"), listOf(main.name, main.description).filter { it.isNotEmpty() }.joinToString(" · "), mono = true,
            ) {
                Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    CardLine("arrowr", L("srv.net.gatewayLine", gateway(main), mode(main)))
                    CardLine("globe", "DNS " + main.dns.joinToString(", ").ifEmpty { "—" })
                    CardLine("plug", main.mac.ifEmpty { "—" }, mono = true)
                }
                if (editable) Row { PageButton(L("srv.usr.edit"), "pencil", primary = true) { ui.selection.end(); sheet = WinNetSheet.Edit(main.index) } }
            }
            val others = adapters.filter { it.index != main.index }
            if (others.isNotEmpty()) {
                BlockTitle(L("srv.net.others"))
                others.forEach { a ->
                    key(a.index) {
                        SwipeRow("${a.index}", ui.selection) {
                            NicRow(a.up, a.name, a.description, a.ipv4.firstOrNull().orEmpty(), mode(a)) { sheet = WinNetSheet.Adapter(a.index) }
                        }
                    }
                }
            }
        }
        val selected = adapters.firstOrNull { "${it.index}" == ui.selection.ids.firstOrNull() }
        val actions = buildList {
            if (selected != null && editable) add(PanelAction("pencil", L("srv.usr.edit")) { ui.selection.end(); sheet = WinNetSheet.Edit(selected.index) })
            add(
                PanelAction("copy", L("srv.net.copyAddress")) {
                    copyText(context, selected?.ipv4?.firstOrNull() ?: selected?.mac.orEmpty())
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            )
        }
        ActionPanel(ui.selection, ui.popups, actions, lift = dockLift(ui))
    }

    val close = { sheet = null }
    when (val open = sheet) {
        null -> {}
        is WinNetSheet.Adapter -> {
            val a = adapters.firstOrNull { it.index == open.index }
            if (a != null) SheetFrame(a.name, close, a.description, large = true, footer = {
                ShortButton(L("common.close"), onClick = close)
                if (editable) ShortButton(L("srv.usr.edit"), "pencil", primary = true) { sheet = WinNetSheet.Edit(a.index) }
            }) {
                SheetFact(L("srv.dock.f.state"), L(if (a.up) "srv.net.up" else "srv.net.down"), badge = if (a.up) BadgeTone.OK else BadgeTone.MUTE)
                SheetFact(L("srv.net.mode"), mode(a))
                SheetFact("IPv4", a.ipv4.joinToString("\n").ifEmpty { "—" }, mono = true)
                SheetFact(L("srv.net.gateway"), gateway(a), mono = true)
                SheetFact("DNS", a.dns.joinToString("\n").ifEmpty { "—" }, mono = true)
                SheetFact("MAC", a.mac.ifEmpty { "—" }, mono = true)
                SheetFact("MTU", "${a.mtu}", mono = true)
                if (a.speedMbps > 0) SheetFact(L("srv.net.speed"), L("srv.net.mbps", a.speedMbps))
            }
        }
        is WinNetSheet.Edit -> {
            val a = adapters.firstOrNull { it.index == open.index }
            if (a != null) key(a.index) { WinEditSheet(a, data?.main?.index == a.index, close, ::askApply) }
        }
        is WinNetSheet.Countdown -> key(open.change.id) {
            CountdownSheet(
                open.change.deadline, L("srv.net.what"),
                confirm = { finish("confirm", open.change, "srv.apply.confirmed") },
                rollback = { finish("rollback", open.change, "srv.apply.reverted") },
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
private fun WinEditSheet(a: WinAdapter, isMain: Boolean, close: () -> Unit, apply: (WinApply) -> Unit) {
    var mode by remember { mutableStateOf(if (a.dhcp) "dhcp" else "static") }
    var address by remember { mutableStateOf(a.ipv4.firstOrNull().orEmpty()) }
    var gateway by remember { mutableStateOf(if (a.hasGateway) a.gateway else "") }
    var dns by remember { mutableStateOf(a.dns.joinToString(", ")) }
    var error by remember { mutableStateOf<String?>(null) }
    SheetFrame(L("srv.net.edit.title", a.name), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.draft.apply"), primary = true) {
            if (mode != "static") {
                apply(WinApply(a.index, mode, dns = words(dns)))
            } else {
                val parts = address.trim().split('/')
                val prefix = parts.getOrNull(1)?.toIntOrNull()
                if (parts.size != 2 || !FwRules.isIpv4(parts[0]) || prefix == null || prefix !in 1..32) error = L("srv.net.badAddress")
                else apply(WinApply(a.index, mode, parts[0], prefix, gateway.trim(), words(dns)))
            }
        }
    }) {
        if (isMain) NoteBlock(L("srv.net.primaryNote"), NoteTone.WARN, "alert")
        SegBar(listOf("static" to L("srv.net.static"), "dhcp" to "DHCP"), mode) { mode = it }
        if (mode == "static") {
            Field(L("srv.net.address"), address, { address = it }, prompt = "192.168.1.45/24", mono = true)
            Field(L("srv.net.gateway"), gateway, { gateway = it }, prompt = "192.168.1.1", mono = true)
        }
        Field(L("srv.net.dns.servers"), dns, { dns = it }, prompt = "192.168.1.1, 1.1.1.1", mono = true)
        InlineError(error)
    }
}
