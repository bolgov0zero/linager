package app.linager.android.ui

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.os.Build
import android.os.Handler
import android.os.Looper
import androidx.activity.compose.BackHandler
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.calculateZoom
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.TransformOrigin
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.toArgb
import androidx.compose.ui.input.pointer.PointerEventPass
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import app.linager.android.R
import app.linager.android.core.*
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import org.connectbot.terminal.ModifierManager
import org.connectbot.terminal.SelectionController
import org.connectbot.terminal.Terminal
import org.connectbot.terminal.TerminalEmulatorFactory

private const val DEFAULT_SIZE = 13f
private val SIZES = 6f..22f

/** One terminal: the emulator, the shell behind it and the held keys. It lives while the terminal is open, apart from the screen that draws it. */
class TerminalHandle(override val card: ServerCard, private val context: Context, model: AppModel, scope: CoroutineScope) : LiveConnection {
    override val key get() = "term:${card.id}"
    override val icon get() = "terminal"
    override val kind get() = "kind.terminal"
    override val note get() = if (lost) L("term.closed") else session.user
    override val lost get() = !session.live
    override val alive get() = session.live

    private val main = Handler(Looper.getMainLooper())
    private val clipboard = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
    var version by mutableIntStateOf(0)
        private set
    val held = HeldKeys { version++ }
    var selection: SelectionController? = null

    // one cell to start with: the first layout always differs, and the shell is opened with the real size
    val emulator = TerminalEmulatorFactory.create(
        initialRows = 1, initialCols = 1,
        onKeyboardInput = { bytes -> session.send(held.typed(bytes)) },
        onResize = { size -> session.size(size.columns, size.rows) },
        // a program on the server copies (OSC 52)
        onClipboardCopy = { text -> copy(text) },
    )

    val session: TerminalSession = TerminalSession(
        scope, model.shellApi(), card.id,
        output = { bytes -> emulator.writeInput(bytes) },
        post = { work -> main.post(work) },
    )

    /** A held key changes what the system keyboard types as well. */
    val modifiers = object : ModifierManager {
        override fun isCtrlActive() = held.ctrl
        override fun isAltActive() = held.alt
        override fun isShiftActive() = held.shift
        override fun clearTransients() = held.releaseAfterTyping()
    }

    val host = KeyHost(
        // the number is read where a key asks: that key is drawn again when a held one changes
        isActive = { id -> version >= 0 && held.isActive(id) },
        isAvailable = held::isAvailable, press = ::press,
    )

    private fun copy(text: String) = clipboard.setPrimaryClip(ClipData.newPlainText("terminal", text))

    fun paste() {
        val text = clipboard.primaryClip?.takeIf { it.itemCount > 0 }?.getItemAt(0)?.coerceToText(context)?.toString()
        if (!text.isNullOrEmpty()) emulator.pasteText(text)
    }

    private fun press(id: String) {
        when (val action = held.press(id)) {
            // after what the emulator has still to send, in the order of the presses
            is KeyAction.Bytes -> main.post { session.send(action.bytes) }
            is KeyAction.Key -> emulator.dispatchKey(action.modifiers, action.code)
            KeyAction.Paste -> paste()
            KeyAction.Copy -> selection?.copySelection()?.takeIf { it.isNotEmpty() }?.let { copy(it) }
            KeyAction.None -> {}
        }
    }

    override fun close() {
        session.close()
        emulator.close()
    }
}

