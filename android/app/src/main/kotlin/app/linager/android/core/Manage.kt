@file:OptIn(ExperimentalSerializationApi::class)

package app.linager.android.core

import java.net.URLEncoder
import kotlinx.serialization.ExperimentalSerializationApi
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonNamingStrategy

// What the pages of a server show and send (ios/Sources/LinagerKit: ServerManage, ServerAdmin, ServerPage). The names of the fields are the
// ones of the server in camel case: the strategy turns them into snake case on the way.

val Snake = Json {
    ignoreUnknownKeys = true
    coerceInputValues = true
    explicitNulls = false
    encodeDefaults = true
    namingStrategy = JsonNamingStrategy.SnakeCase
}

/** A value of a query: spaces and signs that would be taken for the structure are escaped. */
fun queryValue(s: String): String = URLEncoder.encode(s, "UTF-8").replace("+", "%20")

/** A name as one part of an address: what would change the structure is escaped, a slash cannot be a part of it. */
fun pathPart(s: String): String {
    if (s.isEmpty() || s == "." || s == ".." || '/' in s) throw LinagerError.BadResponse
    return s.replace("%", "%25").replace("\\", "%5C").replace("?", "%3F").replace("#", "%23")
}

/** A call of the pages of a server, with its answer read. `tail` follows `api/servers/{id}/`. */
suspend inline fun <reified T> LinagerApi.ask(server: String, method: String, tail: String, body: String? = null, seconds: Long = 90): T {
    val text = call(method, serverPath(server, tail), body, seconds)
    return try {
        Snake.decodeFromString<T>(text.ifBlank { "{}" })
    } catch (e: IllegalArgumentException) {
        throw LinagerError.BadResponse
    }
}

fun serverPath(server: String, tail: String): String {
    val id = pathPart(server)
    return if (tail.isEmpty()) "api/servers/$id" else "api/servers/$id/$tail"
}

/** A call whose answer is not read. */
suspend fun LinagerApi.act(server: String, method: String, tail: String, body: String? = null) {
    call(method, serverPath(server, tail), body)
}

inline fun <reified T> json(value: T): String = Snake.encodeToString(value)

@Serializable data class Confirmed(val confirm: Boolean = true)

// services and processes

@Serializable
data class ServiceUnit(val name: String, val description: String = "", val active: String = "", val sub: String = "", val enabled: String = "") {
    val isRunning get() = active == "active"
    val isFailed get() = active == "failed"
    val shortName get() = name.removeSuffix(".service")
}

@Serializable data class ServiceList(val services: List<ServiceUnit> = emptyList())

enum class ServiceFilter { ALL, RUNNING, FAILED, STOPPED }

/** Failed first, then running, then the rest, each by name. */
fun arrange(units: List<ServiceUnit>, query: String, only: ServiceFilter): List<ServiceUnit> {
    val q = query.trim()
    return units.filter {
        when (only) {
            ServiceFilter.ALL -> true
            ServiceFilter.RUNNING -> it.isRunning
            ServiceFilter.FAILED -> it.isFailed
            ServiceFilter.STOPPED -> !it.isRunning && !it.isFailed
        }
    }.filter { q.isEmpty() || it.name.contains(q, true) || it.description.contains(q, true) }
        .sortedWith(compareBy<ServiceUnit> { if (it.isFailed) 0 else if (it.isRunning) 1 else 2 }.thenBy(String.CASE_INSENSITIVE_ORDER) { it.name })
}

@Serializable
data class ProcessItem(val pid: Int, val user: String = "", val cpu: Double = 0.0, val memPct: Double = 0.0, val rss: Long = 0, val state: String = "", val cmd: String = "") {
    /** The name of the program out of the command line. */
    val program: String
        get() {
            var head = cmd.trim().removePrefix("\"")
            val exe = head.indexOf(".exe", ignoreCase = true)
            head = if (exe >= 0) head.substring(0, exe + 4) else head.substringBefore(' ')
            return head.substring(head.indexOfLast { it == '/' || it == '\\' } + 1)
        }
}

@Serializable data class SignalBody(val signal: String, val confirm: Boolean = true)

@Serializable data class ProcessList(val processes: List<ProcessItem> = emptyList(), val total: Int = 0)

// updates

@Serializable
data class AptPackage(val name: String, val current: String = "", val candidate: String = "", val security: Boolean = false, val reboot: Boolean = false, val ignored: Boolean = false)

@Serializable
data class AptList(val packages: List<AptPackage> = emptyList(), val rebootRequired: Boolean = false, val lastCheck: Long = 0, val busy: Boolean = false) {
    val counted get() = packages.filter { !it.ignored }
    val securityCount get() = counted.count { it.security }
}

