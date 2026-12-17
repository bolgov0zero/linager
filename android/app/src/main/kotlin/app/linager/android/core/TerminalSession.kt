package app.linager.android.core

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

sealed interface TerminalState {
    data object Connecting : TerminalState
    data object Open : TerminalState
    data class Closed(val reason: String, val lost: Boolean = false) : TerminalState
    data object TooMany : TerminalState
    data class Failed(val error: LinagerError) : TerminalState
}

/** How long the size must stay the same before the server is told. */
private const val SETTLE = 150L

/**
 * One terminal on the screen (ios/App/Terminal/TerminalModel.swift): opens the shell once the size of the screen is known, carries the bytes
 * both ways, tells how it ended. `output` draws on the emulator, `post` brings what the connection says to the thread of the screen, in order.
 */
class TerminalSession(
    private val scope: CoroutineScope,
    private val api: LinagerApi,
    val serverId: String,
    private val output: (ByteArray) -> Unit,
    private val post: (() -> Unit) -> Unit,
) {
    var state by mutableStateOf<TerminalState>(TerminalState.Connecting)
        private set
    /** The account the shell runs as; empty is the default one of the server. */
    var user by mutableStateOf("")
        private set
    var users by mutableStateOf(emptyList<String>())
        private set

    /** The mark of the open shell: a file sent to the folder of the terminal names it (null while there is no shell). */
    val dropMark: String? get() = if (state == TerminalState.Open) connection?.mark?.ifEmpty { null } else null

    /** There is a shell, or one is being opened: the connection is to be held. */
    val live: Boolean get() = state == TerminalState.Connecting && started || state == TerminalState.Open

    private var cols = 0
    private var rows = 0
    private var started by mutableStateOf(false)
    private var connection: TerminalConnection? = null
    private var opening: Job? = null
    private var resizing: Job? = null
    /** What belongs to an earlier shell is dropped: every shell has its number. */
    private var shell = 0

    fun start() {
        scope.launch { users = api.terminalUsers(serverId) }
    }

    /** The screen has (another) size in characters. */
    fun size(cols: Int, rows: Int) {
        if (cols <= 0 || rows <= 0) return
        if (cols == this.cols && rows == this.rows) return
        this.cols = cols
        this.rows = rows
        if (!started) {
            started = true
            connect()
            return
        }
        // a keyboard that slides in changes the size many times: the server is told once, when it has settled
        resizing?.cancel()
        resizing = scope.launch {
            delay(SETTLE)
            connection?.resize(this@TerminalSession.cols, this@TerminalSession.rows)
        }
    }

    /** The person typed something (or pasted it). */
    fun send(bytes: ByteArray) {
        connection?.send(bytes)
    }

    private fun connect() {
        state = TerminalState.Connecting
        val mine = ++shell
        val (c, r) = cols to rows
        opening = scope.launch {
            try {
                val opened = api.openTerminal(serverId, c, r, user) { event -> post { if (mine == shell) receive(event) } }
                if (mine != shell) {
                    opened.close()
                    return@launch
                }
                connection = opened
                if (state == TerminalState.Connecting) state = TerminalState.Open
                // the screen may have changed while the shell was being opened
                if (cols != c || rows != r) opened.resize(cols, rows)
            } catch (e: LinagerError) {
                if (mine == shell) state = TerminalState.Failed(e)
            }
        }
    }

    private fun receive(event: TerminalEvent) {
        when (event) {
            is TerminalEvent.Output -> output(event.bytes)
            is TerminalEvent.Closed -> {
                connection = null
                state = if (event.tooMany) TerminalState.TooMany else TerminalState.Closed(event.reason, event.lost)
            }
        }
    }

    /** Types a snippet into the shell, with the Enter that runs it unless `paste` (then it is only typed, to be changed first). */
    fun run(snippet: Snippet, paste: Boolean) {
        if (state != TerminalState.Open) return
        // a line break of a snippet is an Enter of the keyboard
        val text = snippet.command.replace("\r\n", "\r").replace('\n', '\r').trimEnd('\r')
        send((text + if (paste) "" else "\r").toByteArray())
        scope.launch { api.snippetRan(snippet.id, serverId) }
    }

    suspend fun snippets(): List<Snippet> = api.snippets()

    /** A new shell on the same screen: what was printed stays, for copying. */
    fun reconnect() {
        if (state !is TerminalState.Closed) return
        output("\r\n".toByteArray())
        connect()
    }

    /** A shell as another account: the one that runs is closed and a new one opens on a clean screen. */
    fun switchUser(name: String) {
        if (name == user) return
        close()
        user = name
        // a full reset of the emulator (ESC c), then the scrollback (CSI 3 J) that the reset may leave
        output("\u001Bc\u001B[3J".toByteArray())
        if (started) connect()
    }

    /** Leaves: the shell on the server ends with the connection. */
    fun close() {
        shell++
        opening?.cancel()
        resizing?.cancel()
        connection?.close()
        connection = null
    }
}
