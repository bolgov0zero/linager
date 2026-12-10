package app.linager.android.core

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// The data and the meaning of the numbers of a server: ios/Sources/LinagerKit (Models, Status, FolderRows, Dashboard) with the same thresholds.
// Nothing here knows of Android: it is tested on the machine that builds.

// what the server answers: every field has a default, an unknown one is skipped (see `Json` in Client.kt)

@Serializable
data class Sample(
    val cpu: Double = 0.0, @SerialName("mem_pct") val memPct: Double = 0.0, @SerialName("disk_pct") val diskPct: Double = 0.0,
    @SerialName("rx_bps") val rxBps: Double = 0.0, @SerialName("tx_bps") val txBps: Double = 0.0, val uptime: Long = 0,
    @SerialName("failed_services") val failedServices: Int = 0, @SerialName("reboot_required") val rebootRequired: Boolean = false,
    /** -1 = unknown */
    val updates: Int = 0, @SerialName("security_updates") val securityUpdates: Int = 0, @SerialName("image_updates") val imageUpdates: Int = 0,
    /** A Linux agent with a graphical console the Assistant can show. */
    val gui: Boolean = false,
    /** A Windows agent whose remote desktop is off or the edition has none. */
    @SerialName("desktop_off") val desktopOff: Boolean = false,
)

@Serializable
data class Tag(val id: Long, val name: String = "", val color: String = "gray")

@Serializable
data class ServerCard(
    val id: String, val name: String = id, val address: String = "", val os: String = "", @SerialName("agent_version") val agentVersion: String = "",
    val online: Boolean = false, @SerialName("last_seen_at") val lastSeenAt: String? = null, val sample: Sample? = null,
    @SerialName("group_id") val folderId: Long? = null, @SerialName("tag_items") val tags: List<Tag> = emptyList(),
    /** The kinds of trouble the device has among those the administrator counts (Settings, Warnings). Null: an older server does not send it. */
    val problems: List<String>? = null,
    /** The name of the machine itself, which `name` may differ from. */
    val hostname: String = "",
)

@Serializable
data class Folder(val id: Long, val name: String = "", @SerialName("parent_id") val parentId: Long? = null)

@Serializable
data class WebResource(
    val id: Long, val name: String = "", val icon: String = "globe", val address: String = "", @SerialName("server_id") val serverId: String = "",
    @SerialName("server_name") val serverName: String = "", @SerialName("group_id") val folderId: Long? = null, val favorite: Boolean = false,
    val online: Boolean = false, val state: String = "unknown", val ms: Int? = null,
    /** The intermediary of the server is on: without it the resource cannot be opened. */
    @SerialName("proxy_on") val proxyOn: Boolean = false,
    /** How the certificate of an https address is judged: "off" (any), "pin" (only the fingerprint `tlsPin`) or "verify" (valid for the name). */
    @SerialName("tls_mode") val tlsMode: String = "off", @SerialName("tls_pin") val tlsPin: String = "",
)

/** The way of connecting. `mode` is the name of it in the favorites of the server. */
enum class ConnectKind(val mode: String, val icon: String) {
    TERMINAL("term", "terminal"), RDP("rdp", "monitor"), ASSISTANT("asst", "buoy");

    fun offers(c: ServerCard): Boolean = when (this) {
        TERMINAL -> true
        RDP -> isWindows(c.os) && c.sample?.desktopOff != true
        ASSISTANT -> isWindows(c.os) || c.sample?.gui == true
    }
}

@Serializable
data class Favorite(@SerialName("server_id") val serverId: String, val mode: String) {
    val kind: ConnectKind? get() = ConnectKind.entries.firstOrNull { it.mode == mode }
}

enum class AgentFlag { AVAILABLE, UNSUPPORTED }

enum class Level { OK, WARN, CRIT, OFF }

fun levelOf(c: ServerCard): Level {
    if (!c.online) return Level.OFF
    val s = c.sample ?: return Level.OK
    if (s.cpu > 90 || s.memPct > 92 || s.diskPct > 90) return Level.CRIT
    if (s.cpu > 75 || s.memPct > 85 || s.diskPct > 80 || s.failedServices > 0 || s.rebootRequired || s.updates >= 10) return Level.WARN
    return Level.OK
}

enum class MeterLevel { OK, WARN, CRIT }

fun meter(v: Double): MeterLevel = if (v >= 90) MeterLevel.CRIT else if (v >= 75) MeterLevel.WARN else MeterLevel.OK

enum class ChipId(val key: String, val icon: String?) {
    OFFLINE("b.offline", null), FAILED("b.failed", "alert"), REBOOT("b.reboot", "power"), UPDATES("b.updates", "arrowup"),
    IMAGES("b.images", "container"), AGENT_UPDATE("b.agentUpdate", "sparkles"), AGENT_OLD("b.agentOld", "alert"),
}

enum class ChipTone { MUTE, INFO, WARN, CRIT }

data class Chip(val id: ChipId, val n: Int? = null, val tone: ChipTone)

