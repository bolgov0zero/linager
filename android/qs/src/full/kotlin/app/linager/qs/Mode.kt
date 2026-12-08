package app.linager.qs

import android.content.Context
import android.content.Intent
import android.provider.Settings

/** The variant with the control of the phone, through the accessibility service. */
object Mode {
    const val VIEW = false
    val icon = R.drawable.qs_hand

    /** Switched on in the settings. */
    fun enabled(context: Context) = ControlService.enabled(context)

    /** Switched on and running. */
    fun ready(context: Context) = enabled(context) && ControlService.instance != null

    fun settings(context: Context) = Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS)

    fun overlays(context: Context): Overlays? = ControlService.instance?.overlays

    /** The mouse and the keys of the helper. */
    fun input(context: Context, input: Input, scale: Float, remote: Remote, now: Long) {
        remote.take(input, now)?.let { ControlService.instance?.act(it, scale) }
    }

    fun clear() {
        ControlService.instance?.overlays?.clear()
    }
}
