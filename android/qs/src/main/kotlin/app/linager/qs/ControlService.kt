package app.linager.qs

import android.accessibilityservice.AccessibilityService
import android.accessibilityservice.GestureDescription
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.graphics.Path
import android.graphics.PixelFormat
import android.os.CountDownTimer
import android.os.SystemClock
import android.provider.Settings
import android.view.ContextThemeWrapper
import android.view.Gravity
import android.view.KeyCharacterMap
import android.view.KeyEvent
import android.view.View
import android.view.WindowInsets
import android.view.WindowManager
import android.view.accessibility.AccessibilityEvent
import android.widget.FrameLayout
import android.widget.LinearLayout

/**
 * The accessibility service: the one way Android lets an application tap and type in others. It also draws the windows that lie
 * over everything: the question about a connection and the panel that says who is connected. It reads nothing of the screen
 * and does nothing unless the access was started and a helper allowed.
 */
class ControlService : AccessibilityService() {
    private var window: View? = null
    private var countdown: CountDownTimer? = null

    override fun onServiceConnected() {
        super.onServiceConnected()
        instance = this
        Support.changed?.invoke()
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent?) = Unit

    override fun onInterrupt() = Unit

    override fun onUnbind(intent: Intent?): Boolean {
        clear()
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

    // ---- the windows over everything ----

    private fun ui() = Ui(ContextThemeWrapper(this, R.style.Theme_QS))

    private fun show(view: View, width: Int, height: Int, gravity: Int, flags: Int = 0) {
        remove()
        val params = WindowManager.LayoutParams(
            width, height, WindowManager.LayoutParams.TYPE_ACCESSIBILITY_OVERLAY,
            WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or flags, PixelFormat.TRANSLUCENT,
        )
        params.gravity = gravity
        // clear of the status and the navigation bar: Android does not do it for these windows, so the bars are measured
        val manager = getSystemService(WindowManager::class.java)
        val bars = manager.maximumWindowMetrics.windowInsets.getInsetsIgnoringVisibility(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout())
        params.fitInsetsTypes = 0
        if (height == WindowManager.LayoutParams.MATCH_PARENT) {
            view.setPadding(view.paddingLeft + bars.left, view.paddingTop + bars.top, view.paddingRight + bars.right, view.paddingBottom + bars.bottom)
        } else {
            params.y = bars.bottom
            params.x = bars.right
        }
        manager.addView(view, params)
        window = view
    }

    private fun remove() {
        window?.let { runCatching { getSystemService(WindowManager::class.java).removeView(it) } }
        window = null
    }

    /** Takes the question away. */
    fun dismiss() {
        if (countdown != null) {
            countdown?.cancel()
            countdown = null
            remove()
        }
    }

    /** Takes every window away. */
    fun clear() {
        countdown?.cancel()
        countdown = null
        remove()
    }

    /** "<name> wants to connect": the answer is no when the minute runs out. */
    fun ask(name: String, answer: (Boolean) -> Unit) {
        clear()
        val ui = ui()
        var answered = false
        fun say(allow: Boolean) {
            if (answered) return
            answered = true
            dismiss()
            answer(allow)
        }
        val left = ui.text("", 13f, R.color.qs_mute, center = true)
        val sheet = ui.column(0).apply {
            with(ui) {
                background = shape(color(R.color.qs_pop), 28)
                setPadding(dp(20), dp(22), dp(20), dp(18))
                add(orb(R.drawable.qs_monitor, size = 88))
                add(text(getString(R.string.asks, name), 20f, weight = 700, center = true), 14)
                add(text(getString(R.string.asks_text), 14f, R.color.qs_fg2, center = true), 8)
                val buttons = row(0)
                buttons.add(button(getString(R.string.deny)) { say(false) }, 0, 1f)
                buttons.add(button(getString(R.string.allow), Ui.Kind.Primary) { say(true) }, 8, 1f)
                add(buttons, 16)
                add(left, 10)
            }
        }
        // the dimmed screen under the sheet takes the taps, so nothing behind it is pressed by accident
        val back = FrameLayout(ui.context).apply {
            setBackgroundColor(0x80000000.toInt())
            isClickable = true
            setPadding(ui.dp(12), ui.dp(12), ui.dp(12), ui.dp(28))
            addView(sheet, FrameLayout.LayoutParams(FrameLayout.LayoutParams.MATCH_PARENT, FrameLayout.LayoutParams.WRAP_CONTENT, Gravity.BOTTOM))
        }
        show(back, WindowManager.LayoutParams.MATCH_PARENT, WindowManager.LayoutParams.MATCH_PARENT, Gravity.CENTER, WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        countdown = object : CountDownTimer(ASK_MILLIS, 500) {
            override fun onTick(millisUntilFinished: Long) {
                left.text = getString(R.string.declines_in, (millisUntilFinished + 999) / 1000)
            }

            override fun onFinish() = say(false)
        }.start()
    }

    /** The panel of the session; it stays on the screen, and keeps the screen on, until the session ends. */
    fun panel(name: String, disconnect: () -> Unit) {
        clear()
        val since = SupportService.time(this, System.currentTimeMillis())
        lateinit var open: () -> Unit
        fun closed() {
            val ui = ui()
            val bubble = with(ui) {
                FrameLayout(context).apply {
                    setPadding(dp(8), dp(8), dp(8), dp(8))
                    addView(orb(R.drawable.qs_monitor, R.color.qs_accent, R.color.qs_pop, 52), FrameLayout.LayoutParams(dp(52), dp(52)))
                    contentDescription = getString(R.string.expand)
                    setOnClickListener { open() }
                }
            }
            show(bubble, WindowManager.LayoutParams.WRAP_CONTENT, WindowManager.LayoutParams.WRAP_CONTENT, Gravity.BOTTOM or Gravity.END, WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        }
        open = {
            val ui = ui()
            val panel = with(ui) {
                val words = column(
                    2,
                    text(getString(R.string.connected, name), 14f, weight = 500),
                    text(getString(R.string.since, since), 12f, R.color.qs_mute),
                )
                val box = row(0).apply {
                    background = shape(color(R.color.qs_pop), 20, color(R.color.qs_line))
                    setPadding(dp(14), dp(10), dp(10), dp(10))
                }
                box.add(words, 0, 1f)
                box.add(button("", Ui.Kind.Ghost, R.drawable.qs_minus, small = true) { closed() }.apply { contentDescription = getString(R.string.minimize) }, 4)
                box.add(button(getString(R.string.disconnect), Ui.Kind.Danger, small = true) { disconnect() }, 4)
                FrameLayout(context).apply {
                    setPadding(dp(10), dp(10), dp(10), dp(10))
                    addView(box, FrameLayout.LayoutParams(FrameLayout.LayoutParams.MATCH_PARENT, FrameLayout.LayoutParams.WRAP_CONTENT))
                    for (i in 1 until box.childCount) (box.getChildAt(i).layoutParams as LinearLayout.LayoutParams).width = LinearLayout.LayoutParams.WRAP_CONTENT
                }
            }
            show(panel, WindowManager.LayoutParams.MATCH_PARENT, WindowManager.LayoutParams.WRAP_CONTENT, Gravity.BOTTOM, WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
        }
        open()
    }

    companion object {
        var instance: ControlService? = null
            private set

        private const val ASK_MILLIS = 60_000L

        /** Switched on in the settings of Android. */
        fun enabled(context: Context): Boolean {
            val list = Settings.Secure.getString(context.contentResolver, Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES) ?: return false
            val own = ComponentName(context, ControlService::class.java)
            return list.split(':').any { ComponentName.unflattenFromString(it) == own }
        }
    }
}
