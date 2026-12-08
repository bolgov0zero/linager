package app.linager.qs

import android.content.Context
import android.os.Build
import android.provider.Settings
import android.util.Log
import org.json.JSONObject
import java.io.DataInputStream
import java.io.DataOutputStream
import java.io.File
import java.io.IOException
import java.util.concurrent.Executors
import kotlin.concurrent.thread

/**
 * The core: the Go program of Quick Support, started from the native libraries of the package. The two talk over its input and
 * output with frames of a length (4 bytes), a type and a payload (agent/qsbridge.go).
 */
class Core(context: Context, private val listener: Listener) {
    interface Listener {
        fun status(state: String)
        fun ask(name: String)
        fun askEnd()
        fun session(name: String)
        /** [whole]: give the picture even if it has not changed. */
        fun grab(whole: Boolean)
        fun input(input: Input)
        fun clipboard(text: String)
        /** The core ended by itself; 3: the package carries no connection. */
        fun ended(code: Int)
    }

    private val process: Process
    private val out: DataOutputStream
    private val writer = Executors.newSingleThreadExecutor()

    @Volatile private var closed = false

    init {
        val info = context.applicationInfo
        val program = File(info.nativeLibraryDir, "liblinagerqs.so").path
        val command = mutableListOf(program, "-apk", info.sourceDir, "-name", phoneName(context), "-os", "Android ${Build.VERSION.RELEASE}")
        if (Mode.VIEW) command += "-view" // the helper is told that they can only point
        process = ProcessBuilder(command).start()
        out = DataOutputStream(process.outputStream.buffered(1 shl 16))
        thread(name = "qs-log") { runCatching { process.errorStream.bufferedReader().forEachLine { Log.i(TAG, it) } } }
        thread(name = "qs-read") { read() }
    }

    private fun read() {
        try {
            val input = DataInputStream(process.inputStream.buffered())
            while (true) {
                val length = input.readInt()
                if (length < 1 || length > 1 shl 20) throw IOException("bad frame of $length bytes")
                val type = input.readUnsignedByte()
                val data = ByteArray(length - 1).also { input.readFully(it) }
                take(type, if (data.isEmpty()) JSONObject() else JSONObject(String(data, Charsets.UTF_8)))
            }
        } catch (e: Exception) {
            if (!closed) Log.w(TAG, "the core: ${e.message}")
        }
        val code = process.waitFor()
        if (!closed) listener.ended(code)
    }

    private fun take(type: Int, v: JSONObject) {
        when (type) {
            64 -> listener.status(v.optString("state"))
            65 -> listener.ask(v.optString("name"))
            66 -> listener.askEnd()
            67 -> listener.session(v.optString("name"))
            68 -> listener.grab(v.optBoolean("whole"))
            69 -> listener.input(
                Input(
                    v.optString("t"), v.optInt("x"), v.optInt("y"), v.optInt("b"), v.optBoolean("d"),
                    v.optInt("dx"), v.optInt("dy"), v.optInt("sc"), v.optBoolean("ext"),
                ),
            )
            70 -> listener.clipboard(v.optString("text"))
        }
    }

    private fun send(type: Int, head: ByteArray = ByteArray(0), body: ByteArray = ByteArray(0)) {
        if (closed) return
        writer.execute {
            try {
                out.writeInt(1 + head.size + body.size)
                out.writeByte(type)
                out.write(head)
                out.write(body)
                out.flush()
            } catch (e: IOException) {
                Log.w(TAG, "the core does not listen: ${e.message}")
            }
        }
    }

    fun answer(allow: Boolean) = send(1, JSONObject().put("allow", allow).toString().toByteArray())

    fun disconnect() = send(2)

    /** The picture asked for: rows of RGBA without gaps. */
    fun frame(width: Int, height: Int, pixels: ByteArray) {
        val head = java.nio.ByteBuffer.allocate(8).putInt(width).putInt(height).array()
        send(3, head, pixels)
    }

    fun same() = send(4)

    /** Ends the core: closing its input makes it say goodbye to the server and leave. */
    fun close() {
        if (closed) return
        closed = true
        writer.execute { runCatching { out.close() } }
        writer.shutdown()
        thread(name = "qs-end") {
            if (!process.waitFor(5, java.util.concurrent.TimeUnit.SECONDS)) process.destroyForcibly()
        }
    }

    companion object {
        const val TAG = "LinagerQS"

        /** The name the helper finds the phone by in their list. */
        fun phoneName(context: Context): String =
            Settings.Global.getString(context.contentResolver, Settings.Global.DEVICE_NAME)?.takeIf { it.isNotBlank() }
                ?: "${Build.MANUFACTURER} ${Build.MODEL}"
    }
}
