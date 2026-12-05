package app.linager.android.core

import kotlinx.serialization.Serializable

// The streams of text of a server and what is read out of them (ios/Sources/LinagerKit: ServerStream, AptStream, LogStream).

sealed interface ServerStream {
    data class Logs(val unit: String, val priority: Int, val kernel: Boolean, val lines: Int = 200) : ServerStream
    /** "update", "upgrade", "security", or "packages" with their names. */
    data class Apt(val mode: String, val names: List<String> = emptyList()) : ServerStream
    data class WinUpdate(val ids: List<String>) : ServerStream
    data class DockerLogs(val container: String) : ServerStream
    data class DockerPull(val image: String) : ServerStream
    data class DockerUpdate(val containers: List<String>) : ServerStream

    /** The query of the address; null for a value that may not go into one. */
    fun query(): List<Pair<String, String>>? {
        fun ok(pattern: String, value: String) = Regex(pattern).matches(value)
        return when (this) {
            is Logs -> {
                if (unit.isNotEmpty() && !ok("[A-Za-z0-9:_.@-]{1,120}", unit)) return null
                buildList {
                    add("kind" to "logs")
                    add("lines" to "${lines.coerceIn(1, 1000)}")
                    add("priority" to "${priority.coerceIn(0, 7)}")
                    if (unit.isNotEmpty()) add("unit" to unit)
                    if (kernel) add("kernel" to "1")
                }
            }
            is DockerLogs -> if (container.isEmpty() || container.length > 128) null else listOf("kind" to "docker-logs", "container" to container, "lines" to "200")
            is DockerPull -> if (!ok("[A-Za-z0-9][A-Za-z0-9._:/@-]{0,255}", image)) null else listOf("kind" to "docker-pull", "image" to image)
            is DockerUpdate -> when {
                containers.isEmpty() || containers.size > 100 || !containers.all { ok("[A-Za-z0-9][A-Za-z0-9_.-]{0,127}", it) } -> null
                containers.size == 1 -> listOf("kind" to "docker-update", "container" to containers[0])
                else -> listOf("kind" to "docker-update", "containers" to containers.joinToString(","))
            }
            is WinUpdate -> if (ids.size > 200 || !ids.all { ok("[0-9a-fA-F-]{36}", it) }) null
            else listOf("kind" to "winupdate") + if (ids.isEmpty()) emptyList() else listOf("ids" to ids.joinToString(","))
            is Apt -> when {
                mode != "packages" -> listOf("kind" to "apt", "mode" to mode)
                names.isEmpty() || !names.all { ok("[a-z0-9][a-z0-9+.:~-]{0,100}", it) } -> null
                else -> listOf("kind" to "apt", "mode" to "packages", "names" to names.joinToString(","))
            }
        }
    }
}

/** The bytes of a stream as text: a letter cut between two pieces waits for its rest. */
class Utf8Stream {
    private var pending = ByteArray(0)

    fun append(data: ByteArray): String {
        pending += data
        var cut = pending.size
        for (back in 0 until minOf(3, pending.size)) {
            val byte = pending[pending.size - 1 - back].toInt() and 0xff
            if (byte and 0xC0 == 0x80) continue
            val needed = if (byte >= 0xF0) 4 else if (byte >= 0xE0) 3 else if (byte >= 0xC0) 2 else 1
            if (needed > back + 1) cut = pending.size - 1 - back
            break
        }
        val head = pending.copyOfRange(0, cut)
        pending = pending.copyOfRange(cut, pending.size)
        return String(head, Charsets.UTF_8)
    }
}

object LogText {
    private val colours = Regex("\u001B\\[[0-9;?]*[ -/]*[@-~]")

    /** No colour codes, and of a line rewritten by carriage returns only what is left on it. */
    fun clean(text: String): String {
        var s = text.replace("\r\n", "\n").replace(colours, "")
        if ('\r' in s) s = s.split('\n').joinToString("\n") { line -> line.split('\r').lastOrNull { it.isNotEmpty() }.orEmpty() }
        return s
    }

    fun append(text: String, lines: MutableList<String>, limit: Int) {
        if (text.isEmpty()) return
        val parts = clean(text).split('\n')
        if (lines.isEmpty()) lines.add("")
        lines[lines.lastIndex] = lines.last() + parts.first()
        lines.addAll(parts.drop(1))
        while (lines.size > limit) lines.removeAt(0)
    }
}

enum class PackageState { QUEUED, RUNNING, DONE, ERROR, SKIPPED }

private val PackageState.isFinal get() = this == PackageState.DONE || this == PackageState.ERROR || this == PackageState.SKIPPED

sealed interface RunEvent {
    data class Queue(val packages: List<AptPackage>) : RunEvent
    data class Package(val name: String, val state: PackageState, val message: String = "") : RunEvent
    data class Progress(val stage: String, val pct: Int) : RunEvent
}

