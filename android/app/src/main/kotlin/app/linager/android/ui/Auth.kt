package app.linager.android.ui

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.autofill.ContentType
import androidx.compose.ui.draw.clip
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.contentType
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.linager.android.R
import app.linager.android.core.*
import kotlinx.coroutines.delay

// The screens before the shell: the address, the fingerprint, the sign-in, the wait for the approval of the device (ios/App/Auth).

/** What the screen says about a failure. `codeStep` is the second step of the sign-in, where a refused code is not "wrong password". */
fun errorText(e: LinagerError, codeStep: Boolean = false): String = when (e) {
    is LinagerError.Unreachable -> L("err.unreachable") + "\n" + e.detail
    is LinagerError.PinMismatch -> L("err.pinMismatch")
    LinagerError.AccessDenied -> L("err.accessDenied")
    LinagerError.InvalidCredentials -> L(if (codeStep) "err.badCode" else "err.badLogin")
    LinagerError.TotpRequired -> L("err.badCode")
    LinagerError.TwoFactorSetupRequired -> L("err.setup2fa")
    LinagerError.RateLimited -> L("err.rateLimited")
    LinagerError.Unauthorized -> L("err.sessionEnded")
    is LinagerError.Server -> L("err.server", e.status)
    LinagerError.BadResponse -> L("err.badResponse")
    LinagerError.NotFound -> L("err.notFound")
    LinagerError.ApprovalPending -> L("err.approvalPending")
    LinagerError.DeviceDenied -> L("err.deviceDenied")
    LinagerError.DeviceRequired -> L("err.deviceRequired")
    LinagerError.NoPermission -> L("err.noTerminalRight")
    LinagerError.AgentOffline -> L("err.agentOffline")
    LinagerError.FileChanged -> L("err.fileChanged")
    LinagerError.Exists -> L("err.exists")
    LinagerError.ConfirmRequired -> L("err.confirmRequired")
    LinagerError.TooLarge -> L("err.tooLarge")
    LinagerError.NotText -> L("err.notText")
    is LinagerError.Archive -> L(e.key)
    is LinagerError.Warnings -> e.messages.joinToString("\n")
}

@Composable
private fun AuthPage(content: @Composable ColumnScope.() -> Unit) {
    Column(
        Modifier.fillMaxSize().background(theme.bg).statusBarsPadding().navigationBarsPadding().imePadding().verticalScroll(rememberScrollState())
            .padding(start = 24.dp, end = 24.dp, top = 32.dp, bottom = 30.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp), content = content,
    )
}

@Composable
private fun Logo(subtitle: String) {
    Column(Modifier.fillMaxWidth().padding(bottom = 14.dp), horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Image(painterResource(R.drawable.logo), null, Modifier.size(84.dp).clip(rounded(22)))
        Txt("Linager", 32f, theme.fg, Modifier.padding(top = 8.dp), weight = FontWeight.Bold)
        Txt(subtitle, 15f, theme.mute, align = TextAlign.Center)
    }
}

@Composable
fun InputField(
    prompt: String, value: String, change: (String) -> Unit, modifier: Modifier = Modifier, type: KeyboardType = KeyboardType.Text,
    secret: Boolean = false, content: ContentType? = null, action: ImeAction = ImeAction.Next, submit: () -> Unit = {},
) {
    val focus = LocalFocusManager.current
    BasicTextField(
        value, change,
        modifier.fillMaxWidth().height(52.dp).background(theme.chip, rounded(16)).semantics { if (content != null) contentType = content },
        singleLine = true,
        textStyle = TextStyle(color = theme.fg, fontSize = 17.sp, fontFamily = Ubuntu),
        cursorBrush = SolidColor(theme.accent),
        keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.None, autoCorrectEnabled = false, keyboardType = type, imeAction = action),
        keyboardActions = KeyboardActions(onNext = { focus.moveFocus(androidx.compose.ui.focus.FocusDirection.Next) }, onDone = { submit() }, onGo = { submit() }),
        visualTransformation = if (secret) PasswordVisualTransformation() else VisualTransformation.None,
        decorationBox = { field ->
            Box(Modifier.padding(horizontal = 16.dp), contentAlignment = Alignment.CenterStart) {
                if (value.isEmpty()) Txt(prompt, 17f, theme.mute, lines = 1)
                field()
            }
        },
    )
}

@Composable
fun FormNote(text: String, color: Color = theme.critT) {
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Icon("alert", 16, color, Modifier.padding(top = 2.dp))
        Txt(text, 13.5f, color)
    }
}

