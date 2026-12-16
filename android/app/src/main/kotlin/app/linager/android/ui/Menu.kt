package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.layout
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlin.math.roundToInt

/**
 * The menu under the main block (ios/App/Shell/ShellMenu.swift): on the console and on the servers the tree of the folders, the way of connecting
 * or the filter; in the Settings their pages; on a page of a server its sections. At the bottom the part of the application, the theme and the language.
 */
@Composable
fun ShellMenu(state: ShellState) {
    val card = state.page
    Box(Modifier.fillMaxSize()) {
        if (state.section == Section.SETTINGS) {
            SettingsMenu(state)
        } else {
            Column(
                Modifier.fillMaxSize().statusBarsPadding().navigationBarsPadding().padding(start = 16.dp, end = 16.dp, top = 10.dp, bottom = 10.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                Column(Modifier.weight(1f)) {
                    if (state.section == Section.CONSOLE && state.shownMode == ConsoleMode.FAVORITES) FavoritesCount(state) else Tree(state)
                }
                if (state.section == Section.CONSOLE) Modes(state) else Filters(state)
                SectionPicker(state)
                Tools(state)
            }
        }
        if (card != null) {
            // its left edge is the edge of the main block; one more swipe sends it on to the left
            Box(
                Modifier.fillMaxSize().layout { measurable, constraints ->
                    val placeable = measurable.measure(constraints)
                    layout(placeable.width, placeable.height) { placeable.place(IntOffset((-state.serverSlide * placeable.width).roundToInt(), 0)) }
                }.background(theme.menu),
            ) { ServerMenu(state, card) }
        }
    }
}

@Composable
private fun Cell(on: Boolean, modifier: Modifier, onClick: () -> Unit, content: @Composable ColumnScope.() -> Unit) {
    Column(
        modifier.background(if (on) theme.accentSoft else Color.Transparent, rounded(14)).press(rounded(14), onClick = onClick),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center, content = content,
    )
}

@Composable
private fun Modes(state: ShellState) {
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Caption("${L("menu.mode")} · ${L(state.shownMode.key)}", Modifier.padding(horizontal = 2.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            state.modes.forEach { m ->
                val on = m == state.shownMode
                Box(Modifier.weight(1f)) {
                    Cell(on, Modifier.fillMaxWidth().height(46.dp), { state.change { state.mode = m } }) { Icon(m.icon, 22, if (on) theme.accentT else theme.fg2) }
                    if (m == ConsoleMode.ASSISTANT && state.model.quickSupport.isNotEmpty()) QsMark(Modifier.align(Alignment.TopEnd).padding(3.dp))
                }
            }
        }
    }
}

@Composable
private fun Filters(state: ShellState) {
    val totals = summarize(state.cards)
    val cells = listOf(
        Triple(DashboardFilter.ALL, "menu.all", totals.total),
        Triple(DashboardFilter.PROBLEMS, "menu.problems", totals.problems),
        Triple(DashboardFilter.OFFLINE, "menu.offline", totals.offline),
    )
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Caption(L("menu.show"), Modifier.padding(horizontal = 2.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            cells.forEach { (filter, key, n) ->
                val on = state.filter == filter
                val color = if (on) theme.accentT else theme.fg2
                Cell(on, Modifier.weight(1f).height(54.dp), { state.change { state.filter = filter } }) {
                    Txt("$n", 18f, if (filter != DashboardFilter.ALL && n > 0) theme.critT else color, weight = FontWeight.Medium, lines = 1)
                    Txt(L(key), 11f, color, lines = 1)
                }
            }
        }
    }
}

@Composable
private fun Tree(state: ShellState) {
    val folderOfRecords: List<Long?> =
        if (state.section == Section.CONSOLE) consoleRecords(state, state.shownMode, "").map { it.folder } else serverRecords(state, "").map { it.folderId }
    Column(Modifier.fillMaxSize(), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Caption(L("menu.folders"), Modifier.padding(horizontal = 2.dp))
        Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Node(state, null, L("menu.all"), "layers", 0, folderOfRecords.size, false)
            val known = state.folders.map { it.id }.toSet()
            state.folders.filter { (it.parentId == null || it.parentId !in known) && shows(state, it, folderOfRecords) }.forEach { Branch(state, it, 0, folderOfRecords) }
        }
    }
}

@Composable
private fun Branch(state: ShellState, folder: Folder, depth: Int, records: List<Long?>) {
    val kids = state.folders.filter { it.parentId == folder.id && it.id != folder.id && shows(state, it, records) }
    val inside = subtree(state.folders, folder.id)
    Node(state, folder.id, folder.name, "folder", depth, records.count { it in inside }, kids.isNotEmpty())
    if (folder.id in state.expanded && depth < 8) kids.forEach { Branch(state, it, depth + 1, records) }
}