@Serializable
data class WinUpdate(val id: String, val title: String = "", val kb: String = "", val size: Long = 0, val security: Boolean = false, val downloaded: Boolean = false, val needReboot: Boolean = false)

@Serializable
data class WinUpdateList(val updates: List<WinUpdate> = emptyList(), val rebootPending: Boolean = false) {
    val securityCount get() = updates.count { it.security }
}

/** An update that Software Update of a Mac offers. */
@Serializable
data class MacUpdate(val label: String, val title: String = "", val version: String = "", val size: Long = 0, val restart: Boolean = false)

@Serializable
data class MacUpdateList(val updates: List<MacUpdate> = emptyList())

// Docker

@Serializable
data class DockerContainer(
    val id: String, val name: String = "", val image: String = "", val state: String = "", val status: String = "", val ports: List<String> = emptyList(),
    val cpu: Double = 0.0, val memUsed: Long = 0, val memLimit: Long = 0, val upd: String = "", val ignored: Boolean = false, val compose: Boolean = false, val project: String = "",
) {
    val isRunning get() = state == "running"
    val hasNewImage get() = upd == "new" && !ignored
}

@Serializable
data class DockerImage(val id: String, val repoTags: List<String> = emptyList(), val size: Long = 0, val used: Boolean = false) {
    val title get() = repoTags.firstOrNull() ?: id.removePrefix("sha256:").take(12)
}

@Serializable data class DockerInfo(val available: Boolean = false, val containers: List<DockerContainer> = emptyList(), val images: List<DockerImage> = emptyList())
@Serializable data class DockerCheck(val new: Int = 0)
@Serializable data class DockerIgnore(val name: String, val ignore: Boolean)

// disk

@Serializable
data class DiskFs(val mount: String, val device: String = "", val fs: String = "", val total: Long = 0, val used: Long = 0, val avail: Long = 0, val pct: Double = 0.0, val daysLeft: Double = 0.0, val perDay: Double = 0.0)

@Serializable data class DiskCleanItem(val kind: String, val size: Long = 0, val frees: Long = 0)
@Serializable data class DiskState(val filesystems: List<DiskFs> = emptyList(), val cleanup: List<DiskCleanItem> = emptyList())
@Serializable data class DiskCleanRequest(val kind: String, val confirm: Boolean = true)
@Serializable data class DiskCleanResult(val freed: Long = 0)

// metrics

@Serializable data class MetricPoint(val ts: Long = 0, val cpuAvg: Double = 0.0, val memAvg: Double = 0.0, val diskAvg: Double = 0.0, val rxAvg: Double = 0.0, val txAvg: Double = 0.0)
@Serializable data class MetricStats(val min: Double = 0.0, val avg: Double = 0.0, val p95: Double = 0.0, val max: Double = 0.0)
@Serializable data class MetricEvent(val ts: Long = 0, val kind: String = "", val message: String = "")
@Serializable data class Metrics(val period: String = "", val points: List<MetricPoint> = emptyList(), val stats: Map<String, MetricStats> = emptyMap(), val events: List<MetricEvent> = emptyList())

// accounts

@Serializable
data class HostUser(
    val name: String, val uid: Int? = null, val gecos: String = "", val home: String = "", val shell: String = "", val groups: List<String> = emptyList(),
    val sudo: String = "none", val locked: Boolean = false, val lastLogin: Long = 0, val lastFrom: String = "", val sessions: Int = 0, val human: Boolean = false,
    val protected: Boolean = false, val noShell: Boolean = false,
) {
    val isAdmin get() = sudo != "none"
}

@Serializable
data class HostUsers(val users: List<HostUser> = emptyList(), val groups: List<String> = emptyList(), val rootLogin: Boolean = false, val shells: List<String> = emptyList()) {
    /** Without root's own sign-in, taking the rights of the only administrator would lock the server. */
    fun isLastAdmin(name: String): Boolean = !rootLogin && users.none { it.name != name && it.human && it.isAdmin && !it.locked }
}

@Serializable
data class HostUserAdd(val name: String, val gecos: String, val shell: String, val home: String, val groups: List<String>, val sudo: String, val password: String, val sshKey: String, val confirm: Boolean = true)
@Serializable data class UserPatch(val groups: List<String>? = null, val sudo: String? = null, val locked: Boolean? = null, val confirm: Boolean = true)
@Serializable data class PasswordBody(val password: String, val confirm: Boolean = true)
@Serializable data class RemoveHome(val removeHome: Boolean, val confirm: Boolean = true)
@Serializable data class Added(val warnings: List<String> = emptyList())

