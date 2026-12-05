package app.linager.android.core

import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import okio.ByteString.Companion.toByteString

/** A session of the Assistant over its WebSocket. */
interface AssistConnection {
    fun send(frame: ByteArray)
    /** Closes from this side; nothing more is told. */
    fun close()
    /** The computer has sent a beat: from now on a long silence means the way to it is lost. */
    val beats: Boolean
    val silentMillis: Long
}

/** The close of a session that is already open in another Assistant. */
const val ASSIST_BUSY_CODE = 4031
const val ASSIST_BUSY_REASON = "this session is already open in the Assistant"

class SocketAssist(private val events: (AssistEvent) -> Unit, private val now: () -> Long = { System.nanoTime() / 1_000_000 }) : AssistConnection {
    @Volatile private var socket: WebSocket? = null
    @Volatile private var over = false
    @Volatile private var heard = 0L
    @Volatile override var beats = false
        private set

    override val silentMillis: Long get() = now() - heard

    fun listener(opened: () -> Unit, failed: (Throwable, Response?) -> Unit) = object : WebSocketListener() {
        @Volatile private var open = false

        override fun onOpen(webSocket: WebSocket, response: Response) {
            socket = webSocket
            open = true
            heard = now()
            opened()
        }

        override fun onMessage(webSocket: WebSocket, bytes: ByteString) {
            if (over) return
            heard = now()
            if (bytes.size > 0 && (bytes[0].toInt() and 0xff) == AssistFrame.BEAT) beats = true
            val event = AssistProtocol.event(bytes.toByteArray()) ?: return
            if (event is AssistEvent.End) {
                end(event)
                webSocket.close(1000, null)
            } else {
                events(event)
            }
        }

        override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
            end(AssistEvent.Closed(reason, busy = code == ASSIST_BUSY_CODE || reason == ASSIST_BUSY_REASON))
            webSocket.close(1000, null)
        }

        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
            if (!open) failed(t, response) else end(AssistEvent.Closed(describe(t)))
        }
    }

    private fun end(last: AssistEvent) {
        synchronized(this) {
            if (over) return
            over = true
        }
        events(last)
    }

    override fun send(frame: ByteArray) {
        if (!over) socket?.send(frame.toByteString())
    }

    override fun close() {
        synchronized(this) { over = true }
        socket?.close(1000, null)
    }
}
