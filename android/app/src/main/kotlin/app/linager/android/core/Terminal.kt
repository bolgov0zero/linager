package app.linager.android.core

import kotlinx.serialization.Serializable
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import okio.ByteString.Companion.toByteString

/** What a terminal says: the bytes the shell prints, and the end. */
sealed interface TerminalEvent {
    class Output(val bytes: ByteArray) : TerminalEvent
    /**
     * The shell ended or the connection broke. `tooMany`: the server already has the most terminals it allows. `lost`: nobody said goodbye,
     * the reason is what the network said.
     */
    data class Closed(val reason: String, val tooMany: Boolean = false, val lost: Boolean = false) : TerminalEvent
}

/** A shell of a server. The bytes go both ways; the end is told once. */
interface TerminalConnection {
    /** The mark this terminal was opened with: the server knows the terminal by it, and a file sent to its folder names it. */
    val mark: String get() = ""
    fun send(bytes: ByteArray)
    fun resize(cols: Int, rows: Int)
    /** Closes from this side (the shell on the server ends with the connection); nothing more is told. */
    fun close()
}

/** The close code the server gives when a server already has the most terminals it allows. */
const val TOO_MANY_TERMINALS = 4029

/** The reason of the text frame that ends a stream, `{"closed":"<reason>"}`. */
fun closedReason(text: String): String? {
    @Serializable data class M(val closed: String? = null)
    return runCatching { Wire.decodeFromString<M>(text).closed }.getOrNull()
}

/**
 * The terminal over one WebSocket (`api/servers/{id}/stream?kind=terminal`), pinned like every other connection of the client. Binary frames
 * carry the bytes of the shell both ways, the text frame `{"resize":{"cols":..,"rows":..}}` tells the size of the screen.
 */
class SocketTerminal(private val events: (TerminalEvent) -> Unit, override val mark: String = "") : TerminalConnection {
    @Volatile private var socket: WebSocket? = null
    @Volatile private var over = false

    fun listener(opened: () -> Unit, failed: (Throwable, Response?) -> Unit) = object : WebSocketListener() {
        @Volatile private var open = false

        override fun onOpen(webSocket: WebSocket, response: Response) {
            socket = webSocket
            open = true
            opened()
        }

        override fun onMessage(webSocket: WebSocket, bytes: ByteString) {
            if (!over) events(TerminalEvent.Output(bytes.toByteArray()))
        }

        override fun onMessage(webSocket: WebSocket, text: String) {
            closedReason(text)?.let {
                end(TerminalEvent.Closed(it))
                webSocket.close(1000, null)
            }
        }

        override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
            end(TerminalEvent.Closed(reason, tooMany = code == TOO_MANY_TERMINALS))
            webSocket.close(1000, null)
        }

        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
            if (!open) failed(t, response) else end(TerminalEvent.Closed(describe(t), lost = true))
        }
    }

    private fun end(event: TerminalEvent.Closed) {
        synchronized(this) {
            if (over) return
            over = true
        }
        events(event)
    }

    override fun send(bytes: ByteArray) {
        if (!over && bytes.isNotEmpty()) socket?.send(bytes.toByteString())
    }

    override fun resize(cols: Int, rows: Int) {
        if (!over) socket?.send("""{"resize":{"cols":${maxOf(1, cols)},"rows":${maxOf(1, rows)}}}""")
    }

    override fun close() {
        synchronized(this) { over = true }
        socket?.close(1000, null)
    }
}
