package app.linager.android.ui

import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import app.linager.android.core.RdpParams
import app.linager.android.core.ServerCard
import app.linager.android.core.VaultKeys
import app.linager.android.core.VaultKnown
import app.linager.android.core.VaultState
import kotlin.math.roundToInt

/** The sign-in to the remote desktop of a Windows computer (ios/App/RdpLoginView.swift). The password is kept nowhere. */
@Composable
fun RdpLoginSheet(state: ShellState, card: ServerCard) {
    val context = LocalContext.current
    val scope = LocalAppScope.current
    val screen = LocalConfiguration.current
    val remembered = "rdp.login.${card.id}"
    var login by remember { mutableStateOf(state.recall(remembered, "")) }
    var password by remember { mutableStateOf("") }
    var domain by remember { mutableStateOf("") }
    // decided once, as the sheet opens: the cursor must not move when the first letter is typed
    val known = remember { login.isNotEmpty() }
    val ready = login.isNotBlank() && password.isNotEmpty()
    val close = { state.rdpLogin = null }
    var fromKey by remember { mutableStateOf<String?>(null) }
    var keysShown by remember { mutableStateOf(false) }
    val biometry = vaultBiometry(state)

    fun connect() {
        if (!ready) return
        val name = login.trim()
        state.keep(remembered, name)
        // a desktop of 720 lines, as wide as the screen held sideways is
        val long = maxOf(screen.screenWidthDp, screen.screenHeightDp).toFloat()
        val short = minOf(screen.screenWidthDp, screen.screenHeightDp).toFloat()
        val ratio = ((long - 80) / short).coerceIn(1.5f, 2.2f)
        val width = (720 * ratio / 4).roundToInt() * 4
        val host = card.address.ifEmpty { card.name }
        close()
        state.connectRdp(card, RdpParams(name, password, domain.trim(), "$host:3389", width, 720), context, scope)
    }

    SheetFrame(L("rdp.title"), close, card.name, large = true) {
        Field(L("rdp.login"), login, { login = it }, mono = true, first = !known)
        Field(L("rdp.password"), password, { password = it }, secure = true, first = known)
        Field(L("rdp.domain"), domain, { domain = it }, mono = true)
        PageNote(fromKey?.let { L("rdp.fromKey.used", it) } ?: L("rdp.hint"))
        Row(Modifier.padding(horizontal = 20.dp)) {
            ShortButton(L("rdp.fromKey"), icon = "key") {
                if (state.vault.state == VaultState.LOCKED && biometry.ready) biometry.open { keysShown = true } else keysShown = true
            }
        }
        Box(Modifier.padding(horizontal = 20.dp, vertical = 8.dp)) { PrimaryButton(L("rdp.connect"), enabled = ready) { connect() } }
    }
    if (keysShown) {
        val known = VaultKnown(state.cards.map { it.id }.toSet(), state.folders.map { it.id.toString() }.toSet())
        val sections = VaultKeys.sections(state.vault.vault?.entries.orEmpty(), card.id, VaultKeys.chain(card.folderId, state.folders), known, "rdp")
        KeysCard(state, L("rdp.keys.open"), L("remote.signin.keys.here"), sections, { keysShown = false }) { e ->
            KeyPick(e) {
                login = e.login
                domain = e.domain
                password = e.password
                fromKey = e.name
                keysShown = false
            }
        }
    }
}
