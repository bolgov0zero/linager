package app.linager.android.core

import java.text.Collator
import java.text.Normalizer
import javax.crypto.Cipher
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.intOrNull

// The vault of the keys ("Keys" of the desktop application, app/frontend/src/lib/keys/vault.ts): a personal encrypted file of logins and
// passwords (ios/Sources/LinagerKit/Vault.swift). The file stays where the person keeps it; it is opened with the passphrase, read into memory
// and forgotten when it is locked. This side only reads (the keys are made and edited in the desktop application).
//
// File layout (big endian): "LGRK", version 1, key derivation 1 (Argon2id), memory KiB (u32), passes (u32), lanes (u32), salt (16), nonce (12),
// then AES-256-GCM of the JSON `{"v":1,"entries":[...]}` with its 16-byte tag at the end; the first 46 bytes are the associated data.

/** A folder or a server a key is bound to: its id in the panel and its name when the key was saved. */
data class VaultRef(val id: String, val name: String)

data class VaultEntry(
    val id: String, val name: String, val type: String, val login: String, val domain: String = "", val password: String = "", val note: String = "",
    val groups: List<VaultRef> = emptyList(), val servers: List<VaultRef> = emptyList(),
    /** The key is for the login form of a web resource (in the file it is the type "any" with the mark `web`). */
    val web: Boolean = false,
    /** Only for a key that is for two of the three uses: which two ("rdp", "uac", "web", in that order). */
    val uses: List<String>? = null,
) {
    // a password does not belong in a log
    override fun toString() = "VaultEntry($id)"

    /** "CORP\user", or just the login when there is no domain. */
    val account: String get() = if (domain.isEmpty()) login else "$domain\\$login"

    /** Where the key is used, in the order "rdp", "uac", "web": its list of uses, the web mark alone, or what the type says ("any" is all three). */
    val usesList: List<String>
        get() = uses ?: if (web) listOf("web") else when (type) {
            "rdp" -> listOf("rdp")
            "uac" -> listOf("uac")
            else -> listOf("rdp", "uac", "web")
        }

    /** The key is shown under a chip of the filter of the list: a use it is for, or "any" for the key that is for all three. */
    fun matches(chip: String) = if (chip == "any") usesList.size == 3 else chip in usesList

    /** The key fits a form: "rdp" (the remote desktop), "uac" (a prompt of the Assistant) or "web" (the login form of a web resource). */
    fun fits(use: String): Boolean {
        uses?.let { return use in it }
        if (use == "web") return type != "uac"
        return (type == "any" && !web) || type == use
    }
}

/** `FORMAT`: not a vault file (or damaged); `VERSION`: a newer format; `AUTH`: a wrong passphrase or a changed file; `LIMIT`: too big. */
enum class VaultProblem { FORMAT, VERSION, AUTH, LIMIT }

class VaultError(val problem: VaultProblem) : Exception(problem.name)

class Vault(val entries: List<VaultEntry>)

object VaultFile {
    const val MAX_FILE = 1 shl 20
    const val MAX_ENTRIES = 500

    private val MAGIC = byteArrayOf(0x4c, 0x47, 0x52, 0x4b)
    private const val HEADER = 46
    private const val TAG = 16

    // what a file may ask for when it is opened: a file from elsewhere must not eat the memory of the phone
    private const val MIN_MEMORY = 8192
    private const val MAX_MEMORY = 262_144
    private const val MAX_PASSES = 10
    private const val MAX_LANES = 4

    // the limits of the fields of a key (LIMITS in vault.ts; the counts are of UTF-16 units, as JavaScript counts)
    private const val NAME = 80
    private const val LOGIN = 256
    private const val DOMAIN = 256
    private const val PASSWORD = 512
    private const val NOTE = 1000
    private const val ID = 32
    private const val REF_ID = 64
    private const val REFS = 100

    private fun fail(problem: VaultProblem): Nothing = throw VaultError(problem)

