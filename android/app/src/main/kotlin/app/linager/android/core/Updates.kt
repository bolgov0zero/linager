package app.linager.android.core

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// The updates of the server and its agents (ios/Sources/LinagerKit/Updates.swift): the answers of `api/updates`.

@Serializable
data class UpdateStep(
    val id: String = "", val state: String = "", @SerialName("started_ms") val startedMs: Long = 0, @SerialName("finished_ms") val finishedMs: Long = 0,
)

@Serializable
data class ServerRun(
    @SerialName("run_id") val runId: String = "", val state: String = "", val steps: List<UpdateStep> = emptyList(), val from: String = "",
    val to: String = "", val error: String = "", @SerialName("started_at") val startedAt: Long = 0, @SerialName("finished_at") val finishedAt: Long = 0,
) {
    val isRunning get() = state == "running"
    val hasOutcome get() = state == "done" || state == "failed" || state == "rolled_back"
}

@Serializable data class Migrations(val applied: Int = 0, val shipped: Int = 0, val pending: Int = 0)

@Serializable
data class UpdateServer(
    val current: String = "", val available: String? = null, @SerialName("checked_at") val checkedAt: Long = 0,
    @SerialName("check_error") val checkError: String = "", val notes: List<String> = emptyList(), @SerialName("notes_version") val notesVersion: String? = null,
    @SerialName("db_migrations") val migrations: Migrations = Migrations(), @SerialName("last_backup") val lastBackup: Long = 0, val source: String = "",
    @SerialName("can_update") val canUpdate: Boolean = false, @SerialName("update_run") val run: ServerRun = ServerRun(),
) {
    val hasNewer get() = !available.isNullOrEmpty() && available != current
}

@Serializable
data class CachedRelease(
    val version: String = "", val size: Long = 0, @SerialName("downloaded_at") val downloadedAt: Long = 0, val verified: Boolean = false,
    val downloaded: Boolean = false,
)

@Serializable data class AgentStep(val id: String = "", val state: String = "", val detail: String = "")

@Serializable
data class UpdateAgent(
    val id: String, val name: String = "", val os: String = "", val address: String = "", val version: String = "", val status: String = "",
    val online: Boolean = false, val target: String? = null, val step: Int = 0, @SerialName("steps_total") val stepsTotal: Int = 0,
    @SerialName("step_id") val stepId: String? = null, val message: String = "", val manual: Boolean = false, val steps: List<AgentStep> = emptyList(),
    @SerialName("rollback_at") val rollbackAt: Long = 0,
) {
    val isWindows get() = os.lowercase().contains("windows")
    val isMac get() = os.lowercase().startsWith("macos")
    val canUpdate get() = (status == "available" || status == "failed") && online && !manual
    val isBusy get() = status == "updating" || status == "queued" || status == "rollback"
    val isProblem get() = status == "failed" || !online
    val progress get() = if (stepsTotal > 0) minOf(1f, step.toFloat() / stepsTotal) else 0f
}

@Serializable data class Rollout(val state: String = "", val mode: String = "", @SerialName("stop_on_error") val stopOnError: Boolean = false, val version: String = "")

@Serializable
data class UpdateHistory(
    val id: Long, val ts: Long = 0, val kind: String = "", val from: String = "", val to: String = "", val status: String = "", val detail: String = "",
)

@Serializable
data class UpdatesInfo(
    val channel: String = "stable", val server: UpdateServer = UpdateServer(), val cache: List<CachedRelease> = emptyList(),
    @SerialName("cache_prunable") val cachePrunable: Int = 0, val agents: List<UpdateAgent> = emptyList(), val rollout: Rollout? = null,
    val history: List<UpdateHistory> = emptyList(), @SerialName("agents_target") val agentsTarget: String = "",
    @SerialName("latest_known") val latestKnown: String? = null,
) {
    val agentsToUpdate get() = agents.filter { it.canUpdate }
    val agentsBusy get() = agents.filter { it.isBusy }
    val agentsWithProblems get() = agents.filter { it.isProblem }
    val rolloutRunning get() = rollout?.state == "running"
    val isBusy get() = server.run.isRunning || rolloutRunning || agentsBusy.isNotEmpty()
}

enum class RolloutMode(val wire: String) { FIRST_THEN_REST("first_then_rest"), ONE_BY_ONE("one_by_one"), ALL("all") }

enum class AgentFilter {
    ALL, NEED, PROBLEMS;

    fun passes(a: UpdateAgent) = when (this) {
        ALL -> true
        NEED -> a.canUpdate || a.isBusy
        PROBLEMS -> a.isProblem
    }
}

/** "v1.2.3" from "1.2.3" or "v1.2.3"; nothing from nothing. */
fun versionLabel(version: String?): String {
    val bare = version.orEmpty().removePrefix("v").removePrefix("V")
    return if (bare.isEmpty()) "" else "v$bare"
}

@Serializable
data class RolloutRequest(
    val all: Boolean? = null, @SerialName("server_ids") val serverIds: List<String>? = null, val mode: String, @SerialName("stop_on_error") val stopOnError: Boolean,
)
