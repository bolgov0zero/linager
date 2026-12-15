package app.linager.android

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.view.WindowManager
import androidx.activity.ComponentActivity
import androidx.activity.compose.BackHandler
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.unit.dp
import androidx.core.view.WindowCompat
import androidx.lifecycle.lifecycleScope
import androidx.compose.runtime.snapshotFlow
import app.linager.android.core.*
import app.linager.android.data.SecureStore
import app.linager.android.ui.*
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : ComponentActivity() {
    private lateinit var app: LinagerApp
    private lateinit var model: AppModel
    private lateinit var state: ShellState
    private lateinit var unlocker: Unlocker
    /** The application came to the front and has not asked who it is yet: once, a refusal waits for the button. */
    private var askWho = true
    private var localDenied by mutableStateOf(false)
    private var afterAnswer: (() -> Unit)? = null
    private val askLocalNetwork = registerForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        localDenied = !granted
        afterAnswer?.invoke()
        afterAnswer = null
    }
    // the notification of the open terminals; without it they are held all the same
    private val askNotifications = registerForActivityResult(ActivityResultContracts.RequestPermission()) {}

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        app = application as LinagerApp
        model = app.model
        state = ShellState(getSharedPreferences("shell", Context.MODE_PRIVATE), model, app.connections, app.vault, app.vaultSecret, app.scope)
        unlocker = Unlocker(this, app.lock)
        if (model.screen == Screen.LAUNCHING) {
            val saved = SecureStore(this).load()
            if (saved == null) model.launch() else reaching(saved.host) { model.launch() }
        }
        setContent {
            App(this, state, app.lock, unlocker, localDenied) { address, port -> reaching(Endpoint.parse(address, port)?.host) { model.connect(address, port) } }
        }
        lifecycleScope.launch {
            snapshotFlow { app.connections.all.isNotEmpty() || app.ddns.active }.collect { open ->
                if (open && Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
                    askNotifications.launch(Manifest.permission.POST_NOTIFICATIONS)
                }
            }
        }
    }

    /** Android 17 and later keep the local network closed until the person allows it: it is asked for before a server there is reached. */
    private fun reaching(host: String?, then: () -> Unit) {
        if (host == null || Build.VERSION.SDK_INT < 37 || checkSelfPermission(Manifest.permission.ACCESS_LOCAL_NETWORK) == PackageManager.PERMISSION_GRANTED) {
            localDenied = false
            then()
            return
        }
        lifecycleScope.launch {
            if (!withContext(Dispatchers.IO) { isLocalAddress(host) }) {
                then()
                return@launch
            }
            afterAnswer = then
            askLocalNetwork.launch(Manifest.permission.ACCESS_LOCAL_NETWORK)
        }
    }

    // the stream of live events runs only while the application is on the screen
    override fun onStart() {
        super.onStart()
        app.vault.returned()
        model.appear()
        // the application was opened: DuckDNS is told where the phone is (not oftener than every 20 seconds)
        app.scope.launch { app.ddns.refresh(DdnsSource.START) }
    }

    override fun onResume() {
        super.onResume()
        if (askWho && app.lock.locked) {
            askWho = false
            unlocker.ask { if (it) app.lock.unlocked() }
        }
    }

    override fun onStop() {
        model.disappear()
        // the screen of the code of the phone is a part of unlocking, not a way out of the application
        if (!isChangingConfigurations && !app.lock.asking) {
            app.lock.left()
            askWho = true
        }
        // a picker of files is a part of the application too
        if (!isChangingConfigurations && !app.lock.asking && !app.lock.picks) app.vault.left()
        super.onStop()
    }
}