    /** Opens a file with the passphrase. The key derivation takes a moment (it is made slow on purpose): call it away from the main thread. */
    fun open(data: ByteArray, passphrase: String): Vault {
        if (data.size > MAX_FILE) fail(VaultProblem.LIMIT)
        if (data.size < HEADER + TAG || !data.copyOf(4).contentEquals(MAGIC)) fail(VaultProblem.FORMAT)
        if (data[4].toInt() != 1 || data[5].toInt() != 1) fail(VaultProblem.VERSION)
        fun u32(at: Int) = (0 until 4).fold(0L) { sum, i -> (sum shl 8) or (data[at + i].toLong() and 0xff) }
        val m = u32(6)
        val t = u32(10)
        val p = u32(14)
        if (m !in MIN_MEMORY..MAX_MEMORY || t !in 1..MAX_PASSES || p !in 1..MAX_LANES) fail(VaultProblem.FORMAT)
        val salt = data.copyOfRange(18, 34)
        val nonce = data.copyOfRange(34, 46)

        // the passphrase is compared in one Unicode form, so that the same word typed on another keyboard opens the same file
        val pass = Normalizer.normalize(passphrase, Normalizer.Form.NFKC).toByteArray(Charsets.UTF_8)
        val key = try {
            Argon2id.hash(pass, salt, t.toInt(), m.toInt(), p.toInt()) ?: fail(VaultProblem.FORMAT)
        } catch (e: OutOfMemoryError) {
            fail(VaultProblem.LIMIT)
        } finally {
            pass.fill(0)
        }
        val plain = try {
            val cipher = Cipher.getInstance("AES/GCM/NoPadding")
            cipher.init(Cipher.DECRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(TAG * 8, nonce))
            cipher.updateAAD(data, 0, HEADER)
            cipher.doFinal(data, HEADER, data.size - HEADER)
        } catch (e: java.security.GeneralSecurityException) {
            fail(VaultProblem.AUTH) // a wrong passphrase and a changed byte look the same, on purpose
        } finally {
            key.fill(0)
        }
        return try {
            parse(plain.toString(Charsets.UTF_8))
        } finally {
            plain.fill(0)
        }
    }

    // the content

    private fun parse(text: String): Vault {
        val root = try {
            Json.parseToJsonElement(text) as? JsonObject
        } catch (e: IllegalArgumentException) {
            null
        } ?: fail(VaultProblem.FORMAT)
        val version = (root["v"] as? JsonPrimitive)?.takeIf { !it.isString }?.intOrNull
        if (version != 1) fail(VaultProblem.VERSION)
        val list = root["entries"] as? JsonArray ?: fail(VaultProblem.FORMAT)
        if (list.size > MAX_ENTRIES) fail(VaultProblem.LIMIT)
        return Vault(list.map { entry(it) ?: fail(VaultProblem.FORMAT) })
    }

    private fun string(v: JsonElement?, max: Int): String? = (v as? JsonPrimitive)?.takeIf { it.isString }?.content?.takeIf { it.length <= max }

    private fun optional(o: JsonObject, name: String, max: Int): String? = if (name in o) string(o[name], max) else ""

    private fun refs(o: JsonObject, name: String): List<VaultRef>? {
        if (name !in o) return emptyList()
        val list = o[name] as? JsonArray ?: return null
        if (list.size > REFS) return null
        val out = mutableListOf<VaultRef>()
        for (r in list) {
            val ref = r as? JsonObject ?: return null
            val id = string(ref["id"], REF_ID)?.takeIf { it.isNotEmpty() } ?: return null
            val title = optional(ref, "name", NAME) ?: return null
            if (out.any { it.id == id }) return null
            out += VaultRef(id, title)
        }
        return out
    }

    private fun entry(x: JsonElement): VaultEntry? {
        val o = x as? JsonObject ?: return null
        val id = string(o["id"], ID)?.takeIf { it.isNotEmpty() } ?: return null
        val name = string(o["name"], NAME) ?: return null
        val login = string(o["login"], LOGIN) ?: return null
        val domain = optional(o, "domain", DOMAIN) ?: return null
        val password = optional(o, "password", PASSWORD) ?: return null
        val note = optional(o, "note", NOTE) ?: return null
        val groups = refs(o, "groups") ?: return null
        val servers = refs(o, "servers") ?: return null
        val type = string(o["type"], 8)?.takeIf { it == "rdp" || it == "uac" || it == "any" } ?: return null
        val web = (o["web"] as? JsonPrimitive)?.takeIf { !it.isString }?.booleanOrNull == true
        // two of the three: only a plain "any" key may say so, and exactly two known words
        var uses: List<String>? = null
        val named = (o["uses"] as? JsonArray)?.map { string(it, 8) }
        if (type == "any" && !web && named != null && named.all { it != null }) {
            val two = listOf("rdp", "uac", "web").filter { it in named }
            if (two.size == 2) uses = two
        }
        return VaultEntry(id, name, type, login, domain, password, note, groups, servers, web, uses)
    }
}

// the keys for a computer

/** The folders and the servers the panel knows now: a key bound only to things that are gone is "not found". */
class VaultKnown(val servers: Set<String>, val groups: Set<String>)

