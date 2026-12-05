package app.linager.android.data

import app.linager.android.core.AssistInput
import app.linager.android.core.RdpEngine
import app.linager.android.core.RdpEvent
import app.linager.android.core.RdpParams

/** What the library of the RDP core calls, on the thread of its session (rdp/src/lib.rs). The names are the ones it looks for. */
interface RdpCallback {
    fun send(data: ByteArray)
    fun connected(width: Int, height: Int)
    fun frame(x: Int, y: Int, w: Int, h: Int, rgba: ByteArray)
    fun ended(text: String)
}

/** The native methods of rdp/src/lib.rs. */
object RdpNative {
    /** False on a phone of a kind the library is not built for. */
    val available: Boolean by lazy { runCatching { System.loadLibrary("linager_rdp_jni") }.isSuccess }

    @JvmStatic external fun start(username: String, password: String, domain: String, destination: String, width: Int, height: Int, callback: RdpCallback): Long
    @JvmStatic external fun feed(handle: Long, data: ByteArray)
    @JvmStatic external fun feedEnd(handle: Long)
    @JvmStatic external fun mouseMove(handle: Long, x: Int, y: Int)
    @JvmStatic external fun mouseButton(handle: Long, button: Int, down: Boolean)
    @JvmStatic external fun wheel(handle: Long, dx: Int, dy: Int)
    @JvmStatic external fun key(handle: Long, scancode: Int, extended: Boolean, down: Boolean)
    @JvmStatic external fun unicode(handle: Long, scalar: Int, down: Boolean)
    @JvmStatic external fun stop(handle: Long)
}

/** One session of the core. The handle is used under the lock, so that nothing reaches a session that has been freed. */
class NativeRdpEngine : RdpEngine {
    private var handle = 0L

    override fun start(params: RdpParams, send: (ByteArray) -> Unit, event: (RdpEvent) -> Unit): Boolean {
        if (!RdpNative.available) return false
        val callback = object : RdpCallback {
            override fun send(data: ByteArray) = send(data)
            override fun connected(width: Int, height: Int) = event(RdpEvent.Connected(width, height))
            override fun frame(x: Int, y: Int, w: Int, h: Int, rgba: ByteArray) = event(RdpEvent.Frame(x, y, w, h, rgba))
            override fun ended(text: String) = event(RdpEvent.Ended(text))
        }
        synchronized(this) {
            handle = RdpNative.start(params.username, params.password, params.domain, params.destination, params.width, params.height, callback)
            return handle != 0L
        }
    }

    private inline fun with(call: (Long) -> Unit) = synchronized(this) { if (handle != 0L) call(handle) }

    override fun feed(data: ByteArray) = with { RdpNative.feed(it, data) }
    override fun feedEnd() = with { RdpNative.feedEnd(it) }

    override fun input(input: AssistInput) = with {
        when (input) {
            is AssistInput.Move -> RdpNative.mouseMove(it, input.x, input.y)
            is AssistInput.Button -> {
                // the pointer is where the finger is before the button goes
                RdpNative.mouseMove(it, input.x, input.y)
                RdpNative.mouseButton(it, input.button, input.down)
            }
            is AssistInput.Wheel -> RdpNative.wheel(it, input.dx, input.dy)
            is AssistInput.Key -> RdpNative.key(it, input.sc, input.ext, input.down)
            is AssistInput.Unicode -> RdpNative.unicode(it, input.scalar, input.down)
            // not a key of the remote desktop: it has its own way (see RemoteSession.ctrlAltDel)
            AssistInput.CtrlAltDel -> {}
        }
    }

    override fun stop() {
        // the stop waits for the thread of the session, whose last callbacks may want the lock: it is not held then
        val ending = synchronized(this) { handle.also { handle = 0 } }
        if (ending != 0L) RdpNative.stop(ending)
    }
}
