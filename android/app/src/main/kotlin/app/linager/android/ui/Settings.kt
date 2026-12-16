package app.linager.android.ui

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.BuildConfig
import app.linager.android.R
import app.linager.android.core.DdnsState
import app.linager.android.core.VaultState

@Composable
fun SettingsScreen(state: ShellState) {
    // the dots of the menu: whether a device waits and whether something has an update
    LaunchedEffect(state.admin, state.isAdmin) {
        if (state.isAdmin) {
            state.admin.updates.load(quiet = true)
            state.admin.devices.load(quiet = true)
            state.admin.health.load(quiet = true)
        }
    }
    Box(Modifier.fillMaxSize()) {
        // the list stays under its pages: the way back shows it, as it was left
        SettingsScreenOf(state, null)
        state.settingsPage?.let { page -> BackPage { SettingsScreenOf(state, page) } }
    }
}

@Composable
private fun SettingsScreenOf(state: ShellState, page: SettingsPage?) {
    Column(Modifier.fillMaxSize()) {
        ScreenHeader(state, if (page == null) "sliders" else null, { ScreenTitle(L(page?.key ?: "sec.settings"), if (page == null) "Linager" else "") })
        // the page of DDNS lays itself out too (a bar stands over it), and it is for everyone
        if (page == SettingsPage.DDNS) return@Column DdnsPage(state)
        // the own account is for everyone too
        if (page == SettingsPage.PROFILE) return@Column ProfilePage(state)
        // the pages of the administrator lay themselves out: they have actions and a bar that stand over what scrolls
        if (page != null && state.isAdmin) {
            when (page) {
                SettingsPage.USERS -> return@Column AdminUsersPage(state)
                SettingsPage.WARNINGS -> return@Column AdminWarningsPage(state)
                SettingsPage.SNIPPETS -> return@Column AdminSnippetsPage(state)
                SettingsPage.ACCESS -> return@Column AdminAccessPage(state)
                SettingsPage.DEVICES -> return@Column AdminDevicesPage(state)
                SettingsPage.UPDATES -> return@Column AdminUpdatesPage(state)
                SettingsPage.HEALTH -> return@Column AdminHealthPage(state)
                SettingsPage.JOURNAL -> return@Column AdminJournalPage(state)
                else -> {}
            }
        }
        Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).navigationBarsPadding().padding(bottom = if (state.connections.minimized.isEmpty()) 40.dp else 100.dp)) {
            when (page) {
                null -> SettingsList(state)
                SettingsPage.ABOUT -> About(state)
                SettingsPage.SERVERS -> ServersPage(state)
                SettingsPage.KEYBOARD -> KeyboardPage(state)
                SettingsPage.ASSISTANT -> AssistantPage(state)
                SettingsPage.KEYS -> KeysPage(state)
                else -> {}
            }
        }
    }
}

@Composable
private fun Block(title: String, content: @Composable ColumnScope.() -> Unit) {
    Column {
        Caption(title, Modifier.padding(start = 20.dp, end = 20.dp, top = 24.dp, bottom = 6.dp))
        content()
    }
}