/** The marks of the agent among the text of apt: a line that starts with the record separator is a JSON of what goes on. */
class AptStreamParser {
    private var pending = ""

    fun feed(chunk: String): Pair<String, List<RunEvent>> {
        var data = pending + chunk
        pending = ""
        val text = StringBuilder()
        val events = mutableListOf<RunEvent>()
        while (true) {
            val start = data.indexOf('\u001E')
            if (start < 0) break
            text.append(data, 0, start)
            val end = data.indexOf('\n', start + 1)
            if (end < 0) {
                pending = data.substring(start)
                return text.toString() to events
            }
            decode(data.substring(start + 1, end))?.let { events.add(it) }
            data = data.substring(end + 1)
        }
        text.append(data)
        return text.toString() to events
    }

    @Serializable
    private data class Raw(val t: String = "", val name: String = "", val state: String = "", val msg: String = "", val stage: String = "", val pct: Int = 0, val pkgs: List<AptPackage> = emptyList())

    private fun decode(line: String): RunEvent? {
        val r = runCatching { Wire.decodeFromString<Raw>(line) }.getOrNull() ?: return null
        return when (r.t) {
            "queue" -> RunEvent.Queue(r.pkgs)
            "pkg" -> PackageState.entries.firstOrNull { it.name.lowercase() == r.state }?.takeIf { r.name.isNotEmpty() }?.let { RunEvent.Package(r.name, it, r.msg) }
            "progress" -> if (r.stage.isEmpty()) null else RunEvent.Progress(r.stage, r.pct.coerceIn(0, 100))
            else -> null
        }
    }
}

/** Windows Update says what it does in words: the list it found, the stage, the result of every update. */
class WinUpdateStreamParser {
    private var partial = ""
    private var listing = false
    private var titles = mutableListOf<String>()

    fun feed(chunk: String): List<RunEvent> {
        partial += chunk.replace("\r\n", "\n").replace("\r", "\n")
        val events = mutableListOf<RunEvent>()
        while (true) {
            val nl = partial.indexOf('\n')
            if (nl < 0) break
            events += handle(partial.substring(0, nl))
            partial = partial.substring(nl + 1)
        }
        return events
    }

    private fun handle(line: String): List<RunEvent> {
        val trimmed = line.trim()
        if (trimmed.startsWith("Found ") && trimmed.endsWith("update(s).")) {
            listing = true
            titles = mutableListOf()
            return emptyList()
        }
        if (listing && line.startsWith("  ") && trimmed.isNotEmpty() && " -> result " !in line) {
            titles.add(trimmed)
            return listOf(RunEvent.Queue(listOf(AptPackage(trimmed))))
        }
        if (trimmed == "Downloading...") {
            listing = false
            return listOf(RunEvent.Progress("download", -1)) + titles.map { RunEvent.Package(it, PackageState.RUNNING) }
        }
        if (trimmed == "Installing...") {
            listing = false
            return listOf(RunEvent.Progress("install", -1))
        }
        val at = trimmed.indexOf(" -> result ")
        if (at >= 0) {
            val title = trimmed.substring(0, at)
            val rest = trimmed.substring(at + " -> result ".length)
            val code = rest.takeWhile { it.isDigit() }.toIntOrNull() ?: 0
            return listOf(if (code == 2 || code == 3) RunEvent.Package(title, PackageState.DONE) else RunEvent.Package(title, PackageState.ERROR, rest))
        }
        return emptyList()
    }
}

/** What a run of updates has done so far. A state does not go back. */
data class UpdateProgress(
    val order: List<String> = emptyList(), val states: Map<String, PackageState> = emptyMap(), val info: Map<String, AptPackage> = emptyMap(),
    val messages: Map<String, String> = emptyMap(), val stage: String = "", val pct: Int = 0, val error: String = "",
) {
    fun apply(event: RunEvent): UpdateProgress = when (event) {
        is RunEvent.Queue -> {
            val fresh = event.packages.filter { it.name !in states }.distinctBy { it.name }
            copy(order = order + fresh.map { it.name }, states = states + fresh.associate { it.name to PackageState.QUEUED }, info = info + fresh.associateBy { it.name })
        }
        is RunEvent.Package -> if (states[event.name]?.isFinal == true) this else copy(
            order = if (event.name in states) order else order + event.name, states = states + (event.name to event.state),
            messages = if (event.message.isEmpty()) messages else messages + (event.name to event.message),
        )
        is RunEvent.Progress -> copy(stage = event.stage, pct = event.pct)
    }

    /** apt names its own errors in lines that start with "E: ". */
    fun note(text: String): UpdateProgress = text.split('\n').lastOrNull { it.startsWith("E: ") }?.let { copy(error = it.drop(3)) } ?: this

    val total get() = order.size
    val done get() = states.values.count { it == PackageState.DONE }
    val failed get() = states.values.count { it == PackageState.ERROR || it == PackageState.SKIPPED }
    val hasFailure get() = failed > 0 || error.isNotEmpty()
}