/** A head with the server and the account, the emulator, the extra keyboard (ios/App/Terminal/TerminalView.swift). */
@Composable
fun TerminalScreen(state: ShellState, terminal: TerminalHandle) {
    val close = { state.connections.close(terminal) }
    // the screen goes into the corner of the dock, and grows out of it when it comes back
    val shown = remember { Animatable(0.6f) }
    val motion = rememberCoroutineScope()
    LaunchedEffect(Unit) { shown.animateTo(1f, snapSpring()) }
    val minimize: () -> Unit = {
        motion.launch {
            shown.animateTo(0f, tween(220))
            state.connections.minimize()
        }
    }
    val context = LocalContext.current
    val density = LocalDensity.current
    val store = remember { context.getSharedPreferences("terminal", Context.MODE_PRIVATE) }
    val typeface = remember { context.resources.getFont(R.font.ubuntu_mono_regular) }
    var size by remember { mutableFloatStateOf(store.getFloat("size", DEFAULT_SIZE).coerceIn(SIZES.start, SIZES.endInclusive)) }
    var shownSize by remember { mutableStateOf<Float?>(null) }
    var full by remember { mutableStateOf(false) }
    var keyboard by remember { mutableStateOf(true) }
    // the full set is going away and the system keyboard is on its way: the room is kept, so the screen does not jump
    var returning by remember { mutableStateOf(false) }
    var users by remember { mutableStateOf(false) }
    var snippets by remember { mutableStateOf(false) }
    // a file of the phone for the folder the shell is in: the mark of the shell is taken when the button is pressed
    var dropUris by remember { mutableStateOf<List<android.net.Uri>?>(null) }
    var dropMark by remember { mutableStateOf("") }
    val picker = androidx.activity.compose.rememberLauncherForActivityResult(androidx.activity.result.contract.ActivityResultContracts.OpenMultipleDocuments()) { if (it.isNotEmpty()) dropUris = it }
    val session = terminal.session
    val card = state.cards.firstOrNull { it.id == terminal.card.id } ?: terminal.card

    val ime = WindowInsets.ime.getBottom(density)
    val bars = WindowInsets.navigationBars.getBottom(density)
    val saved = remember { store.getFloat("keyboard", 291f) }
    var keyboardHeight by remember { mutableStateOf(saved.dp) }
    LaunchedEffect(ime) {
        if (ime > bars && returning && with(density) { ime.toDp() } >= keyboardHeight - 24.dp) returning = false
        // the height of the keyboard of the system as it was last seen: the full set is as tall
        delay(300)
        val height = with(density) { ime.toDp() }
        if (height > 120.dp && height < 500.dp) {
            keyboardHeight = height
            store.edit().putFloat("keyboard", height.value).apply()
        }
    }
    LaunchedEffect(returning) {
        if (returning) {
            delay(700)
            returning = false
        }
    }
    LaunchedEffect(shownSize) {
        if (shownSize != null) {
            delay(1000)
            shownSize = null
        }
    }
    LaunchedEffect(Unit) { state.model.loadKeyboard() }

    val background = theme.term
    val foreground = theme.fg
    LaunchedEffect(theme.dark) { terminal.emulator.setDefaultColors(foreground.toArgb(), background.toArgb()) }

    fun resize(value: Float) {
        val next = (Math.round(value * 2) / 2f).coerceIn(SIZES.start, SIZES.endInclusive)
        if (next == size) return
        size = next
        shownSize = next
        store.edit().putFloat("size", next).apply()
    }

    // under the keys the buttons of the system stand on the colour of the keys, not on a veil of their own (the lists keep the veil)
    val window = (context as? android.app.Activity)?.window ?: (LocalView.current.context as? android.app.Activity)?.window
    DisposableEffect(window) {
        if (Build.VERSION.SDK_INT >= 29) window?.isNavigationBarContrastEnforced = false
        onDispose { if (Build.VERSION.SDK_INT >= 29) window?.isNavigationBarContrastEnforced = true }
    }

    // the keyboard of the system goes with the screen: left alone it stays over the lists and the button of the minimized terminals
    val activityWindow = window
    DisposableEffect(activityWindow) {
        onDispose { activityWindow?.let { WindowCompat.getInsetsController(it, it.decorView).hide(WindowInsetsCompat.Type.ime()) } }
    }

    val over = session.state is TerminalState.Closed || session.state is TerminalState.Failed || session.state == TerminalState.TooMany
    BackHandler {
        when {
            users || snippets -> {
                users = false
                snippets = false
            }
            // the full set stands for the keyboard: "back" puts it away as it does the keyboard
            full -> {
                full = false
                keyboard = false
            }
            // a back gesture ends nothing: the shell is put away into the corner
            over -> close()
            else -> minimize()
        }
    }

    Column(
        Modifier.fillMaxSize()
            .graphicsLayer {
                val k = shown.value
                alpha = k.coerceIn(0f, 1f)
                scaleX = 0.4f + 0.6f * k
                scaleY = 0.4f + 0.6f * k
                transformOrigin = TransformOrigin(0.9f, 0.95f)
            }
            .background(background).pointerInput(Unit) { detectTapGestures { } },
    ) {
        Row(
            Modifier.fillMaxWidth().background(theme.bg).statusBarsPadding().padding(6.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp),
        ) {
            IconButton("x") { close() }
            IconButton("minus", onClick = minimize)
            Column(Modifier.weight(1f).padding(start = 4.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    LevelDot(levelOf(card))
                    Txt(card.name, 16f, theme.fg, weight = FontWeight.Medium, lines = 1)
                }
                Txt(if (session.user.isEmpty()) card.address else card.address + " · " + session.user, 12f, theme.mute, mono = true, lines = 1)
            }
            if (session.users.isNotEmpty()) {
                IconButton("user", on = users) {
                    snippets = false
                    users = !users
                }
            }
            val open = session.state == TerminalState.Open
            Box(Modifier.alpha(if (open) 1f else 0.4f)) {
                IconButton("upload") {
                    val mark = session.dropMark ?: return@IconButton
                    dropMark = mark
                    picker.launch(arrayOf("*/*"))
                }
            }
            Box(Modifier.alpha(if (open) 1f else 0.4f)) {
                IconButton("code", on = snippets) {
                    users = false
                    snippets = open && !snippets
                }
            }
        }

        Box(Modifier.weight(1f).fillMaxWidth()) {
            Box(Modifier.fillMaxSize().pinch({ size }, ::resize) { resize(DEFAULT_SIZE) }) {
                Terminal(
                    terminalEmulator = terminal.emulator,
                    modifier = Modifier.fillMaxSize().padding(horizontal = 2.dp),
                    typeface = typeface,
                    initialFontSize = size.sp,
                    minFontSize = SIZES.start.sp,
                    maxFontSize = SIZES.endInclusive.sp,
                    backgroundColor = background,
                    foregroundColor = foreground,
                    keyboardEnabled = true,
                    showSoftKeyboard = keyboard && !full,
                    modifierManager = terminal.modifiers,
                    onTerminalTap = {
                        if (full) returning = true
                        full = false
                        keyboard = true
                        users = false
                        snippets = false
                    },
                    onSelectionControllerAvailable = { terminal.selection = it },
                    onPasteRequest = { terminal.paste() },
                    // a link in the output is not opened: what a server prints is not to be trusted with the phone
                    onHyperlinkClick = {},
                )
            }
            shownSize?.let {
                Box(
                    Modifier.align(Alignment.Center).background(theme.pop, Capsule).border(1.dp, theme.line, Capsule).padding(horizontal = 20.dp, vertical = 10.dp),
                ) { Txt(L("term.size", it.toInt()), 17f, theme.fg, weight = FontWeight.Medium) }
            }
            (session.state as? TerminalState.Closed)?.let { closed ->
                Column(
                    Modifier.align(Alignment.BottomCenter).padding(12.dp).fillMaxWidth().shadow(18.dp, rounded(24))
                        .background(theme.pop, rounded(24)).border(1.dp, theme.line, rounded(24)).padding(16.dp),
                    verticalArrangement = Arrangement.spacedBy(4.dp),
                ) {
                    Txt(L("term.closed"), 17f, theme.fg, weight = FontWeight.Bold)
                    val why = when {
                        closed.lost -> L("droid.term.lost") + "\n" + closed.reason
                        closed.reason == "exit" -> L("term.closed.exit")
                        else -> closed.reason
                    }
                    Txt(why, 13.5f, theme.mute)
                    Spacer(Modifier.height(8.dp))
                    PrimaryButton(L("term.reconnect")) { session.reconnect() }
                }
            }
            if (snippets) {
                Box(Modifier.fillMaxSize().pointerInput(Unit) { detectTapGestures { snippets = false } })
                Box(
                    Modifier.align(Alignment.TopEnd).padding(8.dp).widthIn(max = 350.dp).fillMaxWidth().shadow(18.dp, rounded(22))
                        .background(theme.pop, rounded(22)).padding(6.dp),
                ) { SnippetList(session) { snippets = false } }
            }
            if (users) {
                Box(Modifier.fillMaxSize().pointerInput(Unit) { detectTapGestures { users = false } })
                Column(
                    Modifier.align(Alignment.TopEnd).padding(8.dp).width(240.dp).heightIn(max = 360.dp).shadow(18.dp, rounded(22))
                        .background(theme.pop, rounded(22)).verticalScroll(rememberScrollState()).padding(6.dp),
                ) {
                    (listOf("") + session.users).forEach { name ->
                        Row(
                            Modifier.fillMaxWidth().height(46.dp).press(rounded(16)) { users = false; session.switchUser(name) }.padding(horizontal = 12.dp),
                            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
                        ) {
                            Icon("user", 19, theme.fg2)
                            Txt(name.ifEmpty { L("term.user.default") }, 15.5f, theme.fg, Modifier.weight(1f), lines = 1)
                            if (name == session.user) Icon("check", 18, theme.accentT)
                        }
                    }
                }
            }
        }

        val keys = ime > bars || full || returning
        if (keys) {
            ExtraKeyBar(
                state.model.keyboard.bar().blocks, terminal.host, full,
                toggleFull = {
                    if (full) {
                        returning = true
                        keyboard = true
                    }
                    full = !full
                },
                hide = {
                    full = false
                    keyboard = false
                },
            )
        }
        if (full) {
            Column(Modifier.background(theme.keyboard)) {
                FullKeySet(terminal.host, (keyboardHeight - with(density) { bars.toDp() }).coerceAtLeast(160.dp))
                Spacer(Modifier.navigationBarsPadding())
            }
        } else {
            val room = with(density) { maxOf(ime, bars).toDp() }
            Spacer(Modifier.fillMaxWidth().height(if (returning) maxOf(room, keyboardHeight) else room).background(if (keys) theme.keyboard else background))
        }
    }
    // the system keyboard that was put away by "back" is asked for again by the next tap
    var seen by remember { mutableStateOf(false) }
    LaunchedEffect(ime > bars) {
        if (ime > bars) seen = true else if (seen && !full) {
            seen = false
            keyboard = false
        }
    }

    dropUris?.let { TermDropSheet(state, card.id, dropMark, it) { dropUris = null } }

    // a failure is told, and the screen goes with it
    val failure = when (val s = session.state) {
        is TerminalState.Failed -> errorText(s.error)
        TerminalState.TooMany -> L("term.tooMany", card.name)
        else -> null
    }
    if (failure != null) {
        Sheet({ close() }) {
            Txt(L("term.failed.title"), 22f, theme.fg, weight = FontWeight.Bold)
            Txt(failure, 14.5f, theme.fg2)
            PrimaryButton(L("common.ok")) { close() }
        }
    }
}

/** Two fingers change the size of the letters; a double tap of two fingers brings the usual one back. The emulator sees one finger only. */
private fun Modifier.pinch(size: () -> Float, resize: (Float) -> Unit, reset: () -> Unit): Modifier = pointerInput(Unit) {
    var lastTap = 0L
    awaitEachGesture {
        val first = awaitFirstDown(requireUnconsumed = false, pass = PointerEventPass.Initial)
        val start = size()
        var zoom = 1f
        var two = false
        var end = first.uptimeMillis
        do {
            val event = awaitPointerEvent(PointerEventPass.Initial)
            end = event.changes.maxOf { it.uptimeMillis }
            if (event.changes.count { it.pressed } >= 2) {
                two = true
                zoom *= event.calculateZoom()
                // a small trembling of two fingers is a tap, not a pinch
                if (zoom !in 0.95f..1.05f) resize(start * zoom)
            }
            if (two) event.changes.forEach { it.consume() }
        } while (event.changes.any { it.pressed })
        if (two && zoom in 0.95f..1.05f && end - first.uptimeMillis < 300) {
            if (first.uptimeMillis - lastTap < 500) {
                reset()
                lastTap = 0
            } else {
                lastTap = first.uptimeMillis
            }
        }
    }
}
