package app.linager.android.ui

import android.media.Image
import android.media.MediaCodec
import android.media.MediaCodecList
import android.media.MediaFormat
import android.os.Build
import app.linager.android.core.AssistVideo

/**
 * The VP9 stream of the Assistant, decoded by the system (MediaCodec) into plain pixels: the picture is a bitmap the surface moves and zooms,
 * the same as with tiles. Used by one thread at a time.
 */
class Vp9Decoder {
    private var codec: MediaCodec? = null
    private var width = 0
    private var height = 0
    private var time = 0L
    private val info = MediaCodec.BufferInfo()
    var pixels = IntArray(0)
        private set

    fun close() {
        codec?.let { runCatching { it.stop() }; runCatching { it.release() } }
        codec = null
        width = 0
        height = 0
    }

    /**
     * Puts one frame in and takes what has come out into [pixels] (ARGB, width by height of the frame). False when the stream cannot be read
     * from here: a key frame is then needed. A decoder that is still holding its frame says true and leaves the pixels as they were.
     */
    fun decode(frame: AssistVideo, drawn: () -> Unit): Boolean = try {
        if (codec == null || frame.w != width || frame.h != height) {
            if (!frame.key) false else {
                open(frame.w, frame.h)
                feed(frame, drawn)
            }
        } else {
            feed(frame, drawn)
        }
    } catch (e: Exception) {
        // a decoder that failed is not used again: the next key frame makes another
        close()
        false
    }

    private fun open(w: Int, h: Int) {
        close()
        val format = MediaFormat.createVideoFormat(MIME, w, h)
        if (Build.VERSION.SDK_INT >= 30) format.setInteger(MediaFormat.KEY_LOW_LATENCY, 1)
        codec = MediaCodec.createDecoderByType(MIME).apply {
            configure(format, null, null, 0)
            start()
        }
        width = w
        height = h
        pixels = IntArray(w * h)
    }

    private fun feed(frame: AssistVideo, drawn: () -> Unit): Boolean {
        val c = codec ?: return false
        val input = c.dequeueInputBuffer(100_000)
        if (input < 0) return false
        c.getInputBuffer(input)!!.apply { clear(); put(frame.data) }
        time += 1000
        c.queueInputBuffer(input, 0, frame.data.size, time, 0)
        var wait = 30_000L
        while (true) {
            val out = c.dequeueOutputBuffer(info, wait)
            if (out >= 0) {
                c.getOutputImage(out)?.use { image ->
                    convert(image)
                    drawn()
                }
                c.releaseOutputBuffer(out, false)
                wait = 0
            } else if (out != MediaCodec.INFO_OUTPUT_FORMAT_CHANGED) {
                return true
            }
        }
    }

    /** YUV 4:2:0 (BT.709, studio range) into ARGB, in two halves side by side. */
    private fun convert(image: Image) {
        val crop = image.cropRect
        val w = minOf(width, crop.width())
        val h = minOf(height, crop.height())
        val y = image.planes[0]
        val u = image.planes[1]
        val v = image.planes[2]
        val rows = { from: Int, to: Int ->
            val ys = ByteArray(w)
            val us = ByteArray((w + 1) / 2 * u.pixelStride)
            val vs = ByteArray((w + 1) / 2 * v.pixelStride)
            val yb = y.buffer.duplicate()
            val ub = u.buffer.duplicate()
            val vb = v.buffer.duplicate()
            for (row in from until to) {
                yb.position((crop.top + row) * y.rowStride + crop.left * y.pixelStride)
                if (y.pixelStride == 1) yb.get(ys, 0, w) else for (x in 0 until w) ys[x] = yb.get(yb.position() + x * y.pixelStride)
                val chroma = (crop.top + row) / 2
                ub.position(chroma * u.rowStride + crop.left / 2 * u.pixelStride)
                ub.get(us, 0, minOf(us.size, ub.remaining()))
                vb.position(chroma * v.rowStride + crop.left / 2 * v.pixelStride)
                vb.get(vs, 0, minOf(vs.size, vb.remaining()))
                var at = row * width
                for (x in 0 until w) {
                    val l = 298 * ((ys[x].toInt() and 0xff) - 16) + 128
                    val d = (us[(x shr 1) * u.pixelStride].toInt() and 0xff) - 128
                    val e = (vs[(x shr 1) * v.pixelStride].toInt() and 0xff) - 128
                    val r = ((l + 459 * e) shr 8).coerceIn(0, 255)
                    val g = ((l - 55 * d - 136 * e) shr 8).coerceIn(0, 255)
                    val b = ((l + 541 * d) shr 8).coerceIn(0, 255)
                    pixels[at++] = (0xff shl 24) or (r shl 16) or (g shl 8) or b
                }
            }
        }
        val half = Thread { rows(h / 2, h) }
        half.start()
        rows(0, h / 2)
        half.join()
    }

    companion object {
        private const val MIME = "video/x-vnd.on2.vp9"

        /** Whether the phone has a VP9 decoder (every certified phone does). */
        fun available(): Boolean = runCatching {
            MediaCodecList(MediaCodecList.REGULAR_CODECS).findDecoderForFormat(MediaFormat.createVideoFormat(MIME, 1920, 1080)) != null
        }.getOrDefault(false)
    }
}
