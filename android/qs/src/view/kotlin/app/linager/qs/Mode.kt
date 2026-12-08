package app.linager.qs

import android.content.Context
import android.content.Intent
import android.hardware.display.DisplayManager
import android.net.Uri
import android.provider.Settings
import android.view.Display
import android.view.WindowManager

/**
 * The variant without control: the helper sees the screen and points at it. No accessibility service, which a phone refuses to a
 * package from the internet; the windows need "display over other apps" only.
 */
object Mode {
    const val VIEW = true
    val icon = R.drawable.qs_layers

    private var windows: Overlays? = null
    private var pointer: Pointer? = null

    fun enabled(context: Context) = Settings.canDrawOverlays(context)

    fun ready(context: Context) = enabled(context)

    fun settings(context: Context) = Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION, Uri.fromParts("package", context.packageName, null))

    /** A context that may open windows over other applications, outside an activity. */
    private fun windowContext(context: Context): Context {
        val display = context.getSystemService(DisplayManager::class.java).getDisplay(Display.DEFAULT_DISPLAY)
        return context.applicationContext.createDisplayContext(display).createWindowContext(WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY, null)
    }

    fun overlays(context: Context): Overlays? {
        if (!enabled(context)) return null
        return windows ?: Overlays(windowContext(context), WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY).also { windows = it }
    }

    /** A press of the left button marks the place; nothing else of the helper's mouse and keys does anything. */
    fun input(context: Context, input: Input, scale: Float, remote: Remote, now: Long) {
        if (input.t != "b" || input.b != 0 || !input.down || !enabled(context)) return
        val p = pointer ?: Pointer(windowContext(context)).also { pointer = it }
        p.show(input.x / scale, input.y / scale)
    }

    fun clear() {
        windows?.clear()
        pointer?.hide()
    }
}