/**
 * Someone who does not manage the folders sees only the ones with something in this list: an operator may know a folder for a web
 * resource alone, which says nothing among the devices.
 */
private fun shows(state: ShellState, folder: Folder, records: List<Long?>): Boolean {
    if (state.isAdmin) return true
    val inside = subtree(state.folders, folder.id)
    return records.any { it in inside }
}

@Composable
private fun Node(state: ShellState, id: Long?, name: String, icon: String, depth: Int, count: Int, hasKids: Boolean) {
    val on = state.folder == id
    Row(
        Modifier.fillMaxWidth().height(38.dp).background(if (on) theme.accentSoft else Color.Transparent, rounded(13))
            .press(rounded(13)) { state.change { state.folder = id } }.padding(start = (4 + depth * 18).dp, end = 10.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        if (hasKids && id != null) {
            val open = id in state.expanded
            Box(
                Modifier.size(22.dp, 34.dp).press { state.expanded = if (open) state.expanded - id else state.expanded + id },
                contentAlignment = Alignment.Center,
            ) { Icon("right", 14, theme.mute, Modifier.rotate(if (open) 90f else 0f)) }
        } else {
            Spacer(Modifier.width(22.dp))
        }
        Icon(icon, 17, if (on) theme.accentT else theme.fg2)
        Txt(name, 15f, if (on) theme.accentT else theme.fg, Modifier.weight(1f), weight = if (on) FontWeight.Medium else FontWeight.Normal, lines = 1)
        Txt("$count", 12.5f, theme.mute, lines = 1)
    }
}

/** How many of each kind the favorites of the console hold, in the place of the tree of the folders. */
@Composable
private fun FavoritesCount(state: ShellState) {
    val records = consoleRecords(state, ConsoleMode.FAVORITES, "")
    val lines = state.modes.filter { it != ConsoleMode.FAVORITES }.map { m ->
        m to if (m == ConsoleMode.WEB) records.count { it.web != null } else records.count { it.kind == m.kind }
    }
    val online = records.count { it.card?.online ?: it.web?.online ?: false }
    val most = maxOf(1, lines.maxOf { it.second })
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
        Caption(L("menu.favorites"), Modifier.padding(horizontal = 2.dp))
        Row(Modifier.padding(start = 4.dp, top = 6.dp, bottom = 8.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Txt("${records.size}", 34f, theme.fg, Modifier.alignByBaseline(), weight = FontWeight.Bold)
            Txt(L("menu.favorites.records"), 13f, theme.mute, Modifier.alignByBaseline())
        }
        lines.forEach { (mode, count) ->
            Row(Modifier.padding(horizontal = 4.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Icon(mode.icon, 18, theme.accentT)
                Column(verticalArrangement = Arrangement.spacedBy(5.dp)) {
                    Row {
                        Txt(L(mode.key), 15f, theme.fg, Modifier.weight(1f), lines = 1)
                        Txt("$count", 13f, theme.mute, lines = 1)
                    }
                    Box(Modifier.fillMaxWidth().height(4.dp).background(theme.chip, Capsule)) {
                        Box(Modifier.fillMaxWidth(count.toFloat() / most).fillMaxHeight().background(theme.accent, Capsule))
                    }
                }
            }
        }
        Row(Modifier.padding(top = 10.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Count(online, L("menu.favorites.online"), theme.okT, Modifier.weight(1f))
            Count(records.size - online, L("menu.favorites.offline"), if (records.size > online) theme.critT else theme.fg, Modifier.weight(1f))
        }
    }
}

@Composable
private fun Count(n: Int, title: String, color: Color, modifier: Modifier) {
    Column(modifier.background(theme.chip, rounded(14)).padding(vertical = 9.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        Txt("$n", 17f, color, weight = FontWeight.Medium)
        Txt(title, 11f, theme.fg2)
    }
}

@Composable
private fun SectionPicker(state: ShellState) {
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Caption(L("menu.section"), Modifier.padding(horizontal = 2.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            state.sections.forEach { s ->
                val on = state.pageId == null && state.section == s
                val color = if (on) theme.accentT else theme.fg2
                Box(Modifier.weight(1f)) {
                    Cell(on, Modifier.fillMaxWidth().height(54.dp), { state.go(s) }) {
                        Icon(s.icon, 20, color)
                        Spacer(Modifier.height(5.dp))
                        Txt(L(s.key), 11f, color, lines = 1)
                    }
                    if (s == Section.CONSOLE && !on && state.model.quickSupport.isNotEmpty()) QsMark(Modifier.align(Alignment.TopEnd).padding(3.dp))
                }
            }
        }
    }
}

/** Two buttons at the bottom of the menu: the theme and the language. */
@Composable
private fun Tools(state: ShellState, modifier: Modifier = Modifier) {
    val dark = theme.dark
    Row(modifier.padding(top = 12.dp), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        Tool(if (dark) "moon" else "sun", L(if (dark) "theme.dark" else "theme.light"), Modifier.weight(1f)) {
            state.themeChoice = if (dark) ThemeChoice.LIGHT else ThemeChoice.DARK
        }
        Tool("lang", Strings.language.uppercase(), Modifier.weight(1f)) {
            state.language = if (Strings.ru) LanguageChoice.EN else LanguageChoice.RU
        }
    }
}

@Composable
private fun Tool(icon: String, title: String, modifier: Modifier, onClick: () -> Unit) {
    Row(
        modifier.height(44.dp).background(theme.chip, rounded(16)).press(rounded(16), onClick = onClick),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally),
    ) {
        Icon(icon, 18, theme.fg2)
        Txt(title, 13f, theme.fg2, lines = 1)
    }
}

// the menus with a rail: the icons stay at the left, the rest comes with the whole menu

private val RAIL_COLUMN = 46.dp

@Composable
private fun RailColumn(state: ShellState, head: @Composable () -> Unit, rows: @Composable ColumnScope.() -> Unit, foot: @Composable (Modifier) -> Unit) {
    val whole = LocalReveal.current.whole
    Column(
        Modifier.fillMaxSize().statusBarsPadding().navigationBarsPadding().padding(horizontal = 8.dp, vertical = 10.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Box(Modifier.padding(top = 4.dp)) { head() }
        Column(Modifier.weight(1f).verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(1.dp), content = rows)
        // two buttons side by side have no place in the rail
        if (whole > 0.9f) foot(Modifier.padding(horizontal = 8.dp).alpha(whole))
    }
}

@Composable
private fun RailGroup(title: String) {
    val whole = LocalReveal.current.whole
    Box(Modifier.padding(top = 10.dp, bottom = 4.dp).height(14.dp), contentAlignment = Alignment.CenterStart) {
        Caption(title, Modifier.padding(horizontal = 10.dp).alpha(whole))
        Box(Modifier.padding(start = 11.dp).size(24.dp, 1.5.dp).alpha(1 - whole).background(theme.line, Capsule))
    }
}

@Composable
private fun RailRow(icon: String, title: String, on: Boolean, badge: Chip? = null, dot: Boolean = false, onClick: () -> Unit) {
    val whole = LocalReveal.current.whole
    Box(Modifier.fillMaxWidth().height(46.dp).press(rounded(15), onClick = onClick), contentAlignment = Alignment.CenterStart) {
        if (on) {
            // a square around the icon in the rail, the whole line in the whole menu
            Box((if (whole > 0.05f) Modifier.fillMaxWidth(maxOf(0.25f, whole)) else Modifier.width(44.dp)).fillMaxHeight().background(theme.accentSoft, rounded(15)))
        }
        Row(Modifier.padding(horizontal = 13.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
            Box {
                Icon(icon, 20, theme.accentT)
                // something waits there, or the row has a number (it comes with the whole menu): it is seen in the rail too
                if (dot || badge != null) {
                    val color = when (badge?.tone) {
                        ChipTone.CRIT -> theme.crit
                        ChipTone.WARN -> theme.warn
                        ChipTone.INFO -> theme.accent
                        else -> theme.crit
                    }
                    Box(Modifier.align(Alignment.TopEnd).offset(3.dp, (-2).dp).size(7.dp).alpha(if (dot) 1f else 1f - whole).background(color, CircleShape))
                }
            }
            Txt(title, 16.5f, if (on) theme.accentT else theme.fg, Modifier.weight(1f).alpha(whole), weight = if (on) FontWeight.Medium else FontWeight.Normal, lines = 1)
            if (badge != null && whole > 0.05f) Box(Modifier.alpha(whole)) { StateChip(badge) }
        }
    }
}

@Composable
private fun SettingsMenu(state: ShellState) {
    val whole = LocalReveal.current.whole
    RailColumn(
        state,
        head = {
            Row(verticalAlignment = Alignment.CenterVertically) {
                val offline = state.model.offline
                Box(Modifier.width(RAIL_COLUMN), contentAlignment = Alignment.Center) { Box(Modifier.size(9.dp).background(if (offline) theme.warn else theme.ok, CircleShape)) }
                Row(Modifier.alpha(whole), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    Txt("Linager", 19f, theme.fg, weight = FontWeight.Bold, lines = 1)
                    TextBadge(L(if (offline) "st.off" else "settings.connected"), if (offline) BadgeTone.WARN else BadgeTone.OK)
                }
            }
        },
        rows = {
            val page = state.settingsPage
            RailGroup(L("menu.settings.app"))
            RailRow("sliders", L("menu.settings.main"), page == null || page == SettingsPage.ABOUT || page == SettingsPage.KEYS) {
                state.change { state.settingsPage = null }
            }
            RailRow(SettingsPage.PROFILE.icon, L(SettingsPage.PROFILE.key), page == SettingsPage.PROFILE) { state.change { state.settingsPage = SettingsPage.PROFILE } }
            RailRow(SettingsPage.SERVERS.icon, L(SettingsPage.SERVERS.key), page == SettingsPage.SERVERS) { state.change { state.settingsPage = SettingsPage.SERVERS } }
            RailRow(SettingsPage.KEYBOARD.icon, L(SettingsPage.KEYBOARD.key), page == SettingsPage.KEYBOARD) { state.change { state.settingsPage = SettingsPage.KEYBOARD } }
            RailRow(SettingsPage.ASSISTANT.icon, L(SettingsPage.ASSISTANT.key), page == SettingsPage.ASSISTANT) { state.change { state.settingsPage = SettingsPage.ASSISTANT } }
            RailRow(SettingsPage.DDNS.icon, L(SettingsPage.DDNS.key), page == SettingsPage.DDNS) { state.change { state.settingsPage = SettingsPage.DDNS } }
            if (state.isAdmin) {
                RailGroup(L("menu.settings.server"))
                listOf(SettingsPage.USERS, SettingsPage.SNIPPETS, SettingsPage.ACCESS, SettingsPage.DEVICES, SettingsPage.WARNINGS, SettingsPage.HEALTH, SettingsPage.UPDATES, SettingsPage.JOURNAL).forEach { p ->
                    val waits = when (p) {
                        SettingsPage.ACCESS -> state.admin.access.dirty
                        SettingsPage.WARNINGS -> state.admin.warnings.dirty
                        SettingsPage.DEVICES -> state.admin.devices.waiting > 0
                        SettingsPage.UPDATES -> state.admin.updates.needsLook
                        SettingsPage.HEALTH -> state.admin.health.needsLook
                        else -> false
                    }
                    RailRow(p.icon, L(p.key), page == p, dot = waits) { state.change { state.settingsPage = p } }
                }
            }
        },
        foot = { modifier ->
            Column(modifier, verticalArrangement = Arrangement.spacedBy(12.dp)) {
                SectionPicker(state)
                Tools(state)
            }
        },
    )
}

private val groups = listOf(
    "srv.group.general" to listOf(ServerSection.OVERVIEW, ServerSection.METRICS),
    "srv.group.system" to listOf(ServerSection.SERVICES, ServerSection.PROCESSES, ServerSection.LOGS, ServerSection.UPDATES),
    "srv.group.fs" to listOf(ServerSection.FILES, ServerSection.DISK),
    "srv.group.net" to listOf(ServerSection.NETWORK, ServerSection.MANAGE, ServerSection.FIREWALL, ServerSection.SECURITY, ServerSection.USERS),
    "srv.group.apps" to listOf(ServerSection.DOCKER, ServerSection.VIRT),
)

@Composable
private fun ServerMenu(state: ShellState, card: ServerCard) {
    val whole = LocalReveal.current.whole
    val windows = isWindows(card.os)
    RailColumn(
        state,
        head = {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(Modifier.width(RAIL_COLUMN), contentAlignment = Alignment.Center) { LevelDot(levelOf(card)) }
                Row(Modifier.alpha(whole), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(9.dp)) {
                    Txt(card.name, 19f, theme.fg, weight = FontWeight.Bold, lines = 1)
                    CardMarks(card)
                    Txt(shortOs(card.os), 13f, theme.mute, lines = 1)
                }
            }
        },
        rows = {
            // the menu stays open and shows the menu of the list
            RailRow("left", L("srv.backToList"), false) {
                state.pageId = null
                state.menuCompact = false
            }
            groups.forEach { (title, sections) ->
                val shown = sections.filter { it in state.sections(card) }
                if (shown.isNotEmpty()) {
                    RailGroup(L(title))
                    shown.forEach { s ->
                        val sample = card.sample
                        val security = state.detail?.sample?.securityUpdates ?: sample?.securityUpdates ?: 0
                        val badge = when {
                            s == ServerSection.UPDATES && sample != null && sample.updates > 0 ->
                                Chip(ChipId.UPDATES, sample.updates, if (security > 0) ChipTone.CRIT else ChipTone.INFO)
                            s == ServerSection.DOCKER && sample != null && sample.imageUpdates > 0 -> Chip(ChipId.IMAGES, sample.imageUpdates, ChipTone.WARN)
                            else -> null
                        }
                        RailRow(s.icon, L(s.key), state.pageSection == s, badge) { state.change { state.pageSection = s } }
                    }
                }
            }
        },
        foot = { modifier -> Tools(state, modifier) },
    )
}
