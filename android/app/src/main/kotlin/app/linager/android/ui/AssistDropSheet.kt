package app.linager.android.ui

import android.content.Context
import android.net.Uri
import android.provider.OpenableColumns
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import java.io.IOException
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

// A file of the phone sent to the computer that the Assistant shows (ios/App/AssistDropSheet.swift): whose folders they are (the person signed
// in to that session) and three of them. A tap on a folder sends the files there. The computer finds the path itself, writes as that person,
// and never replaces a file.

internal data class DropSource(val name: String, val size: Long, val uri: Uri)

internal fun describeDrop(context: Context, uri: Uri): DropSource {
    var name = uri.lastPathSegment.orEmpty()
    var size = -1L
    runCatching {
        context.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE), null, null, null)?.use {
            if (it.moveToFirst()) {
                it.getString(0)?.let { shown -> name = shown }
                if (!it.isNull(1)) size = it.getLong(1)
            }
        }
    }
    return DropSource(name.substringAfterLast('/').ifEmpty { "file" }, size, uri)
}

internal enum class DropPhase { LOADING, READY, SENDING, DONE, FAILED }

/** What is said about a failure: the refusals of this route have words of their own. */
internal fun dropError(e: LinagerError): String = when {
    e is LinagerError.Server && e.status == 501 -> L("drop.err.old")
    e is LinagerError.Server && e.status == 507 -> L("drop.err.noSpace")
    e == LinagerError.AccessDenied || e == LinagerError.NoPermission -> L("drop.err.forbidden")
    e == LinagerError.TooLarge -> L("drop.err.tooLarge")
    else -> errorText(e)
}

