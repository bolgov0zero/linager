package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import app.linager.android.core.*

// Several servers on one phone: the name of the open server over the title of a screen, the popover that switches, and the page of the
// Settings that keeps them (ios/App/Screens/ServersPage.swift, docs/design/mobile-servers).

/** What the person is told after the change. */
fun ServerNotice.words(): String = when (this) {
    is ServerNotice.Opened -> L("srv.opened", name)
    is ServerNotice.Exists -> L("srv.exists", name)
    is ServerNotice.Forgotten -> if (opened != null) L("srv.forgottenOpened", name, opened) else L("srv.forgotten", name)
    is ServerNotice.SignedOut -> L("srv.signedOut", name)
}

/** The small line over the title of a screen: the open server, and a chevron. A tap opens the popover of the servers. */
@Composable
fun ServerEyebrow(state: ShellState) {
    val model = state.model
    val open = model.servers.firstOrNull { it.isCurrent } ?: return
    val popups = remember { Popups() }
    // amber when this server does not answer or another one asks for the sign-in
    val attention = model.offline || model.servers.any { !it.isCurrent && it.needsLogin }
    Row(
        Modifier.height(22.dp).press { showServerSwitcher(state, popups) },
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Box(Modifier.size(7.dp).background(if (attention) theme.warn else theme.ok, CircleShape))
        Txt(open.title.uppercase(), 11f, theme.fg2, weight = androidx.compose.ui.text.font.FontWeight.Medium, tracking = 1f, lines = 1)
        Icon("down", 12, theme.mute)
    }
    popups.Layer()
}

/**
 * The popover "Servers": every server of the phone (the open one has a check, one without a session says so), and the ways to add one or
 * to manage them.
 */
fun showServerSwitcher(state: ShellState, popups: Popups) {
    val model = state.model
    val items = model.servers.map { s ->
        MenuItem("server", s.title, s.address, checked = s.isCurrent, badge = if (s.needsLogin) L("srv.needsLogin") else null) { model.switchServer(s.id) }
    } + listOf(
        MenuItem("plus", L("srv.add"), gap = true) { model.beginAddingServer() },
        MenuItem("sliders", L("srv.manage")) { state.change { state.settingsPage = SettingsPage.SERVERS; state.section = Section.SETTINGS; state.pageId = null } },
    )
    popups.menu(items, PopAnchor.TOP_CENTER, width = 318.dp)
}

/** The menu of one server of the list: open it, sign out of it, forget it. */
fun showServerMenu(s: ServerEntry, model: AppModel, popups: Popups) {
    val items = buildList {
        if (!s.isCurrent) add(MenuItem("right", L("srv.openIt")) { model.switchServer(s.id) })
        if (!s.needsLogin) add(MenuItem("out", L("srv.signoutRow")) { model.signOutServer(s.id) })
        add(MenuItem("alert", L("acc.forget"), destructive = true, gap = true) { askToForget(s, model, popups) })
    }
    popups.menu(items, PopAnchor.CENTER, title = s.title, width = 300.dp)
}

/** "Forget the server?": what is erased, and where the application goes when it was the open one. */
fun askToForget(s: ServerEntry, model: AppModel, popups: Popups) {
    var text = L("acc.forget.text")
    if (model.servers.size == 1) text += " " + L("srv.forgetLast") else if (s.isCurrent) text += " " + L("srv.forgetOpen")
    popups.ask(L("srv.forgetTitle", s.title), text, L("acc.forget")) { model.forgetServer(s.id) }
}

/** The page "Servers" of the Settings: the servers of the phone, a way to add one. A tap on a server opens its menu. */
@Composable
fun ServersPage(state: ShellState) {
    val model = state.model
    val popups = remember { Popups() }
    Column {
        Caption(L("srv.title"), Modifier.padding(start = 20.dp, end = 20.dp, top = 24.dp, bottom = 6.dp))
        model.servers.forEach { s ->
            Row(
                Modifier.fillMaxWidth().press { showServerMenu(s, model, popups) }.padding(horizontal = 20.dp, vertical = 10.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                LevelDot(if (s.needsLogin) Level.WARN else if (s.isCurrent && model.offline) Level.OFF else Level.OK)
                Column(Modifier.weight(1f)) {
                    Txt(s.title, 15.5f, theme.fg, lines = 1)
                    Txt(s.address, 12.5f, theme.mute, mono = true, lines = 1)
                }
                if (s.needsLogin) TextBadge(L("srv.needsLogin"), BadgeTone.WARN) else if (s.isCurrent) Icon("check", 20, theme.accentT)
            }
        }
        Row(
            Modifier.fillMaxWidth().press { model.beginAddingServer() }.padding(horizontal = 20.dp, vertical = 13.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Icon("plus", 20, theme.accentT)
            Txt(L("srv.add"), 15.5f, theme.accentT)
        }
        Txt(L("srv.listHint"), 12.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 10.dp))
    }
    popups.Layer()
}
