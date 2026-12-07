package app.linager.android.core

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.serialization.Serializable

// The health of the Linager server itself (ios/Sources/LinagerKit/ServerHealth.swift); administrators only.

@Serializable data class HealthIssue(val key: String, val level: String = "warn", val subject: String = "", val value: Double = 0.0, val limit: Double = 0.0)

@Serializable
data class HealthThresholds(
    val diskFree: Int = 15, val memory: Int = 90, val cpu: Int = 85, val cpuMinutes: Int = 10, val poolWaits: Int = 5, val problems: Boolean = true, val audit: Boolean = true,
) {
    /** The same ranges as the server checks. */
    val isValid get() = diskFree in 1..50 && memory in 50..99 && cpu in 50..100 && cpuMinutes in 1..120 && poolWaits in 1..1000
}

@Serializable data class HealthHost(val cpu: Double = 0.0, val cores: Int = 1, val load1: Double = 0.0, val memUsed: Long = 0, val memTotal: Long = 0, val memPct: Double = 0.0)
@Serializable data class HealthProcess(val version: String = "", val uptime: Long = 0, val cpu: Double = 0.0, val rss: Long = 0, val goroutines: Int = 0, val files: Int = 0, val filesMax: Long = 0)

@Serializable
data class HealthDatabase(
    val version: String = "", val size: Long = 0, val growDay: Long? = null, val metrics: Long = 0, val audit: Long = 0, val connections: Int = 0,
    val maxConnections: Int = 0, val longestQuery: Double = 0.0, val writing: Boolean = true,
) {
    val other get() = maxOf(0, size - metrics - audit)
}

@Serializable data class HealthPool(val name: String, val used: Int = 0, val max: Int = 0, val waitsHour: Int = 0, val waitsDay: Int = 0) {
    val short get() = name.removePrefix("linager-")
}

@Serializable data class HealthDisk(val key: String, val path: String = "", val total: Long = 0, val free: Long = 0) {
    val freePercent get() = if (total > 0) free.toDouble() / total * 100 else 100.0
}

@Serializable data class HealthAgents(val online: Int = 0, val total: Int = 0)
@Serializable data class HealthSeries(val step: Int = 30, val ts: List<Long> = emptyList(), val cpu: List<Double> = emptyList(), val mem: List<Double> = emptyList())

@Serializable
data class ServerHealth(
    val level: String = "ok", val issues: List<HealthIssue> = emptyList(), val host: HealthHost = HealthHost(), val process: HealthProcess = HealthProcess(),
    val database: HealthDatabase = HealthDatabase(), val pools: List<HealthPool> = emptyList(), val disks: List<HealthDisk>? = null,
    val agents: HealthAgents = HealthAgents(), val windows: Int = 0, val thresholds: HealthThresholds = HealthThresholds(), val history: HealthSeries = HealthSeries(),
) {
    val databaseDisk get() = disks?.firstOrNull { it.key == "database" }
}

class HealthModel(server: AdminServer) : AdminModel(server) {
    var health by mutableStateOf<ServerHealth?>(null)
        private set
    var tab by mutableStateOf("load")
    var period by mutableStateOf("1h")

    /** Something is wrong and the limits say it is to be shown: the dot of the menu. */
    val needsLook get() = health?.let { it.issues.isNotEmpty() && it.thresholds.problems } ?: false

    suspend fun load(quiet: Boolean = false) {
        try {
            val text = send("GET", "api/server/health?period=$period")
            health = try {
                Snake.decodeFromString<ServerHealth>(text)
            } catch (e: IllegalArgumentException) {
                throw LinagerError.BadResponse
            }
            error = null
        } catch (e: LinagerError) {
            if (!quiet) error = Problem.Failed(e)
        }
    }

    suspend fun save(limits: HealthThresholds): Boolean = change({ load(quiet = true) }) { send("PUT", "api/server/health/thresholds", json(limits)) }
}
