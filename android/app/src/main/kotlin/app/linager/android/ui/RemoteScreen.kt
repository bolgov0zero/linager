package app.linager.android.ui

import android.app.Activity
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.pm.ActivityInfo
import androidx.activity.compose.BackHandler
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.positionChange
import androidx.compose.ui.layout.boundsInRoot
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.LifecycleOwner
import app.linager.android.core.*
import app.linager.android.data.NativeRdpEngine
import kotlin.math.roundToInt
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay

/** One session of the Assistant or of a remote desktop with what its screen has been set to. It lives while it is open, apart from the screen that draws it. */
class RemoteHandle(
    override val card: ServerCard, val windowsSession: String, context: Context, model: AppModel, scope: CoroutineScope,
    /** The sign-in of a remote desktop, kept in memory to connect again; null: the Assistant. */
    private val rdp: RdpParams? = null,
) : LiveConnection {
    private val clipboard = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
    private val app = context
    val picture = BitmapPicture()
    val surface = SurfaceState()
    val session = RemoteSession(
        scope, model.shellApi(), card.id, windowsSession, picture, words = { L(it) },
        copy = { clipboard.setPrimaryClip(ClipData.newPlainText("Linager", it)) },
        desktop = rdp?.let { params -> { events -> model.page { it.openDesktop(card.id, params, NativeRdpEngine(), events) } } },
        soundOut = { AudioTrackSink() },
    )

    var folded by mutableStateOf(false)
    /** The panel was folded because the keyboard came up: it comes back when the keyboard goes. */
    var autoFolded = false
    var selectMode by mutableStateOf(false)
    /** Where the folded button was dragged to, in pixels. */
    var button by mutableStateOf<Offset?>(null)

    fun clipboardText(): String? = clipboard.primaryClip?.takeIf { it.itemCount > 0 }?.getItemAt(0)?.coerceToText(app)?.toString()

    override val key get() = (if (rdp != null) "rdp:" else "asst:") + card.id
    override val icon get() = if (rdp != null) "monitor" else "buoy"
    override val kind get() = if (rdp != null) "kind.rdp" else "kind.assistant"
    override val note get() = if (lost) L("remote.closed") else ""
    override val lost get() = session.isOver
    override val alive get() = !session.isOver
    override fun close() = session.close()
}

// smaller than the 44 points of the iPhone: on a phone of Android those looked too large to the owner
private val BUTTON = 36.dp
private val FOLDED = 40.dp

private enum class PanelMenu { KEYS, MOUSE, ZOOM, CLIPBOARD, MONITOR }