@Composable
private fun SettingsList(state: ShellState) {
    val model = state.model
    var fingerprintOpen by remember { mutableStateOf(false) }
    var asking by remember { mutableStateOf<String?>(null) }
    var backgroundShown by remember { mutableStateOf(false) }
    Column {
        Block(L("settings.connection")) {
            FactRow(L("acc.address"), model.endpoint?.display ?: "—", mono = true)
            FactRow(L("settings.status"), L(if (model.offline) "st.off" else "settings.connected"), color = if (model.offline) theme.warnT else theme.okT)
            model.fingerprint?.let { fingerprint ->
                val raw = fingerprint.removePrefix("SHA256:")
                val short = if (raw.length > 12) raw.take(6) + "…" + raw.takeLast(4) else raw
                FactRow(L("acc.fingerprint"), if (fingerprintOpen) "" else short, mono = true, modifier = Modifier.press { fingerprintOpen = !fingerprintOpen })
                if (fingerprintOpen) FingerprintView(fingerprint, Modifier.padding(horizontal = 20.dp))
            }
            FactRow(L("acc.login"), model.session?.login ?: model.rememberedLogin ?: "—")
            model.session?.role?.let { FactRow(L("acc.role"), L("role.$it")) }
        }
        LocalLock.current?.let { (lock, unlocker) ->
            Block(L("settings.security")) {
                val toggle = {
                    when {
                        lock.enabled -> lock.set(false)
                        // turning it on asks once, so that a phone that cannot unlock is never locked out
                        unlocker?.possible != true -> state.say(L("droid.lock.noCode"))
                        else -> unlocker.ask { if (it) lock.set(true) }
                    }
                }
                Row(Modifier.fillMaxWidth().press(onClick = toggle).padding(horizontal = 20.dp, vertical = 9.dp), verticalAlignment = Alignment.CenterVertically) {
                    Txt(L("droid.lock"), 15.5f, theme.fg, Modifier.weight(1f))
                    PillSwitch(lock.enabled)
                }
                val keys = when {
                    state.vault.state == VaultState.UNLOCKED -> L("keys.state.unlocked")
                    state.vault.fileName == null -> L("keys.subtitle.none")
                    else -> L("keys.state.locked")
                }
                LinkRow(L("keys.title"), keys) { state.settingsPage = SettingsPage.KEYS }
            }
        }
        run {
            val app = LocalContext.current.applicationContext as app.linager.android.LinagerApp
            val context = LocalContext.current
            Block(L("settings.sessions")) {
                LinkRow(L("droid.bg.title"), L(backgroundLook(context, app.background).row), onClick = { backgroundShown = true })
            }
        }
        Block(L("settings.look")) {
            ChoiceRow(
                L("acc.theme"), state.themeChoice,
                listOf(ThemeChoice.SYSTEM to L("acc.theme.system"), ThemeChoice.LIGHT to L("theme.light"), ThemeChoice.DARK to L("theme.dark")),
            ) { state.themeChoice = it }
            ChoiceRow(
                L("settings.language"), state.language,
                listOf(LanguageChoice.SYSTEM to L("acc.theme.system"), LanguageChoice.RU to "Русский", LanguageChoice.EN to "English"),
            ) { state.language = it }
            SwitchLine(L("settings.osIcons"), state.osIcons) { state.osIcons = !state.osIcons }
            SwitchLine(L("settings.tagMarks"), state.tagMarks) { state.tagMarks = !state.tagMarks }
        }
        Block(L("settings.app")) {
            val ddns = (LocalContext.current.applicationContext as app.linager.android.LinagerApp).ddns
            LinkRow(L("droid.ddns.title"), L(if (!ddns.on) "droid.ddns.row.off" else when (ddns.state) {
                DdnsState.OK -> "droid.ddns.state.ok"
                DdnsState.ERROR -> "droid.ddns.state.error"
                DdnsState.WAITING -> "droid.ddns.state.waiting"
                DdnsState.UNSET -> "droid.ddns.state.unset"
            })) { state.settingsPage = SettingsPage.DDNS }
            LinkRow(L("about.title"), BuildConfig.VERSION_NAME) { state.settingsPage = SettingsPage.ABOUT }
        }
        Spacer(Modifier.height(18.dp))
        listOf("acc.signout", "acc.forget").forEach { key ->
            Txt(L(key), 15.5f, theme.critT, Modifier.fillMaxWidth().press(rounded(14)) { asking = key }.padding(horizontal = 20.dp, vertical = 13.dp))
        }
        Txt("w/ ❤️ by bolgov0zero", 11.5f, theme.mute, Modifier.fillMaxWidth().padding(top = 30.dp, bottom = 10.dp), align = TextAlign.Center)
    }
    if (backgroundShown) BackgroundSheet(state, LocalContext.current.applicationContext as app.linager.android.LinagerApp) { backgroundShown = false }
    when (asking) {
        "acc.signout" -> Confirm(L("acc.signout.title"), null, L("acc.signout"), { asking = null }) { model.signOut() }
        "acc.forget" -> Confirm(L("acc.forget.title"), L("acc.forget.text"), L("acc.forget"), { asking = null }) { model.forgetServer() }
    }
}

/** A line with a few chips to choose from; they go under the name when the screen is narrow. */
@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun <T> ChoiceRow(title: String, value: T, options: List<Pair<T, String>>, choose: (T) -> Unit) {
    FlowRow(
        Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 9.dp),
        horizontalArrangement = Arrangement.SpaceBetween, verticalArrangement = Arrangement.spacedBy(8.dp),
        itemVerticalAlignment = Alignment.CenterVertically,
    ) {
        Txt(title, 15.5f, theme.fg, Modifier.padding(end = 8.dp), lines = 1)
        Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            options.forEach { (option, name) ->
                val on = option == value
                Box(Modifier.background(if (on) theme.accentSoft else theme.chip, rounded(13)).press(rounded(13)) { choose(option) }.padding(horizontal = 12.dp, vertical = 7.dp)) {
                    Txt(name, 13.5f, if (on) theme.accentT else theme.chipFg, lines = 1)
                }
            }
        }
    }
}