@Composable
fun App(
    activity: ComponentActivity, state: ShellState, lock: AppLock, unlocker: Unlocker?, localDenied: Boolean,
    connect: (String, String) -> Unit,
) {
    val model = state.model
    val dark = when (state.themeChoice) {
        ThemeChoice.SYSTEM -> isSystemInDarkTheme()
        ThemeChoice.LIGHT -> false
        ThemeChoice.DARK -> true
    }
    val system = LocalConfiguration.current.locales[0].language
    Strings.language = when (state.language) {
        LanguageChoice.SYSTEM -> if (system == "ru") "ru" else "en"
        LanguageChoice.RU -> "ru"
        LanguageChoice.EN -> "en"
    }
    val view = LocalView.current
    // the recent applications show no picture of one that has a lock
    LaunchedEffect(lock.enabled) {
        if (Build.VERSION.SDK_INT >= 33) activity.setRecentsScreenshotEnabled(!lock.enabled)
        else if (lock.enabled) activity.window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        else activity.window.clearFlags(WindowManager.LayoutParams.FLAG_SECURE)
    }
    SideEffect {
        val bars = WindowCompat.getInsetsController(activity.window, view)
        bars.isAppearanceLightStatusBars = !dark
        bars.isAppearanceLightNavigationBars = !dark
    }
    CompositionLocalProvider(LocalPalette provides remember(dark) { Palette(dark) }, LocalAppScope provides (activity.application as? LinagerApp)?.scope.let { it ?: activity.lifecycleScope }) {
        Box(Modifier.fillMaxSize().background(theme.bg)) {
            // nothing of the application is drawn while it is locked: not a window over it either
            if (lock.locked && model.screen != Screen.CONNECT) {
                LockScreen { unlocker?.ask { if (it) lock.unlocked() } }
                return@Box
            }
            when (model.screen) {
                Screen.LAUNCHING -> Image(painterResource(R.drawable.logo), null, Modifier.align(Alignment.Center).size(96.dp).clip(rounded(24)))
                Screen.CONNECT -> ConnectScreen(model, localDenied, connect)
                Screen.LOGIN -> LoginScreen(model)
                Screen.WAITING -> WaitingScreen(model)
                // another server was opened: what belonged to the one that was left (its pages, its connections) is built again
                Screen.DASHBOARD -> key(model.serverEpoch) { CompositionLocalProvider(LocalLock provides (lock to unlocker)) {
                    Shell(state)
                    state.connections.active?.let {
                        key(it) {
                            when (it) {
                                is TerminalHandle -> TerminalScreen(state, it)
                                is RemoteHandle -> RemoteScreen(state, it)
                                is WebHandle -> WebScreen(state, it)
                            }
                        }
                    }
                } }
            }
            model.pinProblem?.let { PinChangeSheet(model, it) }
        }
    }
    LaunchedEffect(model.screen) { if (model.screen != Screen.DASHBOARD) state.leave() }
    // the person moved to another server: what was open on the old one ends with it
    LaunchedEffect(model.serverEpoch) {
        state.leave()
        state.connections.closeAll()
    }
}

@Composable
private fun Shell(state: ShellState) {
    // a server was opened, added, forgotten: the person is told when the main screen is there
    LaunchedEffect(state.model.notice) {
        state.model.notice?.let {
            state.say(it.words())
            state.model.notice = null
        }
    }
    // the server of the open page went from the dashboard: back to the list
    LaunchedEffect(state.cards, state.pageId) {
        if (state.pageId != null && state.cards.isNotEmpty() && state.page == null) state.pageId = null
    }
    Box(Modifier.fillMaxSize()) {
        Drawer(state, menu = { ShellMenu(state) }) {
            Main(state)
        }
        state.rdpLogin?.let { key(it.id) { RdpLoginSheet(state, it) } }
        ToastLayer(state.toast, WindowInsets.navigationBars.asPaddingValues().calculateBottomPadding()) { state.clearToast() }
    }
    // the back button and the back gesture of Android go the way the swipe of the iPhone goes
    BackHandler(state.menuOpen || state.searching || state.canGoBack) {
        when {
            state.menuOpen -> state.menuOpen = false
            state.searching -> {
                state.searching = false
                state.query = ""
            }
            else -> state.back()
        }
    }
}

@Composable
private fun Main(state: ShellState) {
    Box(Modifier.fillMaxSize()) {
        // the screen of the section stays under the page of a server: the way back shows it, as it was left
        // a part or a page that the account does not have (a remembered one, a changed access) is left at once
        val sections = state.sections
        val section = if (state.section in sections) state.section else sections.first()
        LaunchedEffect(sections) {
            if (state.section !in sections) state.section = sections.first()
            if (state.pageId != null && !state.hasDevices) state.pageId = null
        }
        when (section) {
            Section.CONSOLE -> ConsoleScreen(state)
            Section.SERVERS -> ServersScreen(state)
            Section.SETTINGS -> SettingsScreen(state)
        }
        state.page?.let { card -> BackPage { key(card.id) { ServerPage(state, card) } } }
        ConnectionDock(state)
    }
}
