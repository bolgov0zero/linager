package app.linager.android.ui

import android.content.ClipData
import android.content.ClipDescription
import android.content.ClipboardManager
import android.content.Context
import android.os.Build
import android.os.Handler
import android.os.Looper
import android.os.PersistableBundle
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.window.DialogWindowProvider
import androidx.core.view.WindowCompat
import androidx.core.view.WindowInsetsCompat
import androidx.core.view.WindowInsetsControllerCompat
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import app.linager.android.core.*
import app.linager.android.data.VaultFiles
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

// The keys on the phone (ios/App/Settings/KeysViews.swift): the page of the Settings, and the list that comes up where a login is asked for.

/** Where a key is used, in words. */
fun useText(e: VaultEntry): String = if (e.usesList.size == 3) L("keys.type.any") else e.usesList.joinToString(" · ") { L("keys.type.$it") }

private const val CLIP_LABEL = "linager-key"
// one for all: a new copy takes back the clearing that waited for the one before
private val clipboardTimer = Handler(Looper.getMainLooper())

/** Puts a value of a key into the clipboard. A password is marked as a secret and goes from the clipboard after a minute. */
fun copyKey(context: Context, value: String, secret: Boolean) {
    val board = context.applicationContext.getSystemService(ClipboardManager::class.java)
    val clip = ClipData.newPlainText(CLIP_LABEL, value)
    if (secret) {
        clip.description.extras = PersistableBundle().apply { putBoolean(if (Build.VERSION.SDK_INT >= 33) ClipDescription.EXTRA_IS_SENSITIVE else "android.content.extra.IS_SENSITIVE", true) }
    }
    board.setPrimaryClip(clip)
    clipboardTimer.removeCallbacksAndMessages(CLIP_LABEL)
    if (!secret) return
    clipboardTimer.postAtTime({
        // in the background the clipboard cannot be read: it is cleared then too, the password matters more
        val shown = board.primaryClipDescription
        if (shown != null && shown.label != CLIP_LABEL) return@postAtTime
        if (Build.VERSION.SDK_INT >= 28) board.clearPrimaryClip() else board.setPrimaryClip(ClipData.newPlainText("", ""))
    }, CLIP_LABEL, android.os.SystemClock.uptimeMillis() + 60_000)
}

/** Opens the vault with the passphrase kept behind the biometrics. */
class VaultBiometry(private val state: ShellState, private val unlocker: Unlocker?, private val scope: kotlinx.coroutines.CoroutineScope) {
    val ready get() = state.vaultSecret.exists && unlocker != null

    /** `then` runs after the try, whether the vault is open by then or not: the form of the passphrase is there if not. */
    fun open(then: () -> Unit = {}) {
        val cipher = state.vaultSecret.cipherToRead() ?: return then()
        val ask = unlocker ?: return then()
        ask.crypto(L("keys.faceid.reason"), cipher) { opened ->
            val passphrase = opened?.let(state.vaultSecret::read)
            if (passphrase == null) then()
            else scope.launch {
                state.vault.unlock(passphrase)
                then()
            }
        }
    }
}

@Composable
fun vaultBiometry(state: ShellState): VaultBiometry {
    val unlocker = LocalLock.current?.second
    val scope = LocalAppScope.current
    return remember(state, unlocker) { VaultBiometry(state, unlocker, scope) }
}

