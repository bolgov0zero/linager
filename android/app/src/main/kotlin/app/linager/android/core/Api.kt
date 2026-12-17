package app.linager.android.core

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.coroutines.flow.Flow

// What the application asks of a server and what the server answers about the account and about one server.

/** A command saved on the server. */
@Serializable
data class Snippet(val id: Long, val name: String = "", val command: String = "")

/** The device of this phone as the server sees it. */
@Serializable
data class DeviceState(val confirm: Boolean = false, val id: Long? = null, val status: String? = null)

@Serializable
data class ServerBrief(val id: String = "", val name: String = "")

/** What the server answers to a sign-in and to `api/me`. */
@Serializable
data class SessionInfo(
    val csrf: String, val login: String,
    /** "admin", "operator" or "auditor" */
    val role: String = "admin",
    val modules: List<String> = emptyList(),
    /** An operator has the Devices section; true for an older server, which has no sections to take away. */
    val devices: Boolean = true,
    /** Null: an older server that does not know devices. */
    val device: DeviceState? = null,
    /** The name the server gave itself and its stable id; null for an older server. */
    val server: ServerBrief? = null,
) {
    val serverName: String? get() = server?.name?.takeIf { it.isNotBlank() }
    val serverId: String? get() = server?.id?.takeIf { it.isNotBlank() }

    /** The device waits for an administrator: nothing but "who am I" and the sign-out is allowed until then. */
    val isWaiting: Boolean get() = device?.confirm == true && device.status == "pending"

    /** An administrator has every module, an operator the ones given, an auditor none. */
    fun can(module: String): Boolean = role == "admin" || (role == "operator" && module in modules)

    /** The Devices section: everybody but an operator it was not given to. */
    val hasDevices: Boolean get() = role != "operator" || devices
}

@Serializable
data class SystemInfo(
    val hostname: String = "", val os: String = "", val kernel: String = "", val arch: String = "", @SerialName("cpu_model") val cpuModel: String = "",
)

@Serializable
data class DiskUsage(val mount: String = "", val total: Long = 0, val used: Long = 0, val pct: Double = 0.0)

/** The last measurement with all it carries (the dashboard keeps only a part of it: `Sample`). */
@Serializable
data class SampleDetail(
    val cpu: Double = 0.0, @SerialName("mem_used") val memUsed: Long = 0, @SerialName("mem_total") val memTotal: Long = 0,
    @SerialName("mem_pct") val memPct: Double = 0.0, @SerialName("swap_used") val swapUsed: Long = 0, @SerialName("swap_total") val swapTotal: Long = 0,
    val disks: List<DiskUsage> = emptyList(), @SerialName("disk_pct") val diskPct: Double = 0.0, @SerialName("rx_bps") val rxBps: Double = 0.0,
    @SerialName("tx_bps") val txBps: Double = 0.0, val load: List<Double> = emptyList(),
    /** An LXC container: `load` is the load average of its host. */
    @SerialName("host_load") val hostLoad: Boolean = false,
    val uptime: Long = 0, val procs: Int = 0, @SerialName("security_updates") val securityUpdates: Int = 0, val updates: Int = 0,
    @SerialName("image_updates") val imageUpdates: Int = 0,
)

/** `GET api/servers/{id}`: the page of a server. */
@Serializable
data class ServerDetail(
    val id: String, @SerialName("agent_version") val agentVersion: String = "", val system: SystemInfo? = null, val sample: SampleDetail? = null,
    /** The modules of this server that are on. */
    val modules: List<String> = emptyList(),
    val note: String = "",
    /** The TLS key exchange of the agent's connection; empty when it is not connected or the server is an older one. */
    val kex: String = "",
)

@Serializable
data class HistoryPoint(val ts: Long = 0, @SerialName("rx_avg") val rxAvg: Double = 0.0, @SerialName("tx_avg") val txAvg: Double = 0.0)

@Serializable
data class History(val points: List<HistoryPoint> = emptyList())

data class Credentials(val token: String? = null, val csrf: String? = null)