@Serializable
data class WinUser(val name: String, val fullName: String = "", val description: String = "", val enabled: Boolean = true, val sid: String = "", val builtin: Boolean = false, val lastLogon: Long = 0, val groups: List<String> = emptyList()) {
    val isAdmin get() = groups.any { it in ADMIN_GROUPS }
    val isSystem get() = !enabled && Regex("^S-1-5-21-.*-50[0134]$").matches(sid)
}

val ADMIN_GROUPS = listOf("Administrators", "Администраторы")

@Serializable data class WinSession(val id: Int, val user: String = "", val state: String = "", val type: String = "", val client: String = "", val screen: Boolean = false)
@Serializable data class WinUsers(val users: List<WinUser> = emptyList(), val groups: List<String> = emptyList(), val sessions: List<WinSession> = emptyList())
@Serializable data class WinUserAdd(val name: String, val fullName: String, val password: String, val groups: List<String>, val confirm: Boolean = true)
@Serializable data class WinUserPatch(val name: String, val enabled: Boolean? = null, val groups: List<String>? = null, val confirm: Boolean = true)
@Serializable data class WinUserName(val name: String, val password: String? = null, val confirm: Boolean = true)
@Serializable data class SessionNumber(val id: Int, val confirm: Boolean = true)

// Windows settings

@Serializable data class DesktopState(val enabled: Boolean = false, val listening: Boolean = false, val port: Int = 3389, val supported: Boolean = true, val edition: String = "")
@Serializable data class Sas(val policy: Int = 0, val enabled: Boolean = false)
@Serializable data class AssistSessions(val sessions: List<WinSession> = emptyList(), val sas: Sas? = null)
@Serializable data class SasRequest(val enable: Boolean, val confirm: Boolean = true)

// security

@Serializable data class SecSession(val id: String, val user: String = "", val ip: String = "", val since: Long = 0)
@Serializable data class SecSsh(val installed: Boolean = false, val ports: List<String> = emptyList(), val permitRootLogin: String = "", val passwordAuth: String = "", val pubkeyAuth: String = "", val permitEmptyPasswords: String = "")
@Serializable data class SecBan(val ip: String, val jail: String = "", val unbanAt: Long = 0, val attempts: Int = 0)
@Serializable data class F2bSettings(val maxretry: Int = 5, val findtime: Int = 600, val bantime: Int = 3600, val increment: Boolean = false, val recidive: Boolean = false, val ignore: List<String> = emptyList())
@Serializable data class F2bSave(val maxretry: Int, val findtime: Int, val bantime: Int, val increment: Boolean, val recidive: Boolean, val ignore: List<String>, val confirm: Boolean = true)
@Serializable data class Jail(val name: String = "", val totalBanned: Int = 0)
@Serializable
data class Fail2ban(val installed: Boolean = false, val active: Boolean = false, val jails: List<Jail> = emptyList(), val bans: List<SecBan> = emptyList(), val settings: F2bSettings? = null) {
    val totalBanned get() = jails.sumOf { it.totalBanned }
}
@Serializable data class SecLogin(val time: Long = 0, val user: String = "", val ip: String = "", val method: String = "", val priorFailures: Int = 0)
@Serializable data class FailedIp(val ip: String, val count: Int = 0, val users: Int = 0)
@Serializable data class SecFailures(val total: Int = 0, val addresses: Int = 0, val topIps: List<FailedIp> = emptyList())
@Serializable
data class SecKey(val user: String, val file: String = "", val type: String = "", val bits: Int = 0, val fingerprint: String = "", val comment: String = "", val weak: Boolean = false) {
    val id get() = "$user|$file|$fingerprint"
    val typeName: String
        get() = when {
            type == "ssh-ed25519" -> "ED25519"
            type == "ssh-rsa" -> if (bits > 0) "RSA $bits" else "RSA"
            type.startsWith("ecdsa-sha2-") -> "ECDSA " + type.removePrefix("ecdsa-sha2-")
            else -> type
        }
}
@Serializable
data class SecState(
    val periodDays: Int = 7, val selfIp: String = "", val ssh: SecSsh? = null, val fail2ban: Fail2ban? = null, val autoUpdates: Boolean = false,
    val logins: List<SecLogin> = emptyList(), val failures: SecFailures = SecFailures(), val keys: List<SecKey> = emptyList(), val sessions: List<SecSession> = emptyList(),
)

enum class Tone { OK, WARN, CRIT, MUTED }

