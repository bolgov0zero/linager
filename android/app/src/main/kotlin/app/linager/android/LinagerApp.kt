package app.linager.android

import android.app.Application
import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.SystemClock
import androidx.compose.runtime.snapshotFlow
import app.linager.android.core.*
import app.linager.android.data.DdnsData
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
    /** DDNS: the address of the phone for the name at DuckDNS; it lives with the process, whatever server is open. */
    lateinit var ddns: DdnsModel
        private set
    /** The one switch of the background work: the open connections and DDNS. */
    lateinit var background: BackgroundWork
        private set

    override fun onCreate() {
        super.onCreate()
        Strings.load(this)
        Icons.load(this)
        app.linager.android.core.AssistVideoSupport.vp9 = app.linager.android.ui.Vp9Decoder.available()
        app.linager.android.ui.OsGlyphs.load(this)
        // the files of servers that were opened are not kept from one start to the next
        java.io.File(cacheDir, "shared").deleteRecursively()
        val store = SecureStore(this)
        val info = ClientInfo(BuildConfig.VERSION_NAME, Build.VERSION.RELEASE.orEmpty(), Build.MODEL.orEmpty())
        // every request carries the device: this phone's secret token for this server, and what it says about itself
        model = AppModel(scope, store, { profile ->
            LinagerClient(profile.endpoint, profile.fingerprint, Credentials(profile.token, profile.csrf), DeviceIdentity(store.deviceToken(profile.endpoint), info), moved = { fingerprint ->
                // the server replaced its certificate: the new one is pinned from now on
                store.load()?.takeIf { it.endpoint == profile.endpoint }?.let { store.save(it.copy(fingerprint = fingerprint)) }
            })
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
        ddns = DdnsModel(DdnsData(this, store), DuckDns.fetch)
        val switches = getSharedPreferences("background", Context.MODE_PRIVATE)
        background = BackgroundWork(switches.getBoolean("wanted", true)) { switches.edit().putBoolean("wanted", it).apply() }
        // the address is told to DuckDNS while there is something to tell and the process lives
        val watcher = DdnsWatcher(this, ddns, scope)
        scope.launch { snapshotFlow { ddns.active }.distinctUntilChanged().collect { if (it) watcher.start() else watcher.stop() } }
        // the service runs while there is a connection to hold or DDNS to keep, and the person allows the background work
        scope.launch {
            snapshotFlow { Triple(connections.all.count { it.alive }, ddns.active, background.wanted) }.distinctUntilChanged()
                .collect { (shells, address, wanted) -> hold(if (wanted) shells else 0, wanted && address) }
        }
    }

    private var holding = false

    private fun hold(shells: Int, address: Boolean) {
        val keep = shells > 0 || address
        if (!keep && !holding) return
        holding = keep
        val intent = Intent(this, TerminalService::class.java).putExtra(TerminalService.COUNT, shells).putExtra(TerminalService.DDNS, address)
        // The service ends itself on a zero: stopping it from here could come before it has shown its notification, which the system
        // punishes. From the background the system may refuse to start a service: the shell then lives as long as the process is let to.
        runCatching { if (keep) startForegroundService(intent) else startService(intent) }
    }
}
