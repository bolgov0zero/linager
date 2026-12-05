package app.linager.android.ui

import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import app.linager.android.core.*

// The settings of Windows: Remote Desktop, Ctrl+Alt+Del for the Assistant, the sessions (ios/App/Server/WinManageSection.swift).

private data class WinSettings(val rdp: DesktopState?, val assist: AssistSessions?)

@Composable
fun WinManagePage(ui: ServerUi) {
    val context = LocalContext.current
    var sheet by remember { mutableStateOf<Int?>(null) }
    var working by remember { mutableStateOf<String?>(null) }
    val card = ui.card
    val session = ui.model.session
    val modules = ui.state.detail?.takeIf { it.id == ui.id }?.modules.orEmpty()
    val hasDesktop = session?.can("desktop") == true && "desktop" in modules
    val canLogoff = card.online && session?.can("users") == true && (modules.isEmpty() || "users" in modules)
    val load = loading(15, hasDesktop) {
        var first: LinagerError? = null
        val rdp = if (hasDesktop) try {
            ui.get<DesktopState>("desktop/state")
        } catch (e: LinagerError) {
            first = e
            null
        } else null
        val assist = try {
            ui.get<AssistSessions>("assistant/sessions")
        } catch (e: LinagerError) {
            first = e
            null
        }
        val failure = first
        if (failure != null && rdp == null && assist == null) throw failure
        WinSettings(rdp, assist)
    }
    val assist = load.data?.assist
    val sessions = assist?.sessions.orEmpty()
    ui.selection.keep(sessions.map { "${it.id}" })

    fun act(key: String, done: String, tail: String, body: String) {
        working = key
        ui.run(failed = { working = null; ui.say(errorText(it)) }) {
            ui.act("POST", tail, body, 120)
            ui.say(done)
            load.reload()
            working = null
        }
    }
    fun askDesktop(on: Boolean) {
        ui.selection.end()
        ui.popups.ask(L(if (on) "srv.mng.rdp.off.ask" else "srv.mng.rdp.on.ask"), L(if (on) "srv.mng.rdp.off.text" else "srv.mng.rdp.on.text"), L(if (on) "srv.mng.turnOff" else "srv.mng.turnOn"), destructive = on) {
            act("rdp", L(if (on) "srv.mng.rdp.disabled" else "srv.mng.rdp.enabled"), if (on) "desktop/disable" else "desktop/enable", json(Confirmed()))
        }
    }
    fun askSas(on: Boolean) {
        ui.selection.end()
        ui.popups.ask(L(if (on) "srv.mng.sas.deny.ask" else "srv.mng.sas.allow.ask"), L("srv.mng.sas.text"), L(if (on) "srv.mng.sas.deny" else "srv.mng.sas.allow"), destructive = on) {
            act("sas", L(if (on) "srv.mng.sas.denied" else "srv.mng.sas.allowed"), "assistant/sas", json(SasRequest(!on)))
        }
    }
    fun askLogoff(s: WinSession) {
        ui.popups.ask(L("srv.usr.end.ask", s.user.ifEmpty { "#${s.id}" }), L("srv.winses.endText"), L("srv.usr.end")) {
            act("end", L("srv.usr.end.done"), "win/users/logoff", json(SessionNumber(s.id)))
        }
    }
    fun canAssist(s: WinSession) = s.screen && session?.can("assistant") == true && card.online
    val appScope = LocalAppScope.current
    fun assist(s: WinSession) = ui.state.openAssistant(card, context, appScope, if (s.type == "console") "console" else "${s.id}")

    @Composable
    fun Toggle(key: String, on: Boolean, flip: () -> Unit) {
        Box(Modifier.size(52.dp, 36.dp).press(Capsule, enabled = card.online && working == null, onClick = flip), contentAlignment = Alignment.Center) {
            if (working == key) Txt("…", 20f, theme.mute) else PillSwitch(on)
        }
    }

    Box(Modifier.fillMaxSize()) {
        SectionScroll(load) {
            val rdp = load.data!!.rdp
            if (rdp != null) {
                val sub = if (!rdp.supported) L("srv.mng.rdp.unavailable", rdp.edition.ifEmpty { "Windows" })
                else if (rdp.enabled) L("srv.mng.rdp.on", rdp.port) else L("srv.mng.rdp.off")
                InfoCard("monitor", L("srv.mng.rdp"), sub, trailing = if (rdp.supported) ({ Toggle("rdp", rdp.enabled) { askDesktop(rdp.enabled) } }) else null)
            }
            assist?.sas?.let { sas ->
                InfoCard("kbd", "Ctrl+Alt+Del", L(if (sas.enabled) "srv.mng.sas.on" else "srv.mng.sas.off"), trailing = { Toggle("sas", sas.enabled) { askSas(sas.enabled) } })
            }
            if (assist != null) {
                BlockTitle(L("srv.mng.sessions"))
                if (sessions.isEmpty()) Txt(L("srv.mng.noSessions"), 14.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
                sessions.forEach { s ->
                    key(s.id) {
                        SwipeRow("${s.id}", ui.selection) {
                            ManageRecord(
                                s.user.ifEmpty { L("srv.mng.noUser") }, winSessionText(s), onClick = { sheet = s.id },
                                lead = { StateDot(if (s.state.lowercase() == "active") theme.ok else theme.off) },
                            ) { if (s.screen) Icon("buoy", 20, theme.accentT) }
                        }
                    }
                }
            }
        }
        val picked = sessions.firstOrNull { "${it.id}" == ui.selection.ids.firstOrNull() }
        val actions = buildList {
            if (picked != null && canAssist(picked)) add(PanelAction("buoy", L("srv.mng.assist")) { ui.selection.end(); assist(picked) })
            if (picked != null && canLogoff) add(PanelAction("x", L("srv.mng.end"), true) { ui.selection.end(); askLogoff(picked) })
            add(
                PanelAction("copy", L("ctx.copyName")) {
                    copyText(context, picked?.user.orEmpty())
                    ui.selection.end()
                    ui.say(L("common.copied"))
                },
            )
        }
        ActionPanel(ui.selection, ui.popups, actions, lift = dockLift(ui))
    }

    val close = { sheet = null }
    val open = sessions.firstOrNull { it.id == sheet }
    if (open != null) {
        SheetFrame(open.user.ifEmpty { L("srv.mng.noUser") }, close, footer = { ShortButton(L("common.close"), onClick = close) }) {
            SheetFact(L("srv.mng.f.session"), winSessionText(open))
            SheetFact("ID", "${open.id}", mono = true)
            if (!open.screen) NoteBlock(L("srv.mng.noScreen"))
            if (canAssist(open)) ActionRow("buoy", L("srv.mng.assist"), L("srv.mng.assist.sub")) { close(); assist(open) }
            if (canLogoff) ActionRow("x", L("srv.mng.end"), L("srv.winses.endText"), danger = true) { close(); askLogoff(open) }
        }
    }
}
