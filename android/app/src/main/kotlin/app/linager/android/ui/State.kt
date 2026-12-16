package app.linager.android.ui

import android.content.Context
import android.content.SharedPreferences
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import app.linager.android.core.*
import app.linager.android.data.RdpNative
import app.linager.android.data.VaultSecret
import kotlinx.coroutines.CoroutineScope

enum class Section(val icon: String, val key: String) { CONSOLE("terminal", "sec.console"), SERVERS("computer", "sec.servers"), SETTINGS("sliders", "sec.settings") }

enum class ConsoleMode(val icon: String, val key: String, val kind: ConnectKind? = null) {
    FAVORITES("star", "mode.favorites"), TERMINAL("terminal", "kind.terminal", ConnectKind.TERMINAL), RDP("monitor", "kind.rdp", ConnectKind.RDP),
    ASSISTANT("buoy", "kind.assistant", ConnectKind.ASSISTANT), WEB("waypoints", "mode.web")
}

enum class ThemeChoice { SYSTEM, LIGHT, DARK }

enum class LanguageChoice { SYSTEM, RU, EN }

/** The pages of the Settings. */
enum class SettingsPage(val icon: String, val key: String) {
    PROFILE("user", "prof.title"), SERVERS("server", "srv.title"), KEYBOARD("kbd", "kbd.title"), WARNINGS("alert", "warn.title"), USERS("users", "users.title"), SNIPPETS("code", "snip.title"), ACCESS("shieldok", "acc.title"),
    DEVICES("phone", "dev.title"), HEALTH("servercog", "health.title"), UPDATES("update", "upd.title"), JOURNAL("log", "audit.title"), KEYS("key", "keys.title"), ABOUT("info", "about.title"),
    DDNS("globe", "droid.ddns.title"), ASSISTANT("buoy", "kind.assistant")
}

enum class ServerSection(val icon: String, val key: String) {
    OVERVIEW("pulse", "srv.overview"), METRICS("chart", "srv.metrics"), SERVICES("gears", "srv.sec.services"), PROCESSES("cpu", "srv.sec.processes"),
    LOGS("lines", "srv.sec.logs"), UPDATES("update", "srv.sec.updates"), FILES("file", "srv.files"), DISK("disk", "srv.sec.disk"),
    NETWORK("network", "srv.sec.network"), MANAGE("sliders", "srv.sec.manage"), FIREWALL("shieldok", "srv.sec.firewall"),
    SECURITY("lockc", "srv.sec.security"), USERS("users", "srv.sec.users"), DOCKER("box", "srv.sec.docker"), VIRT("boxes", "srv.sec.virt");

    /** A Windows computer has no firewall, security, Docker and journal pages; the settings of Windows are its own page. */
    /** The module of the agent behind the page (the settings of Windows are the matter of the module of the Assistant). */
    fun module(windows: Boolean, mac: Boolean = false) = when (this) {
        UPDATES -> if (windows) "winupdate" else if (mac) "macupdate" else "apt"
        MANAGE -> "assistant"
        else -> name.lowercase()
    }

    /** The right of an operator that opens the page. */
    val right: String
        get() = when (this) {
            UPDATES -> "apt"
            MANAGE -> "assistant"
            else -> name.lowercase()
        }

    /** What an agent that does not report its modules is trusted to have. */
    val oldAgents: Boolean get() = this == SERVICES || this == PROCESSES || this == LOGS || this == UPDATES || this == NETWORK || this == FIREWALL

    fun offered(windows: Boolean) = when (this) {
        LOGS, FIREWALL, SECURITY, DOCKER -> !windows
        MANAGE -> windows
        else -> true
    }
}

/** A file open in the editor: what was read, what has been typed. */
class EditorDraft(val serverId: String, val path: String) {
    var text by mutableStateOf("")
    var original by mutableStateOf("")
    var mtime = 0L
    var loaded by mutableStateOf(false)
    val dirty get() = loaded && text != original
}

