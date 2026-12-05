package app.linager.android

import android.app.Application
import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.SystemClock
import androidx.compose.runtime.snapshotFlow
import app.linager.android.core.*
import app.linager.android.data.SecureStore
import app.linager.android.data.VaultFiles
import app.linager.android.data.VaultPrefs
import app.linager.android.data.VaultSecret
import app.linager.android.ui.AppLock
import app.linager.android.ui.Icons
import app.linager.android.ui.Strings
import app.linager.android.ui.LiveConnection
import kotlinx.coroutines.MainScope
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch

/**
 * What lives as long as the process does, apart from the screen: the state of the server, the open connections, the lock. A terminal goes on
 * while the screen of the application is away; the service with its notification keeps the process for that.
 */
class LinagerApp : Application() {
    val scope = MainScope()
    lateinit var model: AppModel
        private set
    val connections = ConnectionShelf<LiveConnection>({ it.key }, { it.close() })
    lateinit var lock: AppLock
        private set
    /** The keys: what was read of their file lives here, in memory only. */
    lateinit var vault: VaultModel
        private set
    lateinit var vaultSecret: VaultSecret
        private set

    override fun onCreate() {
        super.onCreate()
        Strings.load(this)
        Icons.load(this)
        // the files of servers that were opened are not kept from one start to the next
        java.io.File(cacheDir, "shared").deleteRecursively()
        val store = SecureStore(this)
        val info = ClientInfo(BuildConfig.VERSION_NAME, Build.VERSION.RELEASE.orEmpty(), Build.MODEL.orEmpty())
        // every request carries the device: this phone's secret token for this server, and what it says about itself
        model = AppModel(scope, store, { profile ->
            LinagerClient(profile.endpoint, profile.fingerprint, Credentials(profile.token, profile.csrf), DeviceIdentity(store.deviceToken(profile.endpoint), info))
        })
        lock = AppLock(getSharedPreferences("lock", Context.MODE_PRIVATE))
        vaultSecret = VaultSecret(this)
        vault = VaultModel(VaultPrefs(this), { VaultFiles.read(this, it) }, forgetSecret = vaultSecret::remove, now = SystemClock::elapsedRealtime)
        scope.launch { snapshotFlow { lock.enabled }.collect { vault.appLockOn = it } }
        // the person left the server (a sign-out, a forgotten server): its connections end and the keys are forgotten
        scope.launch {
            snapshotFlow { model.screen }.collect {
                if (it != Screen.DASHBOARD && it != Screen.LAUNCHING) {
                    connections.closeAll()
                    vault.lock()
                }
            }
        }
        // the service runs while there is a connection to hold
        scope.launch {
            snapshotFlow { connections.all.count { it.alive } }.distinctUntilChanged().collect(::hold)
        }
    }

    private var holding = false

    private fun hold(shells: Int) {
        if (shells == 0 && !holding) return
        holding = shells > 0
        val intent = Intent(this, TerminalService::class.java).putExtra(TerminalService.COUNT, shells)
        // The service ends itself on a zero: stopping it from here could come before it has shown its notification, which the system
        // punishes. From the background the system may refuse to start a service: the shell then lives as long as the process is let to.
        runCatching { if (shells > 0) startForegroundService(intent) else startService(intent) }
    }
}