@Composable
fun AssistDropSheet(state: ShellState, handle: RemoteHandle, uris: List<Uri>, close: () -> Unit) {
    val context = LocalContext.current
    val app = context.applicationContext
    val scope = rememberCoroutineScope()
    val serverId = handle.card.id
    val place = handle.windowsSession
    var phase by remember { mutableStateOf(DropPhase.LOADING) }
    var dirs by remember { mutableStateOf<AssistDropDirs?>(null) }
    var sources by remember { mutableStateOf<List<DropSource>>(emptyList()) }
    var folder by remember { mutableStateOf("docs") }
    var fraction by remember { mutableFloatStateOf(0f) }
    var current by remember { mutableStateOf("") }
    var answers by remember { mutableStateOf<List<AssistDropAnswer>>(emptyList()) }
    var failure by remember { mutableStateOf("") }
    var job by remember { mutableStateOf<Job?>(null) }

    val label = if (place == "console") L("drop.console") else L("drop.sessionN", place)
    val nobody = dirs?.nobody == true
    val who = if (nobody) L("drop.nobody") else dirs?.user.orEmpty()
    fun title(id: String) = L("drop.$id")

    LaunchedEffect(Unit) {
        sources = withContext(Dispatchers.IO) { uris.map { describeDrop(app, it) } }
        try {
            dirs = state.model.page { it.assistantDropDirs(serverId, place) }
            phase = DropPhase.READY
        } catch (e: LinagerError) {
            failure = dropError(e)
            phase = DropPhase.FAILED
        }
    }

    fun send(to: String) {
        folder = to
        fraction = 0f
        answers = emptyList()
        phase = DropPhase.SENDING
        val batch = AssistDrop.newBatch()
        job = scope.launch {
            try {
                val got = mutableListOf<AssistDropAnswer>()
                sources.forEachIndexed { i, source ->
                    current = source.name
                    val a = state.model.page {
                        it.assistantDrop(serverId, place, to, batch, source.name, source.size, { app.contentResolver.openInputStream(source.uri) ?: throw IOException("no file") }) { p ->
                            fraction = (i + p) / sources.size
                        }
                    }
                    got += a
                    answers = got.toList()
                }
                fraction = 1f
                phase = DropPhase.DONE
                if (got.none { it.renamed }) {
                    delay(1000)
                    if (phase == DropPhase.DONE) close()
                }
            } catch (e: CancellationException) {
                throw e
            } catch (e: LinagerError) {
                failure = dropError(e)
                phase = DropPhase.FAILED
            } catch (e: IOException) {
                failure = e.message.orEmpty()
                phase = DropPhase.FAILED
            }
        }
    }

    SheetFrame(L("drop.title"), close = { job?.cancel(); close() }) {
        Column(Modifier.padding(horizontal = 20.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
            when (phase) {
                DropPhase.LOADING -> Box(Modifier.fillMaxWidth().padding(vertical = 40.dp), contentAlignment = Alignment.Center) { Txt(L("common.loading"), 14f, theme.mute) }
                DropPhase.READY, DropPhase.SENDING -> {
                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon(if (nobody) "lock" else "user", 24, theme.fg2)
                        Column {
                            Txt(who, 15f, theme.fg, weight = FontWeight.Bold, lines = 1)
                            Txt(if (nobody) L("drop.signin") else label, 12.5f, theme.mute)
                        }
                    }
                    if (phase == DropPhase.READY) {
                        val total = sources.sumOf { maxOf(it.size, 0L) }
                        Row(
                            Modifier.fillMaxWidth().background(theme.hover, RoundedCornerShape(14.dp)).padding(horizontal = 14.dp, vertical = 11.dp),
                            horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Icon("file", 18, theme.fg2)
                            Txt(if (sources.size == 1) sources[0].name else L("drop.count", sources.size), 14.5f, theme.fg, Modifier.weight(1f), lines = 1)
                            if (total > 0) Txt(android.text.format.Formatter.formatShortFileSize(context, total), 12.5f, theme.mute)
                        }
                        Txt(L("drop.where").uppercase(), 11.5f, theme.mute, Modifier.padding(top = 6.dp), weight = FontWeight.Medium, tracking = 0.9f)
                        for (id in AssistDrop.folders) {
                            val path = dirs?.path(id)
                            val usable = !nobody && path != null
                            Row(
                                Modifier.fillMaxWidth().background(theme.hover, RoundedCornerShape(14.dp)).press(RoundedCornerShape(14.dp), enabled = usable) { send(id) }
                                    .padding(horizontal = 14.dp, vertical = 12.dp),
                                horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Icon(when (id) { "desk" -> "monitor"; "docs" -> "file"; else -> "download" }, 20, if (usable) theme.fg2 else theme.mute)
                                Column(Modifier.weight(1f)) {
                                    Txt(title(id), 15.5f, if (usable) theme.fg else theme.mute)
                                    Txt(if (nobody) "—" else path.orEmpty(), 11.5f, theme.mute, lines = 1)
                                }
                                Icon("right", 16, theme.mute)
                            }
                        }
                        if (nobody) Txt(L("drop.nobodyHint"), 12.5f, theme.mute)
                    } else {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            Icon("upload", 16, theme.fg2)
                            Txt(L("drop.sending", title(folder)), 14.5f, theme.fg, Modifier.weight(1f))
                            Txt("${(fraction * 100).toInt()}%", 12.5f, theme.mute)
                        }
                        Box(Modifier.fillMaxWidth().height(6.dp).background(theme.track, Capsule)) {
                            Box(Modifier.fillMaxWidth(fraction.coerceIn(0f, 1f)).fillMaxHeight().background(theme.accent, Capsule))
                        }
                        Txt(current, 12.5f, theme.mute, lines = 1)
                        SecondaryButton(L("common.cancel")) { job?.cancel(); phase = DropPhase.READY }
                    }
                }
                DropPhase.DONE -> {
                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon("check", 26, theme.okT)
                        Column {
                            Txt(L("drop.done", title(folder)), 16f, theme.fg, weight = FontWeight.Bold)
                            Txt("${answers.lastOrNull()?.user ?: who}, $label", 12.5f, theme.mute)
                        }
                    }
                    if (answers.size == 1) Txt(answers[0].path, 12f, theme.fg2)
                    if (answers.any { it.renamed }) Txt(L("drop.renamed"), 12.5f, theme.warnT)
                    PrimaryButton(L("common.close"), onClick = close)
                }
                DropPhase.FAILED -> {
                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon("alert", 26, theme.warnT)
                        Column {
                            Txt(L("drop.failed"), 16f, theme.fg, weight = FontWeight.Bold)
                            Txt(failure, 13f, theme.mute)
                        }
                    }
                    if (answers.isNotEmpty()) Txt(L("drop.partial"), 12.5f, theme.mute)
                    PrimaryButton(L("common.close"), onClick = close)
                }
            }
        }
    }
}