/** One chip per thing that needs a look, in the order of their weight. */
fun chipsFor(c: ServerCard, agent: AgentFlag? = null): List<Chip> {
    val s = c.sample
    if (!c.online) {
        val out = mutableListOf(Chip(ChipId.OFFLINE, tone = ChipTone.MUTE))
        if (s != null && s.updates > 0) out += Chip(ChipId.UPDATES, s.updates, ChipTone.MUTE)
        return out
    }
    val out = mutableListOf<Chip>()
    if (s != null) {
        if (s.failedServices > 0) out += Chip(ChipId.FAILED, s.failedServices, ChipTone.CRIT)
        if (s.rebootRequired) out += Chip(ChipId.REBOOT, tone = ChipTone.WARN)
        if (s.updates > 0) out += Chip(ChipId.UPDATES, s.updates, if (s.updates >= 10) ChipTone.WARN else ChipTone.INFO)
        if (s.imageUpdates > 0) out += Chip(ChipId.IMAGES, s.imageUpdates, if (s.imageUpdates >= 5) ChipTone.WARN else ChipTone.INFO)
    }
    if (agent != null) {
        out += if (agent == AgentFlag.UNSUPPORTED) Chip(ChipId.AGENT_OLD, tone = ChipTone.CRIT) else Chip(ChipId.AGENT_UPDATE, tone = ChipTone.WARN)
    }
    return out
}

data class Totals(val total: Int, val online: Int, val offline: Int, val problems: Int)

/** A device is a "problem" one. The server decides (Settings, Warnings) and sends `problems`; an older server sends none, then the colours decide. */
fun isProblem(c: ServerCard): Boolean = c.problems?.isNotEmpty() ?: (levelOf(c) != Level.OK)

fun summarize(cards: List<ServerCard>): Totals {
    val online = cards.count { it.online }
    return Totals(cards.size, online, cards.size - online, cards.count { isProblem(it) })
}

enum class DashboardFilter { ALL, PROBLEMS, OFFLINE }

fun passes(c: ServerCard, filter: DashboardFilter): Boolean = when (filter) {
    DashboardFilter.ALL -> true
    DashboardFilter.PROBLEMS -> isProblem(c)
    DashboardFilter.OFFLINE -> levelOf(c) == Level.OFF
}

/** "Debian GNU/Linux 12 (bookworm)" becomes "Debian 12". */
fun shortOs(os: String): String {
    val s = os.replace(Regex("""\s*\([^)]*\)"""), "")
        .replace(Regex("""GNU/Linux\s*""", RegexOption.IGNORE_CASE), "")
        .replace(Regex("""^Microsoft\s+"""), "")
        .replace(Regex("""\s+"""), " ").trim()
    return s.ifEmpty { os }
}

fun isWindows(os: String): Boolean = os.startsWith("Windows")
fun isMac(os: String): Boolean = os.startsWith("macOS")

/** A phone of Quick Support. */
fun isAndroid(os: String): Boolean = os.startsWith("Android")

// folders

/** The id of the folder and of every folder under it. */
fun subtree(folders: List<Folder>, id: Long): Set<Long> {
    val out = mutableSetOf(id)
    do {
        val more = folders.filter { it.parentId in out && it.id !in out }.map { it.id }
        out += more
    } while (more.isNotEmpty())
    return out
}

sealed interface FolderRow<out T> {
    /** `count`: the records inside, those of the folders under it included. */
    data class Head(val id: Long, val name: String, val depth: Int, val count: Int, val open: Boolean) : FolderRow<Nothing>
    data class Record<T>(val item: T, val depth: Int) : FolderRow<T>
}

/** The id of the head of the records that have no (known) folder. */
const val LOOSE_FOLDER = -1L

/**
 * The records laid out by the tree: a folder, then its folders, then its own records; a folder with nothing inside (at any depth) is left out,
 * and the records of a folded folder are not listed. `root` starts the tree from one folder; null is the whole tree.
 */
fun <T> folderRows(
    items: List<T>, folderOf: (T) -> Long?, folders: List<Folder>, root: Long? = null, collapsed: Set<Long> = emptySet(), looseName: String = "",
): List<FolderRow<T>> {
    val known = folders.map { it.id }.toSet()
    val byFolder = items.filter { folderOf(it) in known }.groupBy { folderOf(it)!! }
    val loose = items.filter { folderOf(it) !in known }
    val children = folders.groupBy { f -> f.parentId?.takeIf { it in known && it != f.id } }
    fun total(id: Long, seen: Set<Long>): Int =
        (byFolder[id]?.size ?: 0) + children[id].orEmpty().filter { it.id !in seen }.sumOf { total(it.id, seen + it.id) }

    val out = mutableListOf<FolderRow<T>>()
    fun walk(f: Folder, depth: Int, seen: Set<Long>) {
        val n = total(f.id, seen)
        if (n == 0) return
        val open = f.id !in collapsed
        out += FolderRow.Head(f.id, f.name, depth, n, open)
        if (!open) return
        children[f.id].orEmpty().filter { it.id !in seen }.forEach { walk(it, depth + 1, seen + it.id) }
        byFolder[f.id].orEmpty().forEach { out += FolderRow.Record(it, depth) }
    }

    if (root != null) {
        folders.firstOrNull { it.id == root }?.let { walk(it, 0, setOf(it.id)) }
        return out
    }
    children[null].orEmpty().forEach { walk(it, 0, setOf(it.id)) }
    if (loose.isNotEmpty()) {
        val open = LOOSE_FOLDER !in collapsed
        if (folders.isNotEmpty()) out += FolderRow.Head(LOOSE_FOLDER, looseName, 0, loose.size, open)
        if (folders.isEmpty() || open) loose.forEach { out += FolderRow.Record(it, 0) }
    }
    return out
}
