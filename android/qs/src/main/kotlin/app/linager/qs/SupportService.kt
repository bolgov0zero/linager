package app.linager.qs

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.media.projection.MediaProjectionManager
import android.os.Handler
import android.os.IBinder
import android.os.Looper
import android.os.PowerManager
import android.os.SystemClock
import android.text.format.DateFormat
import java.util.Date

/** Where the program stands; the activity draws it. */
enum class Phase { Idle, Connecting, Ready, Busy, Stopped, TimedOut, Revoked, Broken }

/** What the service and the windows share, on the main thread. */
object Support {
    var phase = Phase.Idle
        private set
    /** When the waiting ends by itself, in milliseconds of the clock. */
    var stopsAt = 0L
    var helper = ""
    var changed: (() -> Unit)? = null

    fun set(p: Phase) {
        phase = p
        changed?.invoke()
    }

    val running get() = phase == Phase.Connecting || phase == Phase.Ready || phase == Phase.Busy
}

/**
 * Holds the access while it is open: the core, the capture and the notification. It lives from "Start" until the person stops
 * it, thirty minutes pass without a helper, or the file is revoked. Nothing of it starts by itself.
 */
class SupportService : Service(), Core.Listener {
    private val main = Handler(Looper.getMainLooper())
    private var core: Core? = null
    private var capture: Capture? = null
    private var wake: PowerManager.WakeLock? = null
    private val remote = Remote()
    private var asking = false

