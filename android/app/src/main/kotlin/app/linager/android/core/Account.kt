package app.linager.android.core

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive

// The own account of the person (Settings, Profile) and the warnings of the server (Settings, Warnings): the same requests
// the desktop application and the iPhone make (ios/Sources/LinagerKit/Account.swift).

/** What the server says of the person who is signed in (`api/me`). */
@Serializable
data class Account(
    val id: Long = 0, val login: String = "", val name: String = "", val role: String = "",
    /** The computers this person connects to show a notice. */
    val notify: Boolean = false,
    @SerialName("totp_enabled") val totpEnabled: Boolean = false,
    @SerialName("recovery_left") val recoveryLeft: Int = 0,
)

/** The secret of a second step that waits for the first code. */
@Serializable
data class TotpSetup(val secret: String = "", val uri: String = "")

/**
 * One kind of trouble of a device. The server decides which count; the limits below mirror server/warnings.go and are used
 * only for the number the page shows before the choice is saved.
 */
enum class WarnKind(val group: String, val icon: String) {
    CPU("res", "cpu"), MEM("res", "gauge"), DISK("res", "disk"),
    SVC("sys", "servercog"), REBOOT("sys", "power"), UPD("sys", "download"),
    IMG("more", "container"), AGENT("more", "up"), OFF("more", "pulse");

    val id get() = name.lowercase()

    companion object {
        fun of(id: String): WarnKind? = entries.firstOrNull { it.id == id }

        /** Every kind of trouble a device has, whether it counts or not. A device that is not connected has no trouble but that. */
        fun trouble(c: ServerCard, agent: AgentFlag?): Set<WarnKind> {
            if (!c.online) return setOf(OFF)
            val out = mutableSetOf<WarnKind>()
            c.sample?.let { s ->
                if (s.cpu > 75) out += CPU
                if (s.memPct > 85) out += MEM
                if (s.diskPct > 80) out += DISK
                if (s.failedServices > 0) out += SVC
                if (s.rebootRequired) out += REBOOT
                if (s.updates >= 10) out += UPD
                if (s.imageUpdates >= 5) out += IMG
            }
            if (agent != null) out += AGENT
            return out
        }
    }
}

private fun json(vararg pairs: Pair<String, String>) = JsonObject(pairs.associate { (k, v) -> k to JsonPrimitive(v) }).toString()

class AccountModel(server: AdminServer) : AdminModel(server) {
    var account by mutableStateOf<Account?>(null)
        private set

    suspend fun load() {
        try {
            account = read<Account>(send("GET", "api/me"))
            error = null
        } catch (e: LinagerError) {
            error = Problem.Failed(e)
        }
    }

    suspend fun rename(name: String) = change({ load() }) { send("PUT", "api/users/${account?.id}/name", json("name" to name)) }

    suspend fun notify(on: Boolean) = change({ load() }) {
        send("PUT", "api/users/${account?.id}/notify", JsonObject(mapOf("enabled" to JsonPrimitive(on))).toString())
    }

    // the calls of a sheet: what fails is thrown to it, which says why on the spot

    suspend fun changePassword(current: String, password: String) {
        send("POST", "api/me/password", json("current" to current, "password" to password))
    }

    suspend fun totpSetup(): TotpSetup = read(send("POST", "api/me/totp/setup", "{}"))

    @Serializable
    private data class Codes(@SerialName("recovery_codes") val codes: List<String> = emptyList())

    /** Turns the second step on; the answer is the recovery codes, shown once. */
    suspend fun totpEnable(code: String): List<String> = read<Codes>(send("POST", "api/me/totp/enable", json("code" to code))).codes

    suspend fun totpDisable(password: String) {
        send("POST", "api/me/totp/disable", json("password" to password))
    }

    suspend fun newCodes(password: String): List<String> = read<Codes>(send("POST", "api/me/recovery-codes", json("password" to password))).codes
}

class WarningsModel(server: AdminServer) : AdminModel(server) {
    var saved by mutableStateOf(emptySet<WarnKind>())
        private set
    var chosen by mutableStateOf(emptySet<WarnKind>())
    var loaded by mutableStateOf(false)
        private set

    val dirty get() = loaded && saved != chosen

    @Serializable
    private data class Reply(val kinds: List<String> = emptyList())

    private fun kinds(text: String) = read<Reply>(text).kinds.mapNotNull(WarnKind::of).toSet()

    suspend fun load() {
        try {
            val next = kinds(send("GET", "api/warnings"))
            // a choice that is being made is not thrown away by coming back to the page
            if (!dirty) chosen = next
            saved = next
            loaded = true
            error = null
        } catch (e: LinagerError) {
            error = Problem.Failed(e)
        }
    }

    fun revert() {
        chosen = saved
    }

    suspend fun save(): Boolean = change({}) {
        val list = JsonArray(WarnKind.entries.filter { it in chosen }.map { JsonPrimitive(it.id) })
        saved = kinds(send("PUT", "api/warnings", JsonObject(mapOf("kinds" to list)).toString()))
        chosen = saved
    }
}