private const val SOURCE = "https://github.com/bolgov0zero/linager"

@Composable
private fun ColumnScope.About(state: ShellState) {
    val context = LocalContext.current
    var licenses by remember { mutableStateOf(false) }
    fun open(address: String) {
        runCatching { context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(address))) }
    }
    Column(Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, top = 34.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        Image(painterResource(R.drawable.logo), null, Modifier.size(112.dp).clip(rounded(27)))
        Txt("Linager", 34f, theme.fg, Modifier.padding(top = 18.dp), weight = FontWeight.Bold, tracking = -0.7f)
        Txt(L("about.tagline"), 15f, theme.fg2, Modifier.padding(top = 6.dp), align = TextAlign.Center)
        val version = L("about.versionChip", BuildConfig.VERSION_NAME, BuildConfig.VERSION_CODE.toString())
        Row(
            Modifier.padding(top = 14.dp, bottom = 26.dp).height(32.dp).background(theme.chip, Capsule).press(Capsule) {
                context.getSystemService(Context.CLIPBOARD_SERVICE).let { it as ClipboardManager }.setPrimaryClip(ClipData.newPlainText("Linager", version))
                state.say(L("common.copied"))
            }.padding(start = 14.dp, end = 12.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Txt(version, 13f, theme.chipFg, mono = true, lines = 1)
            Icon("copy", 15, theme.mute)
        }
        Column(Modifier.fillMaxWidth().clip(rounded(20)).background(theme.tile)) {
            AboutRow("code", L("about.source"), "GitHub") { open(SOURCE) }
            Box(Modifier.fillMaxWidth().height(1.dp).background(theme.line))
            AboutRow("sparkles", L("about.news"), BuildConfig.VERSION_NAME) { open("$SOURCE/releases") }
            Box(Modifier.fillMaxWidth().height(1.dp).background(theme.line))
            AboutRow("shieldok", L("about.licenses"), "Apache 2.0") { licenses = true }
        }
        Spacer(Modifier.height(40.dp))
        Txt("w/ ❤️ by bolgov0zero", 14f, theme.fg2, weight = FontWeight.Medium)
        Spacer(Modifier.height(6.dp))
        Txt("Copyright © 2026 bolgov0zero", 12f, theme.mute, align = TextAlign.Center)
        Txt(L("about.font"), 12f, theme.mute, align = TextAlign.Center)
    }
    if (licenses) Licenses { licenses = false }
}

/** What the application is made of, and under which licences. */
@Composable
private fun Licenses(close: () -> Unit) {
    SheetFrame(L("about.licenses"), close, large = true, footer = { ShortButton(L("common.close"), onClick = close) }) {
        listOf(
            Triple("Linager", "Apache 2.0", "© 2026 bolgov0zero"),
            Triple(L("about.lic.font"), "UFL 1.0", "© Canonical Ltd."),
            Triple(L("about.lic.icons"), "ISC", "lucide.dev"),
            Triple("termlib · libvterm", "Apache 2.0 · MIT", "ConnectBot · Paul Evans"),
            Triple("IronRDP · jni", "MIT / Apache 2.0", L("about.lic.rdp")),
            Triple("Jetpack Compose · AndroidX", "Apache 2.0", "Google"),
            Triple("OkHttp", "Apache 2.0", "Square"),
            Triple("kotlinx", "Apache 2.0", "coroutines · serialization, JetBrains"),
        ).forEach { (name, license, note) -> ManageRecord(name, note) { TextBadge(license) } }
    }
}

@Composable
private fun AboutRow(icon: String, title: String, value: String, onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().height(54.dp).press(onClick = onClick).padding(horizontal = 16.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Icon(icon, 20, theme.accentT)
        Txt(title, 15.5f, theme.fg, Modifier.weight(1f), lines = 1)
        Txt(value, 13.5f, theme.mute, lines = 1)
        Icon("right", 16, theme.mute)
    }
}
