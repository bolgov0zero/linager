package app.linager.qs

import android.accessibilityservice.AccessibilityService
import android.accessibilityservice.GestureDescription
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.graphics.Path
import android.os.SystemClock
import android.provider.Settings
import android.view.KeyCharacterMap
import android.view.KeyEvent
import android.view.accessibility.AccessibilityEvent

/**
 * The accessibility service: the one way Android lets an application tap and type in others. Its windows over everything are the
 * question about a connection and the panel that says who is connected. It reads nothing of the screen
 * and does nothing unless the access was started and a helper allowed.
 */
class ControlService : AccessibilityService() {
    val overlays by lazy { Overlays(this, android.view.WindowManager.LayoutParams.TYPE_ACCESSIBILITY_OVERLAY) }

    override fun onServiceConnected() {
        super.onServiceConnected()
        instance = this
        Support.changed?.invoke()
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent?) = Unit

    override fun onInterrupt() = Unit

    override fun onUnbind(intent: Intent?): Boolean {
        overlays.clear()
        instance = null
        // without the control there is no help: the access closes
        if (Support.running) SupportService.command(this, SupportService.STOP)
        Support.changed?.invoke()
        return super.onUnbind(intent)
    }

    // ---- the mouse and the keys ----

    fun act(act: Act, scale: Float) {
        when (act) {
            is Act.Stroke -> stroke(act, scale)
            Act.Back -> performGlobalAction(GLOBAL_ACTION_BACK)
            Act.Home -> performGlobalAction(GLOBAL_ACTION_HOME)
            Act.Recents -> performGlobalAction(GLOBAL_ACTION_RECENTS)
            is Act.Key -> key(act)
        }
    }

    private fun stroke(s: Act.Stroke, scale: Float) {
        val path = Path()
        s.points.forEachIndexed { i, (x, y) ->
            val px = (x / scale).coerceAtLeast(0f)
            val py = (y / scale).coerceAtLeast(0f)
            if (i == 0) path.moveTo(px, py) else path.lineTo(px, py)
        }
        dispatchGesture(GestureDescription.Builder().addStroke(GestureDescription.StrokeDescription(path, 0, s.millis)).build(), null, null)
    }

    private fun key(key: Act.Key) {
        val connection = inputMethod?.currentInputConnection ?: return
        // a character goes in as text, as a keyboard would put it; the rest as the key
        if (key.meta and (Remote.META_CTRL or Remote.META_ALT) == 0) {
            val char = KeyCharacterMap.load(KeyCharacterMap.VIRTUAL_KEYBOARD).get(key.code, key.meta)
            if (char >= 32) {
                connection.commitText(String(Character.toChars(char)), 1, null)
                return
            }
        }
        if (key.code == KeyEvent.KEYCODE_ENTER && key.meta == 0) {
            val editor = inputMethod?.currentInputEditorInfo
            val action = (editor?.imeOptions ?: 0) and android.view.inputmethod.EditorInfo.IME_MASK_ACTION
            val own = (editor?.imeOptions ?: 0) and android.view.inputmethod.EditorInfo.IME_FLAG_NO_ENTER_ACTION == 0
            if (own && action > android.view.inputmethod.EditorInfo.IME_ACTION_NONE) {
                connection.performEditorAction(action)
                return
            }
        }
        val now = SystemClock.uptimeMillis()
        for (what in intArrayOf(KeyEvent.ACTION_DOWN, KeyEvent.ACTION_UP)) {
            connection.sendKeyEvent(
                KeyEvent(now, now, what, key.code, 0, key.meta, KeyCharacterMap.VIRTUAL_KEYBOARD, 0, KeyEvent.FLAG_SOFT_KEYBOARD),
            )
        }
    }

    companion object {
        var instance: ControlService? = null
            private set

        /** Switched on in the settings of Android. */
        fun enabled(context: Context): Boolean {
            val list = Settings.Secure.getString(context.contentResolver, Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES) ?: return false
            val own = ComponentName(context, ControlService::class.java)
            return list.split(':').any { ComponentName.unflattenFromString(it) == own }
        }
    }
}