/** The first screen: the address of the server. The certificate is read and compared before anything is kept. */
@Composable
fun ConnectScreen(model: AppModel, localDenied: Boolean, connect: (String, String) -> Unit) {
    var address by remember { mutableStateOf("") }
    var port by remember { mutableStateOf("") }
    val focus = LocalFocusManager.current
    fun submit() {
        if (address.isBlank() || model.probing) return
        focus.clearFocus()
        connect(address, port)
    }
    // a phone that has servers adds one more: the way back leads to the server that was open
    val canGoBack = model.servers.isNotEmpty()
    androidx.activity.compose.BackHandler(canGoBack) { model.cancelAddingServer() }
    AuthPage {
        if (canGoBack) {
            Row(Modifier.press(Capsule) { model.cancelAddingServer() }.padding(vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Icon("left", 18, theme.accentT)
                Txt(L("srv.addBack"), 16f, theme.accentT)
            }
        }
        Logo(L("connect.subtitle"))
        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
            InputField(L("connect.addressPlaceholder"), address, { address = it }, type = KeyboardType.Uri)
            InputField(L("connect.portPlaceholder"), port, { port = it }, type = KeyboardType.Number, action = ImeAction.Go, submit = ::submit)
        }
        Txt(L("connect.portHint"), 12.5f, theme.mute)
        model.connectError?.let { FormNote(errorText(it)) }
        if (localDenied) FormNote(L("droid.localDenied"), theme.warnT)
        PrimaryButton(L(if (model.probing) "connect.checking" else "connect.button"), busy = model.probing, enabled = address.isNotBlank(), onClick = ::submit)
    }
    model.pending?.let { TrustSheet(model, it) }
}

/** Nothing is kept until the person has compared the fingerprint with the one the server shows. */
@Composable
private fun TrustSheet(model: AppModel, pending: PendingTrust) {
    val context = LocalContext.current
    var copied by remember { mutableStateOf(false) }
    Sheet({ model.cancelTrust() }) {
        Txt(L("trust.title"), 24f, theme.fg, weight = FontWeight.Bold)
        Txt(L("droid.trust.text", pending.endpoint.display), 14.5f, theme.fg2)
        FingerprintView(pending.fingerprint)
        SecondaryButton(L(if (copied) "common.copied" else "common.copy"), if (copied) "check" else "copy") {
            (context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager).setPrimaryClip(ClipData.newPlainText("fingerprint", pending.fingerprint))
            copied = true
        }
        PrimaryButton(L("trust.confirm")) { model.trust() }
        TextButton(L("common.cancel"), theme.mute) { model.cancelTrust() }
    }
}

@Composable
fun LoginScreen(model: AppModel) {
    var login by remember { mutableStateOf(model.rememberedLogin.orEmpty()) }
    var password by remember { mutableStateOf("") }
    var code by remember { mutableStateOf("") }
    var backup by remember { mutableStateOf(false) }
    var forgetting by remember { mutableStateOf(false) }
    val focus = LocalFocusManager.current

    fun submit() {
        if (model.signingIn || login.isBlank() || password.isEmpty()) return
        if (model.needsCode && code.isBlank()) return
        focus.clearFocus()
        model.signIn(login, password, if (model.needsCode) code else null)
    }
    fun back() {
        when {
            model.needsCode -> {
                model.restartLogin()
                code = ""
                backup = false
            }
            // the phone has other servers: this one is left (a server just added is not kept), nothing is forgotten here
            model.servers.size > 1 -> model.leaveLogin()
            // the server was used before: forgetting it erases the pin
            model.rememberedLogin != null -> forgetting = true
            else -> model.forgetServer()
        }
    }
    // a refused code is typed again from the start
    LaunchedEffect(model.loginError) { if (model.loginError != null && model.needsCode) code = "" }
    androidx.activity.compose.BackHandler(model.needsCode || model.servers.size > 1) { back() }

    AuthPage {
        Row(Modifier.press(Capsule, onClick = ::back).padding(vertical = 8.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            Icon("left", 18, theme.accentT)
            Txt(L(if (model.needsCode) "login.title" else "login.back"), 16f, theme.accentT)
        }
        Column(Modifier.padding(bottom = 8.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Txt(L(if (model.needsCode) "totp.title" else "login.title"), 32f, theme.fg, weight = FontWeight.Bold)
            Txt(if (model.needsCode) L("totp.subtitle") else model.endpoint?.display.orEmpty(), 14.5f, theme.mute)
        }
        val ready = login.isNotBlank() && password.isNotEmpty()
        if (!model.needsCode) {
            InputField(L("login.user"), login, { login = it }, content = ContentType.Username)
            InputField(L("login.password"), password, { password = it }, type = KeyboardType.Password, secret = true, content = ContentType.Password, action = ImeAction.Go, submit = ::submit)
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Icon("check", 16, theme.okT)
                Txt(L("login.pinned"), 12.5f, theme.mute)
            }
            model.loginError?.let { FormNote(errorText(it)) }
            PrimaryButton(L("login.button"), busy = model.signingIn, enabled = ready, onClick = ::submit)
        } else {
            if (backup) {
                InputField(L("totp.backupPlaceholder"), code, { code = it }, action = ImeAction.Go, submit = ::submit)
            } else {
                CodeField(code) { typed ->
                    val complete = typed.length == 6 && code.length < 6
                    code = typed
                    if (complete) submit()
                }
            }
            model.loginError?.let { FormNote(errorText(it, codeStep = true)) }
            if (backup) PrimaryButton(L("login.button"), busy = model.signingIn, enabled = code.isNotBlank(), onClick = ::submit)
            TextButton(L(if (backup) "totp.useApp" else "totp.backup"), theme.accentT) {
                backup = !backup
                code = ""
            }
        }
    }
    if (forgetting) Confirm(L("acc.forget.title"), L("acc.forget.text"), L("acc.forget"), { forgetting = false }) { model.forgetServer() }
}

/** Six boxes for the digits of a one-time code; a field that is not seen takes the typing. */
@Composable
private fun CodeField(text: String, change: (String) -> Unit) {
    val focus = remember { FocusRequester() }
    LaunchedEffect(Unit) { focus.requestFocus() }
    BasicTextField(
        text, { typed -> change(typed.filter { it.isDigit() }.take(6)) },
        Modifier.fillMaxWidth().padding(vertical = 8.dp).focusRequester(focus).semantics { contentType = ContentType.SmsOtpCode },
        singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.NumberPassword),
        decorationBox = {
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally)) {
                repeat(6) { i ->
                    val current = i == minOf(text.length, 5)
                    Box(
                        Modifier.size(46.dp, 58.dp).background(theme.chip, rounded(16)).border(2.dp, if (current) theme.accent else Color.Transparent, rounded(16)),
                        contentAlignment = Alignment.Center,
                    ) { Txt(text.getOrNull(i)?.toString().orEmpty(), 28f, theme.fg, weight = FontWeight.Bold) }
                }
            }
        },
    )
}

