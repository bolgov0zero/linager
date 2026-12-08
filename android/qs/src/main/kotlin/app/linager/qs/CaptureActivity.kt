package app.linager.qs

import android.app.Activity
import android.content.Intent
import android.media.projection.MediaProjectionConfig
import android.media.projection.MediaProjectionManager
import android.os.Build
import android.os.Bundle

/** Shows nothing: it lets Android ask its own question about the capture of the screen and hands the answer to the service. */
class CaptureActivity : Activity() {
    override fun onCreate(saved: Bundle?) {
        super.onCreate(saved)
        setShowWhenLocked(true)
        setTurnScreenOn(true)
        if (saved != null) return
        val manager = getSystemService(MediaProjectionManager::class.java)
        // the whole screen, not one application: the helper has to see where they tap
        val question = if (Build.VERSION.SDK_INT >= 34) {
            manager.createScreenCaptureIntent(MediaProjectionConfig.createConfigForDefaultDisplay())
        } else {
            manager.createScreenCaptureIntent()
        }
        @Suppress("DEPRECATION")
        startActivityForResult(question, 1)
    }

    @Deprecated("the activity has no library that offers more")
    override fun onActivityResult(request: Int, result: Int, data: Intent?) {
        SupportService.instance?.captureAnswer(result, data)
        finish()
    }
}
