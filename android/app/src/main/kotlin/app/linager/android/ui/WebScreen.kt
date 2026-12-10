package app.linager.android.ui

import android.annotation.SuppressLint
import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import android.content.MutableContextWrapper
import android.graphics.Bitmap
import android.net.Uri
import android.view.ViewGroup
import android.webkit.*
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clipToBounds
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import app.linager.android.core.*
import app.linager.android.data.AndroidTrust
import java.io.ByteArrayInputStream
import java.text.DateFormat
import java.util.Locale
import kotlin.math.roundToInt
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive

// A web resource opened in the application, through the server and its agent (ios/App/Web/WebScreen.swift).

enum class WebPhase { STARTING, READY, FAILED }

/** What a web resource that is open keeps while its screen is minimized: the intermediary, the page itself, what is known of the certificate. */
class WebHandle(
    override val card: ServerCard, val resource: WebResource, private val app: Context, private val model: AppModel, private val scope: CoroutineScope,
) : LiveConnection {
    private val prefs = app.getSharedPreferences("web", Context.MODE_PRIVATE)
    private val zoomKey = "zoom.${resource.id}"
    /** A name of its own for every resource: the cookies of one are not shown to another. */
    private val host = "r${resource.id}.localhost"

    var phase by mutableStateOf(WebPhase.STARTING)
        private set
    /** Why nothing can be shown: the tunnel did not open (`phase` is FAILED), or the page that was asked for did not come. */
    var failure by mutableStateOf<String?>(null)
        private set
    var certificate by mutableStateOf<WebCertificate?>(null)
        private set
    var progress by mutableFloatStateOf(0f)
        private set
    var loading by mutableStateOf(false)
        private set
    var zoom by mutableFloatStateOf(prefs.getFloat(zoomKey, 1f))
        private set
    var prompt by mutableStateOf<WebPrompt?>(null)
        private set
    /** A word to the person, said by the screen that is shown. */
    var notice by mutableStateOf<Pair<Int, String>?>(null)
    private var notices = 0
    /** Counts the pages made: another one is another view on the screen. */
    var generation by mutableIntStateOf(0)
        private set

    val auth = WebAuth { prompt = it }

    private var proxy: WebProxy? = null
    private var port = 0
    private var start = ""
    private var target: WebTarget? = null
    private var view: WebView? = null
    private var wrapper: MutableContextWrapper? = null
    private var attempt = 0
    private var closed = false

    /** Asks the screen for files of the phone; null while there is no screen. */
    var pickFiles: ((Intent) -> Boolean)? = null
    private var files: ValueCallback<Array<Uri>>? = null

    override val key get() = "web:${resource.id}"
    override val icon get() = "globe"
    override val kind get() = "mode.web"
    override val title get() = resource.name
    override val note get() = if (lost) L("web.unreachable") else L("web.via", resource.serverName)
    override val lost get() = phase == WebPhase.FAILED
    override val alive get() = phase == WebPhase.READY

    private val live get() = model.webResources.firstOrNull { it.id == resource.id } ?: resource

    /** Opens the intermediary, and the page after it. A try that is under way is given up. */
    fun start() {
        if (closed) return
        val mine = ++attempt
        end()
        phase = WebPhase.STARTING
        failure = null
        certificate = null
        val to = WebTarget.of(resource.address) ?: return fail(L("web.badAddress"))
        target = to
        val settings = live
        val made = WebProxy(
            to, settings.tlsMode, settings.tlsPin, webKey(),
            // a thread of the intermediary waits; the call itself is made where the state of the application lives
            open = { runBlocking(Dispatchers.Main) { model.page { it.openWebTunnel(resource.id) } } },
            explain = ::webFailure,
            system = AndroidTrust,
        )
        proxy = made
        scope.launch {
            try {
                val (shown, at) = withContext(Dispatchers.IO) { made.check() to made.start() }
                if (mine != attempt || closed) return@launch
                certificate = shown
                port = at
                start = "http://$host:$at${to.path}"
                // the journal of the server is told once; a failure of that is not a failure of the page
                scope.launch {
                    try {
                        model.page { it.call("POST", "api/web/resources/${resource.id}/open", "{}") }
                    } catch (e: LinagerError) {
                    }
                }
                give(made.key) {
                    if (mine == attempt && !closed) {
                        generation += 1
                        phase = WebPhase.READY
                    }
                }
            } catch (e: Exception) {
                if (mine == attempt && !closed) fail(webFailure(e))
                if (mine == attempt) stopProxy()
            }
        }
    }

    private fun fail(text: String) {
        failure = text
        phase = WebPhase.FAILED
    }

    /** Hands our page the secret the intermediary asks for. Nothing is left on the phone from the pages that were closed before. */
    private fun give(secret: String, then: () -> Unit) {
        val cookies = CookieManager.getInstance()
        fun set() = cookies.setCookie("http://$host:$port/", "${WebHead.KEY_COOKIE}=$secret; Path=/; HttpOnly") { then() }
        if (open.add(this) && open.size == 1) cookies.removeAllCookies { set() } else set()
    }

    private fun stopProxy() {
        val old = proxy ?: return
        proxy = null
        // closing a socket is work of the network, which is not done on the main thread
        Thread { old.close() }.start()
    }

    private fun end() {
        auth.reset()
        files?.onReceiveValue(null)
        files = null
        stopProxy()
        view?.let { old ->
            (old.parent as? ViewGroup)?.removeView(old)
            old.stopLoading()
            old.clearCache(true)
            old.destroy()
        }
        view = null
        wrapper = null
        loading = false
        progress = 0f
    }

    override fun close() {
        if (closed) return
        closed = true
        attempt += 1
        end()
        if (open.remove(this) && open.isEmpty()) {
            CookieManager.getInstance().removeAllCookies(null)
            WebStorage.getInstance().deleteAllData()
            WebViewDatabase.getInstance(app).clearHttpAuthUsernamePassword()
        }
    }

    fun reload() {
        val page = view
        if (phase == WebPhase.READY && page != null) {
            auth.navigationStarted()
            failure = null
            page.reload()
        } else start()
    }

    fun canGoBack() = phase == WebPhase.READY && view?.canGoBack() == true

    fun goBack() {
        failure = null
        view?.goBack()
    }

    fun say(text: String) {
        notice = ++notices to text
    }

    /** What the page has for a sign-in now. */
    fun probe(answer: (WebForm) -> Unit) {
        val page = view ?: return answer(WebForm())
        page.evaluateJavascript(WebLogin.probe) { json ->
            answer(runCatching {
                val o = Json.parseToJsonElement(json).jsonObject
                fun flag(name: String) = o[name]?.jsonPrimitive?.booleanOrNull == true
                WebForm(flag("found"), flag("user"), flag("pw"))
            }.getOrDefault(WebForm()))
        }
    }

    /** Fills the form of the page of the resource; `done` is told whether there was one. */
    fun fill(user: String?, password: String?, submit: Boolean, done: (Boolean) -> Unit) {
        val page = view ?: return done(false)
        // never into a page of another address
        if (page.url?.let { local(Uri.parse(it)) } != true) return done(false)
        page.evaluateJavascript(WebLogin.fill(user, password, submit)) { done(it == "true") }
    }

    fun zoomTo(value: Double) {
        zoom = value.toFloat()
        prefs.edit().putFloat(zoomKey, zoom).apply()
        view?.let(::scale)
    }

    // The page is scaled by the CSS property `zoom` of its root: it reflows to the width of the screen. A pinch stays the one of the view.
    private fun scale(page: WebView) {
        val value = String.format(Locale.US, "%.3f", zoom)
        page.evaluateJavascript("if (document.documentElement) document.documentElement.style.zoom = '$value'", null)
    }

    /** The view of the page for a screen: the one that is kept, or a new one that loads the address. */
    fun attach(context: Context): android.view.View {
        wrapper?.baseContext = context
        view?.let {
            (it.parent as? ViewGroup)?.removeView(it)
            it.onResume()
            return it
        }
        val around = MutableContextWrapper(context)
        val page = runCatching { create(around) }.getOrElse {
            // the phone has no web view, or it is being updated this very moment
            fail(it.message.orEmpty())
            return android.view.View(context)
        }
        wrapper = around
        view = page
        // the bar from the first moment: the view says that a page has started only when the answer is on its way
        loading = true
        page.loadUrl(start)
        return page
    }

    fun detach() {
        view?.onPause()
        wrapper?.baseContext = app
    }

    private fun local(url: Uri) = url.scheme == "http" && url.host == host && url.port == port

    private fun web(url: Uri) = url.scheme == "http" || url.scheme == "https"

    private fun blocked(url: Uri) = say(L("web.blocked", url.host.orEmpty()))

    @SuppressLint("SetJavaScriptEnabled")
    private fun create(context: Context): WebView = WebView(context).apply {
        layoutParams = ViewGroup.LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
        setBackgroundColor(android.graphics.Color.WHITE)
        settings.javaScriptEnabled = true
        settings.domStorageEnabled = true
        settings.builtInZoomControls = true
        settings.displayZoomControls = false
        settings.useWideViewPort = true
        settings.loadWithOverviewMode = true
        settings.allowFileAccess = false
        settings.allowContentAccess = false
        settings.setGeolocationEnabled(false)
        webViewClient = object : WebViewClient() {
            /** A link that leaves for another address goes through the same tunnel when it is the address of the resource, and nowhere otherwise. */
            override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                val url = request.url
                auth.navigationStarted()
                if (local(url) || url.scheme == "about" || url.scheme == "blob" || url.scheme == "data") return false
                if (!web(url)) return true
                if (url.host.equals(target?.host, ignoreCase = true)) {
                    val rest = (url.encodedPath?.ifEmpty { null } ?: "/") + (url.encodedQuery?.let { "?$it" } ?: "") + (url.encodedFragment?.let { "#$it" } ?: "")
                    view.loadUrl("http://$host:$port$rest")
                } else blocked(url)
                return true
            }

            // a form that is posted elsewhere does not pass the check above: it is stopped here, before anything leaves the phone
            override fun shouldInterceptRequest(view: WebView, request: WebResourceRequest): WebResourceResponse? {
                val url = request.url
                if (!request.isForMainFrame || !web(url) || local(url)) return null
                view.post { blocked(url) }
                return WebResourceResponse("text/plain", "utf-8", 204, "No Content", emptyMap(), ByteArrayInputStream(ByteArray(0)))
            }

            override fun onPageStarted(view: WebView, url: String?, favicon: Bitmap?) {
                loading = true
                failure = null
            }

            override fun onPageCommitVisible(view: WebView, url: String?) = scale(view)

            override fun onPageFinished(view: WebView, url: String?) {
                loading = false
                scale(view)
                // a page that forbids zooming may still be pinched
                view.evaluateJavascript(UNLOCK_ZOOM, null)
            }

            override fun onReceivedError(view: WebView, request: WebResourceRequest, error: WebResourceError) {
                if (request.isForMainFrame && local(request.url)) {
                    loading = false
                    failure = error.description?.toString().orEmpty()
                }
            }

            /** HTTP Basic and Digest. Only the resource itself is answered: another address never gets what was typed. */
            override fun onReceivedHttpAuthRequest(view: WebView, handler: HttpAuthHandler, asking: String?, realm: String?) {
                if (asking?.substringBefore(':') != host) return handler.cancel()
                auth.handle(realm.orEmpty()) { given -> if (given == null) handler.cancel() else handler.proceed(given.first, given.second) }
            }

            override fun onRenderProcessGone(view: WebView, detail: RenderProcessGoneDetail): Boolean {
                // the page took the memory or broke: the application goes on, the resource is opened anew by hand
                end()
                fail("")
                return true
            }
        }
        webChromeClient = object : WebChromeClient() {
            override fun onProgressChanged(view: WebView, value: Int) {
                // the view has a `progress` of its own
                this@WebHandle.progress = value / 100f
                loading = value < 100
            }

            override fun onShowFileChooser(view: WebView, callback: ValueCallback<Array<Uri>>, params: FileChooserParams): Boolean {
                val pick = pickFiles ?: return false
                files?.onReceiveValue(null)
                files = callback
                val intent = params.createIntent()
                if (params.mode == FileChooserParams.MODE_OPEN_MULTIPLE) intent.putExtra(Intent.EXTRA_ALLOW_MULTIPLE, true)
                if (!pick(intent)) chosen(Activity.RESULT_CANCELED, null)
                return true
            }
        }
    }

    fun chosen(result: Int, data: Intent?) {
        val answer = files ?: return
        files = null
        val many = data?.clipData?.takeIf { result == Activity.RESULT_OK }?.let { clip -> Array(clip.itemCount) { clip.getItemAt(it).uri } }
        // only what a picker hands over as a document: never a path of the files of this application
        val list = (many ?: WebChromeClient.FileChooserParams.parseResult(result, data))?.filter { it.scheme == "content" && it.authority != "${app.packageName}.files" }
        answer.onReceiveValue(list?.toTypedArray())
    }

    private companion object {
        /** The resources that have been given cookies and are not closed. */
        val open = mutableSetOf<WebHandle>()

        const val UNLOCK_ZOOM = "(function(){var m=document.querySelector('meta[name=viewport]');if(!m)return;var c=m.getAttribute('content')||'';" +
            "var n=c.replace(/user-scalable\\s*=\\s*(no|0)/ig,'user-scalable=yes').replace(/maximum-scale\\s*=\\s*[0-9.]+/ig,'maximum-scale=10');" +
            "if(n!==c)m.setAttribute('content',n)})()"
    }
}

