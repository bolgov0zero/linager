package app.linager.android.core

import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import okio.ByteString.Companion.toByteString

// The remote desktop (RDP) of a Windows computer (ios/Sources/LinagerKit: Rdp, RdpConnection). The protocol itself is the core written in Rust
// (ios/rdp); here is what the rest of the application knows about it.

/** `destination`: "address:port" of the computer as the server knows it. The password stays in memory only. */
data class RdpParams(val username: String, val password: String, val domain: String = "", val destination: String, val width: Int = 1280, val height: Int = 720) {
    // a password does not belong in a log
    override fun toString() = "RdpParams($username@$destination ${width}x$height)"
}

sealed interface RdpEvent {
    data class Connected(val width: Int, val height: Int) : RdpEvent
    /** A changed rectangle of the picture: RGBA, rows packed. */
    class Frame(val x: Int, val y: Int, val w: Int, val h: Int, val rgba: ByteArray) : RdpEvent
    /** The core has ended the session; an empty text is a plain end. */
    data class Ended(val text: String) : RdpEvent
    /** The session is over. `limit`: the server refused a second remote desktop of the computer. */
    data class Closed(val reason: String, val limit: Boolean = false) : RdpEvent
}

/** The RDP core. `send` carries a message to the WebSocket of the server; both callbacks may come from any thread. */
interface RdpEngine {
    fun start(params: RdpParams, send: (ByteArray) -> Unit, event: (RdpEvent) -> Unit): Boolean
    /** A message from the WebSocket. */
    fun feed(data: ByteArray)
    fun feedEnd()
    fun input(input: AssistInput)
    /** Ends the session and frees it. Blocks until the core has stopped, so it is not called from the callbacks. */
    fun stop()
}

interface RdpConnection {
    fun input(input: AssistInput)
    /** Closes from this side; nothing more is told. */
    fun close()
}

const val RDP_LIMIT_CODE = 4030
const val RDP_LIMIT_REASON = "a remote desktop of this server is already open"

/** The core on one side, the WebSocket of the server (RDCleanPath) on the other. */
class RdpLink(
    private val engine: RdpEngine,
    private val params: RdpParams,
    private val events: (RdpEvent) -> Unit,
    /** The core is stopped away from the threads that call it. */
    private val later: (() -> Unit) -> Unit = { Thread(it, "linager-rdp-stop").start() },
) : RdpConnection {
    @Volatile private var socket: WebSocket? = null
    @Volatile private var over = false
    @Volatile private var reason = ""
    @Volatile private var limit = false
    private var stopped = false
    var started = false
        private set

    fun listener(opened: () -> Unit, failed: (Throwable, Response?) -> Unit) = object : WebSocketListener() {
        @Volatile private var open = false

        override fun onOpen(webSocket: WebSocket, response: Response) {
            socket = webSocket
            open = true
            started = engine.start(params, send = { socket?.send(it.toByteString()) }, event = ::told)
            opened()
        }

        override fun onMessage(webSocket: WebSocket, bytes: ByteString) {
            if (!over) engine.feed(bytes.toByteArray())
        }

        override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
            this@RdpLink.reason = reason
            limit = code == RDP_LIMIT_CODE || reason == RDP_LIMIT_REASON
            webSocket.close(1000, null)
            engine.feedEnd()
        }

        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
            if (!open) failed(t, response) else {
                if (reason.isEmpty()) reason = describe(t)
                engine.feedEnd()
            }
        }
    }

    private fun told(event: RdpEvent) {
        if (over) return
        if (event !is RdpEvent.Ended) {
            events(event)
            return
        }
        end(RdpEvent.Closed(if (limit) reason else event.text.ifEmpty { reason }, limit))
    }

    private fun end(last: RdpEvent?) {
        synchronized(this) {
            if (over) return
            over = true
        }
        if (last != null) events(last)
        socket?.close(1000, null)
        stop()
    }

    private fun stop() {
        synchronized(this) {
            if (stopped) return
            stopped = true
        }
        later { engine.stop() }
    }

    override fun input(input: AssistInput) {
        if (!over) engine.input(input)
    }

    override fun close() = end(null)
}

/**
 * What a typed text becomes for a remote desktop. A sign of the US layout is a key (a shortcut, a game, a program that reads keys takes it);
 * any other goes as the character itself, which RDP carries, so there is no clipboard in between as in the Assistant.
 */
object RdpTyping {
    fun steps(text: String, modifiers: Set<PcModifier> = emptySet()): List<AssistInput> {
        val out = mutableListOf<AssistInput>()
        var held = modifiers
        val plain = text.replace("\r\n", "\n")
        var i = 0
        while (i < plain.length) {
            val point = plain.codePointAt(i)
            i += Character.charCount(point)
            val key = when (point) {
                '\n'.code, '\r'.code -> ScanCodes.ENTER
                '\t'.code -> ScanCodes.TAB
                8, 127 -> ScanCodes.BACKSPACE
                else -> if (point < 0x10000) ScanCodes.of(point.toChar()) else null
            }
            if (key != null) out.addAll(press(key, held))
            else {
                out.add(AssistInput.Unicode(point, true))
                out.add(AssistInput.Unicode(point, false))
            }
            held = emptySet()
        }
        return out
    }

    /** A key with the modifiers held around it. */
    fun press(key: KeyStroke, modifiers: Set<PcModifier> = emptySet()): List<AssistInput> =
        AssistTyping.press(key, modifiers).mapNotNull { (it as? AssistTyping.Step.Input)?.input }
}
