package app.linager.android.core

import java.time.OffsetDateTime
import java.util.Locale

/** "1.5 MB": bytes in steps of 1024 for a rate and of 1000 for a size, as the iPhone writes them. */
fun formatBytes(bytes: Long, step: Int = 1000, ru: Boolean = false): String {
    val units = if (ru) listOf("Б", "КБ", "МБ", "ГБ", "ТБ") else listOf("B", "KB", "MB", "GB", "TB")
    var v = maxOf(0L, bytes).toDouble()
    var i = 0
    while (v >= step && i < units.lastIndex) {
        v /= step
        i++
    }
    val locale = if (ru) Locale.forLanguageTag("ru") else Locale.US
    val text = if (i < 2 || v >= 100) String.format(locale, "%.0f", v) else String.format(locale, "%.1f", v)
    return "$text ${units[i]}"
}

/** Megabytes per second with a digit after the point, for the two arrows of the network. */
fun formatMb(bytesPerSecond: Double): String {
    val v = maxOf(0.0, bytesPerSecond) / 1_048_576
    return String.format(Locale.US, if (v >= 10) "%.0f" else "%.1f", v)
}

/** "40 d 4 h": at most `units` units, at least a minute. */
fun formatDuration(seconds: Long, ru: Boolean, units: Int = 2): String {
    val s = maxOf(60L, seconds)
    val parts = listOf(
        s / 86400 to if (ru) "д" else "d",
        s % 86400 / 3600 to if (ru) "ч" else "h",
        s % 3600 / 60 to if (ru) "мин" else "m",
    ).dropWhile { it.first == 0L }.take(units).filter { it.first > 0 }
    return parts.joinToString(" ") { "${it.first} ${it.second}" }
}

/** The seconds since a time of the server (RFC 3339, up to nine digits of a fraction); null when it is not one. */
fun secondsSince(time: String?, nowMillis: Long): Long? =
    time?.let { runCatching { OffsetDateTime.parse(it).toInstant() }.getOrNull() }?.let { maxOf(0L, nowMillis / 1000 - it.epochSecond) }
