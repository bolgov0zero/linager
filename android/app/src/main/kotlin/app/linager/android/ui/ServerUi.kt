package app.linager.android.ui

import kotlinx.coroutines.Job
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import app.linager.android.core.*
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/** What a section of a server has to work with: the server, the popups, the pick, and the calls. */
class ServerUi(val state: ShellState, serverId: String, val scope: CoroutineScope) {
    val id = serverId
    val popups = Popups()
    val selection = Selection()
    val model get() = state.model

    /** What is going up or down: its words, and how far it has got (null: not known). */
    var transfer by mutableStateOf<Pair<String, Float?>?>(null)
    /** The packing or unpacking in flight, to be stopped by the person. */
    var archiving by mutableStateOf<Job?>(null)

    /** The server as it is now; the page closes when it goes from the dashboard. */
    val card get() = state.cards.firstOrNull { it.id == id } ?: ServerCard(id)
    val windows get() = isWindows(card.os)

    suspend inline fun <reified T> get(tail: String): T = model.page { it.ask<T>(id, "GET", tail) }

    suspend inline fun <reified T> send(method: String, tail: String, body: String? = null, seconds: Long = 90): T =
        model.page { it.ask<T>(id, method, tail, body, seconds) }

    suspend fun act(method: String, tail: String, body: String? = null, seconds: Long = 90) {
        model.page { it.call(method, serverPath(id, tail), body, seconds) }
    }

    fun say(text: String) = state.say(text)

    /** An action of the person: it goes on when the page is left, what fails is said. */
    fun run(failed: ((LinagerError) -> Unit)? = null, block: suspend () -> Unit): Job =
        scope.launch {
            try {
                block()
            } catch (e: LinagerError) {
                if (failed != null) failed(e) else say(errorText(e))
            }
        }
}

/** What a page asks for again and again while it is on the screen. */
class Load<T> {
    var data by mutableStateOf<T?>(null)
    var failure by mutableStateOf<LinagerError?>(null)
    internal var fetch: suspend () -> T = { throw LinagerError.NotFound }

    suspend fun reload() {
        try {
            data = fetch()
            failure = null
        } catch (e: LinagerError) {
            // what was shown stays when a later request fails
            if (data == null) failure = e
        } catch (e: CancellationException) {
            throw e
        }
    }
}

/** Asks at once, then every `every` seconds while the application is on the screen; a change of `key` asks at once. */
@Composable
fun <T> loading(every: Int, key: Any? = null, fetch: suspend () -> T): Load<T> {
    val load = remember { Load<T>() }
    refresh(load, every, key, fetch)
    return load
}

/** The same for a load that the page keeps itself. */
@Composable
fun <T> refresh(load: Load<T>, every: Int, key: Any? = null, fetch: suspend () -> T) {
    SideEffect { load.fetch = fetch }
    val owner = LocalContext.current as? LifecycleOwner
    LaunchedEffect(load, key) {
        load.fetch = fetch
        suspend fun loop() {
            while (true) {
                load.reload()
                delay(every * 1000L)
            }
        }
        if (owner == null) loop() else owner.lifecycle.repeatOnLifecycle(Lifecycle.State.STARTED) { loop() }
    }
}

@Composable
fun PageStatus(failure: LinagerError?, retry: () -> Unit) {
    Column(Modifier.fillMaxWidth()) {
        if (failure == null) {
            Txt("…", 24f, theme.mute, Modifier.fillMaxWidth().padding(top = 40.dp), align = TextAlign.Center)
        } else {
            EmptyNote("alert", L("srv.files.failed"), errorText(failure))
            Row(Modifier.padding(horizontal = 80.dp, vertical = 20.dp)) { ShortButton(L("common.retry"), onClick = retry) }
        }
    }
}

/** The content of a section: it pulls to refresh, and until the first answer says what is going on. */
@Composable
fun SectionScroll(load: Load<*>, content: @Composable ColumnScope.() -> Unit) {
    val scope = rememberCoroutineScope()
    PullRefresh({ load.reload() }) {
        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).navigationBarsPadding().padding(bottom = 110.dp)) {
            if (load.data != null) content() else PageStatus(load.failure) { scope.launch { load.reload() } }
        }
    }
}

/** The same for a long list: only what is seen is drawn. */
@Composable
fun SectionList(load: Load<*>, content: LazyListScope.() -> Unit) {
    val scope = rememberCoroutineScope()
    PullRefresh({ load.reload() }) {
        LazyColumn(Modifier.fillMaxSize().navigationBarsPadding(), contentPadding = PaddingValues(bottom = 110.dp)) {
            if (load.data != null) content() else item { PageStatus(load.failure) { scope.launch { load.reload() } } }
        }
    }
}
