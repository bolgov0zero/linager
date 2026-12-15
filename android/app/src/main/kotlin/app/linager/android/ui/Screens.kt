package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.ui.draw.alpha
import androidx.compose.runtime.getValue
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.foundation.border
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.RepeatMode
import androidx.compose.runtime.key
import androidx.compose.runtime.remember
import kotlinx.coroutines.launch
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*

/** The head of a screen: the icon and the name with a note, what the screen offers, and the button of the menu. */
@Composable
fun ScreenHeader(
    state: ShellState, icon: String?, title: @Composable () -> Unit,
    /** The name of the open server stands over the title when the phone has several servers (a page of a device does not name it). */
    showsServer: Boolean = true,
    trailing: @Composable () -> Unit = {},
) {
    val eyebrow = showsServer && state.model.servers.size > 1
    Column(Modifier.fillMaxWidth().statusBarsPadding()) {
        if (eyebrow) Box(Modifier.padding(start = 20.dp, top = 6.dp)) { ServerEyebrow(state) }
        HeaderRow(state, icon, title, trailing, top = if (eyebrow) 2.dp else 6.dp)
    }
}

@Composable
private fun HeaderRow(state: ShellState, icon: String?, title: @Composable () -> Unit, trailing: @Composable () -> Unit, top: androidx.compose.ui.unit.Dp) {
    Row(
        Modifier.fillMaxWidth().padding(start = 18.dp, end = 8.dp, top = top, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        if (icon != null) Icon(icon, 26, theme.accent)
        Box(Modifier.weight(1f)) { title() }
        trailing()
        val quick = state.model.quickSupport.isNotEmpty()
        // a frame that breathes while a computer of Quick Support waits to be noticed
        val seen = !state.model.quickSupportUnseen || (state.section == Section.CONSOLE && state.pageId == null && (state.shownMode == ConsoleMode.ASSISTANT || state.shownMode == ConsoleMode.FAVORITES))
        Box(Modifier.size(44.dp).press(CircleShape) { state.openMenu() }, contentAlignment = Alignment.Center) {
            if (quick && !seen) {
                val glow by rememberInfiniteTransition(label = "qs").animateFloat(0.1f, 1f, infiniteRepeatable(tween(1000), RepeatMode.Reverse), label = "glow")
                Box(Modifier.fillMaxSize().alpha(glow).background(theme.warn.copy(alpha = 0.16f), CircleShape).border(1.dp, theme.warn, CircleShape))
            }
            Icon("menu", 22, theme.fg2)
            if (quick) {
                QsMark(Modifier.align(Alignment.TopEnd).padding(top = 4.dp, end = 2.dp))
            } else if (summarize(state.cards).problems > 0) {
                Box(
                    Modifier.align(Alignment.TopEnd).padding(top = 7.dp, end = 7.dp).size(12.dp).background(theme.bg, CircleShape).padding(2.dp)
                        .background(theme.crit, CircleShape),
                )
            }
        }
    }
}

@Composable
fun ScreenTitle(text: String, note: String = "") {
    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
        Txt(text, 30f, theme.fg, Modifier.alignByBaseline(), weight = FontWeight.Bold, tracking = -0.6f, lines = 1)
        if (note.isNotEmpty()) Txt(note, 14f, theme.mute, Modifier.alignByBaseline().weight(1f, fill = false), lines = 1)
    }
}

@Composable
private fun SearchButton(state: ShellState) {
    IconButton("search", on = state.searching) {
        state.searching = !state.searching
        if (!state.searching) state.query = ""
    }
}

@Composable
private fun GroupHead(name: String, count: Int, depth: Int, open: Boolean, toggle: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().press(onClick = toggle)
            .padding(start = (20 + depth * 16).dp, end = 20.dp, top = if (depth == 0) 20.dp else 12.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        if (depth > 0) Icon("folder", 14, theme.mute)
        Txt(
            name, if (depth == 0) 17f else 14.5f, if (depth == 0) theme.fg else theme.fg2,
            weight = if (depth == 0) FontWeight.Bold else FontWeight.Medium, lines = 1,
        )
        Txt("$count", 13f, theme.mute, lines = 1)
        Spacer(Modifier.weight(1f))
        Icon("down", 16, theme.mute, Modifier.rotate(if (open) 0f else -90f))
    }
}

