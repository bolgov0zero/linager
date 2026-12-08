package app.linager.qs

import android.Manifest
import android.app.Activity
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.view.Gravity
import android.view.View
import android.view.WindowInsets
import android.widget.LinearLayout
import android.widget.ScrollView

/** The one window of the application: the guide through the permissions, then the state of the access. */
class MainActivity : Activity() {
    private val prefs by lazy { getSharedPreferences("qs", MODE_PRIVATE) }

    /** The step of the guide about the control: 1 try, 2 allow restricted settings, 3 switch on. */
    private var step
        get() = prefs.getInt("step", 1)
        set(v) = prefs.edit().putInt("step", v).apply()
    private var guided
        get() = prefs.getBoolean("guided", false)
        set(v) = prefs.edit().putBoolean("guided", v).apply()

    /** The step whose settings were just opened: the next one is shown when the person comes back without success. */
    private var visited = 0

    override fun onCreate(saved: Bundle?) {
        super.onCreate(saved)
        visited = saved?.getInt("visited") ?: 0
    }

    override fun onSaveInstanceState(out: Bundle) {
        super.onSaveInstanceState(out)
        out.putInt("visited", visited)
    }

    override fun onResume() {
        super.onResume()
        if (visited in 1..2 && !ControlService.enabled(this)) step = visited + 1
        visited = 0
        Support.changed = { runOnUiThread { draw() } }
        draw()
    }

    override fun onPause() {
        Support.changed = null
        window.decorView.removeCallbacks(askLocal)
        super.onPause()
    }

