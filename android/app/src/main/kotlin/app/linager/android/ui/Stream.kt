package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import app.linager.android.core.*
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

// The streams of text of a server: the journal, the output of the jobs.

/** Opens a stream and gives its text until it ends; answers with what the server said at the end. Leaving closes it. */
suspend fun ServerUi.follow(stream: ServerStream, opened: () -> Unit = {}, output: (String) -> Unit): String {
    val events = Channel<TerminalEvent>(Channel.UNLIMITED)
    val connection = model.page { api -> api.openStream(id, stream) { events.trySend(it) } }
    try {
        opened()
        val decoder = Utf8Stream()
        for (event in events) {
            when (event) {
                is TerminalEvent.Output -> output(decoder.append(event.bytes))
                is TerminalEvent.Closed -> return event.reason
            }
        }
        return ""
    } finally {
        connection.close()
    }
}

sealed interface StreamPhase {
    data object Connecting : StreamPhase
    data object Open : StreamPhase
    data class Closed(val reason: String) : StreamPhase
    data class Failed(val error: LinagerError) : StreamPhase
}

/** The lines of a stream. What comes is drawn a few times a second, not with every piece. */
class LogModel(private val limit: Int = 2000) {
    private val buffer = mutableListOf("")
    private val pending = StringBuilder()
    /** The number of the first line kept: it names the rows of the list. */
    private var first = 0
    var version by mutableIntStateOf(0)
        private set
    var phase by mutableStateOf<StreamPhase>(StreamPhase.Connecting)

    val size: Int get() = buffer.size
    fun line(i: Int) = buffer.getOrElse(i) { "" }
    fun key(i: Int) = first + i
    val text get() = buffer.joinToString("\n")

    fun reset() {
        buffer.clear()
        buffer.add("")
        pending.setLength(0)
        first = 0
        phase = StreamPhase.Connecting
        version++
    }

    fun feed(piece: String) {
        pending.append(piece)
    }

    fun flush() {
        if (pending.isEmpty()) return
        LogText.append(pending.toString(), buffer, Int.MAX_VALUE)
        pending.setLength(0)
        if (buffer.size > limit) {
            val cut = buffer.size - limit
            buffer.subList(0, cut).clear()
            first += cut
        }
        version++
    }

    /** Reads a stream into the lines until it ends. */
    suspend fun read(ui: ServerUi, stream: ServerStream) = coroutineScope {
        val draw = launch {
            while (true) {
                delay(150)
                flush()
            }
        }
        try {
            val reason = ui.follow(stream, { phase = StreamPhase.Open }) { feed(it) }
            flush()
            phase = StreamPhase.Closed(reason)
        } catch (e: LinagerError) {
            flush()
            phase = StreamPhase.Failed(e)
        } finally {
            draw.cancel()
        }
    }
}

