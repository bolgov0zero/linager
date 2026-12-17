package app.linager.android.ui

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*
import kotlinx.coroutines.launch

// The own account: the name and the notice on the computers (an administrator), the password, the second step and the
// recovery codes. The same as in the desktop application (ios/App/Account/ProfilePage.swift).

private sealed class ProfileSheet {
    data object Password : ProfileSheet()
    data class Enable(val setup: TotpSetup) : ProfileSheet()
    data object Disable : ProfileSheet()
    data object Recovery : ProfileSheet()
    /** The recovery codes, shown once. */
    data class Codes(val codes: List<String>) : ProfileSheet()
}

private const val MIN_PASSWORD = 12

@Composable
fun ColumnScope.ProfilePage(state: ShellState) {
    val model = state.admin.account
    val scope = rememberCoroutineScope()
    var name by remember { mutableStateOf("") }
    var sheet by remember { mutableStateOf<ProfileSheet?>(null) }
    LaunchedEffect(model) { model.load() }
    val account = model.account
    // the server answers with the login for a name that was never given: the field must not show that
    val given = account?.let { if (it.name == it.login) "" else it.name }.orEmpty()
    LaunchedEffect(given) { name = given }
    AdminScroll {
        if (account == null) {
            Waiting(model.error == null, model.error, "prof.title", "srv.loadFailed") { scope.launch { model.load() } }
        } else {
            Row(Modifier.padding(start = 20.dp, end = 20.dp, top = 14.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                val shown = account.name.ifEmpty { account.login }
                Avatar(shown.take(1).uppercase(), size = 56)
                Column(verticalArrangement = Arrangement.spacedBy(5.dp)) {
                    Txt(shown, 19f, theme.fg, weight = FontWeight.Bold, lines = 1)
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        // the server answers with the login for a name that was never given
                        if (shown != account.login) Txt(account.login, 12.5f, theme.mute, mono = true, lines = 1)
                        TextBadge(L("role.${account.role}"), BadgeTone.INFO)
                    }
                }
            }
            ErrorLine(model.error)
            if (account.role == "admin") {
                SectionCaption(L("prof.person"))
                Field(L("prof.name"), name, { if (it.length <= 64) name = it })
                if (name.trim() != given) {
                    Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 4.dp)) {
                        ShortButton(L("common.save"), primary = true, busy = model.working) {
                            scope.launch { if (model.rename(name.trim())) state.say(L("prof.name.saved")) }
                        }
                    }
                }
                SwitchLine(L("prof.notice"), account.notify, sub = L("prof.notice.hint")) { scope.launch { model.notify(!account.notify) } }
            }
            SectionCaption(L("settings.security"))
            LinkRow(L("prof.password"), L("prof.change")) { sheet = ProfileSheet.Password }
            LinkRow(L("prof.2fa"), L(if (account.totpEnabled) "common.on" else "common.off")) {
                if (account.totpEnabled) sheet = ProfileSheet.Disable else scope.launch {
                    try {
                        sheet = ProfileSheet.Enable(model.totpSetup())
                    } catch (e: LinagerError) {
                        state.say(errorText(e))
                    }
                }
            }
            if (account.totpEnabled) LinkRow(L("prof.codes"), L("prof.codes.left", account.recoveryLeft)) { sheet = ProfileSheet.Recovery }
        }
    }
    sheet?.let { which ->
        key(which) {
            ProfileSheetView(state, model, which, close = { sheet = null }) { codes ->
                sheet = codes?.let { ProfileSheet.Codes(it) }
                scope.launch { model.load() }
            }
        }
    }
}