/** The file, the passphrase and the buttons: what stands where the vault is not open. */
@Composable
fun VaultUnlockPanel(state: ShellState, side: Int = 20) {
    val vault = state.vault
    val context = LocalContext.current
    val lock = LocalLock.current?.first
    val unlocker = LocalLock.current?.second
    val scope = LocalAppScope.current
    val biometry = vaultBiometry(state)
    var passphrase by remember { mutableStateOf("") }
    // an application that is locked is a person who is known: the keys follow it
    var remember by remember { mutableStateOf(lock?.enabled == true) }
    var kept by remember { mutableStateOf(state.vaultSecret.exists) }
    val picker = rememberLauncherForActivityResult(ActivityResultContracts.OpenDocument()) { uri ->
        lock?.picked()
        if (uri != null) {
            vault.choose(uri.toString(), VaultFiles.keep(context.applicationContext, uri))
            passphrase = ""
            kept = false
        }
    }
    fun pick() {
        lock?.pick()
        runCatching { picker.launch(arrayOf("*/*")) }.onFailure { lock?.picked() }
    }
    fun unlock() {
        if (passphrase.isEmpty() || vault.state == VaultState.UNLOCKING) return
        val typed = passphrase
        val keep = remember && state.vaultSecret.available && !state.vaultSecret.exists
        scope.launch {
            if (!vault.unlock(typed)) return@launch
            passphrase = ""
            if (!keep) return@launch
            val cipher = state.vaultSecret.cipherToKeep() ?: return@launch state.say(L("keys.faceid.failed"))
            unlocker?.crypto(L("keys.faceid.remember"), cipher) { opened ->
                if (opened == null || !state.vaultSecret.keep(opened, typed)) state.vaultSecret.remove()
            }
        }
    }
    Column(verticalArrangement = Arrangement.spacedBy(6.dp)) {
        val name = vault.fileName
        if (name == null) {
            Txt(L("keys.intro"), 14f, theme.mute, Modifier.padding(horizontal = side.dp, vertical = 8.dp))
            Row(Modifier.padding(horizontal = side.dp)) { ShortButton(L("keys.file.choose"), icon = "folder") { pick() } }
        } else {
            Row(Modifier.padding(horizontal = side.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Icon("file", 20, theme.accentT)
                Txt(name, 14f, theme.fg, Modifier.weight(1f), mono = true, lines = 1)
                Box(Modifier.press(Capsule) { pick() }.padding(horizontal = 6.dp, vertical = 4.dp)) { Txt(L("keys.file.change"), 14f, theme.accentT, lines = 1) }
            }
            // Field keeps its own side margin of 20
            Box(Modifier.padding(horizontal = (side - 20).coerceAtLeast(0).dp)) { Field(L("keys.passphrase"), passphrase, { passphrase = it }, secure = true) }
            if (state.vaultSecret.available && !kept && !state.vaultSecret.exists) SwitchLine(L("keys.faceid.remember"), remember) { remember = !remember }
            vault.problem?.let { Box(Modifier.padding(horizontal = side.dp, vertical = 4.dp)) { FormNote(L(it)) } }
            Box(Modifier.padding(horizontal = side.dp, vertical = 6.dp)) {
                PrimaryButton(L("keys.unlock"), busy = vault.state == VaultState.UNLOCKING, enabled = passphrase.isNotEmpty()) { unlock() }
            }
            if (state.vaultSecret.exists && biometry.ready) {
                Row(Modifier.padding(horizontal = side.dp)) { ShortButton(L("keys.unlock.faceid"), icon = "user", enabled = vault.state != VaultState.UNLOCKING) { biometry.open() } }
            }
        }
    }
}

@Composable
fun KeysPage(state: ShellState) {
    val vault = state.vault
    var query by remember { mutableStateOf("") }
    var type by remember { mutableStateOf<String?>(null) }
    var selected by remember { mutableStateOf<VaultEntry?>(null) }
    val popups = remember { Popups() }
    val opened = vault.vault
    if (opened == null) {
        selected = null
        VaultUnlockPanel(state)
        return
    }
    val entry = selected
    if (entry != null) {
        KeyDetail(state, entry) { selected = null }
        return
    }
    fun menu() {
        popups.menu(buildList {
            add(MenuItem("lock", L("keys.lock")) { vault.lock() })
            if (!vault.appLockOn) {
                listOf(0, 1, 5, 15, 30, -1).forEachIndexed { i, n ->
                    val title = if (n == 0) L("keys.autolock.0") else if (n < 0) L("keys.autolock.never") else L("keys.autolock.n", n)
                    add(MenuItem("clock", title, checked = vault.autolock == n, gap = i == 0) { vault.autolock = n })
                }
            }
            if (state.vaultSecret.exists) add(MenuItem("user", L("keys.faceid.off"), gap = true) { state.vaultSecret.remove() })
            add(MenuItem("trash", L("keys.file.forget"), destructive = true, gap = !state.vaultSecret.exists) {
                popups.ask(L("keys.file.forget.title"), L("keys.file.forget.text"), L("keys.file.forget")) { vault.forget() }
            })
        }, title = if (vault.appLockOn) L("keys.autolock.app") else null)
    }
    Row(Modifier.padding(start = 16.dp, end = 10.dp, top = 4.dp), verticalAlignment = Alignment.CenterVertically) {
        Row(Modifier.weight(1f).horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Chip(L("keys.type.all"), type == null) { type = null }
            listOf("rdp", "uac", "web", "any").forEach { t -> Chip(L("keys.type.$t"), type == t) { type = t } }
        }
        IconButton("more") { menu() }
    }
    InlineSearch(query, L("keys.search")) { query = it }
    val shown = opened.entries
        .filter { e -> (type == null || e.matches(type!!)) && (query.isBlank() || e.name.contains(query.trim(), true) || e.login.contains(query.trim(), true)) }
        .sortedWith(VaultKeys.byName)
    if (shown.isEmpty()) Column(Modifier.fillMaxWidth()) { EmptyNote("key", L("keys.empty")) }
    shown.forEach { e ->
        ManageRecord(e.name, e.account, onClick = { selected = e }) { TextBadge(useText(e)) }
    }
    popups.Layer()
}

@Composable
private fun KeyDetail(state: ShellState, entry: VaultEntry, back: () -> Unit) {
    val context = LocalContext.current
    var revealed by remember(entry.id) { mutableStateOf(false) }
    var copied by remember(entry.id) { mutableStateOf(false) }
    LaunchedEffect(revealed) {
        if (revealed) {
            delay(10_000)
            revealed = false
        }
    }
    androidx.activity.compose.BackHandler(onBack = back)

    @Composable
    fun field(title: String, value: String, secret: Boolean) {
        Row(Modifier.fillMaxWidth().padding(start = 20.dp, end = 12.dp, top = 4.dp, bottom = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Txt(title, 14.5f, theme.mute, lines = 1)
            Box(Modifier.weight(1f), contentAlignment = Alignment.CenterEnd) {
                Txt(if (secret && !revealed) "•".repeat(8) else value, 14.5f, theme.fg, mono = true, lines = if (secret) 4 else 2)
            }
            if (secret) IconButton("key", on = revealed) { revealed = !revealed }
            IconButton("copy") {
                copyKey(context, value, secret)
                copied = secret
                if (!secret) state.say(L("common.copied"))
            }
        }
    }

    Row(Modifier.press(rounded(14), onClick = back).padding(horizontal = 20.dp, vertical = 10.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Icon("left", 18, theme.accentT)
        Txt(entry.name, 17f, theme.fg, weight = FontWeight.Medium, lines = 1)
    }
    FactRow(L("keys.use"), useText(entry))
    field(L("keys.login"), entry.login, false)
    if (entry.domain.isNotEmpty()) field(L("keys.domain"), entry.domain, false)
    field(L("keys.password"), entry.password, true)
    if (copied) Txt(L("keys.copied"), 12.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 4.dp))
    if (entry.note.isNotEmpty()) {
        PageBlock(L("keys.note")) { SelectionContainer { Txt(entry.note, 14.5f, theme.fg, Modifier.padding(horizontal = 20.dp)) } }
    }
    PageBlock(L("keys.bound")) {
        if (VaultKeys.isForAll(entry)) Txt(L("keys.bound.all"), 14.5f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 8.dp))
        @Composable
        fun bound(icon: String, stored: String, current: String?) {
            Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                Icon(icon, 18, theme.mute)
                Txt(current ?: stored, 15f, theme.fg, Modifier.weight(1f), lines = 1)
                if (current == null) TextBadge(L("keys.bound.lost"), BadgeTone.WARN)
            }
        }
        entry.servers.forEach { r ->
            val web = r.id.removePrefix("web:").toLongOrNull()?.takeIf { r.id.startsWith("web:") }
            if (web != null) bound("cable", r.name, state.model.webResources.firstOrNull { it.id == web }?.name)
            else bound("computer", r.name, state.cards.firstOrNull { it.id == r.id }?.name)
        }
        entry.groups.forEach { r -> bound("folder", r.name, state.folders.firstOrNull { it.id.toString() == r.id }?.name) }
    }
}

