package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import java.time.Instant
import java.time.LocalDate
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale

// The shared pieces of the pages of the administrator (ios/App/Admin/AdminUI.swift).

fun problemText(p: Problem): String = when (p) {
    is Problem.Failed -> errorText(p.error)
    is Problem.Words -> L(p.key, *p.args.toTypedArray())
}

private fun locale() = Locale.forLanguageTag(Strings.language)

private fun format(instant: Instant, formatter: DateTimeFormatter) = formatter.withLocale(locale()).withZone(ZoneId.systemDefault()).format(instant)

/** A date and a time of the server in seconds. */
fun stamp(seconds: Long): String = format(Instant.ofEpochSecond(seconds), DateTimeFormatter.ofLocalizedDateTime(FormatStyle.MEDIUM, FormatStyle.SHORT))

/** For a row: the time for today, the day and the time for the rest. */
fun logTime(seconds: Long): String {
    if (seconds <= 0) return ""
    val at = Instant.ofEpochSecond(seconds)
    val today = at.atZone(ZoneId.systemDefault()).toLocalDate() == LocalDate.now()
    return if (today) format(at, DateTimeFormatter.ofLocalizedTime(FormatStyle.SHORT)) else stamp(seconds)
}

private fun instant(time: String): Instant? = runCatching { OffsetDateTime.parse(time).toInstant() }.getOrNull()

/** "5 Nov 2026" of a time as the server writes it (RFC 3339); what it is when it is not one. */
fun dayText(time: String): String = instant(time)?.let { format(it, DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM)) } ?: time.ifEmpty { "—" }

/** "3 h ago", at least a minute. */
fun agoText(seconds: Long): String = formatDuration(maxOf(60, System.currentTimeMillis() / 1000 - seconds), Strings.ru, 1) + " " + L("upd.ago")

/** When a device was seen: "now", or how long ago. */
fun seenText(time: String): String {
    val at = instant(time) ?: return time.ifEmpty { "—" }
    return if (System.currentTimeMillis() / 1000 - at.epochSecond < 60) L("dev.now") else agoText(at.epochSecond)
}

/** The page of an administrator: what scrolls, and what stands over it (the actions of a pick, the bar of a draft). */
@Composable
fun AdminScroll(overlay: @Composable BoxScope.() -> Unit = {}, content: @Composable ColumnScope.() -> Unit) {
    Box(Modifier.fillMaxSize()) {
        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).navigationBarsPadding().padding(bottom = 110.dp), content = content)
        overlay()
    }
}

/** Before the first answer: the wait, or why there is none with a way to try again. */
@Composable
fun ColumnScope.Waiting(loading: Boolean, problem: Problem?, title: String, text: String, retry: () -> Unit) {
    if (loading || problem == null) {
        Txt("…", 28f, theme.mute, Modifier.fillMaxWidth().padding(top = 70.dp), align = TextAlign.Center)
        return
    }
    EmptyNote("alert", L(title), problemText(problem).ifEmpty { L(text) })
    Row(Modifier.padding(horizontal = 60.dp, vertical = 16.dp)) { ShortButton(L("common.retry"), primary = true, onClick = retry) }
}

@Composable
fun ErrorLine(problem: Problem?) {
    if (problem != null) Box(Modifier.padding(horizontal = 20.dp, vertical = 8.dp)) { FormNote(problemText(problem)) }
}

/** A list that has nothing. */
@Composable
fun Nothing(text: String) {
    Txt(text, 14f, theme.mute, Modifier.fillMaxWidth().padding(horizontal = 30.dp, vertical = 40.dp), align = TextAlign.Center)
}

@Composable
fun FootNote(text: String) {
    Txt(text, 11.5f, theme.mute, Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, top = 22.dp), align = TextAlign.Center)
}

/** One of a few ways, with a word about it. */
@Composable
fun ChoiceCard(title: String, hint: String? = null, on: Boolean, pick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 3.dp).background(if (on) theme.accentSoft else theme.chip, rounded(16))
            .border(1.dp, if (on) theme.accent.copy(alpha = 0.35f) else Color.Transparent, rounded(16)).press(rounded(16), onClick = pick).padding(horizontal = 14.dp, vertical = 11.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Column(Modifier.weight(1f)) {
            Txt(title, 14.5f, if (on) theme.accentT else theme.fg, weight = FontWeight.Medium)
            if (hint != null) Txt(hint, 12f, if (on) theme.accentT else theme.mute)
        }
        if (on) Icon("check", 18, theme.accentT)
    }
}

@Composable
fun SectionCaption(text: String) {
    Caption(text, Modifier.padding(start = 20.dp, end = 20.dp, top = 22.dp, bottom = 6.dp))
}