@Composable
private fun ProfileSheetView(state: ShellState, model: AccountModel, sheet: ProfileSheet, close: () -> Unit, done: (List<String>?) -> Unit) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    var current by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var again by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var problem by remember { mutableStateOf<String?>(null) }
    var busy by remember { mutableStateOf(false) }

    // a wrong password or code is answered with a refusal, which here is that and not the access restriction
    fun run(refused: String, work: suspend () -> Unit) {
        if (busy) return
        busy = true
        problem = null
        scope.launch {
            try {
                work()
            } catch (e: LinagerError) {
                problem = if (e == LinagerError.AccessDenied || e == LinagerError.Server(422)) L(refused) else errorText(e)
            }
            busy = false
        }
    }
    fun copy(text: String) {
        (context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager).setPrimaryClip(ClipData.newPlainText("Linager", text))
        state.say(L("common.copied"))
    }

    val title = L(
        when (sheet) {
            ProfileSheet.Password -> "prof.password.title"
            is ProfileSheet.Enable -> "prof.2fa.enable"
            ProfileSheet.Disable -> "prof.2fa.disable"
            ProfileSheet.Recovery -> "prof.codes.new"
            is ProfileSheet.Codes -> "prof.codes"
        },
    )
    SheetFrame(title, close, footer = {
        if (sheet is ProfileSheet.Codes) {
            ShortButton(L("common.copy"), icon = "copy") { copy(sheet.codes.joinToString("\n")) }
            ShortButton(L("prof.codes.saved"), primary = true, onClick = close)
        } else {
            ShortButton(L("common.cancel"), onClick = close)
            when (sheet) {
                ProfileSheet.Password -> ShortButton(L("prof.change"), primary = true, busy = busy, enabled = current.isNotEmpty() && password.isNotEmpty()) {
                    when {
                        password.length < MIN_PASSWORD -> problem = L("prof.err.short")
                        password != again -> problem = L("prof.err.mismatch")
                        else -> run("prof.err.password") {
                            model.changePassword(current, password)
                            state.say(L("prof.password.done"))
                            done(null)
                        }
                    }
                }
                is ProfileSheet.Enable -> ShortButton(L("prof.enable"), primary = true, busy = busy, enabled = code.trim().length == 6) {
                    run("prof.err.code") { done(model.totpEnable(code.trim())) }
                }
                ProfileSheet.Disable -> ShortButton(L("prof.disable"), primary = true, danger = true, busy = busy, enabled = current.isNotEmpty()) {
                    run("prof.err.password") {
                        model.totpDisable(current)
                        state.say(L("prof.2fa.disabled"))
                        done(null)
                    }
                }
                else -> ShortButton(L("prof.codes.create"), primary = true, busy = busy, enabled = current.isNotEmpty()) {
                    run("prof.err.password") { done(model.newCodes(current)) }
                }
            }
        }
    }) {
        when (sheet) {
            ProfileSheet.Password -> {
                Field(L("prof.password.current"), current, { current = it }, secure = true)
                Field(L("prof.password.new"), password, { password = it }, prompt = L("prof.password.min"), secure = true)
                Field(L("prof.password.again"), again, { again = it }, secure = true)
            }
            is ProfileSheet.Enable -> {
                PageNote(L("prof.2fa.hint"))
                Column(
                    Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 8.dp).background(theme.chip.copy(alpha = 0.5f), rounded(18)).padding(14.dp),
                    horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    // groups of four are easier to type into an authenticator by hand
                    Txt(sheet.setup.secret.chunked(4).joinToString(" "), 16f, theme.fg, mono = true, align = TextAlign.Center)
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        ShortButton(L("common.copy"), icon = "copy") { copy(sheet.setup.secret) }
                        ShortButton(L("prof.2fa.open"), icon = "key") {
                            runCatching { context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(sheet.setup.uri))) }
                        }
                    }
                }
                Field(L("prof.2fa.code"), code, { code = it }, prompt = "123456", mono = true, number = true)
            }
            ProfileSheet.Disable -> {
                PageNote(L("prof.2fa.disable.hint"))
                Field(L("prof.password"), current, { current = it }, secure = true)
            }
            ProfileSheet.Recovery -> {
                PageNote(L("prof.codes.regen.hint"))
                Field(L("prof.password"), current, { current = it }, secure = true)
            }
            is ProfileSheet.Codes -> {
                Box(Modifier.padding(horizontal = 20.dp, vertical = 6.dp)) { NoteBlock(L("prof.codes.once")) }
                sheet.codes.chunked(2).forEach { pair ->
                    Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 4.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        pair.forEach { c ->
                            Txt(c, 14f, theme.fg, Modifier.weight(1f).background(theme.chip, rounded(12)).padding(vertical = 9.dp), mono = true, align = TextAlign.Center)
                        }
                        if (pair.size == 1) Spacer(Modifier.weight(1f))
                    }
                }
            }
        }
        InlineError(problem)
    }
}
