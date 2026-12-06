package app.linager.android

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import app.linager.android.ui.L

/**
 * Keeps the process while terminals and sessions of the Assistant are open, and while DDNS is on: Android cuts the connections of an application in the background in some tens of seconds.
 * The notification says how many there are and nothing about the servers: it is seen on a locked phone.
 */
class TerminalService : Service() {
    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val shells = intent?.getIntExtra(COUNT, 0) ?: 0
        val address = intent?.getBooleanExtra(DDNS, false) ?: false
        if (shells <= 0 && !address) {
            stopForeground(STOP_FOREGROUND_REMOVE)
            stopSelf()
            return START_NOT_STICKY
        }
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(NotificationChannel(CHANNEL, L("droid.sessions.channel"), NotificationManager.IMPORTANCE_LOW))
        val open = PendingIntent.getActivity(
            this, 0, Intent(this, MainActivity::class.java).setFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP), PendingIntent.FLAG_IMMUTABLE,
        )
        val notification = Notification.Builder(this, CHANNEL)
            .setSmallIcon(R.drawable.ic_notification)
            .setContentTitle(if (shells > 0) L("droid.sessions", shells) else L("droid.ddns.running"))
            .apply { if (shells > 0 && address) setContentText(L("droid.ddns.running")) }
            .setContentIntent(open)
            .setOngoing(true)
            .setVisibility(Notification.VISIBILITY_PUBLIC)
            .build()
        if (Build.VERSION.SDK_INT >= 34) startForeground(ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
        else startForeground(ID, notification)
        // a process that was killed has lost its shells: there is nothing to come back for
        return START_NOT_STICKY
    }

    /** The person swiped the application away: its shells end with it. */
    override fun onTaskRemoved(rootIntent: Intent?) {
        (application as LinagerApp).connections.closeAll()
        stopSelf()
    }

    companion object {
        const val COUNT = "count"
        const val DDNS = "ddns"
        private const val CHANNEL = "sessions"
        private const val ID = 1
    }
}