/** What went wrong on the way to a resource, in the words of the application. */
fun webFailure(e: Throwable): String = when (e) {
    is WebTlsError.Changed -> L("web.cert.changed")
    is WebTlsError.Untrusted -> L("web.cert.untrusted")
    is WebTlsError.Failed -> if (e.why.isEmpty()) L("web.tls.failed") else L("web.tls.failedWhy", e.why)
    is LinagerError -> errorText(e)
    else -> e.message.orEmpty()
}

@Composable
fun WebScreen(state: ShellState, handle: WebHandle) {
    val context = LocalContext.current
    val lock = LocalLock.current?.first
    val scope = LocalAppScope.current
    var menu by remember { mutableStateOf(false) }
    var card by remember { mutableStateOf(false) }
    var keysShown by remember { mutableStateOf(false) }
    val biometry = vaultBiometry(state)
    val resource = state.model.webResources.firstOrNull { it.id == handle.resource.id } ?: handle.resource
    val server = state.cards.firstOrNull { it.id == resource.serverId }
    val serverName = resource.serverName.ifEmpty { server?.name.orEmpty() }
    val target = remember(resource.address) { WebTarget.of(resource.address) }
    val close = { state.connections.close(handle) }
    val minimize = { state.connections.minimize() }
    val toServer = {
        val id = resource.serverId
        close()
        state.openPage(id)
    }

    val picker = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) {
        lock?.picked()
        handle.chosen(it.resultCode, it.data)
    }
    DisposableEffect(handle) {
        handle.pickFiles = { intent ->
            lock?.pick()
            try {
                picker.launch(intent)
                true
            } catch (e: ActivityNotFoundException) {
                lock?.picked()
                false
            }
        }
        onDispose { handle.pickFiles = null }
    }

    // a back gesture ends nothing: first the page goes back, then the resource is put away into the corner
    BackHandler {
        when {
            handle.canGoBack() -> handle.goBack()
            handle.phase == WebPhase.FAILED -> close()
            else -> minimize()
        }
    }

    Box(Modifier.fillMaxSize().background(theme.bg).pointerInput(Unit) { detectTapGestures { } }) {
        Column(Modifier.fillMaxSize().statusBarsPadding().navigationBarsPadding().imePadding()) {
            // the head
            Row(Modifier.padding(horizontal = 6.dp, vertical = 6.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(2.dp)) {
                HeadIcon("x", L("common.close"), close)
                HeadIcon("minus", L("common.minimize"), minimize)
                Row(
                    Modifier.weight(1f).padding(horizontal = 2.dp).height(46.dp).background(theme.chip, Capsule)
                        .semantics { contentDescription = L("web.card.title") + ", " + resource.name }
                        .press(Capsule) { card = true }.padding(horizontal = 14.dp),
                    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    // green for https, amber for https whose certificate is not checked, red for http (nothing is encrypted from the server on)
                    val route = if (target?.isSecure != true) theme.critT else if (resource.tlsMode == "off" || resource.tlsMode.isEmpty()) theme.warnT else theme.okT
                    Icon(if (target?.isSecure == true) "lock" else "alert", 16, route)
                    Column(Modifier.weight(1f)) {
                        Txt(resource.name, 14.5f, theme.fg, weight = FontWeight.Medium, lines = 1)
                        Txt(resource.address, 11.5f, theme.mute, mono = true, lines = 1)
                    }
                }
                HeadIcon("key", L("web.keys.title")) {
                    if (state.vault.state == VaultState.LOCKED && biometry.ready) biometry.open { keysShown = true } else keysShown = true
                }
                HeadIcon("rotate", L("web.reload")) { handle.reload() }
                HeadIcon("more", L("common.more")) { menu = true }
            }
            // the page. Until it has something to show, a web view fills with its background all it is let to draw on, which without the clip
            // is the whole window: the head would be gone under white
            Box(Modifier.weight(1f).fillMaxWidth().clipToBounds()) {
                if (handle.phase == WebPhase.READY) {
                    key(handle.generation) { AndroidView({ handle.attach(it) }, Modifier.fillMaxSize(), onRelease = { handle.detach() }) }
                }
                val failure = handle.failure
                when {
                    failure != null -> WebFailed(failure, { handle.reload() }, toServer.takeIf { state.hasDevices })
                    handle.phase == WebPhase.STARTING -> Box(Modifier.fillMaxSize().background(Color.White), contentAlignment = Alignment.Center) {
                        Txt("…", 28f, Color(0xFF8A8A8A))
                    }
                }
                if (handle.phase == WebPhase.READY && handle.loading) {
                    Box(Modifier.fillMaxWidth(handle.progress.coerceIn(0.05f, 1f)).height(3.dp).background(theme.accent))
                }
            }
            Row(Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 10.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                LevelDot(server?.let(::levelOf) ?: Level.OFF)
                Txt(L("web.via", serverName), 12.5f, theme.mute, lines = 1)
            }
        }

        val toast = handle.notice ?: state.toast
        ToastLayer(toast, WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding() + 40.dp) {
            handle.notice = null
            state.clearToast()
        }

        if (menu) {
            WebMenu({ menu = false }) {
                // the menu stays open while the scale is changed
                ZoomRow(handle)
                PopRow(MenuItem("rotate", L("web.reload")) {}) {
                    menu = false
                    handle.reload()
                }
                val favorite = resource.favorite
                PopRow(MenuItem("star", L(if (favorite) "act.unfavorite" else "act.favorite")) {}) {
                    menu = false
                    scope.launch {
                        try {
                            state.model.setWebFavorite(resource.id, !favorite)
                            handle.say(L(if (favorite) "act.unfavorited" else "act.favorited"))
                        } catch (e: LinagerError) {
                            handle.say(errorText(e))
                        }
                    }
                }
                PopRow(MenuItem("copy", L("act.copyLink")) {}) {
                    menu = false
                    copyText(context, resource.address)
                    handle.say(L("common.copied"))
                }
                if (state.hasDevices) PopRow(MenuItem("computer", L("web.toServer")) {}) {
                    menu = false
                    toServer()
                }
            }
        }
        if (card) WebCard(resource, target, serverName, handle.certificate, { card = false }) { pin ->
            card = false
            copyText(context, pin)
            handle.say(L("common.copied"))
        }
        handle.prompt?.let { prompt -> key(prompt.id) { WebSignIn(state, resource, target, prompt, handle.auth) } }
        if (keysShown) WebKeys(state, handle, resource) { keysShown = false }
    }
}

