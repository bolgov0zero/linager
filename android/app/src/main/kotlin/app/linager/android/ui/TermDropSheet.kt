package app.linager.android.ui

import android.net.Uri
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

// A file of the phone sent to the folder a terminal is in (ios/App/Terminal/TermDropSheet.swift): the folder the shell is in now, and one
// button that sends the files there. The computer finds the folder itself, writes as the account the shell runs as, and never replaces a file.

/** What is said about a failure: the refusals of this route have words of their own. */
private fun termDropError(e: LinagerError): String =
    if (e is LinagerError.Server && e.status == 404) L("term.drop.err.closed") else dropError(e)

@Composable
fun TermDropSheet(state: ShellState, serverId: String, mark: String, uris: List<Uri>, close: () -> Unit) {
    val context = LocalContext.current
    val app = context.applicationContext
    val scope = rememberCoroutineScope()
    var phase by remember { mutableStateOf(DropPhase.LOADING) }
    var dir by remember { mutableStateOf<TermDropDir?>(null) }
    var sources by remember { mutableStateOf<List<DropSource>>(emptyList()) }
    var fraction by remember { mutableFloatStateOf(0f) }
    var current by remember { mutableStateOf("") }
    var answers by remember { mutableStateOf<List<AssistDropAnswer>>(emptyList()) }
    var failure by remember { mutableStateOf("") }
    var job by remember { mutableStateOf<Job?>(null) }

    LaunchedEffect(Unit) {
        sources = withContext(Dispatchers.IO) { uris.map { describeDrop(app, it) } }
        try {
            dir = state.model.page { it.terminalDropDir(serverId, mark) }
            phase = DropPhase.READY
        } catch (e: LinagerError) {
            failure = termDropError(e)
            phase = DropPhase.FAILED
        }
    }

    fun send() {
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
                        it.terminalDrop(serverId, mark, batch, source.name, source.size, { app.contentResolver.openInputStream(source.uri) ?: throw IOException("no file") }) { p ->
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
                failure = termDropError(e)
                phase = DropPhase.FAILED
            } catch (e: IOException) {
                failure = e.message.orEmpty()
                phase = DropPhase.FAILED
            }
        }
    }

    SheetFrame(L("term.drop.title"), close = { job?.cancel(); close() }) {
        Column(Modifier.padding(horizontal = 20.dp), verticalArrangement = Arrangement.spacedBy(14.dp)) {
            when (phase) {
                DropPhase.LOADING -> Box(Modifier.fillMaxWidth().padding(vertical = 40.dp), contentAlignment = Alignment.Center) { Txt(L("common.loading"), 14f, theme.mute) }
                DropPhase.READY, DropPhase.SENDING -> {
                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
                        Icon("folder", 24, theme.fg2)
                        Column {
                            Txt(dir?.path ?: "—", 14.5f, theme.fg, weight = FontWeight.Bold, lines = 2)
                            Txt(listOfNotNull(dir?.user?.ifEmpty { null }).joinToString(" · "), 12.5f, theme.mute, lines = 1)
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
                        if (dir?.usable == true) {
                            PrimaryButton(L("term.drop.here")) { send() }
                        } else {
                            Txt(L(if (dir?.reason == "closed") "term.drop.err.closed" else "term.drop.err.nofolder"), 13f, theme.warnT)
                        }
                    } else {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            Icon("upload", 16, theme.fg2)
                            Txt(L("term.drop.sending"), 14.5f, theme.fg, Modifier.weight(1f))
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
                            Txt(L("term.drop.done"), 16f, theme.fg, weight = FontWeight.Bold)
                            Txt(dir?.path.orEmpty(), 12.5f, theme.mute, lines = 1)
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
                    if (answers.isNotEmpty()) Txt(L("term.drop.partial"), 12.5f, theme.mute)
                    PrimaryButton(L("common.close"), onClick = close)
                }
            }
        }
    }
}
