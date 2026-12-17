package app.linager.android.core

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.JsonObject

// The sections of the server for an administrator: its users, snippets, access to its port, devices and journal (ios/Sources/LinagerKit:
// Admin, Audit). The same calls as the desktop application makes.

/** What is sent: every field is written, the empty ones too. */
val Full = Json(Wire) { encodeDefaults = true }

enum class UserRole(val wire: String) { ADMIN("admin"), OPERATOR("operator"), AUDITOR("auditor") }

/** What an operator or an auditor may reach. */
@Serializable
data class UserAccess(
    val servers: List<String> = emptyList(), val groups: List<Long> = emptyList(), val tags: List<Long> = emptyList(),
    val modules: List<String> = emptyList(), val web: List<Long> = emptyList(), @SerialName("qs_tags") val qsTags: List<Long> = emptyList(),
    /** An operator has the Devices section (the Console is open to every operator). Null: not said, and nothing is sent. */
    val devices: Boolean? = null,
) {
    val quickSupport get() = QUICK_SUPPORT in modules

    /** Quick Support is a module of its own; without it its tags mean nothing. */
    fun withQuickSupport(on: Boolean): UserAccess {
        val rest = modules.filter { it != QUICK_SUPPORT }
        return if (on) copy(modules = rest + QUICK_SUPPORT) else copy(modules = rest, qsTags = emptyList())
    }

    val agentModules get() = modules.filter { it != QUICK_SUPPORT }
    val reach get() = servers.size + groups.size + tags.size

    companion object {
        const val QUICK_SUPPORT = "quicksupport"
    }
}

@Serializable
data class UserRow(
    val id: Long, val login: String = "", val name: String = "", val disabled: Boolean = false, val notify: Boolean = false, val role: String = "admin",
    @SerialName("totp_enabled") val totpEnabled: Boolean = false, @SerialName("created_at") val createdAt: String = "", val current: Boolean = false,
    val access: UserAccess? = null,
    /** The recovery codes of the two-factor sign-in that are not used yet. */
    @SerialName("recovery_left") val recoveryLeft: Int = 0,
) {
    val userRole get() = UserRole.entries.firstOrNull { it.wire == role } ?: UserRole.ADMIN
    val displayName get() = name.trim().ifEmpty { login }
    val initials get() = displayName.split(' ', '.', '_', '-').filter { it.isNotEmpty() }.take(2).map { it.first() }.joinToString("").uppercase()
}

@Serializable data class UserList(val users: List<UserRow> = emptyList())
@Serializable data class TagList(val tags: List<Tag> = emptyList())

object AdminModules {
    val groups = listOf(
        "connect" to listOf("terminal", "desktop", "assistant", "assistant_view"),
        "fs" to listOf("files", "disk"),
        "system" to listOf("services", "processes", "logs", "apt", "users"),
        "net" to listOf("network", "firewall", "security"),
        "apps" to listOf("docker", "virt"),
    )
    /** The choice of an operator without the Devices section: only what the Console reaches. */
    val consoleGroups = listOf(
        "connect" to listOf("terminal", "desktop", "assistant", "assistant_view"),
        "windows" to listOf("files", "processes", "services", "users"),
    )
    /** The ways to connect to a device: an operator is given at least one of them (the server asks the same). */
    val connect = setOf("terminal", "desktop", "assistant", "assistant_view")
    val console = connect + setOf("files", "processes", "services", "users")
    /** With one of these an operator is as good as root. */
    val root = setOf("terminal", "desktop", "assistant", "files", "network", "firewall", "security", "users", "docker", "virt")
    fun hasRoot(modules: List<String>) = modules.any { it in root }
}

object UserForm {
    fun loginValid(s: String) = s.length in 3..32 && s.all { it in 'a'..'z' || it in '0'..'9' || it == '.' || it == '_' || it == '-' }
    fun passwordValid(s: String) = s.length >= 12
}

