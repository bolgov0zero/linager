package app.linager.android.ui

import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import java.text.NumberFormat
import java.util.Locale
import kotlinx.coroutines.launch

// SSH, fail2ban, the sign-ins and the keys of a server (ios/App/Server/SecuritySection.swift).

private sealed interface SecSheet {
    data object Checks : SecSheet
    data object F2b : SecSheet
    data object F2bSettingsOf : SecSheet
    data class Ban(val ip: String) : SecSheet
    data object Bans : SecSheet
    data class Banned(val ip: String) : SecSheet
    data object Attacks : SecSheet
    data object Keys : SecSheet
    data class Key(val id: String) : SecSheet
}

private fun durationText(seconds: Int) = when {
    seconds < 0 -> L("srv.sec.dur.forever")
    seconds > 0 && seconds % 86400 == 0 -> L("srv.sec.dur.d", seconds / 86400)
    seconds > 0 && seconds % 3600 == 0 -> L("srv.sec.dur.h", seconds / 3600)
    else -> L("srv.sec.dur.m", maxOf(1, seconds / 60))
}

fun whenText(seconds: Long) = if (seconds > 0) clock(seconds, "d MMM, HH:mm") else "—"

private fun number(n: Int) = NumberFormat.getIntegerInstance(Locale.forLanguageTag(Strings.language)).format(n)

@Composable
private fun SecTile(icon: String, title: String, value: String, sub: String, valueColor: Color = theme.fg, subColor: Color = theme.mute, onClick: () -> Unit) {
    Column(
        Modifier.fillMaxWidth().border(1.dp, theme.line, rounded(24)).press(rounded(24), onClick = onClick).padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(2.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(7.dp)) {
            Icon(icon, 15, theme.mute)
            Txt(title.uppercase(), 11f, theme.mute, tracking = 1f, lines = 1)
        }
        Txt(value, 21f, valueColor, weight = FontWeight.Bold, lines = 1, shrink = 0.6f)
        Txt(sub, 12.5f, subColor, lines = 1, shrink = 0.8f)
    }
}