    private fun notified() = checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) == PackageManager.PERMISSION_GRANTED

    private fun controlled() = ControlService.enabled(this) && ControlService.instance != null

    private fun draw() {
        val ui = Ui(this)
        window.decorView.removeCallbacks(askLocal)
        if (Support.phase == Phase.Connecting) window.decorView.postDelayed(askLocal, 6000)
        if (!notified() || !controlled()) {
            show(ui, guide(ui))
            return
        }
        if (!guided) {
            // the last step is done: the person closes the guide with the check mark
            show(ui, guide(ui))
            return
        }
        show(ui, state(ui))
    }

    private class Page(val body: List<View>, val foot: List<View>, val centred: Boolean = false)

    private fun show(ui: Ui, page: Page) = with(ui) {
        val head = row(10, logo(), column(0, text("Linager QS", 15f, weight = 700), text(getString(R.string.subtitle), 13f, R.color.qs_mute)))
        val body = column(0)
        if (page.centred) body.gravity = Gravity.CENTER
        page.body.forEach { body.add(it, 12) }
        val scroll = ScrollView(context).apply {
            isFillViewport = true
            isVerticalScrollBarEnabled = false
            addView(body)
        }
        val root = column(0).apply { setPadding(dp(18), dp(10), dp(18), dp(12)) }
        root.add(head)
        root.add(scroll, 12, 1f)
        page.foot.forEach { root.add(it, 8) }
        root.setOnApplyWindowInsetsListener { v, insets ->
            val bars = insets.getInsets(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout())
            v.setPadding(dp(18) + bars.left, dp(10) + bars.top, dp(18) + bars.right, dp(12) + bars.bottom)
            insets
        }
        setContentView(root)
    }

    // ---- the guide ----

    private fun guide(ui: Ui): Page = with(ui) {
        val done = listOf(notified(), controlled()).count { it }
        val title = text(getString(R.string.guide_title), 28f, weight = 700)
        val lead = text(getString(R.string.guide_lead, done, 2), 14.5f, R.color.qs_fg2)
        val bar = row(0)
        repeat(2) { i ->
            bar.add(View(context).apply {
                background = shape(color(if (i < done) R.color.qs_accent else R.color.qs_chip), 2)
                layoutParams = LinearLayout.LayoutParams(0, dp(4), 1f)
            }, 6)
        }
        // the system switched off what was on before: say so, and show what is missing
        val lost = guided && !controlled()
        val warning = if (lost) row(10, icon(R.drawable.qs_triangle_alert, R.color.qs_warn_text), null).apply {
            background = shape(color(R.color.qs_warn_soft), 14)
            setPadding(dp(13), dp(11), dp(13), dp(11))
            add(text(getString(R.string.lost_text), 13.5f, R.color.qs_warn_text), 10, 1f)
        } else {
            null
        }

        val notifications = card(
            ui, R.drawable.qs_bell, getString(R.string.notif_title), getString(if (notified()) R.string.notif_done else R.string.notif_hint),
            ok = notified(), current = !notified(),
            extra = if (notified()) emptyList() else listOf(button(getString(R.string.notif_button), Ui.Kind.Primary, small = true) { askNotifications() }),
        )
        val extra = mutableListOf<View>()
        if (notified() && !controlled()) {
            if (ControlService.enabled(context)) {
                // switched on, but Android does not run it: off and on again brings it back
                extra += text(getString(R.string.lost_text), 13.5f, R.color.qs_fg2)
                extra += button(getString(R.string.try_button), Ui.Kind.Primary, small = true) { openAccessibility(0) }
            } else {
                extra += sub(ui, 1, getString(R.string.try_title), getString(R.string.try_text), getString(R.string.try_button)) { openAccessibility(1) }
                extra += sub(ui, 2, getString(R.string.allow_title), getString(R.string.allow_text), getString(R.string.allow_button)) { openDetails() }
                extra += sub(ui, 3, getString(R.string.on_title), getString(R.string.on_text), getString(R.string.try_button)) { openAccessibility(0) }
            }
        }
        val control = card(
            ui, R.drawable.qs_hand, getString(R.string.control_title),
            getString(if (controlled()) R.string.control_done else if (lost) R.string.control_lost else R.string.control_hint),
            ok = controlled(), current = notified() && !controlled(), extra = extra,
        )
        val foot = mutableListOf<View>()
        if (notified() && !controlled() && step == 3 && !ControlService.enabled(context)) {
            foot += button(getString(R.string.still_blocked), Ui.Kind.Ghost) { step = 2; draw() }
        }
        if (done == 2) {
            foot += button("", Ui.Kind.Primary, R.drawable.qs_check) { guided = true; draw() }.apply { contentDescription = getString(R.string.done) }
        }
        Page(listOfNotNull(title, lead, bar, warning, notifications, control), foot)
    }

    private fun card(ui: Ui, icon: Int, title: String, hint: String, ok: Boolean, current: Boolean, extra: List<View>) = with(ui) {
        val words = column(2, text(title, 15f, weight = 500), text(hint, 12.5f, R.color.qs_mute))
        val top = row(0, icon(icon))
        top.add(words, 12, 1f)
        if (ok) top.add(icon(R.drawable.qs_check, R.color.qs_ok), 8)
        column(12, top).apply {
            background = shape(color(R.color.qs_card), 18, color(if (current) R.color.qs_accent else R.color.qs_line))
            setPadding(dp(14), dp(13), dp(14), dp(13))
            extra.forEach { add(it, 12) }
        }
    }

    /** A step of the guide about the control: only the current one shows its words and its button. */
    private fun sub(ui: Ui, number: Int, title: String, words: String, action: String, press: () -> Unit): View = with(ui) {
        val current = number == step
        val passed = number < step
        val mark = if (passed) {
            orb(R.drawable.qs_check, R.color.qs_ok, R.color.qs_ok_soft, 24)
        } else {
            text("$number", 12.5f, if (current) R.color.qs_on_accent else R.color.qs_fg2, 500).apply {
                gravity = Gravity.CENTER
                background = shape(color(if (current) R.color.qs_accent else R.color.qs_chip), 12)
                layoutParams = LinearLayout.LayoutParams(dp(24), dp(24))
            }
        }
        val body = column(4, text(title, 14f, weight = 500))
        if (current) {
            body.add(text(words, 13.5f, R.color.qs_fg2), 4)
            body.add(button(action, Ui.Kind.Primary, small = true, press = press), 10)
        }
        row(0, mark).apply {
            gravity = Gravity.TOP
            add(body, 10, 1f)
            alpha = if (current || passed) 1f else 0.5f
        }
    }

    private fun askNotifications() {
        // after two refusals Android no longer asks: the settings still can
        if (prefs.getBoolean("asked", false) && !shouldShowRequestPermissionRationale(Manifest.permission.POST_NOTIFICATIONS)) {
            startActivity(Intent(Settings.ACTION_APP_NOTIFICATION_SETTINGS).putExtra(Settings.EXTRA_APP_PACKAGE, packageName))
            return
        }
        requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), 1)
    }

    override fun onRequestPermissionsResult(code: Int, permissions: Array<out String>, results: IntArray) {
        if (code == 1) {
            prefs.edit().putBoolean("asked", true).apply()
            draw()
        }
    }

    private fun openAccessibility(from: Int) {
        visited = from
        startActivity(Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS))
    }

    private fun openDetails() {
        visited = 2
        startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.fromParts("package", packageName, null)))
    }

    // ---- the access ----

    private fun start() = SupportService.command(this, SupportService.START)

    // Android 17 reaches a server of the local network only with the word of the person. Most servers are not there, so the
    // question comes only when the connection does not come by itself.
    private val askLocal = Runnable {
        if (Support.phase == Phase.Connecting && Build.VERSION.SDK_INT >= 37 && checkSelfPermission(LOCAL_NETWORK) != PackageManager.PERMISSION_GRANTED) {
            requestPermissions(arrayOf(LOCAL_NETWORK), 2)
        }
    }

    private fun remove() = startActivity(Intent(Intent.ACTION_DELETE, Uri.fromParts("package", packageName, null)))

    private fun state(ui: Ui): Page = with(ui) {
        fun page(icon: Int, title: Int, words: String, ink: Int = R.color.qs_accent, fill: Int = R.color.qs_accent_soft, more: View? = null, foot: List<View>) =
            Page(listOfNotNull(orb(icon, ink, fill), text(getString(title), 23f, weight = 700, center = true), text(words, 14.5f, R.color.qs_fg2, center = true), more), foot, centred = true)

        val quiet = R.color.qs_mute to R.color.qs_chip
        val stop = button(getString(R.string.stop), Ui.Kind.Danger, R.drawable.qs_power) { SupportService.command(context, SupportService.STOP) }
        when (Support.phase) {
            Phase.Idle -> page(R.drawable.qs_smartphone, R.string.start_title, getString(R.string.start_text),
                foot = listOf(button(getString(R.string.start), Ui.Kind.Primary) { start() }))
            Phase.Connecting -> page(R.drawable.qs_refresh_cw, R.string.connecting_title, getString(R.string.connecting_text),
                foot = listOf(button(getString(R.string.cancel)) { SupportService.command(context, SupportService.STOP) }))
            Phase.Ready -> page(R.drawable.qs_monitor, R.string.ready_title, getString(R.string.ready_text), R.color.qs_ok, R.color.qs_ok_soft,
                more = column(
                    6,
                    text(Core.phoneName(context), 14f, R.color.qs_fg, 500, center = true),
                    text(getString(R.string.stops_at, SupportService.time(context, Support.stopsAt)), 13f, R.color.qs_fg2, center = true),
                ), foot = listOf(stop))
            Phase.Busy -> Page(
                listOf(orb(R.drawable.qs_monitor), text(getString(R.string.busy_title, Support.helper), 23f, weight = 700, center = true), text(getString(R.string.busy_text), 14.5f, R.color.qs_fg2, center = true)),
                listOf(button(getString(R.string.disconnect), Ui.Kind.Danger) { SupportService.command(context, SupportService.DISCONNECT) }, stop), centred = true,
            )
            Phase.Stopped -> page(R.drawable.qs_power, R.string.stopped_title, getString(R.string.stopped_text), quiet.first, quiet.second,
                foot = listOf(button(getString(R.string.start_again), Ui.Kind.Primary) { start() }, button(getString(R.string.remove), Ui.Kind.Ghost) { remove() }))
            Phase.TimedOut -> page(R.drawable.qs_clock, R.string.timeout_title, getString(R.string.timeout_text), quiet.first, quiet.second,
                foot = listOf(button(getString(R.string.start), Ui.Kind.Primary) { start() }))
            Phase.Revoked -> page(R.drawable.qs_circle_x, R.string.revoked_title, getString(R.string.revoked_text), R.color.qs_bad, R.color.qs_bad_soft,
                foot = listOf(button(getString(R.string.remove)) { remove() }))
            Phase.Broken -> page(R.drawable.qs_triangle_alert, R.string.broken_title, getString(R.string.broken_text), R.color.qs_bad, R.color.qs_bad_soft,
                foot = listOf(button(getString(R.string.remove)) { remove() }))
        }
    }

    private companion object {
        const val LOCAL_NETWORK = "android.permission.ACCESS_LOCAL_NETWORK"
    }
}