/** A finding of the check of SSH: the keys of the strings and how much it matters. */
data class SecCheck(val label: String, val value: String, val tone: Tone)

fun securityChecks(s: SecState, securityUpdates: Int = -1, rebootRequired: Boolean = false): List<SecCheck> {
    val out = mutableListOf<SecCheck>()
    val ssh = s.ssh
    if (ssh != null && ssh.installed) {
        when (ssh.permitRootLogin) {
            "yes" -> out += SecCheck("sec.chk.root", "sec.root.yes", Tone.CRIT)
            "no" -> out += SecCheck("sec.chk.root", "sec.root.no", Tone.OK)
            "prohibit-password", "without-password", "forced-commands-only" -> out += SecCheck("sec.chk.root", "sec.root.key", Tone.OK)
        }
        if (ssh.passwordAuth == "yes") out += SecCheck("sec.chk.password", "sec.password.yes", Tone.WARN)
        if (ssh.passwordAuth == "no") out += SecCheck("sec.chk.password", "sec.password.no", Tone.OK)
        out += if (ssh.pubkeyAuth == "no") SecCheck("sec.chk.pubkey", "sec.pubkey.no", Tone.WARN) else SecCheck("sec.chk.pubkey", "sec.pubkey.yes", Tone.OK)
        if (ssh.permitEmptyPasswords == "yes") out += SecCheck("sec.chk.empty", "sec.empty.yes", Tone.CRIT)
    }
    if (s.fail2ban?.installed != true) out += SecCheck("sec.chk.f2b", "sec.f2b.none", Tone.WARN)
    else if (!s.fail2ban.active) out += SecCheck("sec.chk.f2b", "sec.f2b.stopped", Tone.WARN)
    out += if (s.autoUpdates) SecCheck("sec.chk.auto", "sec.auto.on", Tone.OK) else SecCheck("sec.chk.auto", "sec.auto.off", Tone.WARN)
    if (securityUpdates > 0) out += SecCheck("sec.chk.secupd", "sec.secupd.some", Tone.WARN)
    if (rebootRequired) out += SecCheck("sec.chk.reboot", "sec.reboot.yes", Tone.WARN)
    return out
}

@Serializable data class EndSession(val session: String, val confirm: Boolean = true)
@Serializable data class BanRequest(val ip: String, val duration: Int, val confirm: Boolean = true)
@Serializable data class UnbanRequest(val ips: List<String>, val confirm: Boolean = true)
@Serializable data class RemoveKey(val user: String, val file: String, val fingerprint: String, val confirm: Boolean = true)

// firewall and network: a draft is applied for a while and goes back by itself unless it is confirmed

@Serializable data class PendingChange(val id: String, val deadline: Double = 0.0)
@Serializable data class ChangeId(val id: String)

@Serializable data class FwSet(val name: String, val family: String = "ipv4", val elements: List<String> = emptyList())
@Serializable data class FwRule(val text: String, val packets: Long? = null, val bytes: Long? = null)
@Serializable data class FwChain(val name: String, val policy: String = "accept", val rules: List<FwRule> = emptyList())
@Serializable data class FwDraft(val sets: List<FwSet> = emptyList(), val chains: List<FwChain> = emptyList())

val CHAINS = listOf("input", "forward", "output")

@Serializable
data class FirewallInfo(
    val available: Boolean = true, val ufwActive: Boolean = false, val chains: List<FwChain> = emptyList(), val sets: List<FwSet> = emptyList(), val ruleset: String = "",
    val pending: PendingChange? = null, val draft: FwDraft? = null,
) {
    /** The three chains as the person sees them: the draft over what stands, without the rule of the system. */
    val shown: FwDraft
        get() {
            val source = draft?.chains ?: chains
            return FwDraft(
                draft?.sets ?: sets,
                CHAINS.map { name ->
                    val c = source.firstOrNull { it.name == name }
                    FwChain(name, c?.policy ?: "accept", c?.rules.orEmpty().filter { !FwRules.isSystem(it.text) })
                },
            )
        }

    /** What the draft changes, in lines. */
    val changes: List<String>
        get() {
            if (draft == null) return emptyList()
            val after = shown
            val out = mutableListOf<String>()
            for (c in after.chains) {
                val before = chains.firstOrNull { it.name == c.name }
                if (before != null && before.policy != c.policy) out += "${c.name}: ${before.policy} → ${c.policy}"
                val was = before?.rules.orEmpty().map { it.text }.filter { !FwRules.isSystem(it) }
                val next = c.rules.map { it.text }
                val added = next.filter { it !in was }
                val removed = was.filter { it !in next }
                out += added.map { "${c.name}: + $it" } + removed.map { "${c.name}: − $it" }
                if (added.isEmpty() && removed.isEmpty() && was != next) out += "${c.name}: ⇅"
            }
            for (s in after.sets) if (sets.firstOrNull { it.name == s.name }?.elements != s.elements) out += "@${s.name}"
            for (s in sets) if (after.sets.none { it.name == s.name }) out += "− @${s.name}"
            return out
        }
}

