package app.linager.qs

import android.content.Context
import android.graphics.PixelFormat
import android.os.CountDownTimer
import android.view.ContextThemeWrapper
import android.view.Gravity
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import android.view.WindowInsets
import android.view.WindowManager
import android.widget.FrameLayout
import android.widget.LinearLayout
import kotlin.math.abs

/**
 * The windows that lie over everything: the question about a connection and the panel that says who is connected. [type] is
 * the kind of window the variant may open: one of the accessibility service, or one "over other applications".
 */
class Overlays(private val context: Context, private val type: Int) {
    private var window: View? = null
    private var layout: WindowManager.LayoutParams? = null
    private var countdown: CountDownTimer? = null
    // where the person moved the icon of the folded panel to, from the right and the bottom edge; kept for the session
    private var iconAt: Pair<Int, Int>? = null

    private fun ui() = Ui(ContextThemeWrapper(context, R.style.Theme_QS))

    private fun show(view: View, width: Int, height: Int, gravity: Int, flags: Int = 0) {
        remove()
        val params = WindowManager.LayoutParams(
            width, height, type,
            WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or flags, PixelFormat.TRANSLUCENT,
        )
        params.gravity = gravity
        val manager = context.getSystemService(WindowManager::class.java)
        // Clear of the status and the navigation bar. Android does this itself for a window over other applications; for one of
        // the accessibility service it does not, so there the bars are measured.
        if (type == WindowManager.LayoutParams.TYPE_ACCESSIBILITY_OVERLAY) {
            val bars = manager.maximumWindowMetrics.windowInsets.getInsetsIgnoringVisibility(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout())
            params.fitInsetsTypes = 0
            if (height == WindowManager.LayoutParams.MATCH_PARENT) {
                view.setPadding(view.paddingLeft + bars.left, view.paddingTop + bars.top, view.paddingRight + bars.right, view.paddingBottom + bars.bottom)
            } else {
                params.y = bars.bottom
                params.x = bars.right
            }
        }
        manager.addView(view, params)
        window = view
        layout = params
    }

    private fun remove() {
        window?.let { runCatching { context.getSystemService(WindowManager::class.java).removeView(it) } }
        window = null
    }

    /** The icon follows the finger; a touch that does not move it is a tap, which unfolds the panel. */
    private fun draggable(view: View) {
        val manager = context.getSystemService(WindowManager::class.java)
        val params = layout ?: return
        fun place(x: Int, y: Int) {
            val screen = manager.maximumWindowMetrics.bounds
            params.x = x.coerceIn(0, maxOf(0, screen.width() - view.width))
            params.y = y.coerceIn(0, maxOf(0, screen.height() - view.height))
            runCatching { manager.updateViewLayout(view, params) }
        }
        iconAt?.let { (x, y) ->
            params.x = x
            params.y = y
            manager.updateViewLayout(view, params)
        }
        val slop = ViewConfiguration.get(context).scaledTouchSlop
        var fromX = 0f
        var fromY = 0f
        var startX = 0
        var startY = 0
        var moved = false
        view.setOnTouchListener { v, event ->
            when (event.actionMasked) {
                MotionEvent.ACTION_DOWN -> {
                    fromX = event.rawX
                    fromY = event.rawY
                    startX = params.x
                    startY = params.y
                    moved = false
                }
                MotionEvent.ACTION_MOVE -> {
                    val dx = event.rawX - fromX
                    val dy = event.rawY - fromY
                    if (moved || abs(dx) > slop || abs(dy) > slop) {
                        moved = true
                        // the window is measured from the right and the bottom edge
                        place(startX - dx.toInt(), startY - dy.toInt())
                    }
                }
                MotionEvent.ACTION_UP -> if (moved) iconAt = params.x to params.y else v.performClick()
            }
            true
        }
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
        iconAt = null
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
                add(text(context.getString(R.string.asks, name), 20f, weight = 700, center = true), 14)
                add(text(context.getString(R.string.asks_text), 14f, R.color.qs_fg2, center = true), 8)
                val buttons = row(0)
                buttons.add(button(context.getString(R.string.deny)) { say(false) }, 0, 1f)
                buttons.add(button(context.getString(R.string.allow), Ui.Kind.Primary) { say(true) }, 8, 1f)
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
                left.text = context.getString(R.string.declines_in, (millisUntilFinished + 999) / 1000)
            }

            override fun onFinish() = say(false)
        }.start()
    }

    /** The panel of the session; it stays on the screen, and keeps the screen on, until the session ends. */
    fun panel(name: String, disconnect: () -> Unit) {
        clear() // a new session starts with the icon at its place
        val since = SupportService.time(context, System.currentTimeMillis())
        lateinit var open: () -> Unit
        fun closed() {
            val ui = ui()
            val bubble = with(ui) {
                FrameLayout(context).apply {
                    setPadding(dp(8), dp(8), dp(8), dp(8))
                    val mark = orb(R.drawable.qs_monitor, R.color.qs_accent, R.color.qs_pop, 52)
                    // ringed, so that it is seen on a light screen as well as on a dark one
                    (mark.background as android.graphics.drawable.GradientDrawable).setStroke(dp(2), color(R.color.qs_accent))
                    addView(mark, FrameLayout.LayoutParams(dp(52), dp(52)))
                    contentDescription = context.getString(R.string.expand)
                    setOnClickListener { open() }
                }
            }
            show(bubble, WindowManager.LayoutParams.WRAP_CONTENT, WindowManager.LayoutParams.WRAP_CONTENT, Gravity.BOTTOM or Gravity.END, WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
            draggable(bubble)
        }
        open = {
            val ui = ui()
            val panel = with(ui) {
                val words = column(
                    2,
                    text(context.getString(R.string.connected, name), 14f, weight = 500),
                    text(context.getString(R.string.since, since), 12f, R.color.qs_mute),
                )
                val box = row(0).apply {
                    background = shape(color(R.color.qs_pop), 20, color(R.color.qs_line))
                    setPadding(dp(14), dp(10), dp(10), dp(10))
                }
                box.add(words, 0, 1f)
                box.add(button("", Ui.Kind.Ghost, R.drawable.qs_minus, small = true) { closed() }.apply { contentDescription = context.getString(R.string.minimize) }, 4)
                box.add(button(context.getString(R.string.disconnect), Ui.Kind.Danger, small = true) { disconnect() }, 4)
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

    private companion object {
        const val ASK_MILLIS = 60_000L
    }
}