/** The text of a stream; it stays at its end until the person scrolls away. */
@Composable
fun LogBox(log: LogModel, follow: Boolean, stopped: () -> Unit, modifier: Modifier = Modifier) {
    val list = rememberLazyListState()
    val version = log.version
    LaunchedEffect(version, follow) { if (follow && log.size > 0) list.scrollToItem(log.size - 1) }
    Box(
        modifier.padding(horizontal = 10.dp).background(theme.term, rounded(16)).pointerInput(Unit) {
            // a finger that moves the text stops the following
            awaitEachGesture {
                val down = awaitFirstDown(requireUnconsumed = false, pass = PointerEventPass.Initial)
                while (true) {
                    val event = awaitPointerEvent(PointerEventPass.Initial)
                    val change = event.changes.firstOrNull { it.id == down.id } ?: break
                    if (!change.pressed) break
                    if (change.position.y - down.position.y > viewConfiguration.touchSlop) {
                        stopped()
                        break
                    }
                }
            }
        },
    ) {
        SelectionContainer {
            LazyColumn(Modifier.fillMaxSize(), list, contentPadding = PaddingValues(10.dp)) {
                // the version is read so that the last line is drawn again when it grows
                if (version >= 0) items(log.size, key = { log.key(it) }) { Txt(log.line(it).ifEmpty { " " }, 11.5f, theme.fg2, mono = true) }
            }
        }
        val phase = log.phase
        if (phase is StreamPhase.Connecting) Txt("…", 24f, theme.mute, Modifier.align(Alignment.Center))
        if (phase is StreamPhase.Failed) {
            Column(Modifier.align(Alignment.Center).padding(24.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Icon("alert", 36, theme.mute)
                Txt(errorText(phase.error), 13.5f, theme.mute, align = TextAlign.Center)
            }
        }
    }
}

/** A job whose output is shown in a sheet. */
data class StreamJob(val title: String, val stream: ServerStream, val isLog: Boolean = false)

@Composable
fun StreamSheet(ui: ServerUi, job: StreamJob, close: () -> Unit, finished: () -> Unit = {}) {
    val log = remember(job) { LogModel() }
    var follow by remember(job) { mutableStateOf(true) }
    LaunchedEffect(job) {
        log.read(ui, job.stream)
        if (!job.isLog) finished()
    }
    val status = when (val phase = log.phase) {
        StreamPhase.Connecting -> L("srv.log.connecting")
        StreamPhase.Open -> if (job.isLog) "" else L("srv.job.running")
        is StreamPhase.Closed -> phase.reason.ifEmpty { L("srv.job.ended") }
        is StreamPhase.Failed -> errorText(phase.error)
    }
    SheetFrame(job.title, close, status, large = true, scrolls = false, footer = { ShortButton(L("common.close"), onClick = close) }) {
        LogBox(log, follow, { follow = false }, Modifier.fillMaxSize())
    }
}

@Composable
fun LogsPage(ui: ServerUi) {
    val log = remember { LogModel() }
    val context = LocalContext.current
    var field by remember { mutableStateOf("") }
    var unit by remember { mutableStateOf("") }
    var priority by remember { mutableStateOf(ui.state.recall("srv.log.priority", "6").toIntOrNull() ?: 6) }
    var kernel by remember { mutableStateOf(false) }
    var follow by remember { mutableStateOf(true) }
    val owner = context as? LifecycleOwner
    // the unit is taken when the typing stops
    LaunchedEffect(field) {
        if (field.isNotEmpty()) delay(800)
        unit = field.trim()
    }
    LaunchedEffect(unit, priority, kernel) {
        suspend fun run() {
            log.reset()
            follow = true
            log.read(ui, ServerStream.Logs(unit, priority, kernel, 200))
            awaitCancellation()
        }
        // Android cuts the connections of an application in the background: the journal is opened anew on the way back
        if (owner == null) run() else owner.lifecycle.repeatOnLifecycle(Lifecycle.State.STARTED) { run() }
    }
    Column(Modifier.fillMaxSize().navigationBarsPadding().padding(bottom = 10.dp)) {
        InlineSearch(field, L("srv.log.unit")) { field = it }
        ToolChips(listOf(7 to L("srv.log.p7"), 6 to L("srv.log.p6"), 4 to L("srv.log.p4"), 3 to L("srv.log.p3")), priority) {
            priority = it
            ui.state.keep("srv.log.priority", "$it")
        }
        Row(Modifier.padding(horizontal = 14.dp, vertical = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Chip(L("srv.log.kernel"), kernel, icon = "cpu") { kernel = !kernel }
            Chip(L("srv.log.follow"), follow, icon = "down") { follow = true }
            Box(
                Modifier.size(34.dp).background(theme.chip, Capsule).press(Capsule) {
                    copyText(context, log.text.takeLast(100_000))
                    ui.say(L("common.copied"))
                },
                contentAlignment = Alignment.Center,
            ) { Icon("copy", 16, theme.chipFg) }
            val status = when (log.phase) {
                StreamPhase.Connecting -> L("srv.log.connecting")
                StreamPhase.Open -> "journalctl"
                is StreamPhase.Closed -> L("srv.log.closed")
                is StreamPhase.Failed -> ""
            }
            Txt(status, 12.5f, theme.mute, Modifier.weight(1f), lines = 1, align = TextAlign.End)
        }
        LogBox(log, follow, { follow = false }, Modifier.fillMaxWidth().weight(1f))
    }
}