    private val idle = Runnable { finish(Phase.TimedOut) }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            START -> if (core == null) start()
            STOP -> finish(Phase.Stopped)
            DISCONNECT -> core?.disconnect()
        }
        if (core == null) stopSelf()
        return START_NOT_STICKY
    }

    private fun start() {
        instance = this
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(NotificationChannel(CHANNEL, getString(R.string.channel), NotificationManager.IMPORTANCE_LOW))
        Support.set(Phase.Connecting)
        startForeground(ID, notification(), ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
        wake = getSystemService(PowerManager::class.java).newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "linager:qs").apply {
            setReferenceCounted(false)
            acquire(MAX_AWAKE)
        }
        waitAgain()
        try {
            core = Core(this, this)
        } catch (e: Exception) {
            android.util.Log.e(Core.TAG, "the core does not start", e)
            finish(Phase.Broken)
        }
    }

    /** Thirty minutes from now, unless somebody connects. */
    private fun waitAgain() {
        main.removeCallbacks(idle)
        Support.stopsAt = System.currentTimeMillis() + IDLE
        main.postAtTime(idle, SystemClock.uptimeMillis() + IDLE)
    }

    private fun finish(phase: Phase) {
        main.removeCallbacks(idle)
        endCapture()
        asking = false
        ControlService.instance?.clear()
        core?.close()
        core = null
        wake?.let { if (it.isHeld) it.release() }
        Support.helper = ""
        Support.set(phase)
        if (instance === this) instance = null
        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    override fun onDestroy() {
        if (core != null) finish(Phase.Stopped)
        super.onDestroy()
    }

    // ---- what the core says (its thread) ----

    override fun status(state: String) {
        main.post {
            if (core == null) return@post
            when (state) {
                "revoked" -> finish(Phase.Revoked)
                "online" -> show(if (Support.helper.isEmpty()) Phase.Ready else Phase.Busy)
                "connecting" -> show(Phase.Connecting)
            }
        }
    }

    override fun ask(name: String) {
        main.post {
            val control = ControlService.instance
            if (core == null || control == null) {
                core?.answer(false)
                return@post
            }
            asking = true
            remote.reset()
            control.ask(name) { allow ->
                if (!asking) return@ask
                if (allow) {
                    // Android asks about the screen itself, and only an activity may let it
                    startActivity(Intent(this, CaptureActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
                } else {
                    answer(false)
                }
            }
        }
    }

    override fun askEnd() {
        main.post {
            asking = false
            ControlService.instance?.dismiss()
        }
    }

    override fun session(name: String) {
        main.post {
            if (core == null) return@post
            val was = Support.helper
            Support.helper = name
            if (name.isEmpty()) {
                if (was.isEmpty()) return@post
                waitAgain() // before the notification is drawn again, which says until when
                endCapture()
                remote.reset()
                ControlService.instance?.clear()
                show(Phase.Ready)
            } else {
                main.removeCallbacks(idle)
                if (was != name) ControlService.instance?.panel(name) { core?.disconnect() }
                show(Phase.Busy)
            }
        }
    }

    override fun grab(whole: Boolean) {
        main.post {
            val c = core ?: return@post
            capture?.grab(c, whole)
        }
    }

    override fun input(input: Input) {
        main.post {
            // while the person is asked, the helper presses nothing: the answer is theirs
            if (asking || Support.helper.isEmpty()) return@post
            val scale = capture?.scale ?: return@post
            remote.take(input, SystemClock.uptimeMillis())?.let { ControlService.instance?.act(it, scale) }
        }
    }

    override fun clipboard(text: String) {
        main.post {
            if (Support.helper.isEmpty()) return@post
            getSystemService(ClipboardManager::class.java).setPrimaryClip(ClipData.newPlainText("Linager", text))
        }
    }

    override fun ended(code: Int) {
        main.post { if (core != null) finish(if (code == 3) Phase.Broken else Phase.Stopped) }
    }

    // ---- the answer to the question and the capture ----

    private fun answer(allow: Boolean) {
        asking = false
        ControlService.instance?.dismiss()
        if (!allow) endCapture()
        core?.answer(allow)
    }

    /** The answer of Android about the screen, from [CaptureActivity]. */
    fun captureAnswer(result: Int, data: Intent?) {
        if (!asking || core == null) return
        if (data == null || result != android.app.Activity.RESULT_OK) {
            answer(false)
            return
        }
        try {
            startForeground(ID, notification(), ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE or ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION)
            val projection = getSystemService(MediaProjectionManager::class.java).getMediaProjection(result, data)!!
            endCapture(keepType = true)
            // the mirroring that ends by itself ends the connection: the next one asks again
            capture = Capture(this, projection) { main.post { core?.disconnect() } }
            answer(true)
        } catch (e: Exception) {
            android.util.Log.e(Core.TAG, "the screen is not captured", e)
            answer(false)
        }
    }

    private fun endCapture(keepType: Boolean = false) {
        val had = capture != null
        capture?.close()
        capture = null
        if (had && !keepType && core != null) startForeground(ID, notification(), ServiceInfo.FOREGROUND_SERVICE_TYPE_SPECIAL_USE)
    }

    // ---- the notification ----

    private fun show(phase: Phase) {
        Support.set(phase)
        getSystemService(NotificationManager::class.java).notify(ID, notification())
    }

    private fun notification(): Notification {
        val open = PendingIntent.getActivity(this, 0, Intent(this, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE)
        val busy = Support.helper.isNotEmpty()
        val title = when {
            busy -> getString(R.string.connected, Support.helper)
            Support.phase == Phase.Connecting -> getString(R.string.connecting_title)
            else -> getString(R.string.ready_title)
        }
        val builder = Notification.Builder(this, CHANNEL)
            .setSmallIcon(R.drawable.qs_monitor)
            .setContentTitle(title)
            .setContentIntent(open)
            .setOngoing(true)
            .setForegroundServiceBehavior(Notification.FOREGROUND_SERVICE_IMMEDIATE)
        if (!busy) builder.setContentText(getString(R.string.stops_at, time(this, Support.stopsAt)))
        val action = if (busy) DISCONNECT else STOP
        val press = PendingIntent.getService(this, action.hashCode(), Intent(this, SupportService::class.java).setAction(action), PendingIntent.FLAG_IMMUTABLE)
        builder.addAction(Notification.Action.Builder(null, getString(if (busy) R.string.disconnect else R.string.stop), press).build())
        return builder.build()
    }

    companion object {
        var instance: SupportService? = null
            private set

        const val START = "app.linager.qs.START"
        const val STOP = "app.linager.qs.STOP"
        const val DISCONNECT = "app.linager.qs.DISCONNECT"
        private const val CHANNEL = "access"
        private const val ID = 1
        private const val IDLE = 30 * 60 * 1000L
        private const val MAX_AWAKE = 6 * 60 * 60 * 1000L

        fun time(context: Context, at: Long): String = DateFormat.getTimeFormat(context).format(Date(at))

        fun command(context: Context, action: String) {
            val intent = Intent(context, SupportService::class.java).setAction(action)
            if (action == START) context.startForegroundService(intent) else context.startService(intent)
        }
    }
}