/** The list of snippets as the server orders it. */
object Reorder {
    fun <T> moved(items: List<T>, from: Int, to: Int): List<T> {
        if (from !in items.indices || from == to) return items
        val list = items.toMutableList()
        val item = list.removeAt(from)
        list.add(to.coerceIn(0, list.size), item)
        return list
    }

    /** Where a row dragged by `offset` from its place would land. */
    fun target(from: Int, offset: Float, height: Float, count: Int): Int =
        if (height <= 0 || count <= 0) from else (from + Math.round(offset / height)).coerceIn(0, count - 1)
}

// access to the port of the application

const val DEFAULT_LOOKUP = 60
/** The ways to choose how often the names are looked up. */
val LOOKUP_STEPS = listOf(5, 10, 30, 60, 300)

@Serializable data class AccessRule(val cidr: String, val note: String = "")

/** `mode`: "off", "white" or "black". `interval`: how often the server asks DNS about the names of the lists, in seconds (5 to 300; a server that has not got it says 60). */
@Serializable
data class AccessConfig(
    val mode: String = "off", val white: List<AccessRule> = emptyList(), val black: List<AccessRule> = emptyList(), val interval: Int = DEFAULT_LOOKUP,
) {
    val rules get() = if (mode == "white") white else if (mode == "black") black else emptyList()
    fun withRules(list: List<AccessRule>) = if (mode == "white") copy(white = list) else if (mode == "black") copy(black = list) else this
}

@Serializable
data class AccessHost(
    val ips: List<String> = emptyList(), @SerialName("checked_at") val checkedAt: Long = 0, val failing: Boolean = false, val expired: Boolean = false,
    val error: String = "",
)

@Serializable data class AccessVerdict(val ip: String = "", val allowed: Boolean = false, val reason: String = "")

@Serializable
data class AccessState(
    val config: AccessConfig = AccessConfig(), val you: AccessVerdict? = null, @SerialName("denied_24h") val denied24h: Int = 0,
    val hosts: Map<String, AccessHost> = emptyMap(),
)

@Serializable data class AccessProblem(val code: String = "", val ip: String = "", val reason: String = "", val host: String = "")

@Serializable
data class AccessCheck(
    val problems: List<AccessProblem> = emptyList(), val you: AccessVerdict? = null, val test: AccessVerdict? = null,
    val hosts: Map<String, AccessHost> = emptyMap(),
)

@Serializable
data class AccessLogRow(
    val id: Long, val ts: Long = 0, @SerialName("client_ip") val clientIp: String = "", val event: String = "", val login: String = "", val reason: String = "",
)

@Serializable data class AccessLog(val rows: List<AccessLogRow> = emptyList())
@Serializable data class ResolvedHost(val status: AccessHost = AccessHost())

enum class AddressKind { IPV4, IPV6, HOST }

object AccessAddress {
    /** What a typed entry of a list is: an address or a network of IPv4 or IPv6, a name of a host, or nothing of these. */
    fun kind(raw: String): AddressKind? {
        val s = raw.trim()
        if (s.isEmpty()) return null
        val parts = s.split('/')
        if (parts.size > 2) return null
        val address = parts[0]
        val mask = if (parts.size == 2) parts[1].toIntOrNull()?.takeIf { it >= 0 } ?: return null else null
        val v4 = address.split('.')
        if (v4.size == 4 && v4.all { p -> p.isNotEmpty() && p.length <= 3 && p.all { it in '0'..'9' } && p.toInt() <= 255 }) {
            return if ((mask ?: 0) <= 32) AddressKind.IPV4 else null
        }
        if (':' in address && address.all { it in '0'..'9' || it in 'a'..'f' || it in 'A'..'F' || it == ':' || it == '.' }) {
            return if ((mask ?: 0) <= 128) AddressKind.IPV6 else null
        }
        val label = Regex("[A-Za-z0-9-]+")
        if (parts.size == 1 && '.' in address && address.any { it.isLetter() } && address.split('.').all { label.matches(it) }) return AddressKind.HOST
        return null
    }

