package app.linager.android.core

import kotlin.math.abs
import kotlin.math.min
import kotlin.math.sign

/**
 * The slopes of a smooth line through points that never overshoots them (the "monotone" curve of the charts of the iPhone application,
 * Steffen's method). `xs` must rise.
 */
fun monotoneSlopes(xs: FloatArray, ys: FloatArray): FloatArray {
    val n = xs.size
    if (n < 2) return FloatArray(n)
    val step = FloatArray(n - 1) { xs[it + 1] - xs[it] }
    val secant = FloatArray(n - 1) { if (step[it] == 0f) 0f else (ys[it + 1] - ys[it]) / step[it] }
    val slopes = FloatArray(n)
    for (i in 1 until n - 1) {
        val before = secant[i - 1]
        val after = secant[i]
        val width = step[i - 1] + step[i]
        val mean = if (width == 0f) 0f else (before * step[i] + after * step[i - 1]) / width
        slopes[i] = (sign(before) + sign(after)) * min(min(abs(before), abs(after)), 0.5f * abs(mean))
    }
    if (n == 2) {
        slopes[0] = secant[0]
        slopes[1] = secant[0]
    } else {
        slopes[0] = (3 * secant[0] - slopes[1]) / 2
        slopes[n - 1] = (3 * secant[n - 2] - slopes[n - 2]) / 2
    }
    return slopes
}