/** The computer on the whole screen, held sideways, with a panel over it (ios/App/RemoteScreen.swift). */
@Composable
fun RemoteScreen(state: ShellState, handle: RemoteHandle) {
    val session = handle.session
    val context = LocalContext.current
    val root = LocalView.current
    val density = LocalDensity.current
    val store = remember { context.getSharedPreferences("remote", Context.MODE_PRIVATE) }
    var zoom by remember { mutableStateOf(RemoteZoom.entries.firstOrNull { it.name == store.getString("zoom", null) } ?: RemoteZoom.FIT) }
    var touch by remember { mutableStateOf(RemoteTouch.entries.firstOrNull { it.name == store.getString("touch", null) } ?: RemoteTouch.DIRECT) }
    var showStats by remember { mutableStateOf(store.getBoolean("stats", true)) }
    var menu by remember { mutableStateOf<PanelMenu?>(null) }
    /** The question before the keyboard and the mouse of the computer are blocked. */
    var askLock by remember { mutableStateOf(false) }
    var full by remember { mutableStateOf(false) }
    var returning by remember { mutableStateOf(false) }
    var wanted by remember { mutableStateOf(false) }
    var typing by remember { mutableStateOf(false) }
    var surface by remember { mutableStateOf<RemoteSurfaceView?>(null) }
    var keysShown by remember { mutableStateOf(false) }
    // a file of the phone to send to the computer: the system picker, then the sheet with the folders
    var dropUris by remember { mutableStateOf<List<android.net.Uri>?>(null) }
    val picker = androidx.activity.compose.rememberLauncherForActivityResult(androidx.activity.result.contract.ActivityResultContracts.OpenMultipleDocuments()) { if (it.isNotEmpty()) dropUris = it }
    val biometry = vaultBiometry(state)
    // with the vault closed and the passphrase behind the biometrics they are asked for at once, and the list follows
    fun openKeys() {
        if (state.vault.state == VaultState.LOCKED && biometry.ready) biometry.open { keysShown = true } else keysShown = true
    }

    val close = { state.connections.close(handle) }
    val minimize = { state.connections.minimize() }

    LaunchedEffect(Unit) { state.model.loadKeyboard() }

    // sideways and with nothing of the system around while the computer is looked at
    val activity = context as? Activity
    DisposableEffect(activity) {
        val window = activity?.window
        val bars = window?.let { WindowCompat.getInsetsController(it, it.decorView) }
        activity?.requestedOrientation = ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE
        bars?.systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
        bars?.hide(WindowInsetsCompat.Type.systemBars())
        root.keepScreenOn = true
        onDispose {
            activity?.requestedOrientation = ActivityInfo.SCREEN_ORIENTATION_PORTRAIT
            bars?.hide(WindowInsetsCompat.Type.ime())
            bars?.show(WindowInsetsCompat.Type.systemBars())
            root.keepScreenOn = false
        }
    }
    // a session that is not looked at gets no pictures: minimized, locked, or the application in the background
    val owner = context as? LifecycleOwner
    DisposableEffect(owner, handle) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_STOP) session.setPaused(true)
            if (event == Lifecycle.Event.ON_START) session.setPaused(false)
        }
        if (owner != null) owner.lifecycle.addObserver(observer) else session.setPaused(false)
        onDispose {
            owner?.lifecycle?.removeObserver(observer)
            session.setPaused(true)
        }
    }
    // the connection is opened when the screen has turned, so that the picture fits from the first frame
    LaunchedEffect(handle) {
        delay(350)
        session.start()
    }

    val ime = WindowInsets.ime.getBottom(density)
    // the keyboard of the sign-in card is not the keyboard of the computer: no extra keys over it
    val keys = !typing && (ime > 0 || full || returning)
    var seen by remember { mutableStateOf(false) }
    LaunchedEffect(ime > 0) {
        if (typing) return@LaunchedEffect
        if (ime > 0) {
            seen = true
            returning = false
        } else if (seen && !full) {
            seen = false
            wanted = false
        }
    }
    LaunchedEffect(returning) {
        if (returning) {
            delay(700)
            returning = false
        }
    }
    // the panel makes room for the keyboard by itself
    LaunchedEffect(keys) {
        if (keys && !handle.folded) {
            handle.autoFolded = true
            handle.folded = true
            menu = null
        } else if (!keys && handle.autoFolded) {
            handle.autoFolded = false
            handle.folded = false
        }
    }
    fun showKeyboard(show: Boolean) {
        wanted = show
        if (!show) full = false
        surface?.keyboard(show)
    }

    BackHandler {
        when {
            typing -> typing = false
            menu != null -> menu = null
            full -> {
                full = false
                showKeyboard(false)
            }
            session.isOver -> close()
            else -> minimize()
        }
    }

    val direction = LocalLayoutDirection.current
    // with the keyboard up the system shows its buttons at a side even over the whole screen: the picture and the panel stay clear of them
    val cutout = WindowInsets.displayCutout.union(WindowInsets.navigationBars)
    val left = cutout.getLeft(density, direction)
    val right = cutout.getRight(density, direction)
    var keysHeight by remember { mutableIntStateOf(0) }

    BoxWithConstraints(Modifier.fillMaxSize().background(Color.Black).pointerInput(Unit) { detectTapGestures { } }) {
        val width = constraints.maxWidth.toFloat()
        val height = constraints.maxHeight.toFloat()
        AndroidView(
            factory = { made ->
                RemoteSurfaceView(made, handle.picture, handle.surface, session).also { view ->
                    surface = view
                    session.onPicture = { view.refresh() }
                    view.refresh()
                }
            },
            modifier = Modifier.fillMaxSize(),
            update = { view ->
                view.zoom = zoom
                view.touch = touch
                view.selectMode = handle.selectMode
                view.insets(left, right, if (keys) keysHeight else 0)
            },
            onRelease = { session.onPicture = {} },
        )

        val stateNow = session.state
        if (stateNow == RemoteState.Connecting || (!session.hasPicture && stateNow == RemoteState.Open)) {
            Column(
                Modifier.fillMaxSize().background(Color.Black), horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(14.dp, Alignment.CenterVertically),
            ) {
                Spinner()
                Txt(handle.card.name, 17f, Color.White, weight = FontWeight.Bold)
                Txt(L(if (session.asking) "qs.waiting" else "remote.connecting"), 15f, Color.White.copy(alpha = 0.6f), Modifier.padding(horizontal = 40.dp), align = TextAlign.Center)
            }
        }
        if (session.reconnecting || stateNow == RemoteState.Waking) {
            Pill(L(if (session.reconnecting) "remote.reconnecting" else "remote.waking"), Modifier.align(Alignment.TopCenter).padding(top = 58.dp))
        }
        val hello = session.hello
        if (showStats && !session.isRdp && hello != null && stateNow == RemoteState.Open && session.hasPicture && !keys) {
            val stats = session.stats
            Pill(
                L("remote.stats", stats.fps.roundToInt(), String.format(java.util.Locale.US, "%.1f", stats.kbps / 1000.0)),
                Modifier.align(Alignment.BottomStart).padding(start = with(density) { left.toDp() } + 8.dp, bottom = 10.dp), size = 12f,
            )
        }
        session.notice?.let { Pill(it, Modifier.align(Alignment.Center), size = 14.5f) }

        // the keys over the keyboard, or in its place
        Column(Modifier.align(Alignment.BottomCenter).fillMaxWidth().onSizeChanged { keysHeight = it.height }) {
            if (keys) {
                val host = remember(handle) {
                    KeyHost(
                        isActive = { id -> PcModifier.entries.any { it.name.lowercase() == id && it in session.modifiers } },
                        isAvailable = { true }, press = { remoteKey(session, it) },
                    )
                }
                ExtraKeyBar(
                    state.model.keyboard.bar().blocks, host, full,
                    toggleFull = {
                        if (full) {
                            returning = true
                            full = false
                            showKeyboard(true)
                        } else {
                            full = true
                            surface?.keyboard(false)
                        }
                    },
                    hide = { showKeyboard(false) },
                )
                if (full) FullKeySet(host, with(density) { (height * 0.46f).toDp() })
                else Spacer(Modifier.fillMaxWidth().height(with(density) { ime.toDp() }).background(theme.keyboard))
            }
        }

        // the panel
        val buttons = remember { mutableStateMapOf<PanelMenu, Float>() }
        var panelBottom by remember { mutableFloatStateOf(0f) }
        if (!handle.folded) {
            Row(
                Modifier.align(Alignment.TopCenter).padding(top = 8.dp, start = with(density) { maxOf(left, right).toDp() } + 8.dp, end = with(density) { maxOf(left, right).toDp() } + 8.dp)
                    .onGloballyPositioned { panelBottom = it.boundsInRoot().bottom }
                    .shadow(14.dp, Capsule).background(theme.pop, Capsule).border(1.dp, theme.line, Capsule).pointerInput(Unit) { detectTapGestures { } }.padding(4.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                PanelButton("x", L("remote.close"), tint = theme.critT) { close() }
                PanelButton("minus", L("dock.minimize")) { menu = null; minimize() }
                Divider()
                Row(Modifier.weight(1f, fill = false).horizontalScroll(rememberScrollState())) {
                    fun toggle(which: PanelMenu) {
                        menu = if (menu == which) null else which
                    }
                    @Composable
                    fun MenuButton(which: PanelMenu, icon: String, label: String) {
                        Box(Modifier.onGloballyPositioned { buttons[which] = it.boundsInRoot().center.x }) {
                            PanelButton(icon, label, on = menu == which) { toggle(which) }
                        }
                    }
                    PanelButton("kbd", L("remote.keyboard"), on = wanted || full) { menu = null; showKeyboard(!(wanted || full)) }
                    MenuButton(PanelMenu.KEYS, "command", L("remote.keys"))
                    MenuButton(PanelMenu.MOUSE, if (handle.selectMode) "tcursor" else if (touch == RemoteTouch.DIRECT) "hand" else "cursor", L("remote.mouse"))
                    MenuButton(PanelMenu.ZOOM, "maximize", L("remote.zoom"))
                    // the remote desktop has no clipboard and monitors of its own here (the quality is in the Settings)
                    if (!session.isRdp) {
                        MenuButton(PanelMenu.CLIPBOARD, "clipboard", L("remote.clipboard"))
                        // a file goes into the folders of the person at the computer; Quick Support only shows the screen (no files)
                        if (state.model.quickSupport.none { it.id == handle.card.id }) PanelButton("upload", L("remote.sendfile")) { menu = null; picker.launch(arrayOf("*/*")) }
                        if (hello != null && hello.monitors.size > 1) MenuButton(PanelMenu.MONITOR, "monitor", L("remote.monitor"))
                        // the sound of the computer and the lock of its keyboard and mouse: the Assistant of a Windows computer (Quick Support has neither), both off at every connection
                        if (hello != null && state.model.quickSupport.none { it.id == handle.card.id }) {
                            if (hello.audio) PanelButton(if (session.soundOn) "volume" else "volumex", L("remote.sound"), on = session.soundOn) { menu = null; session.toggleSound() }
                            if (hello.lock) PanelButton(if (session.lockedBy != null) "lock" else "lockopen", L("remote.lock"), warn = session.lockedBy != null) {
                                menu = null
                                if (session.lockedBy != null) session.setLock(false) else askLock = true
                            }
                        }
                    }
                    if (session.stats.isSignInDesktop) PanelButton("key", L("remote.signin"), badge = true) {
                        menu = null
                        showKeyboard(false)
                        openKeys()
                    }
                }
                Divider()
                PanelButton("up", L("remote.fold")) {
                    menu = null
                    handle.autoFolded = false
                    handle.folded = true
                }
            }
        }

        if (askLock) Confirm(L("remote.lock.ask.title"), L("remote.lock.ask.text"), L("remote.lock.ask.ok"), close = { askLock = false }) { session.setLock(true) }

        val open = menu
        if (open != null && !handle.folded) {
            val linux = hello?.isLinux == true
            val quick = state.model.quickSupport.any { it.id == handle.card.id }
            fun item(icon: String, key: String, checked: Boolean = false, gap: Boolean = false, run: () -> Unit) =
                MenuItem(icon, L(key), checked = checked, gap = gap, run = run)
            fun shortcut(icon: String, key: String, stroke: KeyStroke, with: Set<PcModifier>, label: String, gap: Boolean = false) =
                item(icon, key, gap = gap) { session.shortcut(stroke, with, label) }
            val ctrl = setOf(PcModifier.CTRL)
            val items: List<MenuItem> = when (open) {
                PanelMenu.KEYS -> if (hello?.isMac == true) buildList {
                    // a Mac: Command is the key the others call Windows
                    val cmd = setOf(PcModifier.WIN)
                    add(shortcut("grid", "remote.keys.cmd", ScanCodes.WIN, emptySet(), "⌘"))
                    add(shortcut("search", "remote.keys.spotlight", ScanCodes.of(' ')!!, cmd, "⌘ Space"))
                    add(shortcut("copy", "remote.keys.alttab", ScanCodes.TAB, cmd, "⌘ Tab"))
                    add(shortcut("x", "remote.keys.esc", ScanCodes.ESC, emptySet(), "Esc"))
                    add(shortcut("copy", "remote.keys.copy", ScanCodes.of('c')!!, cmd, "⌘ C", gap = true))
                    add(shortcut("clipboard", "remote.keys.paste", ScanCodes.of('v')!!, cmd, "⌘ V"))
                } else buildList {
                    if (!linux && !quick) add(item("lock", if (session.isRdp) "remote.keys.cadrdp" else "remote.keys.cad") { session.ctrlAltDel() })
                    add(shortcut("grid", "remote.keys.win", ScanCodes.WIN, emptySet(), "Win"))
                    add(shortcut("copy", "remote.keys.alttab", ScanCodes.TAB, setOf(PcModifier.ALT), "Alt+Tab"))
                    if (!linux) add(shortcut("pulse", "remote.keys.taskmgr", ScanCodes.ESC, ctrl + PcModifier.SHIFT, "Ctrl+Shift+Esc"))
                    add(shortcut("x", "remote.keys.esc", ScanCodes.ESC, emptySet(), "Esc"))
                    add(shortcut("copy", "remote.keys.copy", ScanCodes.of('c')!!, ctrl, "Ctrl+C", gap = true))
                    add(shortcut("clipboard", "remote.keys.paste", ScanCodes.of('v')!!, ctrl, "Ctrl+V"))
                }
                PanelMenu.MOUSE -> listOf(
                    item("hand", "remote.mouse.direct", touch == RemoteTouch.DIRECT) { touch = RemoteTouch.DIRECT; store.edit().putString("touch", touch.name).apply() },
                    item("cursor", "remote.mouse.pad", touch == RemoteTouch.PAD) { touch = RemoteTouch.PAD; store.edit().putString("touch", touch.name).apply() },
                    item("tcursor", "remote.mouse.select", handle.selectMode, gap = true) {
                        handle.selectMode = !handle.selectMode
                        session.show(L(if (handle.selectMode) "remote.mouse.select.on" else "remote.mouse.select.off"))
                    },
                )
                PanelMenu.ZOOM -> listOf(RemoteZoom.FIT to ("maximize" to "remote.zoom.fit"), RemoteZoom.WIDTH to ("swap" to "remote.zoom.width"), RemoteZoom.ACTUAL to ("search" to "remote.zoom.actual"))
                    .map { (value, look) ->
                        item(look.first, look.second, zoom == value) {
                            zoom = value
                            surface?.resetZoom()
                            store.edit().putString("zoom", value.name).apply()
                        }
                    } + listOfNotNull(
                        if (session.isRdp) null else item("pulse", "remote.stats.show", showStats, gap = true) { showStats = !showStats; store.edit().putBoolean("stats", showStats).apply() },
                    )
                PanelMenu.CLIPBOARD -> listOf(
                    item("arrowup", "remote.clip.send") { session.sendClipboard(handle.clipboardText()) },
                    item("update", "remote.clip.get") { session.fetchClipboard() },
                )
                PanelMenu.MONITOR -> buildList {
                    add(item("monitor", "remote.monitor.all", hello?.monitor == -1) { session.selectMonitor(-1) })
                    hello?.monitors?.indices?.forEach { i -> add(MenuItem("monitor", L("remote.monitor.n", i + 1), checked = hello.monitor == i) { session.selectMonitor(i) }) }
                }
            }
            Box(Modifier.fillMaxSize().background(Color.Black.copy(alpha = 0.5f)).pointerInput(Unit) { detectTapGestures { menu = null } })
            val menuWidth = with(density) { 270.dp.toPx() }
            val x = ((buttons[open] ?: (width / 2)) - menuWidth / 2).coerceIn(12f, maxOf(12f, width - menuWidth - 12f))
            Column(
                Modifier.offset { IntOffset(x.roundToInt(), panelBottom.roundToInt() + 6.dp.roundToPx()) }.width(270.dp)
                    .heightIn(max = with(density) { maxOf(140f, height - panelBottom - 12.dp.toPx()).toDp() })
                    .shadow(18.dp, rounded(28)).background(theme.pop, rounded(28)).border(1.dp, theme.line, rounded(28)).pointerInput(Unit) { detectTapGestures { } }
                    .verticalScroll(rememberScrollState()).padding(horizontal = 8.dp, vertical = 8.dp),
            ) {
                items.forEach { entry ->
                    if (entry.gap) Spacer(Modifier.height(8.dp))
                    PopRow(entry) {
                        menu = null
                        entry.run()
                    }
                }
            }
        }

        // the panel folded away: a round button that is dragged and keeps to a side
        if (handle.folded) {
            val size = with(density) { FOLDED.toPx() }
            val lowest = maxOf(6f, height - size - with(density) { 24.dp.toPx() } - (if (keys) keysHeight else 0))
            val minX = left + with(density) { 6.dp.toPx() }
            val maxX = maxOf(minX, width - right - size - with(density) { 6.dp.toPx() })
            val place = handle.button ?: Offset(maxX, with(density) { 12.dp.toPx() })
            val shown = Offset(place.x.coerceIn(minX, maxX), place.y.coerceIn(6f, lowest))
            val now by rememberUpdatedState(shown)
            Box(
                Modifier.offset { IntOffset(shown.x.roundToInt(), shown.y.roundToInt()) }.size(FOLDED).shadow(12.dp, CircleShape)
                    .background(theme.pop, CircleShape).border(1.dp, theme.line, CircleShape)
                    .pointerInput(minX, maxX, lowest) {
                        awaitEachGesture {
                            val down = awaitFirstDown()
                            var at = now
                            var way = 0f
                            while (true) {
                                val change = awaitPointerEvent().changes.firstOrNull { it.id == down.id } ?: break
                                if (!change.pressed) break
                                // the button moves under the finger, so its own movement is a part of what the finger has made
                                val delta = change.positionChange()
                                way += delta.getDistance()
                                at = Offset((at.x + delta.x).coerceIn(minX, maxX), (at.y + delta.y).coerceIn(6f, lowest))
                                if (way > 6.dp.toPx()) handle.button = at
                                change.consume()
                            }
                            if (way > 6.dp.toPx()) {
                                handle.button = Offset(if (at.x + size / 2 < width / 2) minX else maxX, at.y)
                            } else {
                                handle.autoFolded = false
                                handle.folded = false
                            }
                        }
                    },
                contentAlignment = Alignment.Center,
            ) { Icon("more", 20, theme.fg) }
        }

        (session.state as? RemoteState.Closed)?.let { closed ->
            EndCard(L("remote.closed"), closed.reason) {
                ShortButton(L("remote.close"), onClick = close)
                ShortButton(L("remote.reconnect"), primary = true) { session.reconnect() }
            }
        }
        val failure = when (val now = session.state) {
            is RemoteState.Failed -> errorText(now.error)
            RemoteState.Busy -> L("remote.busy")
            else -> null
        }
        if (failure != null) EndCard(L("remote.failed.title"), failure) { ShortButton(L("common.ok"), primary = true, onClick = close) }
        if (keysShown) SignInKeys(state, handle, { keysShown = false }) {
            keysShown = false
            typing = true
        }
        if (typing) SignInCard(session) { typing = false }
        dropUris?.let { AssistDropSheet(state, handle, it) { dropUris = null } }
    }
}

