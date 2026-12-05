package app.linager.android.core

import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.TimeUnit
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okio.ByteString
import okio.ByteString.Companion.toByteString

/**
 * One TCP connection to the address of a web resource, carried by the server and its agent as a WebSocket of binary messages (ByteTunnel of
 * the iPhone application). Both directions wait for the slower side: what is not read yet holds the socket back, what is not sent yet holds
 * the writer back.
 */
class SocketTunnel : ByteStream {
    @Volatile private var socket: WebSocket? = null
    @Volatile private var ended = false
    @Volatile private var closed = false
    private val arrived = LinkedBlockingQueue<ByteString>(32)

    fun listener(opened: () -> Unit, failed: (Throwable, Response?) -> Unit) = object : WebSocketListener() {
        @Volatile private var open = false

        override fun onOpen(webSocket: WebSocket, response: Response) {
            socket = webSocket
            open = true
            opened()
        }

        override fun onMessage(webSocket: WebSocket, bytes: ByteString) {
            if (bytes.size == 0) return
            while (!closed && !arrived.offer(bytes, 100, TimeUnit.MILLISECONDS)) Unit
        }

        override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
            ended = true
            webSocket.close(1000, null)
        }

        override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
            if (!open) failed(t, response) else ended = true
        }
    }

    override val input: InputStream = object : InputStream() {
        private var chunk = ByteString.EMPTY
        private var at = 0

        override fun read(): Int {
            val one = ByteArray(1)
            return if (read(one, 0, 1) < 0) -1 else one[0].toInt() and 0xFF
        }

        override fun read(b: ByteArray, off: Int, len: Int): Int {
            if (len == 0) return 0
            while (at >= chunk.size) {
                if (closed) return -1
                // the end is looked at first: what was put in before it is still taken
                val over = ended
                val next = arrived.poll(if (over) 0 else 100, TimeUnit.MILLISECONDS)
                if (next != null) {
                    chunk = next
                    at = 0
                } else if (over) {
                    return -1
                }
            }
            val n = minOf(len, chunk.size - at)
            chunk.copyInto(at, b, off, n)
            at += n
            return n
        }
    }

    override val output: OutputStream = object : OutputStream() {
        override fun write(b: Int) = write(byteArrayOf(b.toByte()), 0, 1)

        override fun write(b: ByteArray, off: Int, len: Int) {
            var from = off
            while (from < off + len) {
                val socket = socket ?: throw IOException("the tunnel is closed")
                while (socket.queueSize() > QUEUE && !closed && !ended) Thread.sleep(5)
                val n = minOf(MESSAGE, off + len - from)
                if (closed || ended || !socket.send(b.toByteString(from, n))) throw IOException("the tunnel is closed")
                from += n
            }
        }
    }

    override fun close() {
        if (closed) return
        closed = true
        arrived.clear()
        socket?.close(1000, null)
    }

    private companion object {
        const val MESSAGE = 32 * 1024
        const val QUEUE = 1024 * 1024L
    }
}