/** What the state of the application needs from the server. LinagerClient is the real one; the tests bring their own. */
interface LinagerApi {
    suspend fun login(login: String, password: String, totp: String?): SessionInfo
    suspend fun me(): SessionInfo
    suspend fun dashboard(): List<ServerCard>
    suspend fun folders(): List<Folder>
    /** Administrators only; anyone else (and any failure) gets an empty answer: the flags are an extra. */
    suspend fun agentFlags(): Map<String, AgentFlag>
    /** Extras too: a server that does not have them leaves them empty. */
    suspend fun favorites(): List<Favorite>
    suspend fun webResources(): List<WebResource>
    suspend fun serverDetail(serverId: String): ServerDetail
    /** The history of the last hour. */
    suspend fun history(serverId: String): History
    suspend fun logout()
    /** A shell of a server; `user` empty is the default account. */
    suspend fun openTerminal(serverId: String, cols: Int, rows: Int, user: String, events: (TerminalEvent) -> Unit): TerminalConnection =
        throw LinagerError.AgentOffline
    /** The accounts a shell can be opened as: empty when the account may not see them (or the agent is offline). */
    suspend fun terminalUsers(serverId: String): List<String> = emptyList()
    suspend fun keyboard(): KeyboardDoc = KeyboardDoc()
    /** Replaces the keyboard of the account; the answer is what the server kept. */
    suspend fun setKeyboard(doc: KeyboardDoc): KeyboardDoc = throw LinagerError.NotFound
    /** The snippets of the server: commands to type into a terminal. */
    suspend fun snippets(): List<Snippet> = emptyList()
    /** Tells the server, for its audit journal, that a snippet was typed into the terminal of a server. */
    suspend fun snippetRan(id: Long, serverId: String) {}
    /** A call of the management of a server: `path` starts with "api/", `body` is JSON; the answer is the text. */
    suspend fun call(method: String, path: String, body: String? = null, seconds: Long = 90): String = throw LinagerError.NotFound
    /** A stream of text of a server: the journal, or the output of a job. */
    suspend fun openStream(serverId: String, stream: ServerStream, events: (TerminalEvent) -> Unit): TerminalConnection = throw LinagerError.AgentOffline
    /** Writes a file of a server into a file of the phone. */
    suspend fun download(serverId: String, path: String, target: java.io.File): Unit = throw LinagerError.NotFound
    /** Sends `length` bytes to a path of a server; `progress` is told the part that has gone, 0..1. */
    suspend fun upload(serverId: String, path: String, length: Long, source: () -> java.io.InputStream, progress: (Float) -> Unit): Unit =
        throw LinagerError.NotFound
    /** Whose folders a file sent from the Assistant would go into. 501: the agent is too old or has no Files; 403: no right. */
    suspend fun assistantDropDirs(serverId: String, session: String): AssistDropDirs = throw LinagerError.NotFound
    /** Sends a file into a folder of the person of the session; the computer finds the path and never replaces a file. */
    suspend fun assistantDrop(serverId: String, session: String, folder: String, batch: String, name: String, length: Long, source: () -> java.io.InputStream, progress: (Float) -> Unit): AssistDropAnswer =
        throw LinagerError.NotFound
    /** The folder a file sent to a terminal goes into: where the shell of the terminal with this mark is now. 404: the terminal is closed. */
    suspend fun terminalDropDir(serverId: String, mark: String): TermDropDir = throw LinagerError.NotFound
    /** Sends a file into the folder of a terminal; the computer finds the folder and never replaces a file. */
    suspend fun terminalDrop(serverId: String, mark: String, batch: String, name: String, length: Long, source: () -> java.io.InputStream, progress: (Float) -> Unit): AssistDropAnswer =
        throw LinagerError.NotFound
    /** Packs ("compress") or unpacks ("extract") on the server; `progress` is told the part that is done, 0..1. Cancelling stops the work. */
    suspend fun archive(serverId: String, action: String, body: String, progress: (Float) -> Unit): ArchiveResult = throw LinagerError.NotFound
    /** The Assistant of a computer: `session` is "console" or the number of a Windows session. */
    suspend fun openAssistant(serverId: String, session: String, resume: String, events: (AssistEvent) -> Unit): AssistConnection =
        throw LinagerError.AgentOffline
    suspend fun assistantSettings(serverId: String): AssistSettings = throw LinagerError.NotFound
    suspend fun setAssistantSettings(serverId: String, settings: AssistSettings): Unit = throw LinagerError.NotFound
    suspend fun assistantSettings(): AssistSettings = throw LinagerError.NotFound
    suspend fun setAssistantSettings(settings: AssistSettings): Unit = throw LinagerError.NotFound
    /** The computers that run Quick Support now. A server without it, an account without the right: none. */
    suspend fun quickSupport(): List<QsComputer> = emptyList()
    /** The remote desktop of a Windows computer, through the core `engine`. `login` goes to the journal of the server only. */
    suspend fun openDesktop(serverId: String, params: RdpParams, engine: RdpEngine, events: (RdpEvent) -> Unit): RdpConnection =
        throw LinagerError.AgentOffline
    /** One connection to the address of a web resource, carried by the server and its agent. */
    suspend fun openWebTunnel(resourceId: Long): ByteStream = throw LinagerError.AgentOffline
    /** The names of the live events; the data is not read: the dashboard is asked again. */
    fun live(): Flow<String>
    /** The session cookie and the CSRF token as they are now, to be kept. */
    fun credentials(): Credentials
}