/** The tile a record stands on: it moves in with its folder. */
@Composable
private fun Tile(id: String, depth: Int, selection: Selection, onClick: () -> Unit, content: @Composable () -> Unit) {
    // a swipe to the left picks the record: the panel of what can be done with it comes at the bottom
    SwipeRow(id, selection, Modifier.padding(start = (12 + depth * 16).dp, end = 12.dp, bottom = 4.dp)) {
        Box(Modifier.fillMaxWidth().background(if (id in selection) theme.sel else theme.tile, rounded(14)).press(rounded(14), onClick = onClick)) { content() }
    }
}

private fun matches(query: String, vararg texts: String): Boolean {
    val q = query.trim()
    return q.isEmpty() || texts.any { it.contains(q, ignoreCase = true) }
}

/** A record of the console: a server (with the way it is opened when it comes from the favorites), or a web resource. */
data class Record(val card: ServerCard? = null, val web: WebResource? = null, val kind: ConnectKind? = null) {
    val folder get() = card?.folderId ?: web?.folderId
    val id get() = if (card != null) "${card.id}:${kind?.mode.orEmpty()}" else "web:${web?.id}"
}

/** What the console lists, before the folder is chosen: the same for the screen and for the menu, whose tree counts these records. */
fun consoleRecords(state: ShellState, mode: ConsoleMode, query: String): List<Record> {
    val folders = state.folders.associate { it.id to it.name }
    val resources = state.model.webResources
    fun hit(c: ServerCard) = matches(query, c.name, c.hostname, c.address, c.os, folders[c.folderId].orEmpty())
    fun hit(w: WebResource) = matches(query, w.name, w.address, w.serverName, folders[w.folderId].orEmpty())
    return when (mode) {
        ConsoleMode.FAVORITES ->
            state.model.favorites.mapNotNull { f ->
                val kind = f.kind ?: return@mapNotNull null
                state.cards.firstOrNull { it.id == f.serverId && kind.offers(it) && hit(it) }?.let { Record(card = it, kind = kind) }
            } + resources.filter { it.favorite && hit(it) }.map { Record(web = it) }
        ConsoleMode.WEB -> resources.filter { hit(it) }.map { Record(web = it) }
        // an operator of Quick Support only has no servers to open this way
        ConsoleMode.ASSISTANT -> if (state.model.session?.can("assistant") == false) emptyList()
        else state.cards.filter { ConnectKind.ASSISTANT.offers(it) && hit(it) }.map { Record(card = it) }
        else -> state.cards.filter { mode.kind!!.offers(it) && hit(it) }.map { Record(card = it) }
    }
}

fun serverRecords(state: ShellState, query: String): List<ServerCard> =
    state.cards.filter { passes(it, state.filter) && matches(query, it.name, it.hostname, it.address) }

/** A list with its pull to refresh, what it says when it has nothing, and the note of a server out of reach. */
@Composable
private fun RecordList(state: ShellState, empty: Boolean, nothing: @Composable ColumnScope.() -> Unit, rows: @Composable ColumnScope.() -> Unit) {
    PullRefresh({ state.model.refresh() }) {
        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).navigationBarsPadding().padding(bottom = if (state.connections.minimized.isEmpty()) 40.dp else 100.dp)) {
            val model = state.model
            if (model.offline && model.cards.isNotEmpty()) OfflineNote(model.updatedAt)
            if (empty) {
                when {
                    model.cards.isEmpty() && model.loading -> Txt("…", 24f, theme.mute, Modifier.fillMaxWidth().padding(top = 60.dp), align = TextAlign.Center)
                    model.cards.isEmpty() && model.offline -> EmptyNote("alert", L("dash.offline.title"), L("dash.offline.empty"))
                    model.cards.isEmpty() -> EmptyNote("computer", L("dash.empty.title"), L("dash.empty.text"))
                    state.searching && state.query.isNotEmpty() -> EmptyNote("search", L("ui.noResults"))
                    else -> nothing()
                }
            }
            rows()
        }
    }
}

