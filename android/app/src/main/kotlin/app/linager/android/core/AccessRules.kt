package app.linager.android.core

// The rules of "Role and access" (ios/Sources/LinagerKit/AccessRules.swift, app/frontend/src/lib/settings/access-model.ts): the steps
// of a role, what an operator can be given with and without the Devices section, and which devices a draft shows. No screen, no calls.

enum class AccessStep(val wire: String) {
    USER("user"), SECTIONS("sections"), DEVICES("devices"), MODULES("modules"), WEB("web"), QUICK_SUPPORT("quickSupport"), REVIEW("review");

    companion object {
        fun flow(role: UserRole): List<AccessStep> = when (role) {
            UserRole.ADMIN -> listOf(USER)
            UserRole.OPERATOR -> listOf(USER, SECTIONS, DEVICES, MODULES, WEB, QUICK_SUPPORT, REVIEW)
            UserRole.AUDITOR -> listOf(USER, DEVICES, REVIEW)
        }
    }
}

/** What the screens hold while a user is made or changed. `modules` are the modules of a device; Quick Support is a switch of its own. */
data class AccessDraft(
    val role: UserRole = UserRole.OPERATOR, val devices: Boolean = true, val servers: List<String> = emptyList(), val groups: List<Long> = emptyList(),
    val tags: List<Long> = emptyList(), val modules: List<String> = emptyList(), val web: List<Long> = emptyList(),
    val quickSupport: Boolean = false, val qsTags: List<Long> = emptyList(),
) {
    /** The modules that are saved: without the Devices section the ones of the page of a device are taken off. */
    val effectiveModules get() = if (role != UserRole.OPERATOR) emptyList() else if (devices) modules else modules.filter { it in AdminModules.console }

    /** An operator without a way to connect cannot be saved. */
    val needsConnection get() = role == UserRole.OPERATOR && modules.none { it in AdminModules.connect }

    /** What is sent to the server. */
    val access: UserAccess
        get() = when (role) {
            UserRole.ADMIN -> UserAccess()
            UserRole.AUDITOR -> UserAccess(servers, groups, tags)
            UserRole.OPERATOR -> UserAccess(
                servers, groups, tags, effectiveModules + if (quickSupport) listOf(UserAccess.QUICK_SUPPORT) else emptyList(), web,
                if (quickSupport) qsTags else emptyList(), devices,
            )
        }

    companion object {
        fun of(role: UserRole, a: UserAccess?) = AccessDraft(
            role, a?.devices ?: true, a?.servers.orEmpty(), a?.groups.orEmpty(), a?.tags.orEmpty(), a?.agentModules.orEmpty(), a?.web.orEmpty(),
            a?.quickSupport ?: false, a?.qsTags.orEmpty(),
        )
    }
}

/** Why a device is visible: through a folder, through a tag, or by itself. */
sealed interface DeviceVisibility {
    data object ByFolder : DeviceVisibility
    data class ByTag(val tag: Long) : DeviceVisibility
    data object Own : DeviceVisibility
}

/**
 * A folder of the choice: how many devices under it are visible, whether the whole of it is given (itself, from a folder above, or,
 * outside any folder, every device), whether that comes from above, and whether only a part is given.
 */
data class FolderChoice(val visible: Int, val total: Int, val whole: Boolean, val inherited: Boolean, val mixed: Boolean)

sealed interface DeviceTreeRow {
    data class Branch(val id: Long, val name: String, val depth: Int, val open: Boolean) : DeviceTreeRow
    data class Device(val card: ServerCard, val depth: Int) : DeviceTreeRow
}

/** The tree of the folders with their devices; the devices outside any folder stand under `LOOSE_FOLDER`. */
class DeviceTree(private val folders: List<Folder>, cards: List<ServerCard>) {
    private val cards = cards.sortedBy { it.name.lowercase() }
    private val known = folders.map { it.id }.toSet()
    private val children = folders.groupBy { f -> f.parentId?.takeIf { it in known && it != f.id } }

    /** The folder and every folder under it. */
    fun subtree(id: Long): Set<Long> {
        val out = mutableSetOf(id)
        var grew = true
        while (grew) {
            grew = false
            for (f in folders) if (f.id !in out && f.parentId in out) grew = out.add(f.id) || grew
        }
        return out
    }