/** The keys that fit the login form of a resource: the ones of the resource and of its server first. */
private fun webSections(state: ShellState, resource: WebResource): VaultSections {
    val folder = resource.folderId ?: state.cards.firstOrNull { it.id == resource.serverId }?.folderId
    val known = VaultKnown(
        (state.cards.map { it.id } + state.model.webResources.map { "web:${it.id}" }).toSet(), state.folders.map { it.id.toString() }.toSet(),
    )
    return VaultKeys.sectionsForResource(resource.id, resource.serverId, state.vault.vault?.entries.orEmpty(), VaultKeys.chain(folder, state.folders), known)
}

@Composable
private fun WebKeys(state: ShellState, handle: WebHandle, resource: WebResource, close: () -> Unit) {
    val context = LocalContext.current
    var form by remember { mutableStateOf<WebForm?>(null) }
    var note by remember { mutableStateOf<String?>(null) }
    LaunchedEffect(Unit) { handle.probe { form = it } }
    fun run(e: VaultEntry, user: Boolean, password: Boolean, submit: Boolean) {
        handle.fill(if (user) e.account else null, if (password) e.password else null, submit) { ok ->
            if (ok) {
                close()
                handle.say(L(if (submit) "web.keys.signedIn" else "web.keys.filled"))
            } else note = L("web.keys.noform")
        }
    }
    fun copy(value: String, secret: Boolean) {
        copyKey(context, value, secret)
        close()
        handle.say(L(if (secret) "keys.copied" else "common.copied"))
    }
    KeysCard(
        state, L("web.keys.open"), L("web.keys.here"), webSections(state, resource), close,
        warning = note ?: if (form?.found == false) L("web.keys.noform") else null,
    ) { e ->
        KeyRow(e, L("web.keys.signin"), enabled = form?.found == true, run = { run(e, user = true, password = true, submit = true) }) {
            KeyAction("user", L("web.keys.onlyLogin"), form?.user == true) { run(e, user = true, password = false, submit = false) }
            KeyAction("key", L("web.keys.onlyPassword"), form?.password == true) { run(e, user = false, password = true, submit = false) }
            KeyAction("copy", L("web.keys.copyLogin")) { copy(e.account, false) }
            KeyAction("copy", L("web.keys.copyPassword"), e.password.isNotEmpty()) { copy(e.password, true) }
        }
    }
}