@Serializable
data class FwListener(val proto: String = "", val port: Int = 0, val addrs: List<String> = emptyList(), val process: String = "", val conns: Int? = null, val firewall: String = "", val risky: Boolean = false) {
    val id get() = "$proto/$port/$process/${addrs.joinToString()}"
}
@Serializable data class FwPorts(val listeners: List<FwListener> = emptyList())
@Serializable data class FwLogEvent(val time: Double = 0.0, val chain: String = "", val action: String = "", val src: String = "", val dport: Int = 0, val proto: String = "")
@Serializable data class FwLog(val events: List<FwLogEvent> = emptyList())
@Serializable data class FwCheck(val ok: Boolean = false, val error: String = "")
@Serializable data class ConfirmFlag(val confirm: Boolean)

@Serializable
data class NetInterface(
    val name: String, val state: String = "", val kind: String = "", val mac: String = "", val mtu: Int = 0, val mode: String = "", val addresses: List<String> = emptyList(),
    val gateway: String = "", val rxBytes: Long = 0, val txBytes: Long = 0, val primary: Boolean = false, val editable: Boolean = false,
) {
    val up get() = state == "UP"
}
@Serializable data class NetRoute(val dst: String = "", val gateway: String = "", val dev: String = "")
@Serializable
data class NetChange(val iface: String, val mode: String = "manual", val address: String = "", val gateway: String = "", val mtu: Int = 1500, val up: Boolean = true) {
    val cleaned get() = copy(address = if (mode == "dhcp") "" else address.trim(), gateway = if (mode == "dhcp") "" else gateway.trim())

    companion object {
        fun of(i: NetInterface) = NetChange(i.name, if (i.mode == "dhcp") "dhcp" else "static", i.addresses.firstOrNull().orEmpty(), i.gateway, i.mtu, i.up)
    }
}
@Serializable data class NetDraft(val changes: List<NetChange> = emptyList())
@Serializable data class NetDns(val nameservers: List<String> = emptyList(), val search: List<String> = emptyList())
@Serializable data class NetFile(val name: String, val text: String = "")
@Serializable
data class NetworkInfo(
    val backend: String = "", val editable: Boolean = false, val interfaces: List<NetInterface> = emptyList(), val dns: NetDns = NetDns(), val dnsEditable: Boolean = false,
    val routes: List<NetRoute> = emptyList(), val configPreview: String = "", val configEditable: Boolean? = null, val netplanFiles: List<NetFile> = emptyList(),
    val pending: PendingChange? = null, val draft: NetDraft? = null,
) {
    val main get() = interfaces.firstOrNull { it.primary } ?: interfaces.firstOrNull { it.kind == "physical" && it.up } ?: interfaces.firstOrNull()
}
@Serializable data class NetFieldError(val iface: String = "", val field: String = "", val message: String = "")
@Serializable data class NetCheck(val errors: List<NetFieldError> = emptyList())
@Serializable data class DnsRequest(val nameservers: List<String>, val search: List<String>, val confirm: Boolean = true)
@Serializable data class NetConfigRequest(val text: String, val file: String? = null, val confirm: Boolean = true)

@Serializable
data class WinAdapter(
    val index: Int, val name: String = "", val description: String = "", val mac: String = "", val up: Boolean = false, val virtual: Boolean = false, val mtu: Int = 0,
    val speedMbps: Int = 0, val dhcp: Boolean = false, val ipv4: List<String> = emptyList(), val gateway: String = "", val dns: List<String> = emptyList(),
) {
    val hasGateway get() = gateway.isNotEmpty() && gateway != "0.0.0.0"
}
@Serializable
data class WinNet(val adapters: List<WinAdapter> = emptyList(), val pending: PendingChange? = null) {
    val main
        get() = adapters.firstOrNull { it.up && !it.virtual && it.hasGateway } ?: adapters.firstOrNull { it.up && it.hasGateway }
            ?: adapters.firstOrNull { it.up } ?: adapters.firstOrNull()
}
@Serializable data class WinApply(val index: Int, val mode: String, val ip: String? = null, val prefix: Int? = null, val gateway: String? = null, val dns: List<String>, val confirm: Boolean = true)