data class VaultSections(
    /** Bound to this server. */
    val here: List<VaultEntry> = emptyList(),
    /** Bound to the folder of this server (or a folder above it). */
    val group: List<VaultEntry> = emptyList(),
    /** For all servers; a binding that points only at things that are gone counts as this. */
    val all: List<VaultEntry> = emptyList(),
    /** Bound to other servers and folders. */
    val other: List<VaultEntry> = emptyList(),
) {
    /** What fits this computer: this server's keys first. */
    val fitting: List<VaultEntry> get() = here + group + all
}

object VaultKeys {
    fun isForAll(e: VaultEntry) = e.groups.isEmpty() && e.servers.isEmpty()

    /** The key is bound, and everything it is bound to is gone from the panel. */
    fun isLost(e: VaultEntry, known: VaultKnown) = !isForAll(e) && e.groups.none { it.id in known.groups } && e.servers.none { it.id in known.servers }

    /** By name, the way a person reads the numbers in them. */
    val byName: Comparator<VaultEntry> = Comparator { a, b -> natural(a.name, b.name) }

    private fun natural(a: String, b: String): Int {
        val collator = Collator.getInstance().apply { strength = Collator.SECONDARY }
        val part = Regex("""\d+|\D+""")
        val x = part.findAll(a).map { it.value }.toList()
        val y = part.findAll(b).map { it.value }.toList()
        for (i in 0 until minOf(x.size, y.size)) {
            val numbers = x[i][0].isDigit() && y[i][0].isDigit()
            val c = if (numbers) x[i].trimStart('0').length.compareTo(y[i].trimStart('0').length).takeIf { it != 0 } ?: x[i].trimStart('0').compareTo(y[i].trimStart('0'))
            else collator.compare(x[i], y[i])
            if (c != 0) return c
        }
        return x.size - y.size
    }

    private fun split(entries: List<VaultEntry>, mine: Set<String>, chain: List<Long>, known: VaultKnown): VaultSections {
        val folders = chain.map { it.toString() }.toSet()
        val here = mutableListOf<VaultEntry>()
        val group = mutableListOf<VaultEntry>()
        val all = mutableListOf<VaultEntry>()
        val other = mutableListOf<VaultEntry>()
        for (e in entries) {
            when {
                isForAll(e) || isLost(e, known) -> all += e
                e.servers.any { it.id in mine } -> here += e
                e.groups.any { it.id in folders } -> group += e
                else -> other += e
            }
        }
        return VaultSections(here.sortedWith(byName), group.sortedWith(byName), all.sortedWith(byName), other.sortedWith(byName))
    }

    /** The keys of a form of a computer, in the order shown: this server, its folder, all, then the rest. */
    fun sections(entries: List<VaultEntry>, serverId: String, chain: List<Long>, known: VaultKnown, use: String): VaultSections =
        split(entries.filter { it.fits(use) }, setOf(serverId), chain, known)

    /** The keys for the login form of a web resource. A key bound to the resource itself (`web:` and its number) comes first, as on the desktop. */
    fun sectionsForResource(resourceId: Long, serverId: String, entries: List<VaultEntry>, chain: List<Long>, known: VaultKnown): VaultSections =
        split(entries.filter { it.fits("web") }, setOf(serverId, "web:$resourceId"), chain, known)

    /** The folder and the folders above it, the folder first. */
    fun chain(folderId: Long?, folders: List<Folder>): List<Long> {
        val byId = folders.associateBy { it.id }
        val out = mutableListOf<Long>()
        var current = folderId?.let { byId[it] }
        while (current != null && current.id !in out) {
            out += current.id
            current = current.parentId?.let { byId[it] }
        }
        return out
    }
}

// signing in with a key

enum class SignInAction {
    /** The login (with the domain), then Tab: the focus goes to the field of the password. */
    LOGIN,
    /** The password, then Enter: for a screen that has the login already. */
    PASSWORD,
    /** The login, Tab, the password, Enter. */
    SIGN_IN,
}

/** One thing to type on the sign-in or UAC screen, and what is pressed after it. The label is the name of the key (it goes to the audit journal). */
data class SignInTyping(val text: String, val after: String, val label: String) {
    override fun toString() = "SignInTyping($label, $after)"
}

fun VaultEntry.typing(action: SignInAction): List<SignInTyping> = when (action) {
    SignInAction.LOGIN -> listOf(SignInTyping(account, "tab", name))
    SignInAction.PASSWORD -> listOf(SignInTyping(password, "enter", name))
    SignInAction.SIGN_IN -> listOf(SignInTyping(account, "tab", name), SignInTyping(password, "enter", name))
}
