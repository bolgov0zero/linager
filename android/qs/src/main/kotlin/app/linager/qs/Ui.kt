package app.linager.qs

import android.content.Context
import android.content.res.ColorStateList
import android.graphics.Outline
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.graphics.drawable.RippleDrawable
import android.view.Gravity
import android.view.View
import android.view.ViewGroup
import android.view.ViewOutlineProvider
import android.widget.FrameLayout
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.TextView
import kotlin.math.roundToInt

/** The few shapes the windows are built of, in the colours of "Milk" and "Graphite" and the font Ubuntu. */
class Ui(val context: Context) {
    fun dp(v: Float) = (v * context.resources.displayMetrics.density).roundToInt()
    fun dp(v: Int) = dp(v.toFloat())
    fun color(id: Int) = context.getColor(id)

    private val regular: Typeface = context.resources.getFont(R.font.ubuntu_regular)
    private val medium: Typeface = context.resources.getFont(R.font.ubuntu_medium)
    private val bold: Typeface = context.resources.getFont(R.font.ubuntu_bold)

    fun shape(fill: Int, radius: Int, line: Int? = null) = GradientDrawable().apply {
        setColor(fill)
        cornerRadius = dp(radius).toFloat()
        if (line != null) setStroke(dp(1), line)
    }

    fun text(value: CharSequence, size: Float = 15f, color: Int = R.color.qs_fg, weight: Int = 400, center: Boolean = false) = TextView(context).apply {
        text = value
        textSize = size
        setTextColor(this@Ui.color(color))
        typeface = when {
            weight >= 700 -> bold
            weight >= 500 -> medium
            else -> regular
        }
        if (center) gravity = Gravity.CENTER_HORIZONTAL
        setLineSpacing(0f, 1.1f)
    }

    fun icon(id: Int, color: Int = R.color.qs_fg2, size: Int = 22) = ImageView(context).apply {
        setImageResource(id)
        imageTintList = ColorStateList.valueOf(this@Ui.color(color))
        layoutParams = LinearLayout.LayoutParams(dp(size), dp(size))
    }

    fun column(gap: Int = 0, vararg children: View?) = LinearLayout(context).apply {
        orientation = LinearLayout.VERTICAL
        children.filterNotNull().forEach { add(it, gap) }
    }

    fun row(gap: Int = 0, vararg children: View?) = LinearLayout(context).apply {
        orientation = LinearLayout.HORIZONTAL
        gravity = Gravity.CENTER_VERTICAL
        children.filterNotNull().forEach { add(it, gap) }
    }

    /** Adds a view [gap] dp after the one before; keeps a size that was set. */
    fun LinearLayout.add(view: View, gap: Int = 0, weight: Float = 0f) {
        val vertical = orientation == LinearLayout.VERTICAL
        val params = view.layoutParams as? LinearLayout.LayoutParams ?: LinearLayout.LayoutParams(
            if (vertical) ViewGroup.LayoutParams.MATCH_PARENT else ViewGroup.LayoutParams.WRAP_CONTENT,
            ViewGroup.LayoutParams.WRAP_CONTENT,
        )
        if (weight > 0) {
            params.weight = weight
            if (vertical) params.height = 0 else params.width = 0
        }
        if (childCount > 0) {
            if (vertical) params.topMargin = dp(gap) else params.marginStart = dp(gap)
        }
        addView(view, params)
    }

    enum class Kind { Primary, Plain, Danger, Ghost }

    fun button(label: CharSequence, kind: Kind = Kind.Plain, icon: Int? = null, small: Boolean = false, enabled: Boolean = true, press: () -> Unit): View {
        val (fill, ink) = when (kind) {
            Kind.Primary -> R.color.qs_accent to R.color.qs_on_accent
            Kind.Plain -> R.color.qs_chip to R.color.qs_fg
            Kind.Danger -> R.color.qs_bad_soft to R.color.qs_bad_text
            Kind.Ghost -> android.R.color.transparent to R.color.qs_fg2
        }
        return row(8).apply {
            gravity = Gravity.CENTER
            minimumHeight = dp(if (small) 40 else 50)
            setPadding(dp(14), dp(8), dp(14), dp(8))
            val back = shape(color(fill), if (small) 12 else 16)
            background = RippleDrawable(ColorStateList.valueOf(color(R.color.qs_line)), back, shape(-1, if (small) 12 else 16))
            if (icon != null) add(icon(icon, ink, 20))
            if (label.isNotEmpty()) add(text(label, if (small) 14f else 15f, ink, 500, center = true), 8)
            isClickable = true
            isFocusable = true
            isEnabled = enabled
            alpha = if (enabled) 1f else 0.38f
            setOnClickListener { press() }
        }
    }

    /** A round mark with an icon: what the screen is about. */
    fun orb(icon: Int, ink: Int = R.color.qs_accent, fill: Int = R.color.qs_accent_soft, size: Int = 112) = FrameLayout(context).apply {
        background = GradientDrawable().apply { shape = GradientDrawable.OVAL; setColor(this@Ui.color(fill)) }
        addView(icon(icon, ink, size * 3 / 7), FrameLayout.LayoutParams(dp(size * 3 / 7), dp(size * 3 / 7), Gravity.CENTER))
        layoutParams = LinearLayout.LayoutParams(dp(size), dp(size)).apply { gravity = Gravity.CENTER_HORIZONTAL }
    }

    /** The logo with the rounded corners of icon.svg (3 of its 14): the picture itself is a square. */
    fun logo(size: Int = 28) = ImageView(context).apply {
        setImageResource(R.drawable.logo)
        layoutParams = LinearLayout.LayoutParams(dp(size), dp(size))
        outlineProvider = object : ViewOutlineProvider() {
            override fun getOutline(view: View, outline: Outline) = outline.setRoundRect(0, 0, view.width, view.height, view.width * 3 / 14f)
        }
        clipToOutline = true
    }
}
