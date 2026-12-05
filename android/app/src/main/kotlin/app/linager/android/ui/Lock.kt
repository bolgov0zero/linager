package app.linager.android.ui

import android.app.Activity
import android.app.KeyguardManager
import android.content.Context
import android.content.Intent
import android.content.SharedPreferences
import android.hardware.biometrics.BiometricManager
import android.hardware.biometrics.BiometricPrompt
import android.os.Build
import android.os.CancellationSignal
import android.os.SystemClock
import androidx.activity.ComponentActivity
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import javax.crypto.Cipher

/**
 * The lock of the application (ios/App/LockModel.swift): with it on, what the application shows is covered once it has been in the background
 * and opens with the fingerprint, the face or the code of the phone.
 */
class AppLock(private val store: SharedPreferences) {
    var enabled by mutableStateOf(store.getBoolean("enabled", false))
        private set
    var locked by mutableStateOf(enabled)
        private set
    /** The system is asking who it is: leaving the screen for its question is not leaving the application. */
    var asking = false

    /** When a picker of the system was opened over the application, 0 when none is. */
    private var picking = 0L
    val picks get() = picking != 0L

    fun left() {
        if (enabled && !asking && picking == 0L) locked = true
    }

    /** The application opens a picker of files of the system: that is not leaving it, unless the person stays away. */
    fun pick() {
        picking = SystemClock.elapsedRealtime()
    }

    fun picked() {
        if (enabled && picking != 0L && SystemClock.elapsedRealtime() - picking > PICK_LIMIT) locked = true
        picking = 0
    }

    fun unlocked() {
        locked = false
    }

    fun set(on: Boolean) {
        enabled = on
        if (!on) locked = false
        store.edit().putBoolean("enabled", on).apply()
    }
}

private const val PICK_LIMIT = 120_000L

/** The lock and who asks for it, for the page of the Settings. */
val LocalLock = staticCompositionLocalOf<Pair<AppLock, Unlocker?>?> { null }

enum class Presence { CONFIRMED, CANCELLED, NEEDS_NAME }

/** Asks the phone who it is. It is made with the activity: the code screen of old versions answers through it. */
class Unlocker(private val activity: ComponentActivity, private val lock: AppLock) {
    private var then: ((Boolean) -> Unit)? = null
    private val code = activity.registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { done(it.resultCode == Activity.RESULT_OK) }
    private val keyguard get() = activity.getSystemService(Context.KEYGUARD_SERVICE) as KeyguardManager

    /** A phone without a code or a pattern cannot be asked. */
    val possible: Boolean get() = keyguard.isDeviceSecure

    /**
     * The face or the finger of the person before a dangerous action (ios/App/Shell/Danger.swift). A phone that cannot ask for them, or a
     * person who would rather not, is asked for the name of the server instead.
     */
    fun presence(reason: String, answer: (Presence) -> Unit) {
        if (lock.asking) return
        val can = Build.VERSION.SDK_INT >= 30 &&
            activity.getSystemService(BiometricManager::class.java).canAuthenticate(BiometricManager.Authenticators.BIOMETRIC_WEAK) == BiometricManager.BIOMETRIC_SUCCESS
        if (!can || Build.VERSION.SDK_INT < 30) {
            answer(Presence.NEEDS_NAME)
            return
        }
        lock.asking = true
        var answered = false
        fun finish(result: Presence) {
            if (answered) return
            answered = true
            lock.asking = false
            answer(result)
        }
        BiometricPrompt.Builder(activity)
            .setTitle(reason)
            .setAllowedAuthenticators(BiometricManager.Authenticators.BIOMETRIC_WEAK)
            .setNegativeButton(L("danger.useName"), activity.mainExecutor) { _, _ -> finish(Presence.NEEDS_NAME) }
            .build()
            .authenticate(CancellationSignal(), activity.mainExecutor, object : BiometricPrompt.AuthenticationCallback() {
                override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult) = finish(Presence.CONFIRMED)
                override fun onAuthenticationError(errorCode: Int, errString: CharSequence) = finish(
                    if (errorCode == BiometricPrompt.BIOMETRIC_ERROR_USER_CANCELED || errorCode == BiometricPrompt.BIOMETRIC_ERROR_CANCELED) Presence.CANCELLED
                    else Presence.NEEDS_NAME,
                )
            })
    }

    /** The biometrics that open `cipher` (a key of the Keystore); `answer` gets it back, or null when the person did not pass. */
    fun crypto(title: String, cipher: Cipher, answer: (Cipher?) -> Unit) {
        if (lock.asking || Build.VERSION.SDK_INT < 30) return answer(null)
        lock.asking = true
        var answered = false
        fun finish(result: Cipher?) {
            if (answered) return
            answered = true
            lock.asking = false
            answer(result)
        }
        BiometricPrompt.Builder(activity)
            .setTitle(title)
            .setAllowedAuthenticators(BiometricManager.Authenticators.BIOMETRIC_STRONG)
            .setNegativeButton(L("common.cancel"), activity.mainExecutor) { _, _ -> finish(null) }
            .build()
            .authenticate(BiometricPrompt.CryptoObject(cipher), CancellationSignal(), activity.mainExecutor, object : BiometricPrompt.AuthenticationCallback() {
                override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult) = finish(result.cryptoObject?.cipher)
                override fun onAuthenticationError(errorCode: Int, errString: CharSequence) = finish(null)
            })
    }

    private fun done(ok: Boolean) {
        lock.asking = false
        val next = then
        then = null
        next?.invoke(ok)
    }

    fun ask(answer: (Boolean) -> Unit) {
        if (lock.asking) return
        // the code of the phone was taken away after the lock was turned on: there is nothing to unlock with
        if (!possible) {
            answer(true)
            return
        }
        lock.asking = true
        then = answer
        if (Build.VERSION.SDK_INT >= 30) {
            BiometricPrompt.Builder(activity)
                .setTitle(L("lock.reason"))
                .setAllowedAuthenticators(BiometricManager.Authenticators.BIOMETRIC_WEAK or BiometricManager.Authenticators.DEVICE_CREDENTIAL)
                .build()
                .authenticate(CancellationSignal(), activity.mainExecutor, object : BiometricPrompt.AuthenticationCallback() {
                    override fun onAuthenticationSucceeded(result: BiometricPrompt.AuthenticationResult) = done(true)
                    override fun onAuthenticationError(errorCode: Int, errString: CharSequence) = done(false)
                })
        } else {
            // before Android 11 the screen of the code of the phone: on most of them it takes the fingerprint too
            @Suppress("DEPRECATION")
            val intent: Intent? = keyguard.createConfirmDeviceCredentialIntent(L("lock.reason"), null)
            if (intent == null) done(false) else code.launch(intent)
        }
    }
}

@Composable
fun LockScreen(unlock: () -> Unit) {
    Column(
        Modifier.fillMaxSize().background(theme.bg).statusBarsPadding().navigationBarsPadding().padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(14.dp, Alignment.CenterVertically),
    ) {
        Icon("lock", 44, theme.mute)
        Txt(L("lock.title"), 22f, theme.fg, weight = FontWeight.Bold)
        Row(
            Modifier.padding(top = 6.dp).height(52.dp).background(theme.accent, Capsule).press(Capsule, onClick = unlock).padding(horizontal = 26.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Icon("user", 20, theme.onAccent)
            Txt(L("lock.unlock"), 17f, theme.onAccent, weight = FontWeight.Medium)
        }
    }
}
