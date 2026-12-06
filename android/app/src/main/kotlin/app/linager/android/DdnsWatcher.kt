package app.linager.android

import android.content.Context
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import app.linager.android.core.DdnsModel
import app.linager.android.core.DdnsSource
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * Tells DuckDNS the address while the process lives and DDNS is on: when the network changes (a pause first, for the new network to settle) and
 * every five minutes. The model itself keeps calls at least 20 seconds apart.
 */
class DdnsWatcher(context: Context, private val ddns: DdnsModel, private val scope: CoroutineScope) {
    private val manager = context.getSystemService(ConnectivityManager::class.java)
    private var timer: Job? = null
    private var pending: Job? = null
    private var callback: ConnectivityManager.NetworkCallback? = null

    private fun soon() {
        pending?.cancel()
        pending = scope.launch {
            delay(SETTLE_MS)
            ddns.refresh(DdnsSource.NETWORK)
        }
    }

    fun start() {
        if (timer != null) return
        val mine = object : ConnectivityManager.NetworkCallback() {
            override fun onAvailable(network: Network) = soon()
            override fun onLinkPropertiesChanged(network: Network, linkProperties: LinkProperties) = soon()
        }
        // a phone that has no network answers with an exception only on some versions: the timer goes on without the callback
        if (runCatching { manager.registerDefaultNetworkCallback(mine) }.isSuccess) callback = mine
        timer = scope.launch {
            while (true) {
                delay(EVERY_MS)
                ddns.refresh(DdnsSource.BACKGROUND)
            }
        }
    }

    fun stop() {
        callback?.let { runCatching { manager.unregisterNetworkCallback(it) } }
        callback = null
        timer?.cancel()
        timer = null
        pending?.cancel()
        pending = null
    }

    private companion object {
        const val SETTLE_MS = 2_000L
        const val EVERY_MS = 5 * 60_000L
    }
}