/** Where the person is and what the menu is set to. What is worth keeping for the next start is kept. */
class ShellState(
    private val store: SharedPreferences, val model: AppModel,
    val connections: ConnectionShelf<LiveConnection>, val vault: VaultModel, val vaultSecret: VaultSecret, private val appScope: CoroutineScope,
) {
    private inline fun <reified T : Enum<T>> stored(key: String, fallback: T): T =
        enumValues<T>().firstOrNull { it.name == store.getString(key, null) } ?: fallback

    private fun put(key: String, value: String) = store.edit().putString(key, value).apply()

    /** A choice of a page that is worth keeping: the period of the charts, the order of a list. */
    fun recall(key: String, fallback: String): String = store.getString(key, null) ?: fallback
    fun keep(key: String, value: String) = put(key, value)

    private fun ids(key: String) = store.getString(key, "")!!.split(",").mapNotNull { it.toLongOrNull() }.toSet()

    private var sectionState by mutableStateOf(stored("section", Section.CONSOLE))
    var section: Section
        get() = sectionState
        set(value) {
            sectionState = value
            put("section", value.name)
            folder = null
            query = ""
            searching = false
        }

    private var modeState by mutableStateOf(stored("mode", ConsoleMode.TERMINAL))
    var mode: ConsoleMode
        get() = modeState
        set(value) {
            modeState = value
            put("mode", value.name)
            folder = null
        }

    private var filterState by mutableStateOf(stored("filter", DashboardFilter.ALL))
    var filter: DashboardFilter
        get() = filterState
        set(value) {
            filterState = value
            put("filter", value.name)
            folder = null
        }

    private var themeState by mutableStateOf(stored("theme", ThemeChoice.SYSTEM))
    var themeChoice: ThemeChoice
        get() = themeState
        set(value) {
            themeState = value
            put("theme", value.name)
        }

    /** The marks of the operating systems beside the names of the servers. */
    var osIcons: Boolean
        get() = OsGlyphs.shown
        set(value) {
            OsGlyphs.shown = value
            put("osIcons", value.toString())
        }

    /** The marks of the tags beside the names of the devices in the lists. */
    var tagMarks: Boolean
        get() = TagMarks.shown
        set(value) {
            TagMarks.shown = value
            put("tagMarks", value.toString())
        }

    init {
        OsGlyphs.shown = store.getString("osIcons", null) != "false"
        TagMarks.shown = store.getString("tagMarks", null) != "false"
    }

    private var languageState by mutableStateOf(stored("language", LanguageChoice.SYSTEM))
    var language: LanguageChoice
        get() = languageState
        set(value) {
            languageState = value
            put("language", value.name)
        }

    private var expandedState by mutableStateOf(ids("expanded"))
    var expanded: Set<Long>
        get() = expandedState
        set(value) {
            expandedState = value
            put("expanded", value.joinToString(","))
        }

    private var collapsedState by mutableStateOf(ids("collapsed"))
    var collapsed: Set<Long>
        get() = collapsedState
        set(value) {
            collapsedState = value
            put("collapsed", value.joinToString(","))
        }

    var folder by mutableStateOf<Long?>(null)
    var query by mutableStateOf("")
    var searching by mutableStateOf(false)
    var settingsPage by mutableStateOf<SettingsPage?>(null)
    var pageId by mutableStateOf<String?>(null)
    var pageSection by mutableStateOf(ServerSection.OVERVIEW)

    var menuOpen by mutableStateOf(false)
    /** The open menu of a page of a server or of the Settings shows its icons alone. */
    var menuCompact by mutableStateOf(false)
    /** How far the sections of the server have slid away over the menu of the application, 0..1. */
    var serverSlide by mutableFloatStateOf(0f)

    val cards: List<ServerCard> get() = model.cards
    val folders: List<Folder> get() = model.folders
    val isAdmin: Boolean get() = model.session?.role == "admin"

    /** The Devices section and the pages of the devices. */
    val hasDevices: Boolean get() = model.session?.hasDevices ?: true

    /** The parts the account has: an auditor only looks at the devices, an operator has them only when the section was given. */
    val sections: List<Section>
        get() = when {
            model.session?.role == "auditor" -> listOf(Section.SERVERS, Section.SETTINGS)
            hasDevices -> Section.entries
            else -> listOf(Section.CONSOLE, Section.SETTINGS)
        }

    private fun may(module: String) = model.session?.can(module) ?: true

    /**
     * The modes of the picker of the menu, in its order: the ones this account may use and that have something to list (a device that
     * opens that way, a resource). The favorites stay. Until the lists are read, an empty one hides nothing.
     */
    val modes: List<ConsoleMode>
        get() = ConsoleMode.entries.filter {
            val unread = !model.listsRead
            when (it) {
                ConsoleMode.FAVORITES -> true
                ConsoleMode.TERMINAL -> may("terminal") && (unread || cards.any(ConnectKind.TERMINAL::offers))
                ConsoleMode.RDP -> may("desktop") && (unread || cards.any(ConnectKind.RDP::offers))
                ConsoleMode.ASSISTANT -> (may("assistant") || may("quicksupport")) &&
                    (unread || (may("assistant") && cards.any(ConnectKind.ASSISTANT::offers)) || (may("quicksupport") && model.quickSupport.isNotEmpty()))
                ConsoleMode.WEB -> unread || model.webResources.isNotEmpty()
            }
        }

    /** The mode of the menu, or the first this account may use when the stored one is not allowed. */
    val shownMode: ConsoleMode get() = if (mode in modes) mode else modes.firstOrNull { it != ConsoleMode.FAVORITES } ?: ConsoleMode.FAVORITES

    /** The text open in the editor. It is kept here, so that the lock of the application does not take what was typed. */
    var editor by mutableStateOf<EditorDraft?>(null)

    /** What the server said of the server whose page is open. */
    var detail by mutableStateOf<ServerDetail?>(null)
    var network by mutableStateOf(emptyList<HistoryPoint>())
    var pageFailure by mutableStateOf<LinagerError?>(null)

    /** The sections the server and the account have: an operator the modules given, an agent its modules (an old one is trusted with the old pages). */
    fun sections(card: ServerCard): List<ServerSection> {
        val windows = isWindows(card.os)
        val session = model.session
        val modules = detail?.takeIf { it.id == card.id }?.modules.orEmpty()
        return ServerSection.entries.filter { s ->
            when (s) {
                ServerSection.OVERVIEW, ServerSection.METRICS -> true
                ServerSection.FILES -> isAdmin || modules.isEmpty() || "files" in modules
                else -> s.offered(windows) && (session?.can(s.right) ?: false) && if (modules.isEmpty()) s.oldAgents else s.module(windows, isMac(card.os)) in modules
            }
        }
    }

    /** Opens a terminal of a server as an account of it (null: as the server opens them). */
    fun openTerminalAs(card: ServerCard, context: Context, scope: CoroutineScope, user: String) {
        openTerminal(card, context, scope)
        (connections.active as? TerminalHandle)?.takeIf { it.card.id == card.id }?.session?.switchUser(user)
    }

    /** Opens a terminal of a server, or brings its minimized one back; a server that does not answer is told, not opened. */
    fun openTerminal(card: ServerCard, context: Context, scope: CoroutineScope) =
        open(card, "term:${card.id}") { TerminalHandle(card, context.applicationContext, model, scope).also { it.session.start() } }

    /**
     * Opens the Assistant of a computer, or brings its minimized one back. `session`: the Windows session asked for (the console when none
     * is named); a minimized one that looks at another gives way.
     */
    fun openAssistant(card: ServerCard, context: Context, scope: CoroutineScope, session: String? = null) {
        val key = "asst:${card.id}"
        if (session != null) {
            connections.minimized.filterIsInstance<RemoteHandle>().firstOrNull { it.key == key && it.windowsSession != session }?.let(connections::close)
        }
        open(card, key) { RemoteHandle(card, session ?: "console", context.applicationContext, model, scope) }
    }

    /** The computer whose sign-in to the remote desktop is being asked for. */
    var rdpLogin by mutableStateOf<ServerCard?>(null)

    /** The remote desktop: the minimized one comes back, otherwise the name and the password are asked for. */
    fun openRdp(card: ServerCard) {
        if (connections.active != null) return
        val kept = connections.minimized.firstOrNull { it.key == "rdp:${card.id}" }
        when {
            kept != null -> restore(kept)
            !card.online -> say(L("console.offline.text", card.name))
            !RdpNative.available -> say(L("droid.rdp.unavailable"))
            else -> {
                clearForTerminal()
                rdpLogin = card
            }
        }
    }

    fun connectRdp(card: ServerCard, params: RdpParams, context: Context, scope: CoroutineScope) =
        open(card, "rdp:${card.id}") { RemoteHandle(card, "console", context.applicationContext, model, scope, params) }

    /** A web resource, through the server and its agent: the minimized one comes back. */
    fun openWeb(resource: WebResource, context: Context, scope: CoroutineScope) {
        if (connections.active != null) return
        val key = "web:${resource.id}"
        connections.minimized.firstOrNull { it.key == key }?.let { restore(it); return }
        if (!resource.proxyOn || !resource.online) {
            say(if (resource.online) L("web.proxyOff", resource.serverName) else L("console.offline.text", resource.serverName))
            return
        }
        clearForTerminal()
        val card = cards.firstOrNull { it.id == resource.serverId } ?: ServerCard(resource.serverId, name = resource.serverName, online = true)
        connections.open(key) { WebHandle(card, resource, context.applicationContext, model, scope).also { it.start() } }
    }

    private fun open(card: ServerCard, key: String, create: () -> LiveConnection) {
        if (connections.active != null) return
        if (!card.online && connections.minimized.none { it.key == key }) {
            say(L("console.offline.text", card.name))
            return
        }
        clearForTerminal()
        connections.open(key, create)
    }

    fun restore(connection: LiveConnection) {
        clearForTerminal()
        connections.restore(connection)
    }

    private fun clearForTerminal() {
        menuOpen = false
        searching = false
        query = ""
    }

    private fun newAdmin() = AdminModels({ method, path, body, seconds -> model.page { it.call(method, path, body, seconds) } }, appScope)

    /** The pages of the administrator; they are kept while the person is signed in, for the dots of the menu. */
    var admin by mutableStateOf(newAdmin())
        private set

    /** Leaves everything that was open: the person signed out or connects to another server. */
    fun leave() {
        menuOpen = false
        pageId = null
        settingsPage = null
        folder = null
        query = ""
        searching = false
        detail = null
        editor = null
        rdpLogin = null
        admin.updates.stopAsking()
        admin = newAdmin()
    }

    var toast by mutableStateOf<Pair<Int, String>?>(null)
        private set
    private var toasts = 0

    fun say(text: String) {
        toast = ++toasts to text
    }

    fun clearToast() {
        toast = null
    }


    val page: ServerCard? get() = cards.firstOrNull { it.id == pageId }

    /** The menu has a rail of icons: the sections of a server, the pages of the Settings. */
    val hasRail get() = pageId != null || section == Section.SETTINGS

    val canGoBack get() = pageId != null || (section == Section.SETTINGS && settingsPage != null)

    fun back() {
        if (pageId != null) pageId = null else if (section == Section.SETTINGS) settingsPage = null
    }

    fun openMenu() {
        menuCompact = false
        menuOpen = true
    }

    /** A change of what the main block shows, made from the menu: the menu closes after it. */
    fun change(apply: () -> Unit) {
        apply()
        menuOpen = false
    }

    fun go(s: Section) = change {
        pageId = null
        if (s != section) settingsPage = null
        section = s
    }

    fun openPage(id: String) {
        editor = null
        detail = null
        network = emptyList()
        pageFailure = null
        serverSlide = 0f
        pageSection = ServerSection.OVERVIEW
        pageId = id
        searching = false
        query = ""
    }

    fun toggleFolded(id: Long) {
        collapsed = if (id in collapsed) collapsed - id else collapsed + id
    }
}
