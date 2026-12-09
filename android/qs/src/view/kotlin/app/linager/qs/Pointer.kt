package app.linager.qs

import android.animation.ValueAnimator
import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.PixelFormat
import android.graphics.RadialGradient
import android.graphics.Shader
import android.os.Handler
import android.os.Looper
import android.view.ContextThemeWrapper
import android.view.Gravity
import android.view.View
import android.view.WindowManager
import android.view.animation.AccelerateDecelerateInterpolator

/**
 * The mark of the helper: a soft blue light that breathes, with a small white dot in the middle, at the place the helper clicked, for a few
 * seconds. There are no words: a light at the place is enough. The window takes no touches, so the person taps through it, and it is
 * see-through enough for Android to let those touches pass (at most 0.8).
 */
class Pointer(private val context: Context) {
    private val main = Handler(Looper.getMainLooper())
    private var view: View? = null
    private var breath: ValueAnimator? = null
    private val gone = Runnable { hide() }

    fun show(x: Float, y: Float) {
        hide()
        val ui = Ui(ContextThemeWrapper(context, R.style.Theme_QS))
        val size = ui.dp(88)
        val accent = ui.color(R.color.qs_accent)
        var t = 0f // 0 to 1 and back: the light swells and fades
        val light = object : View(ui.context) {
            private val glow = Paint(Paint.ANTI_ALIAS_FLAG)
            private val core = Paint(Paint.ANTI_ALIAS_FLAG)

            override fun onDraw(canvas: Canvas) {
                val c = width / 2f
                val r = c * 1.4142f // the light reaches the corners of the box and is gone at its edge
                glow.shader = RadialGradient(
                    c, c, r,
                    intArrayOf(Color.argb(217, Color.red(accent), Color.green(accent), Color.blue(accent)), Color.argb(115, Color.red(accent), Color.green(accent), Color.blue(accent)), Color.argb(0, Color.red(accent), Color.green(accent), Color.blue(accent))),
                    floatArrayOf(0f, 0.32f, 0.7f), Shader.TileMode.CLAMP,
                )
                glow.alpha = (255 * (0.75f + 0.25f * t)).toInt()
                val s = 0.82f + 0.18f * t
                canvas.save()
                canvas.scale(s, s, c, c)
                canvas.drawCircle(c, c, c, glow)
                canvas.restore()
                core.style = Paint.Style.FILL
                core.color = Color.WHITE
                canvas.drawCircle(c, c, ui.dp(7).toFloat(), core)
                core.style = Paint.Style.STROKE
                core.strokeWidth = ui.dp(3.5f).toFloat()
                core.color = accent
                canvas.drawCircle(c, c, ui.dp(7).toFloat() + core.strokeWidth / 2, core)
            }
        }
        breath = ValueAnimator.ofFloat(0f, 1f).apply {
            duration = 750
            repeatCount = ValueAnimator.INFINITE
            repeatMode = ValueAnimator.REVERSE
            interpolator = AccelerateDecelerateInterpolator()
            addUpdateListener {
                t = it.animatedValue as Float
                light.invalidate()
            }
            start()
        }
        val manager = context.getSystemService(WindowManager::class.java)
        val params = WindowManager.LayoutParams(
            size, size, WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY,
            WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE or WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE or
                WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN or WindowManager.LayoutParams.FLAG_LAYOUT_NO_LIMITS,
            PixelFormat.TRANSLUCENT,
        )
        params.gravity = Gravity.TOP or Gravity.LEFT
        params.x = x.toInt() - size / 2
        params.y = y.toInt() - size / 2
        params.alpha = 0.8f
        params.fitInsetsTypes = 0
        params.layoutInDisplayCutoutMode = WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_ALWAYS
        manager.addView(light, params)
        view = light
        main.postDelayed(gone, SHOWN)
    }

    fun hide() {
        main.removeCallbacks(gone)
        breath?.cancel()
        breath = null
        val v = view ?: return
        runCatching { context.getSystemService(WindowManager::class.java).removeView(v) }
        view = null
    }

    private companion object {
        const val SHOWN = 3000L
    }
}