/** A card with the keys over a screen that asks for a login: the passphrase first, when the vault is locked. */
@Composable
fun KeysCard(
    state: ShellState, hint: String, hereTitle: String, sections: VaultSections, close: () -> Unit, warning: String? = null,
    manual: (() -> Unit)? = null, immersive: Boolean = false, row: @Composable (VaultEntry) -> Unit,
) {
    var all by remember { mutableStateOf(false) }
    Dialog(close, DialogProperties(usePlatformDefaultWidth = false, decorFitsSystemWindows = false)) {
        // a dialog is a window of its own: over a computer that is looked at it keeps the bars of the system away too
        val view = LocalView.current
        if (immersive) SideEffect {
            (view.parent as? DialogWindowProvider)?.window?.let { window ->
                val bars = WindowCompat.getInsetsController(window, view)
                bars.systemBarsBehavior = WindowInsetsControllerCompat.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
                bars.hide(WindowInsetsCompat.Type.systemBars())
            }
        }
        Box(
            Modifier.fillMaxSize().pointerInput(Unit) { detectTapGestures { close() } }.statusBarsPadding().navigationBarsPadding().imePadding().padding(8.dp),
            contentAlignment = Alignment.TopCenter,
        ) {
            Column(
                Modifier.widthIn(max = 380.dp).fillMaxWidth().shadow(20.dp, rounded(28)).background(theme.pop, rounded(28)).border(1.dp, theme.line, rounded(28))
                    .pointerInput(Unit) { detectTapGestures { } }.verticalScroll(rememberScrollState()).padding(horizontal = 8.dp, vertical = 10.dp),
            ) {
                Row(Modifier.padding(start = 12.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    Icon("key", 20, theme.accentT)
                    Txt(L("web.keys.title"), 18f, theme.fg, Modifier.weight(1f), weight = FontWeight.Bold, lines = 1)
                    IconButton("x", onClick = close)
                }
                if (state.vault.vault == null) {
                    Txt(hint, 14f, theme.mute, Modifier.padding(horizontal = 12.dp, vertical = 4.dp))
                    VaultUnlockPanel(state, side = 12)
                } else {
                    if (warning != null) Box(Modifier.padding(horizontal = 12.dp, vertical = 6.dp)) { FormNote(warning, theme.warnT) }
                    @Composable
                    fun group(title: String, list: List<VaultEntry>) {
                        if (list.isEmpty()) return
                        Caption(title, Modifier.padding(start = 12.dp, end = 12.dp, top = 12.dp, bottom = 4.dp))
                        list.forEach { key(it.id) { row(it) } }
                    }
                    group(hereTitle, sections.here)
                    group(L("remote.signin.keys.group"), sections.group)
                    group(L("remote.signin.keys.all"), sections.all)
                    if (sections.other.isNotEmpty()) {
                        Row(Modifier.fillMaxWidth().press(rounded(14)) { all = !all }.padding(12.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            Icon(if (all) "up" else "down", 16, theme.accentT)
                            Txt(L(if (all) "keys.hide" else "remote.signin.showall"), 15f, theme.accentT)
                        }
                        if (all) group(L("remote.signin.keys.other"), sections.other)
                    }
                    if (sections.fitting.isEmpty() && sections.other.isEmpty()) Column(Modifier.fillMaxWidth()) { EmptyNote("key", L("keys.empty")) }
                }
                if (manual != null) {
                    Row(Modifier.padding(start = 10.dp, end = 10.dp, top = 8.dp)) { ShortButton(L("remote.signin.manual"), icon = "kbd", onClick = manual) }
                }
            }
        }
    }
}

/** The name of a key over its account. */
@Composable
fun KeyLines(entry: VaultEntry, modifier: Modifier = Modifier) {
    Column(modifier) {
        Txt(entry.name, 16f, theme.fg, weight = FontWeight.Medium, lines = 1)
        Txt(entry.account, 12.5f, theme.mute, mono = true, lines = 1)
    }
}

/** One action under the "…" of a key. */
@Composable
fun KeyAction(icon: String, title: String, enabled: Boolean = true, run: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().press(rounded(14), enabled = enabled, onClick = run).padding(horizontal = 12.dp, vertical = 11.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Icon(icon, 20, if (enabled) theme.accentT else theme.mute)
        Txt(title, 16f, if (enabled) theme.fg else theme.mute)
    }
}

/** A key that is picked as a whole (a login form takes it). */
@Composable
fun KeyPick(entry: VaultEntry, pick: () -> Unit) {
    Box(Modifier.fillMaxWidth().press(rounded(14), onClick = pick).padding(horizontal = 12.dp, vertical = 8.dp)) { KeyLines(entry) }
}

/** A key with its main button and its other actions behind "…". */
@Composable
fun KeyRow(entry: VaultEntry, button: String, enabled: Boolean, run: () -> Unit, actions: @Composable ColumnScope.() -> Unit) {
    var more by remember { mutableStateOf(false) }
    Column {
        Row(Modifier.padding(start = 12.dp, end = 4.dp, top = 4.dp, bottom = 4.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            KeyLines(entry, Modifier.weight(1f))
            IconButton("more", on = more) { more = !more }
            Box(
                Modifier.height(38.dp).background(if (enabled) theme.accent else theme.chip, Capsule).press(Capsule, enabled = enabled, onClick = run).padding(horizontal = 14.dp),
                contentAlignment = Alignment.Center,
            ) { Txt(button, 14.5f, if (enabled) theme.onAccent else theme.mute, weight = FontWeight.Medium, lines = 1) }
        }
        if (more) actions()
    }
}
