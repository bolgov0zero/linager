package app.linager.qs

import android.content.Context
import android.graphics.PixelFormat
import android.hardware.display.DisplayManager
import android.hardware.display.VirtualDisplay
import android.media.Image
import android.media.ImageReader
import android.media.projection.MediaProjection
import android.os.Handler
import android.os.HandlerThread
import android.view.Display
import android.view.WindowManager
import kotlin.math.max
import kotlin.math.roundToInt

/**
 * The pictures of the screen: a mirror of the display drawn into an image reader, at most [LONG_SIDE] pixels long. The core asks
 * for a picture when it wants one; it gets the newest, or hears that nothing changed.
 */
class Capture(private val context: Context, private val projection: MediaProjection, private val stopped: () -> Unit) {
    private val thread = HandlerThread("qs-capture").apply { start() }
    private val handler = Handler(thread.looper)
    private val displays = context.getSystemService(DisplayManager::class.java)
    private var reader: ImageReader? = null
    private var display: VirtualDisplay? = null
    private var latest: ByteArray? = null
    private var fresh = false
    private var waiting: Core? = null
    private var width = 0
    private var height = 0
    private var closed = false

    /** Picture pixels per pixel of the screen. */
    @Volatile var scale = 1f
        private set

    private val rotation = object : DisplayManager.DisplayListener {
        override fun onDisplayAdded(displayId: Int) = Unit
        override fun onDisplayRemoved(displayId: Int) = Unit
        override fun onDisplayChanged(displayId: Int) {
            if (displayId == Display.DEFAULT_DISPLAY) size()
        }
    }

    init {
        projection.registerCallback(object : MediaProjection.Callback() {
            // the system or the person ended the mirroring: the lock screen, the chip in the status bar
            override fun onStop() {
                if (!closed) stopped()
            }
        }, handler)
        handler.post {
            size()
            displays.registerDisplayListener(rotation, handler)
        }
    }

    /** Makes the mirror, or gives it the new size after a rotation. */
    private fun size() {
        if (closed) return
        val bounds = context.getSystemService(WindowManager::class.java).maximumWindowMetrics.bounds
        val k = minOf(1f, LONG_SIDE / max(bounds.width(), bounds.height()).toFloat())
        val w = (bounds.width() * k).roundToInt() and 1.inv()
        val h = (bounds.height() * k).roundToInt() and 1.inv()
        if (w == width && h == height) return
        width = w
        height = h
        scale = w / bounds.width().toFloat()
        val density = context.resources.configuration.densityDpi
        val next = ImageReader.newInstance(w, h, PixelFormat.RGBA_8888, 2)
        next.setOnImageAvailableListener({ source -> source.acquireLatestImage()?.use { keep(it) } }, handler)
        val mirror = display
        if (mirror == null) {
            // one mirror for one permission: Android 14 and later refuse a second one
            display = projection.createVirtualDisplay(
                "Linager QS", w, h, density, DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR, next.surface, null, handler,
            )
        } else {
            mirror.resize(w, h, density)
            mirror.surface = next.surface
        }
        reader?.close()
        reader = next
        latest = null
        fresh = false
    }

    private fun keep(image: Image) {
        if (image.width != width || image.height != height) return
        val plane = image.planes[0]
        val buffer = plane.buffer
        val row = width * 4
        val pixels = latest?.takeIf { it.size == row * height } ?: ByteArray(row * height)
        if (plane.rowStride == row) {
            buffer.get(pixels, 0, minOf(pixels.size, buffer.remaining()))
        } else {
            for (y in 0 until height) {
                buffer.position(y * plane.rowStride)
                buffer.get(pixels, y * row, row)
            }
        }
        latest = pixels
        fresh = true
        waiting?.let { waiting = null; give(it) }
    }

    private fun give(core: Core) {
        val pixels = latest ?: run { waiting = core; return }
        if (fresh) {
            fresh = false
            core.frame(width, height, pixels.copyOf()) // the buffer is written again by the next picture
        } else {
            core.same()
        }
    }

    /** [whole]: a new Assistant has seen nothing yet. */
    fun grab(core: Core, whole: Boolean) {
        handler.post {
            if (closed) return@post
            if (whole) fresh = true
            give(core)
        }
    }

    fun close() {
        closed = true
        handler.post {
            displays.unregisterDisplayListener(rotation)
            display?.release()
            reader?.close()
            runCatching { projection.stop() }
            thread.quitSafely()
        }
    }

    private companion object {
        const val LONG_SIDE = 1600
    }
}