    fun isHost(s: String) = kind(s) == AddressKind.HOST
}

// devices

@Serializable
data class DeviceRow(
    val id: Long, @SerialName("user_id") val userId: Long = 0, val user: String = "", val platform: String = "",
    @SerialName("app_version") val appVersion: String = "", @SerialName("os_version") val osVersion: String = "", val model: String = "",
    val label: String = "", val status: String = "pending", @SerialName("last_ip") val lastIp: String = "",
    @SerialName("last_seen") val lastSeen: String = "", val current: Boolean = false,
    /** The TLS key exchange of the last request; empty when not known. */
    val kex: String = "",
) {
    val isPending get() = status != "approved" && status != "denied"
    val isDenied get() = status == "denied"
    val isMobile get() = platform == "ios" || platform == "android"
    fun title(platformName: String) = label.trim().ifEmpty { model.trim().ifEmpty { platformName } }
    val versions get() = listOf(appVersion, osVersion).filter { it.isNotBlank() }.joinToString(" · ")
}

@Serializable
data class DevicesState(
    val enabled: Boolean = false, val pending: Int = 0, @SerialName("can_enable") val canEnable: Boolean = false, val devices: List<DeviceRow> = emptyList(),
) {
    val waiting get() = devices.filter { it.isPending }
    val others get() = devices.filter { !it.isPending }
}

// the audit journal

@Serializable
data class AuditItem(
    val id: Long, val ts: Long = 0, val actor: String = "", val action: String = "", @SerialName("target_type") val targetType: String = "",
    @SerialName("target_name") val targetName: String = "", val result: String = "", @SerialName("client_ip") val clientIp: String = "",
    @SerialName("remote_addr") val remoteAddr: String = "", val details: JsonElement = JsonNull,
) {
    /** The details as they are read: indented, the keys in order; nothing for none. */
    val detailsText: String
        get() {
            if (details is JsonNull || (details is JsonObject && details.isEmpty())) return ""
            return pretty.encodeToString(JsonElement.serializer(), sorted(details))
        }

    private companion object {
        val pretty = Json { prettyPrint = true; prettyPrintIndent = "  " }
        fun sorted(e: JsonElement): JsonElement = when (e) {
            is JsonObject -> JsonObject(e.keys.sorted().associateWith { sorted(e.getValue(it)) })
            is JsonArray -> JsonArray(e.map(::sorted))
            else -> e
        }
    }
}

@Serializable data class AuditPage(val items: List<AuditItem> = emptyList(), @SerialName("next_before") val nextBefore: Long = 0)

data class AuditQuery(val before: Long = 0, val action: String = "", val actor: String = "", val result: String = "", val search: String = "") {
    val query: String
        get() = (listOf("limit=50") + listOfNotNull(if (before > 0) "before=$before" else null) +
            listOf("action" to action, "actor" to actor, "result" to result, "q" to search).filter { it.second.isNotEmpty() }
                .map { (k, v) -> "$k=${queryValue(v)}" }).joinToString("&")
}

/** The groups of actions of the journal: the prefixes the server filters by, and the key of the name. */
val JOURNAL_GROUPS = listOf(
    "auth." to "auth", "user." to "users", "snippet." to "snippets", "security." to "security", "hostuser." to "hostusers",
    "enroll.,server." to "servers", "network." to "network", "firewall." to "firewall", "files." to "files", "service." to "services",
    "stream.,terminal." to "stream", "desktop." to "desktop", "assistant." to "assistant", "web." to "web", "quicksupport." to "quicksupport",
    "update." to "updates", "docker." to "docker", "process." to "process", "virt." to "virt", "health." to "health", "metrics." to "metrics", "dashboard." to "dashboard",
    "access.,cert." to "access", "connection." to "connection", "device." to "devices",
)