@Composable
fun SecurityPage(ui: ServerUi) {
    val context = LocalContext.current
    val load = loading(30) { ui.get<SecState>("security") }
    var sheet by remember { mutableStateOf<SecSheet?>(null) }
    val data = load.data
    val sample = ui.state.detail?.takeIf { it.id == ui.id }?.sample
    val checks = data?.let { securityChecks(it, sample?.securityUpdates ?: -1) }.orEmpty()
    val worries = checks.count { it.tone == Tone.WARN || it.tone == Tone.CRIT }
    val f2b = data?.fail2ban
    val online = ui.card.online
    val canBan = online && f2b?.installed == true && f2b.active
    val keys = data?.keys.orEmpty()
    val weak = keys.count { it.weak }
    val sessions = data?.sessions.orEmpty()
    ui.selection.keep(sessions.map { it.id })

    val f2bState = if (f2b?.installed != true) L("srv.sec.f2b.none") else L(if (f2b.active) "srv.sec.f2b.on" else "srv.sec.f2b.off")
    fun open(next: SecSheet) {
        ui.selection.end()
        sheet = next
    }
    fun act(done: String, tail: String, body: String) = ui.run {
        try {
            ui.act("POST", tail, body)
            ui.say(done)
        } finally {
            load.reload()
        }
    }
    fun askEnd(s: SecSession) = ui.popups.ask(L("srv.usr.end.ask", s.user), L("srv.usr.end.text"), L("srv.usr.end")) {
        act(L("srv.usr.end.done"), "security/terminate", json(EndSession(s.id)))
    }
    suspend fun saving(done: String, method: String, tail: String, body: String): String? = try {
        ui.act(method, tail, body)
        ui.say(done)
        load.reload()
        null
    } catch (e: LinagerError) {
        errorText(e)
    }

    Box(Modifier.fillMaxSize()) {
        SectionScroll(load) {
            val state = load.data!!
            val bans = state.fail2ban?.bans?.size ?: 0
            Column(Modifier.padding(horizontal = 12.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Box(Modifier.weight(1f)) {
                        SecTile(
                            "shield", "SSH", "$worries", L(if (worries == 0) "srv.sec.allGood" else "srv.sec.worries"),
                            valueColor = if (checks.any { it.tone == Tone.CRIT }) theme.critT else if (worries > 0) theme.warnT else theme.okT,
                        ) { open(SecSheet.Checks) }
                    }
                    Box(Modifier.weight(1f)) { SecTile("shieldok", "fail2ban", f2bState, L("srv.sec.banned", bans)) { open(SecSheet.F2b) } }
                }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Box(Modifier.weight(1f)) { SecTile("alert", L("srv.sec.failures"), number(state.failures.total), L("srv.sec.days", state.periodDays)) { open(SecSheet.Attacks) } }
                    Box(Modifier.weight(1f)) {
                        SecTile("key", L("srv.sec.keys"), "${state.keys.size}", if (weak > 0) L("srv.sec.weak", weak) else L("srv.sec.noWeak"), subColor = if (weak > 0) theme.warnT else theme.mute) { open(SecSheet.Keys) }
                    }
                }
            }
            BlockTitle(L("srv.sec.now"))
            if (sessions.isEmpty()) Txt(L("srv.sec.noSessions"), 14.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
            sessions.forEach { s ->
                key(s.id) {
                    SwipeRow(s.id, ui.selection, swipes = online) {
                        ManageRecord(s.user, listOf("SSH", s.ip, whenText(s.since)).filter { it.isNotEmpty() && it != "—" }.joinToString(" · "), lead = { StateDot(theme.ok) })
                    }
                }
            }
            val logins = state.logins.take(30)
            if (logins.isNotEmpty()) {
                BlockTitle(L("srv.sec.logins"))
                logins.forEach { l ->
                    ManageRecord(l.user, listOf(whenText(l.time), l.ip).filter { it.isNotEmpty() }.joinToString(" · ")) {
                        if (l.priorFailures > 0) TextBadge(L("srv.sec.priorFailures", l.priorFailures), BadgeTone.WARN)
                    }
                }
            }
        }
        val picked = sessions.firstOrNull { it.id == ui.selection.ids.firstOrNull() }
        ActionPanel(
            ui.selection, ui.popups,
            listOf(
                PanelAction("x", L("srv.mng.end"), true) { ui.selection.end(); picked?.let { askEnd(it) } },
                PanelAction("copy", L("srv.net.copyAddress")) {
                    copyText(context, picked?.ip.orEmpty())
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            ),
            lift = dockLift(ui),
        )
    }

    val close = { sheet = null }
    val closeButton: @Composable RowScope.() -> Unit = { ShortButton(L("common.close"), onClick = close) }
    when (val open = sheet) {
        null -> {}
        SecSheet.Checks -> SheetFrame(L("srv.sec.checks"), close, large = true, footer = closeButton) {
            checks.forEach { c ->
                Row(Modifier.padding(horizontal = 20.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    val color = when (c.tone) {
                        Tone.OK -> theme.okT
                        Tone.CRIT -> theme.critT
                        Tone.WARN -> theme.warnT
                        Tone.MUTED -> theme.mute
                    }
                    Icon(if (c.tone == Tone.OK) "check" else "alert", 20, color)
                    Txt(L(c.label), 15f, theme.fg, Modifier.weight(1f))
                    Txt(L(c.value), 13.5f, theme.mute, Modifier.weight(1f), align = TextAlign.End)
                }
            }
            data?.ssh?.ports?.takeIf { it.isNotEmpty() }?.let { SheetFact(L("srv.sec.sshPorts"), it.joinToString(", "), mono = true) }
        }
        SecSheet.F2b -> SheetFrame("fail2ban", close, large = true, footer = closeButton) {
            if (f2b?.installed != true) NoteBlock(L("srv.sec.f2b.install"), NoteTone.WARN, "alert")
            else {
                SheetFact(L("srv.dock.f.state"), f2bState, badge = if (f2b.active) BadgeTone.OK else BadgeTone.WARN)
                f2b.settings?.let { SheetFact(L("srv.sec.f2b.rule"), L("srv.sec.f2b.ruleText", it.maxretry, it.findtime / 60, durationText(it.bantime))) }
                SheetFact(L("srv.sec.f2b.total"), number(f2b.totalBanned))
                if (canBan) ActionRow("plus", L("srv.sec.ban")) { sheet = SecSheet.Ban("") }
                ActionRow("lockc", L("srv.sec.bans"), L("srv.sec.addresses", f2b.bans.size)) { sheet = SecSheet.Bans }
                if (f2b.settings != null && online) ActionRow("sliders", L("srv.sec.f2b.settings"), L("srv.sec.f2b.settings.sub")) { sheet = SecSheet.F2bSettingsOf }
            }
        }
        SecSheet.F2bSettingsOf -> {
            val settings = f2b?.settings
            if (settings != null) F2bSettingsSheet(remember { settings }, data.selfIp, close) { next ->
                saving(
                    L("srv.sec.f2b.saved"), "PUT", "security/fail2ban",
                    json(F2bSave(next.maxretry, next.findtime, next.bantime, next.increment, next.recidive, next.ignore)),
                )
            }
        }
        is SecSheet.Ban -> key(open.ip) {
            BanSheet(open.ip, data?.selfIp.orEmpty(), close) { ip, seconds -> saving(L("srv.sec.banDone", ip), "POST", "security/ban", json(BanRequest(ip, seconds))) }
        }
        SecSheet.Bans -> SheetFrame(L("srv.sec.bans"), close, large = true, footer = {
            ShortButton(L("common.close"), onClick = close)
            if (canBan) ShortButton(L("srv.sec.ban"), "plus", primary = true) { sheet = SecSheet.Ban("") }
        }) {
            val bans = f2b?.bans.orEmpty()
            if (bans.isEmpty()) Txt(L("srv.sec.noBans"), 14f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
            bans.forEach { b ->
                val until = if (b.unbanAt > 0) L("srv.sec.until", whenText(b.unbanAt)) else L("srv.sec.dur.forever")
                ActionRow("lockc", b.ip, if (b.attempts > 0) until + " · " + L("srv.sec.attempts", b.attempts) else until) { sheet = SecSheet.Banned(b.ip) }
            }
        }
        is SecSheet.Banned -> {
            val b = f2b?.bans?.firstOrNull { it.ip == open.ip }
            if (b != null) SheetFrame(b.ip, close, footer = { ShortButton(L("common.back")) { sheet = SecSheet.Bans } }) {
                SheetFact(L("srv.sec.f.banned"), if (b.unbanAt > 0) L("srv.sec.until", whenText(b.unbanAt)) else L("srv.sec.dur.forever"))
                if (b.attempts > 0) SheetFact(L("srv.sec.f.attempts"), "${b.attempts}")
                if (b.jail.isNotEmpty()) SheetFact("jail", b.jail, mono = true)
                if (online) ActionRow("check", L("srv.sec.unban")) {
                    close()
                    ui.popups.ask(L("srv.sec.unban.ask", b.ip), L("srv.sec.unban.text"), L("srv.sec.unban"), destructive = false) {
                        act(L("srv.sec.unbanDone", b.ip), "security/unban", json(UnbanRequest(listOf(b.ip))))
                    }
                }
            }
        }
        SecSheet.Attacks -> SheetFrame(L("srv.sec.attacks"), close, large = true, footer = closeButton) {
            val failures = data?.failures ?: SecFailures()
            SheetFact(L("srv.sec.days", data?.periodDays ?: 7), number(failures.total))
            SheetFact(L("srv.sec.f.addresses"), number(failures.addresses))
            if (failures.topIps.isNotEmpty()) BlockTitle(L("srv.sec.from"))
            failures.topIps.forEach { a ->
                ManageRecord(a.ip, L("srv.sec.attempts", a.count), mono = true) {
                    if (f2b?.bans?.any { it.ip == a.ip } == true) TextBadge(L("srv.sec.f.banned"), BadgeTone.BAD)
                    else if (canBan && a.ip != data?.selfIp) {
                        Box(Modifier.height(34.dp).press(Capsule) { sheet = SecSheet.Ban(a.ip) }.padding(horizontal = 14.dp), contentAlignment = Alignment.Center) {
                            Txt(L("srv.sec.block"), 13.5f, theme.critT, weight = FontWeight.Medium, lines = 1)
                        }
                    }
                }
            }
        }
        SecSheet.Keys -> SheetFrame(L("srv.sec.keys.title"), close, large = true, footer = closeButton) {
            if (keys.isEmpty()) Txt(L("srv.sec.noKeys"), 14f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
            keys.forEach { k ->
                ActionRow("key", k.user, listOf(k.typeName, k.comment).filter { it.isNotEmpty() }.joinToString(" · "), trailing = if (k.weak) L("srv.sec.weakBadge") else null) {
                    sheet = SecSheet.Key(k.id)
                }
            }
        }
        is SecSheet.Key -> {
            val k = keys.firstOrNull { it.id == open.id }
            if (k != null) SheetFrame(L("srv.sec.keyOf", k.user), close, large = true, footer = { ShortButton(L("common.back")) { sheet = SecSheet.Keys } }) {
                SheetFact(L("srv.sec.f.type"), k.typeName)
                SheetFact(L("srv.fw.f.comment"), k.comment.ifEmpty { "—" })
                SheetFact(L("srv.sec.f.file"), k.file, mono = true)
                SheetFact(L("srv.sec.f.fingerprint"), k.fingerprint, mono = true)
                if (k.weak) NoteBlock(L("srv.sec.weakNote"), NoteTone.WARN, "alert")
                ActionRow("copy", L("srv.sec.copyFingerprint")) {
                    copyText(context, k.fingerprint)
                    ui.say(L("common.copied"))
                }
                if (online) ActionRow("trash", L("srv.sec.removeKey"), L("srv.sec.removeKey.sub"), danger = true) {
                    close()
                    ui.popups.ask(L("srv.sec.removeKey.ask", k.user), L("srv.sec.removeKey.text"), L("common.delete")) {
                        act(L("srv.sec.keyRemoved"), "security/keys/remove", json(RemoveKey(k.user, k.file, k.fingerprint)))
                    }
                }
            }
        }
    }
}

@Composable
private fun BanSheet(address: String, selfIp: String, close: () -> Unit, ban: suspend (String, Int) -> String?) {
    var text by remember { mutableStateOf(address) }
    var duration by remember { mutableIntStateOf(0) }
    var working by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    val scope = rememberCoroutineScope()
    val ip = text.trim()
    val own = ip.isNotEmpty() && ip == selfIp
    val valid = (FwRules.isIpv4(ip) || FwRules.isIpv6(ip)) && !own
    SheetFrame(L("srv.sec.ban"), close, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("srv.sec.banAction"), primary = true, danger = true, busy = working, enabled = valid) {
            working = true
            scope.launch {
                error = ban(ip, duration)
                working = false
                if (error == null) close()
            }
        }
    }) {
        Field(L("srv.sec.f.address"), text, { text = it }, prompt = "198.51.100.7", mono = true)
        Caption(L("srv.sec.term"), Modifier.padding(start = 20.dp, top = 8.dp))
        SegBar(listOf(0 to L("srv.sec.term.default"), 3600 to durationText(3600), 86400 to L("srv.sec.dur.h", 24), 604800 to durationText(604800)), duration) { duration = it }
        PageNote(L("srv.sec.ownNote"))
        InlineError(if (own) L("srv.sec.ownAddress") else error)
    }
}

@Composable
private fun F2bSettingsSheet(settings: F2bSettings, selfIp: String, close: () -> Unit, save: suspend (F2bSettings) -> String?) {
    var tries by remember { mutableStateOf("${settings.maxretry}") }
    var window by remember { mutableStateOf("${maxOf(1, settings.findtime / 60)}") }
    var term by remember { mutableStateOf(if (settings.bantime < 0) "-1" else "${maxOf(1, settings.bantime / 60)}") }
    var ignore by remember { mutableStateOf(settings.ignore.joinToString(" ")) }
    var working by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    val scope = rememberCoroutineScope()
    val t = tries.toIntOrNull()?.takeIf { it > 0 }
    val w = window.toIntOrNull()?.takeIf { it > 0 }
    val b = term.toIntOrNull()?.takeIf { it > 0 || it == -1 }
    SheetFrame(L("srv.sec.f2b.settings.title"), close, large = true, footer = {
        ShortButton(L("common.cancel"), onClick = close)
        ShortButton(L("common.save"), primary = true, busy = working, enabled = t != null && w != null && b != null) {
            if (t == null || w == null || b == null) return@ShortButton
            val next = settings.copy(maxretry = t, findtime = w * 60, bantime = if (b == -1) -1 else b * 60, ignore = words(ignore))
            working = true
            scope.launch {
                error = save(next)
                working = false
                if (error == null) close()
            }
        }
    }) {
        Field(L("srv.sec.f2b.tries"), tries, { tries = it }, mono = true, number = true)
        Field(L("srv.sec.f2b.window"), window, { window = it }, mono = true, number = true)
        Field(L("srv.sec.f2b.term"), term, { term = it }, mono = true)
        Field(L("srv.sec.f2b.ignore"), ignore, { ignore = it }, mono = true, lines = 2)
        if (selfIp.isNotEmpty()) PageNote(L("srv.sec.f2b.selfNote", selfIp))
        InlineError(error)
    }
}