@Composable
private fun HeadIcon(icon: String, label: String, onClick: () -> Unit) {
    Box(Modifier.semantics { contentDescription = label }) { IconButton(icon, onClick = onClick) }
}

@Composable
private fun WebFailed(text: String, retry: () -> Unit, toServer: (() -> Unit)?) {
    Column(
        Modifier.fillMaxSize().background(theme.bg).pointerInput(Unit) { detectTapGestures { } }.verticalScroll(rememberScrollState()).padding(horizontal = 30.dp),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(10.dp, Alignment.CenterVertically),
    ) {
        Icon("alert", 44, theme.crit)
        Txt(L("web.failed.title"), 20f, theme.fg, weight = FontWeight.Bold, align = TextAlign.Center)
        if (text.isNotEmpty()) Txt(text, 14f, theme.mute, align = TextAlign.Center)
        Row(Modifier.padding(top = 10.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            ShortButton(L("common.retry"), primary = true, onClick = retry)
            if (toServer != null) ShortButton(L("web.toServer"), onClick = toServer)
        }
    }
}

/** A menu of its own at the upper right corner: one of its lines does not close it. */
@Composable
private fun WebMenu(close: () -> Unit, content: @Composable ColumnScope.() -> Unit) {
    Dialog(close, DialogProperties(usePlatformDefaultWidth = false)) {
        Box(Modifier.fillMaxSize().pointerInput(Unit) { detectTapGestures { close() } }.padding(horizontal = 12.dp, vertical = 8.dp), contentAlignment = Alignment.TopEnd) {
            Column(
                Modifier.padding(top = 48.dp).width(264.dp).shadow(20.dp, rounded(28)).background(theme.pop, rounded(28)).border(1.dp, theme.line, rounded(28))
                    .pointerInput(Unit) { detectTapGestures { } }.verticalScroll(rememberScrollState()).padding(horizontal = 8.dp, vertical = 10.dp),
                content = content,
            )
        }
    }
}

/** The scale of the page: minus, the value (a tap on it goes back to 100 %), plus. */
@Composable
private fun ZoomRow(handle: WebHandle) {
    val value = handle.zoom.toDouble()
    @Composable
    fun step(icon: String, up: Boolean, label: String) {
        val edge = if (up) value >= WebZoom.steps.last() - 0.001 else value <= WebZoom.steps.first() + 0.001
        Box(
            Modifier.size(52.dp, 44.dp).alpha(if (edge) 0.4f else 1f).background(theme.chip, Capsule).semantics { contentDescription = label }
                .press(Capsule, enabled = !edge) { handle.zoomTo(WebZoom.next(value, up)) },
            contentAlignment = Alignment.Center,
        ) { Icon(icon, 20, theme.accentT) }
    }
    Row(Modifier.fillMaxWidth().padding(horizontal = 6.dp, vertical = 2.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        step("minus", false, L("web.zoom.out"))
        Box(
            Modifier.weight(1f).height(44.dp).semantics { contentDescription = L("web.zoom.reset") }.press(Capsule) { handle.zoomTo(1.0) },
            contentAlignment = Alignment.Center,
        ) { Txt("${(value * 100).roundToInt()}%", 18f, theme.fg, weight = FontWeight.Medium, lines = 1) }
        step("plus", true, L("web.zoom.in"))
    }
}

/** The card of the connection: the way the certificate is judged, what it says, and whether it is the accepted one. */
@Composable
private fun WebCard(
    resource: WebResource, target: WebTarget?, server: String, certificate: WebCertificate?, close: () -> Unit, copy: (String) -> Unit,
) {
    if (target == null) return
    val mode = resource.tlsMode.ifEmpty { "off" }
    @Composable
    fun fact(title: String, value: String) = Column {
        Txt(L(title), 12f, theme.mute)
        Txt(value, 14.5f, theme.fg)
    }
    Dialog(close, DialogProperties(usePlatformDefaultWidth = false)) {
        Box(Modifier.fillMaxSize().pointerInput(Unit) { detectTapGestures { close() } }.padding(16.dp), contentAlignment = Alignment.Center) {
            Column(
                Modifier.width(330.dp).shadow(20.dp, rounded(28)).background(theme.pop, rounded(28)).border(1.dp, theme.line, rounded(28))
                    .pointerInput(Unit) { detectTapGestures { } }.verticalScroll(rememberScrollState()).padding(horizontal = 8.dp, vertical = 10.dp),
            ) {
                Column(Modifier.padding(start = 14.dp, end = 14.dp, top = 8.dp, bottom = 6.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Txt(L("web.card.title"), 18f, theme.fg, weight = FontWeight.Bold)
                    if (!target.isSecure) {
                        Txt(L("web.card.http"), 14f, theme.critT)
                        fact("web.card.address", resource.address)
                        fact("web.card.route", L("web.card.route.http", server))
                        Txt(L("web.card.advice"), 13.5f, theme.mute)
                    } else {
                        fact("web.card.mode", L("web.card.mode.$mode"))
                        val info = certificate?.info
                        if (info == null) {
                            Txt(L("web.card.none"), 14f, theme.mute)
                        } else {
                            fact("web.card.subject", info.subject)
                            fact("web.card.issuer", if (info.selfSigned) L("web.card.self") else info.issuer)
                            info.notAfter?.let { fact("web.card.until", DateFormat.getDateInstance(DateFormat.LONG, Locale(Strings.language)).format(it)) }
                            Column(Modifier.fillMaxWidth().press(rounded(8)) { copy(info.pin) }) {
                                Txt(L("web.card.pin"), 12f, theme.mute)
                                Txt(info.pin, 11.5f, theme.fg, mono = true)
                            }
                            val (words, color) = when {
                                mode == "pin" -> L("web.card.ok.pin") to theme.okT
                                mode == "verify" || certificate.valid -> L("web.card.ok.valid") to theme.okT
                                else -> L("web.card.off") to theme.warnT
                            }
                            Txt(words, 13.5f, color)
                        }
                    }
                }
                PopRow(MenuItem("check", L("common.ok")) {}, close)
            }
        }
    }
}

/** The sign-in a resource asks for itself. Nothing is kept on the phone: it lives while the resource is open. */
@Composable
private fun WebSignIn(state: ShellState, resource: WebResource, target: WebTarget?, prompt: WebPrompt, auth: WebAuth) {
    var fromKey by remember { mutableStateOf<String?>(null) }
    var keysShown by remember { mutableStateOf(false) }
    val biometry = vaultBiometry(state)
    var user by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    val ready = user.isNotEmpty()
    val host = target?.host ?: resource.address
    val who = if (prompt.realm.isEmpty()) host else "$host (${prompt.realm})"
    SheetFrame(L("web.auth.title"), { auth.cancel(prompt.id) }, resource.name, large = true) {
        PageNote(L("web.auth.asks", who))
        if (prompt.wrong) Box(Modifier.padding(horizontal = 20.dp, vertical = 4.dp)) { FormNote(L("web.auth.wrong"), theme.warnT) }
        Field(L("web.auth.user"), user, { user = it }, mono = true, first = true)
        Field(L("web.auth.password"), password, { password = it }, secure = true)
        fromKey?.let { PageNote(L("rdp.fromKey.used", it)) }
        Row(Modifier.padding(horizontal = 20.dp)) {
            ShortButton(L("rdp.fromKey"), icon = "key") {
                if (state.vault.state == VaultState.LOCKED && biometry.ready) biometry.open { keysShown = true } else keysShown = true
            }
        }
        Box(Modifier.padding(horizontal = 20.dp, vertical = 8.dp)) { PrimaryButton(L("web.keys.signin"), enabled = ready) { auth.submit(prompt.id, user, password) } }
    }
    if (keysShown) KeysCard(state, L("web.keys.open"), L("web.keys.here"), webSections(state, resource), { keysShown = false }) { e ->
        KeyPick(e) {
            user = e.account
            password = e.password
            fromKey = e.name
            keysShown = false
        }
    }
}
