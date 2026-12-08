package app.linager.android.core

import kotlinx.serialization.Serializable

// The virtual machines of a hypervisor host (ios/Sources/LinagerKit/Virt.swift): the answers of the server and what the page decides without drawing.

@Serializable data class VirtNode(val name: String, val online: Boolean = false, val cpu: Double = 0.0, val mem: Long = 0, val maxMem: Long = 0)

@Serializable data class VirtTask(val action: String = "", val since: Long = 0, val error: String = "")

@Serializable
data class VirtMachine(
    val id: String, val name: String = "", val kind: String = "vm", val node: String = "", val state: String = "stopped", val cpu: Double = 0.0,
    val cores: Int = 1, val mem: Long = 0, val maxMem: Long = 0, val disk: Long = 0, val uptime: Long = 0, val task: VirtTask? = null,
) {
    val isContainer get() = kind == "lxc"
    val isTemplate get() = state == "template"
    /** A task that is running (a failed one is only shown). */
    val isBusy get() = task != null && task.error.isEmpty()
    val memoryPercent get() = if (maxMem > 0) minOf(100.0, mem.toDouble() / maxMem * 100) else 0.0
}

@Serializable
data class VirtList(
    val available: Boolean? = null, val platform: String = "proxmox", val version: String = "", val cluster: String = "",
    val nodes: List<VirtNode> = emptyList(), val machines: List<VirtMachine> = emptyList(),
) {
    val isHyperV get() = platform == "hyperv"
}

@Serializable
data class VirtSnapshot(val id: String, val name: String = "", val parent: String = "", val time: Long = 0, val description: String = "", val memory: Boolean = false, val type: String = "")

@Serializable
data class VirtInfo(
    val state: String = "stopped", val addresses: List<String> = emptyList(), val system: String = "", val generation: Int = 0, val autostart: Boolean = false, val description: String = "",
    val tags: List<String> = emptyList(), val networks: List<String> = emptyList(), val storage: String = "", val disk: Long = 0, val canSnapshot: Boolean = false,
    val snapshots: List<VirtSnapshot> = emptyList(), val current: String = "",
) {
    fun children(of: String) = snapshots.filter { it.parent == of }
}

@Serializable
data class VirtBody(
    val kind: String, val node: String, val machine: String, val confirm: Boolean = true, val force: Boolean = false,
    val name: String = "", val description: String = "", val memory: Boolean = false, val first: Boolean = false, val start: Boolean = false,
)

enum class VirtAction(val icon: String) {
    START("play"), SHUTDOWN("power"), REBOOT("rotate"), STOP("square"), RESET("zap"), RESUME("play"), PAUSE("pause"), SAVE("download");

    val wire get() = name.lowercase()
    /** These can lose data. */
    val isDanger get() = this == STOP || this == RESET
    /** What stops or restarts a machine is asked about first. */
    val needsAsk get() = this == SHUTDOWN || this == REBOOT || this == STOP || this == RESET

    companion object {
        /** The actions a machine offers in its state. A container has no reset; pause and save are for Hyper-V. */
        fun offered(hyperV: Boolean, state: String, container: Boolean): List<VirtAction> = when (state) {
            "stopped", "saved" -> listOf(START)
            "paused" -> listOf(RESUME, STOP)
            "running" -> buildList {
                add(SHUTDOWN); add(REBOOT)
                if (hyperV) { add(PAUSE); add(SAVE) }
                add(STOP)
                if (!container) add(RESET)
            }
            else -> emptyList()
        }
    }
}

object VirtRules {
    private val pveName = Regex("^[A-Za-z][A-Za-z0-9_-]{1,39}$")

    /** Why a name of a new snapshot cannot be taken: a key of the strings, or null. */
    fun nameError(hyperV: Boolean, snapshots: List<VirtSnapshot>, name: String): String? {
        if (name.isBlank()) return "virt.snap.err.empty"
        if (hyperV) return if (name.length > 100) "virt.snap.err.long" else null
        if (!pveName.matches(name)) return "virt.snap.err.chars"
        if (name == "current" || snapshots.any { it.name == name }) return "virt.snap.err.taken"
        return null
    }

    fun canKeepMemory(hyperV: Boolean, container: Boolean, state: String) = !hyperV && !container && (state == "running" || state == "paused")
}