    private fun covered(d: AccessDraft) = d.groups.flatMap { subtree(it) }.toSet()
    private fun loose(c: ServerCard) = c.folderId == null || c.folderId !in known
    private fun under(id: Long): List<ServerCard> {
        if (id == LOOSE_FOLDER) return cards.filter(::loose)
        val ids = subtree(id)
        return cards.filter { it.folderId in ids }
    }

    private fun why(d: AccessDraft, covered: Set<Long>, c: ServerCard): DeviceVisibility? {
        if (c.folderId != null && c.folderId in covered) return DeviceVisibility.ByFolder
        c.tags.firstOrNull { it.id in d.tags }?.let { return DeviceVisibility.ByTag(it.id) }
        return if (c.id in d.servers) DeviceVisibility.Own else null
    }

    fun why(d: AccessDraft, c: ServerCard) = why(d, covered(d), c)

    fun visible(d: AccessDraft): List<ServerCard> {
        val cov = covered(d)
        return cards.filter { why(d, cov, it) != null }
    }

    /**
     * The rows, folded unless the folder is in `open`: the subfolders first, then the devices by name, the devices outside any folder
     * last. A search opens what has a match.
     */
    fun rows(open: Set<Long>, query: String, looseName: String): List<DeviceTreeRow> {
        val q = query.trim()
        fun hit(c: ServerCard) = q.isEmpty() || c.name.contains(q, true) || c.address.contains(q, true)
        fun named(f: Folder) = q.isNotEmpty() && f.name.contains(q, true)
        fun matches(f: Folder, seen: Set<Long>): Boolean =
            q.isEmpty() || named(f) || under(f.id).any(::hit) || children[f.id].orEmpty().any { it.id !in seen && matches(it, seen + f.id) }
        val out = mutableListOf<DeviceTreeRow>()
        fun walk(f: Folder, depth: Int, above: Boolean, seen: Set<Long>) {
            if (!above && !matches(f, seen)) return
            val all = above || named(f)
            val shown = q.isNotEmpty() || f.id in open
            out += DeviceTreeRow.Branch(f.id, f.name, depth, shown)
            if (!shown) return
            children[f.id].orEmpty().filter { it.id !in seen }.forEach { walk(it, depth + 1, all, seen + f.id) }
            cards.filter { it.folderId == f.id && (all || hit(it)) }.forEach { out += DeviceTreeRow.Device(it, depth + 1) }
        }
        children[null].orEmpty().forEach { walk(it, 0, false, setOf(it.id)) }
        val rest = cards.filter { loose(it) && hit(it) }
        if (rest.isNotEmpty()) {
            val shown = q.isNotEmpty() || LOOSE_FOLDER in open
            out += DeviceTreeRow.Branch(LOOSE_FOLDER, looseName, 0, shown)
            if (shown) rest.forEach { out += DeviceTreeRow.Device(it, 1) }
        }
        return out
    }

    fun state(d: AccessDraft, id: Long): FolderChoice {
        val all = under(id)
        val cov = covered(d)
        val seen = all.count { why(d, cov, it) != null }
        if (id == LOOSE_FOLDER) {
            val whole = all.isNotEmpty() && all.all { it.id in d.servers }
            return FolderChoice(seen, all.size, whole, false, !whole && seen > 0)
        }
        val own = id in d.groups
        val inherited = !own && id in cov
        val whole = own || inherited
        val inner = subtree(id)
        return FolderChoice(seen, all.size, whole, inherited, !whole && (seen > 0 || d.groups.any { it in inner }))
    }

    /** Gives or takes away a folder. A folder that is given covers what is under it, so the single choices there are dropped. */
    fun toggle(d: AccessDraft, id: Long): AccessDraft {
        val inside = under(id).map { it.id }
        if (id == LOOSE_FOLDER) {
            val rest = d.servers.filter { it !in inside }
            return d.copy(servers = if (inside.all { it in d.servers }) rest else rest + inside)
        }
        if (id in d.groups) return d.copy(groups = d.groups - id)
        if (id in covered(d)) return d
        val inner = subtree(id)
        return d.copy(groups = d.groups.filter { it !in inner } + id, servers = d.servers.filter { it !in inside })
    }
}