@Composable
private fun OfflineNote(since: Long?) {
    Row(
        Modifier.padding(start = 14.dp, end = 14.dp, top = 6.dp).fillMaxWidth().background(theme.warnS, rounded(14)).padding(horizontal = 14.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Icon("alert", 18, theme.warnT)
        val time = since?.let { java.text.DateFormat.getTimeInstance(java.text.DateFormat.SHORT).format(java.util.Date(it)) }
        Txt(if (time != null) L("dash.offline.since", time) else L("dash.offline.retry"), 13.5f, theme.warnT)
    }
}

@Composable
fun ConsoleScreen(state: ShellState) {
    val context = LocalContext.current
    val scope = LocalAppScope.current
    val mode = state.shownMode
    val records = consoleRecords(state, mode, state.query)
    val rows = folderRows(records, { it.folder }, state.folders, state.folder, state.collapsed, L("list.noFolder"))
    val selection = remember(mode) { Selection() }
    val popups = remember { Popups() }
    selection.keep(records.map { it.id })
    // the computers of Quick Support stand on top of the Assistant and of the favorites; they belong to no folder
    val listsQuick = mode == ConsoleMode.ASSISTANT || mode == ConsoleMode.FAVORITES
    val quick = if (listsQuick && state.folder == null) state.model.quickSupport.filter { it.matches(state.query) } else emptyList()
    // the mark blinks until a list with these computers has been on the screen
    val ids = if (listsQuick && state.pageId == null) quick.map { it.id } else emptyList()
    LaunchedEffect(ids) { if (ids.isNotEmpty()) state.model.markQuickSupportSeen() }

    fun open(record: Record) {
        val card = record.card
        val kind = record.kind ?: mode.kind
        when {
            card != null && kind == ConnectKind.TERMINAL -> state.openTerminal(card, context, scope)
            card != null && kind == ConnectKind.ASSISTANT -> state.openAssistant(card, context, scope)
            card != null && kind == ConnectKind.RDP -> state.openRdp(card)
            else -> record.web?.let { state.openWeb(it, context, scope) }
        }
    }
    Box(Modifier.fillMaxSize()) {
        Column(Modifier.fillMaxSize()) {
            ScreenHeader(state, "terminal", { ScreenTitle(L("sec.console"), L(mode.key)) }) { SearchButton(state) }
            if (state.searching) SearchBar(state.query, L("console.search"), { state.query = it }) { state.searching = false; state.query = "" }
            RecordList(
                state, rows.isEmpty() && quick.isEmpty(),
                nothing = {
                    when {
                        mode == ConsoleMode.FAVORITES -> EmptyNote("star", L("console.noFavorites"), L("console.noFavorites.text"))
                        mode == ConsoleMode.WEB -> EmptyNote("waypoints", L("console.noWeb"), L("console.noWeb.text"))
                        else -> EmptyNote("folder", L(if (state.folder == null) "console.nothing.kind" else "ui.emptyFolder"))
                    }
                },
            ) {
                if (quick.isNotEmpty()) {
                    val shown = QUICK_GROUP !in state.collapsed
                    GroupHead("Quick Support", quick.size, 0, shown) { state.toggleFolded(QUICK_GROUP) }
                    if (shown) quick.forEach { computer ->
                        key("qs:" + computer.id) {
                            Box(Modifier.padding(start = 12.dp, end = 12.dp, bottom = 4.dp).fillMaxWidth().background(theme.tile, rounded(14)).press(rounded(14)) { state.openAssistant(computer.card, context, scope) }) {
                                QuickSupportRow(computer, mode == ConsoleMode.FAVORITES)
                            }
                        }
                    }
                }
                rows.forEach { row ->
                    when (row) {
                        is FolderRow.Head -> GroupHead(row.name, row.count, row.depth, row.open) { state.toggleFolded(row.id) }
                        is FolderRow.Record -> key(row.item.id) {
                            val card = row.item.card
                            val web = row.item.web
                            Tile(row.item.id, row.depth, selection, { open(row.item) }) {
                                if (card != null) ConsoleServerRow(card, row.item.kind) else if (web != null) WebRow(web, mode == ConsoleMode.FAVORITES, nameOnly = true)
                            }
                        }
                    }
                }
            }
        }
        ConsolePanel(state, mode, records, selection, popups, ::open)
    }
    popups.Layer()
}

/** What can be done with the picked record of the Console: it depends on the way of the list. */
@Composable
private fun BoxScope.ConsolePanel(state: ShellState, mode: ConsoleMode, records: List<Record>, selection: Selection, popups: Popups, open: (Record) -> Unit) {
    val context = LocalContext.current
    val scope = LocalAppScope.current
    fun picked(ids: List<String>) = records.filter { it.id in ids }
    fun finish(text: String? = null) {
        selection.end()
        if (text != null) state.say(text)
    }
    fun mark(done: String?, change: suspend () -> Unit) {
        finish(done)
        scope.launch {
            try {
                change()
            } catch (e: LinagerError) {
                state.say(errorText(e))
            }
        }
    }
    fun copy(title: String) = PanelAction("copy", title) { ids ->
        val text = picked(ids).mapNotNull { it.web?.address ?: it.card?.address }.filter { it.isNotEmpty() }.joinToString("\n")
        copyText(context, text)
        finish(L("common.copied"))
    }
    val page = PanelAction("computer", L("ctx.page"), single = true) { ids ->
        val record = picked(ids).firstOrNull() ?: return@PanelAction
        val id = record.card?.id ?: record.web?.serverId ?: return@PanelAction
        finish()
        state.openPage(id)
    }
    fun opening(icon: String, title: String) = PanelAction(icon, title, single = true) { ids ->
        val record = picked(ids).firstOrNull() ?: return@PanelAction
        finish()
        open(record)
    }
    val lift = if (state.connections.minimized.isEmpty()) 0 else 68
    // without the Devices section there is no page of a device to go to
    val pages = if (state.hasDevices) listOf(page) else emptyList()
    when (mode) {
        ConsoleMode.FAVORITES -> {
            val off = PanelAction("star", L("act.unfavorite")) { ids ->
                val list = picked(ids)
                mark(null) {
                    for (r in list) {
                        if (r.card != null && r.kind != null) state.model.setFavorite(r.card.id, r.kind.mode, false)
                        if (r.web != null) state.model.setWebFavorite(r.web.id, false)
                    }
                }
            }
            ActionPanel(selection, popups, listOf(opening("terminal", L("act.open")), off), pages + copy(L("act.copyAddress")), lift)
        }
        ConsoleMode.WEB -> {
            val favorite = PanelAction("star", L("act.favorite")) { ids ->
                val list = picked(ids).mapNotNull { it.web }
                // all of them are marked: the mark is taken off; otherwise the rest get it
                val on = !list.all { it.favorite }
                mark(L(if (on) "act.favorited" else "act.unfavorited")) { list.filter { it.favorite != on }.forEach { state.model.setWebFavorite(it.id, on) } }
            }
            ActionPanel(selection, popups, listOf(opening("globe", L("act.open")), favorite, copy(L("act.copyLink"))), pages, lift)
        }
        else -> {
            val kind = mode.kind ?: ConnectKind.TERMINAL
            val favorite = PanelAction("star", L("act.favorite")) { ids ->
                val list = picked(ids).mapNotNull { it.card }
                mark(L("act.favorited")) { list.forEach { state.model.setFavorite(it.id, kind.mode, true) } }
            }
            ActionPanel(selection, popups, listOf(opening(kind.icon, L(mode.key)), favorite), pages + copy(L("act.copyAddress")), lift)
        }
    }
}

/** The key of the group of Quick Support among the folded folders: the ids of folders are positive, -1 is the one of "no folder". */
private const val QUICK_GROUP = -2L

/** A computer of Quick Support: the dot (amber while an operator is on it), its name, the tags, who is at it. */
@Composable
private fun QuickSupportRow(computer: QsComputer, wayIcon: Boolean) {
    Row(
        Modifier.fillMaxWidth().heightIn(min = 46.dp).padding(horizontal = 14.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        LevelDot(if (computer.busy.isEmpty()) Level.OK else Level.WARN)
        Txt(computer.name, 16f, theme.fg, weight = FontWeight.Medium, lines = 1)
        if (isAndroid(computer.os)) SystemMark(windows = false, mac = false, android = true)
        if (TagMarks.shown) Row(horizontalArrangement = Arrangement.spacedBy(4.dp), verticalAlignment = Alignment.CenterVertically) {
            computer.tags.take(3).forEach { TagMark(it) }
            if (computer.tags.size > 3) Txt("+${computer.tags.size - 3}", 11f, theme.mute, weight = FontWeight.Medium, lines = 1)
        }
        Txt(computer.busy.ifEmpty { computer.shortUser }, 13f, theme.mute, Modifier.weight(1f), lines = 1, align = TextAlign.End)
        if (wayIcon) Icon("buoy", 18, theme.mute)
    }
}

/** The mark of Quick Support. It stands inside its button, over it. */
@Composable
fun QsMark(modifier: Modifier = Modifier) {
    Box(modifier.height(12.dp).background(theme.warn, Capsule).padding(horizontal = 3.dp), contentAlignment = Alignment.Center) {
        Txt("QS", 8.5f, theme.onAccent, weight = FontWeight.Bold, lines = 1)
    }
}

@Composable
private fun ConsoleServerRow(card: ServerCard, kind: ConnectKind?) {
    val level = levelOf(card)
    Row(
        Modifier.fillMaxWidth().heightIn(min = 46.dp).padding(horizontal = 14.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        LevelDot(level)
        Txt(card.name, 16f, if (level == Level.OFF) theme.mute else theme.fg, weight = FontWeight.Medium, lines = 1)
        CardMarks(card)
        Txt(if (card.online) card.address else L("st.off"), 13f, theme.mute, Modifier.weight(1f), lines = 1, align = TextAlign.End)
        if (kind != null) Icon(kind.icon, 18, theme.mute)
    }
}

@Composable
fun WebRow(w: WebResource, wayIcon: Boolean, nameOnly: Boolean = false) { // the console shows the name alone
    Row(
        Modifier.fillMaxWidth().heightIn(min = if (nameOnly) 46.dp else 52.dp).padding(horizontal = 14.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        // a resource not checked yet keeps the place of the dot
        val level = when (w.state) {
            "ok" -> Level.OK
            "warn" -> Level.WARN
            "crit" -> Level.CRIT
            "off" -> Level.OFF
            else -> null
        }
        if (level != null) LevelDot(level) else Spacer(Modifier.size(14.dp))
        Box(Modifier.size(30.dp).background(theme.chip, rounded(11)), contentAlignment = Alignment.Center) {
            val name = "wi-${w.icon}"
            Icon(if (Icons.has(name)) name else "wi-globe", 18, theme.fg2)
        }
        Column(Modifier.weight(1f)) {
            Txt(w.name, 16f, theme.fg, weight = FontWeight.Medium, lines = 1)
            if (!nameOnly) Txt(listOf(w.address, w.serverName).filter { it.isNotEmpty() }.joinToString(" · "), 12.5f, theme.mute, lines = 1)
        }
        val ms = w.ms
        when (w.state) {
            "ok" -> if (ms != null) Txt(L("web.ms", ms), 12.5f, theme.mute, lines = 1)
            "warn" -> TextBadge(if (ms != null) L("web.ms", ms) else L("st.warn"), BadgeTone.WARN)
            "crit", "off" -> TextBadge(L("web.unreachable"), BadgeTone.BAD)
        }
        if (wayIcon) Icon("globe", 18, theme.mute)
    }
}

@Composable
fun ServersScreen(state: ShellState) {
    val context = LocalContext.current
    val scope = LocalAppScope.current
    val cards = serverRecords(state, state.query)
    val rows = folderRows(cards, { it.folderId }, state.folders, state.folder, state.collapsed, L("list.noFolder"))
    val totals = summarize(state.cards)
    val selection = remember { Selection() }
    val popups = remember { Popups() }
    val restart = rememberRestart(state)
    selection.keep(cards.map { it.id })
    Box(Modifier.fillMaxSize()) {
        Column(Modifier.fillMaxSize()) {
            ScreenHeader(
                state, "computer",
                {
                    ScreenTitle(
                        L("sec.servers"),
                        if (totals.problems > 0) L("srv.countProblems", totals.total, totals.problems) else "${totals.total}",
                    )
                },
            ) { SearchButton(state) }
            if (state.searching) SearchBar(state.query, L("dash.search"), { state.query = it }) { state.searching = false; state.query = "" }
            RecordList(state, rows.isEmpty(), nothing = { EmptyNote("folder", L(if (state.folder == null) "dash.nothing" else "ui.emptyFolder")) }) {
                rows.forEach { row ->
                    when (row) {
                        is FolderRow.Head -> GroupHead(row.name, row.count, row.depth, row.open) { state.toggleFolded(row.id) }
                        is FolderRow.Record -> key(row.item.id) {
                            Tile(row.item.id, row.depth, selection, { state.openPage(row.item.id) }) { ServerCardRow(row.item) }
                        }
                    }
                }
            }
        }
        fun picked(ids: List<String>) = cards.filter { it.id in ids }
        fun one(ids: List<String>, run: (ServerCard) -> Unit) {
            val card = picked(ids).firstOrNull() ?: return
            selection.end()
            run(card)
        }
        fun copy(title: String, value: (ServerCard) -> String) = PanelAction("copy", title) { ids ->
            copyText(context, picked(ids).map(value).filter { it.isNotEmpty() }.joinToString("\n"))
            selection.end()
            state.say(L("common.copied"))
        }
        val actions = buildList {
            if (state.model.session?.can("terminal") == true) {
                add(PanelAction("terminal", L("kind.terminal"), single = true) { ids -> one(ids) { state.openTerminal(it, context, scope) } })
            }
            if (state.isAdmin) {
                add(PanelAction("power", L("srv.danger.reboot"), destructive = true, single = true) { ids -> one(ids) { restart(it) } })
            }
            add(
                PanelAction("star", L("act.favorite")) { ids ->
                    val list = picked(ids)
                    selection.end()
                    state.say(L("act.favorited"))
                    scope.launch {
                        try {
                            list.forEach { state.model.setFavorite(it.id, ConnectKind.TERMINAL.mode, true) }
                        } catch (e: LinagerError) {
                            state.say(errorText(e))
                        }
                    }
                },
            )
        }
        ActionPanel(
            selection, popups, actions,
            listOf(
                PanelAction("computer", L("ctx.page"), single = true) { ids -> one(ids) { state.openPage(it.id) } },
                copy(L("act.copyAddress")) { it.address },
                copy(L("ctx.copyName")) { it.name },
            ),
            lift = if (state.connections.minimized.isEmpty()) 0 else 68,
        )
    }
    popups.Layer()
}

@Composable
private fun ServerCardRow(card: ServerCard) {
    val level = levelOf(card)
    Column(Modifier.fillMaxWidth().padding(14.dp), verticalArrangement = Arrangement.spacedBy(9.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(7.dp)) {
            LevelDot(level)
            Txt(card.name, 16f, if (level == Level.OFF) theme.mute else theme.fg, weight = FontWeight.Medium, lines = 1)
            CardMarks(card)
            Spacer(Modifier.weight(1f))
            StateChips(chipsFor(card))
        }
        val s = card.sample
        if (!card.online || s == null) {
            Txt(if (card.online) L("srv.noData") else offlineText(card), 12.5f, theme.mute, Modifier.padding(start = 15.dp), lines = 1)
        } else {
            Row(Modifier.padding(start = 15.dp), horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                Meter(L("m.cpu"), s.cpu, Modifier.weight(1f))
                Meter(L("m.ram"), s.memPct, Modifier.weight(1f))
                Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Txt(L("m.net"), 11.5f, theme.mute, lines = 1)
                        Txt(rate(s.rxBps + s.txBps), 12.5f, theme.fg2, Modifier.weight(1f), weight = FontWeight.Medium, lines = 1, align = TextAlign.End)
                    }
                    Txt("↓ ${formatMb(s.rxBps)}  ↑ ${formatMb(s.txBps)}", 11f, theme.mute, lines = 1)
                }
            }
        }
    }
}

@Composable
private fun Meter(title: String, value: Double, modifier: Modifier) {
    Column(modifier, verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Txt(title, 11.5f, theme.mute, lines = 1)
            Txt("${Math.round(value)}%", 12.5f, theme.fg2, Modifier.weight(1f), weight = FontWeight.Medium, lines = 1, align = TextAlign.End)
        }
        MeterBar(value, track = theme.fg.copy(alpha = 0.08f))
    }
}

fun rate(bytesPerSecond: Double): String = L("unit.perSecond", formatBytes(bytesPerSecond.toLong(), 1024, Strings.ru))

fun offlineText(card: ServerCard): String {
    val silent = secondsSince(card.lastSeenAt, System.currentTimeMillis()) ?: return L("srv.offline")
    return L("srv.offlineSince", formatDuration(silent, Strings.ru, units = 1))
}