/** The keys for the sign-in or UAC screen of the computer: this server's first. */
@Composable
private fun SignInKeys(state: ShellState, handle: RemoteHandle, close: () -> Unit, manual: () -> Unit) {
    val session = handle.session
    val card = handle.card
    val entries = state.vault.vault?.entries.orEmpty()
    val known = VaultKnown(state.cards.map { it.id }.toSet(), state.folders.map { it.id.toString() }.toSet())
    val sections = VaultKeys.sections(entries, card.id, VaultKeys.chain(card.folderId, state.folders), known, "uac")
    fun run(e: VaultEntry, action: SignInAction) {
        if (!session.signIn(e.typing(action))) session.show(L("remote.type.desktop"))
        close()
    }
    KeysCard(
        state, L("remote.signin.open"), L("remote.signin.keys.here"), sections, close,
        warning = if (session.stats.isSignInDesktop) null else L("remote.signin.notnow"), manual = manual, immersive = true,
    ) { e ->
        KeyRow(e, L("remote.signin.act.signin"), enabled = true, run = { run(e, SignInAction.SIGN_IN) }) {
            KeyAction("user", L("remote.signin.act.login")) { run(e, SignInAction.LOGIN) }
            KeyAction("key", L("remote.signin.act.password")) { run(e, SignInAction.PASSWORD) }
        }
    }
}