/** Signed in, but an administrator has not approved this phone yet: the model asks again every few seconds. */
@Composable
fun WaitingScreen(model: AppModel) {
    var seconds by remember { mutableIntStateOf(0) }
    LaunchedEffect(Unit) {
        while (true) {
            delay(1000)
            seconds++
        }
    }
    Column(
        Modifier.fillMaxSize().background(theme.bg).statusBarsPadding().navigationBarsPadding().padding(start = 28.dp, end = 28.dp, bottom = 30.dp),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Spacer(Modifier.weight(1f))
        Icon("lock", 44, theme.mute)
        Txt(L("wait.title"), 24f, theme.fg, weight = FontWeight.Bold, align = TextAlign.Center)
        Txt(L("wait.text", model.endpoint?.display.orEmpty()), 15f, theme.fg2, align = TextAlign.Center)
        Txt("%d:%02d".format(seconds / 60, seconds % 60), 24f, theme.fg, mono = true)
        Txt(L("wait.hint"), 13f, theme.mute, align = TextAlign.Center)
        if (model.waitingOffline) FormNote(L("wait.offline"), theme.warnT)
        Spacer(Modifier.weight(1f))
        SecondaryButton(L("wait.signOut")) { model.signOut() }
    }
}

/** The server shows another certificate than the pinned one: the person compares the two before anything changes. */
@Composable
fun PinChangeSheet(model: AppModel, problem: PinProblem) {
    var accepting by remember { mutableStateOf(false) }
    var forgetting by remember { mutableStateOf(false) }
    Sheet({ model.dismissPinProblem() }) {
        Txt(L("pin.title"), 22f, theme.fg, weight = FontWeight.Bold)
        Txt(L("pin.text"), 14.5f, theme.fg2)
        Caption(L("pin.pinned"))
        FingerprintView(problem.pinned)
        problem.seen?.let {
            Caption(L("pin.offered"))
            FingerprintView(it)
        }
        Txt(L("pin.acceptHint"), 13f, theme.mute)
        PrimaryButton(L("pin.accept"), enabled = problem.seen != null, danger = true) { accepting = true }
        TextButton(L("pin.forget"), theme.critT) { forgetting = true }
        TextButton(L("common.cancel"), theme.mute) { model.dismissPinProblem() }
    }
    if (accepting) Confirm(L("pin.accept.title"), L("pin.accept.text"), L("pin.accept"), { accepting = false }) { model.acceptNewCertificate() }
    if (forgetting) Confirm(L("acc.forget.title"), L("acc.forget.text"), L("acc.forget"), { forgetting = false }) { model.forgetServer() }
}
