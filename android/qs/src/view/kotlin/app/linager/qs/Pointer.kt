package app.linager.qs

import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.PixelFormat
import android.os.Handler
import android.os.Looper
import android.view.ContextThemeWrapper
import android.view.Gravity
import android.view.View
import android.view.WindowManager

/**
 * "Tap here": a ring at the place the helper clicked, for a few seconds. The window takes no touches, so the person taps through
 * it, and it is see-through enough for Android to let those touches pass (at most 0.8).
 */
class Pointer(private val context: Context) {
    private val main = Handler(Looper.getMainLooper())
    private var views = listOf<View>()
    private val gone = Runnable { hide() }

    fun show(x: Float, y: Float) {
        hide()
        val ui = Ui(ContextThemeWrapper(context, R.style.Theme_QS))
        val size = ui.dp(72)
        val ring = object : View(ui.context) {
            private val paint = Paint(Paint.ANTI_ALIAS_FLAG)

            override fun onDraw(canvas: Canvas) {
                val c = width / 2f
                paint.style = Paint.Style.FILL
                paint.color = ui.color(R.color.qs_accent)
                paint.alpha = 70
                canvas.drawCircle(c, c, c - ui.dp(4), paint)
                paint.alpha = 255
                canvas.drawCircle(c, c, ui.dp(7).toFloat(), paint)
                paint.style = Paint.Style.STROKE
                paint.strokeWidth = ui.dp(4).toFloat()
                canvas.drawCircle(c, c, c - ui.dp(4), paint)
            }
        }
        val label = ui.text(context.getString(R.string.tap_here), 14f, R.color.qs_on_accent, 500).apply {
            background = ui.shape(ui.color(R.color.qs_accent), 14)
            setPadding(ui.dp(12), ui.dp(6), ui.dp(12), ui.dp(6))
        }
        val manager = context.getSystemService(WindowManager::class.java)
        val screen = manager.maximumWindowMetrics.bounds
        add(manager, ring, size, size, x.toInt() - size / 2, y.toInt() - size / 2)
        // the words under the ring, above it near the bottom edge, and always inside the screen
        label.measure(View.MeasureSpec.UNSPECIFIED, View.MeasureSpec.UNSPECIFIED)
        val below = y.toInt() + size / 2 + ui.dp(4)
        val top = if (below + label.measuredHeight < screen.height() - ui.dp(48)) below else y.toInt() - size / 2 - ui.dp(4) - label.measuredHeight
        val left = (x.toInt() - label.measuredWidth / 2).coerceIn(0, maxOf(0, screen.width() - label.measuredWidth))
        add(manager, label, WindowManager.LayoutParams.WRAP_CONTENT, WindowManager.LayoutParams.WRAP_CONTENT, left, top)
        main.postDelayed(gone, SHOWN)
    }

    private fun add(manager: WindowManager, view: View, width: Int, height: Int, x: Int, y: Int) {
        val params = WindowManager.LayoutParams(
            width, height, WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY,
            WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE or
                WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN or WindowManager.LayoutParams.FLAG_LAYOUT_NO_LIMITS,
            PixelFormat.TRANSLUCENT,
        )
        params.gravity = Gravity.TOP or Gravity.LEFT
        params.x = x
        params.y = y
        params.alpha = 0.8f
        params.fitInsetsTypes = 0
        params.layoutInDisplayCutoutMode = WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_ALWAYS
        manager.addView(view, params)
        views = views + view
    }

    fun hide() {
        main.removeCallbacks(gone)
        val manager = context.getSystemService(WindowManager::class.java)
        views.forEach { runCatching { manager.removeView(it) } }
        views = emptyList()
    }

    private companion object {
        const val SHOWN = 3000L
    }
}