@Composable
private fun BoxScope.EndCard(title: String, text: String, buttons: @Composable RowScope.() -> Unit) {
    Column(
        Modifier.align(Alignment.Center).padding(24.dp).widthIn(max = 380.dp).shadow(18.dp, rounded(28)).background(theme.pop, rounded(28))
            .border(1.dp, theme.line, rounded(28)).pointerInput(Unit) { detectTapGestures { } }.padding(20.dp),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Txt(title, 18f, theme.fg, weight = FontWeight.Bold, align = TextAlign.Center)
        Txt(text, 14f, theme.mute, align = TextAlign.Center)
        Row(Modifier.padding(top = 8.dp), horizontalArrangement = Arrangement.spacedBy(8.dp), content = buttons)
    }
}

@Composable
private fun Pill(text: String, modifier: Modifier, size: Float = 13f) {
    Box(modifier.background(theme.pop, Capsule).border(1.dp, theme.line, Capsule).padding(horizontal = 12.dp, vertical = 6.dp)) {
        Txt(text, size, theme.fg, weight = FontWeight.Medium, lines = 2)
    }
}

@Composable
private fun Spinner() {
    val turn by rememberInfiniteTransition(label = "spin").animateFloat(0f, 360f, infiniteRepeatable(tween(900, easing = LinearEasing), RepeatMode.Restart), label = "angle")
    Canvas(Modifier.size(34.dp)) {
        drawArc(Color.White.copy(alpha = 0.2f), 0f, 360f, false, style = Stroke(3.dp.toPx()))
        drawArc(Color.White, turn, 90f, false, style = Stroke(3.dp.toPx()))
    }
}

@Composable
private fun PanelButton(icon: String, label: String, on: Boolean = false, badge: Boolean = false, tint: Color? = null, warn: Boolean = false, onClick: () -> Unit) {
    Box(
        Modifier.size(BUTTON).background(if (warn) theme.warnS else if (on) theme.accentSoft else Color.Transparent, CircleShape)
            .semantics { contentDescription = label }.press(CircleShape, onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Icon(icon, 18, tint ?: if (warn) theme.warnT else if (on) theme.accentT else theme.fg2)
        if (badge) Box(Modifier.align(Alignment.TopEnd).padding(top = 7.dp, end = 7.dp).size(7.dp).background(theme.crit, CircleShape))
    }
}

@Composable
private fun Divider() {
    Box(Modifier.padding(horizontal = 4.dp).width(1.dp).height(18.dp).background(theme.line))
}

/**
 * Text for the sign-in screen of the computer, where the clipboard does not work and a layout may not be what it seems. A card at the top:
 * held sideways with the keyboard up there is no room for a sheet.
 */
@Composable
private fun BoxScope.SignInCard(session: RemoteSession, close: () -> Unit) {
    var text by remember { mutableStateOf("") }
    var after by remember { mutableStateOf("") }
    val keyboard = LocalSoftwareKeyboardController.current
    DisposableEffect(Unit) { onDispose { keyboard?.hide() } }
    fun type() {
        if (text.isEmpty()) return
        session.typeOnSignIn(text, after)
        close()
    }
    Box(Modifier.fillMaxSize().background(Color.Black.copy(alpha = 0.5f)).pointerInput(Unit) { detectTapGestures { close() } })
    Column(
        Modifier.align(Alignment.TopCenter).padding(top = 6.dp).widthIn(max = 520.dp).fillMaxWidth().shadow(18.dp, rounded(24))
            .background(theme.bg, rounded(24)).border(1.dp, theme.line, rounded(24)).pointerInput(Unit) { detectTapGestures { } }
            .verticalScroll(rememberScrollState()).padding(vertical = 4.dp),
    ) {
        Row(Modifier.padding(start = 20.dp, end = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            Txt(L("remote.signin.title"), 17f, theme.fg, Modifier.weight(1f), weight = FontWeight.Bold, lines = 1)
            IconButton("x", onClick = close)
        }
        Field("", text, { text = it }, prompt = L("remote.signin.field"), secure = true, first = true)
        Row(Modifier.padding(end = 20.dp), verticalAlignment = Alignment.CenterVertically) {
            SegBar(listOf("" to L("remote.signin.none"), "tab" to L("remote.signin.tab"), "enter" to L("remote.signin.enter")), after, Modifier.weight(1f)) { after = it }
            Row(Modifier.width(120.dp)) { ShortButton(L("remote.signin.type"), primary = true, enabled = text.isNotEmpty()) { type() } }
        }
    }
}
