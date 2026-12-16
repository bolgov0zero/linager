package app.linager.android.ui

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.Path
import android.os.SystemClock
import android.text.InputType
import android.view.Choreographer
import android.view.HapticFeedbackConstants
import android.view.KeyEvent
import android.view.MotionEvent
import android.view.View
import android.view.inputmethod.BaseInputConnection
import android.view.inputmethod.EditorInfo
import android.view.inputmethod.InputConnection
import android.view.inputmethod.InputMethodManager
import app.linager.android.core.*
import kotlin.math.abs
import kotlin.math.hypot
import kotlin.math.max
import kotlin.math.min
import kotlin.math.roundToInt

// The picture of the computer and everything done to it by a finger: clicks, drags, the wheel, the zoom, the keyboard
// (ios/App/RemoteSurface.swift, whose rules and numbers these are; a point of the iPhone is a dp here).

enum class RemoteZoom { FIT, WIDTH, ACTUAL }
enum class RemoteTouch { DIRECT, PAD }

/** The picture of the computer, put together out of its tiles. */
class BitmapPicture : RemotePicture {
    private var image: Bitmap? = null

    @Synchronized
    override fun resize(width: Int, height: Int) {
        // a screen of several monitors is wide, but not without end
        image = if (width <= 0 || height <= 0 || width > 16384 || height > 16384 || width.toLong() * height > 40_000_000L) null
        else Bitmap.createBitmap(width, height, Bitmap.Config.ARGB_8888).apply {
            eraseColor(Color.BLACK)
            setHasMipMap(true)
        }
    }

    private val video = Vp9Decoder()

    override fun applyVideo(frame: AssistVideo): Boolean = synchronized(video) {
        video.decode(frame) {
            synchronized(this) {
                val target = image
                if (target != null && target.width == frame.w && target.height == frame.h) target.setPixels(video.pixels, 0, frame.w, 0, 0, frame.w, frame.h)
            }
        }
    }

    override fun endVideo(): Unit = synchronized(video) { video.close() }

    override fun apply(tiles: List<AssistTile>) {
        val decoded = tiles.mapNotNull { t -> BitmapFactory.decodeByteArray(t.jpeg, 0, t.jpeg.size)?.let { t to it } }
        synchronized(this) {
            val target = image ?: return
            val canvas = Canvas(target)
            for ((t, piece) in decoded) {
                if (t.w > 0 && t.h > 0 && t.x + t.w <= target.width && t.y + t.h <= target.height) {
                    canvas.drawBitmap(piece, null, android.graphics.Rect(t.x, t.y, t.x + t.w, t.y + t.h), null)
                }
                piece.recycle()
            }
        }
    }

    private var row = IntArray(0)

    @Synchronized
    override fun applyRgba(x: Int, y: Int, w: Int, h: Int, rgba: ByteArray) {
        val target = image ?: return
        if (w <= 0 || h <= 0 || x < 0 || y < 0 || x + w > target.width || y + h > target.height || rgba.size < w * h * 4) return
        if (row.size < w * h) row = IntArray(w * h)
        java.nio.ByteBuffer.wrap(rgba, 0, w * h * 4).order(java.nio.ByteOrder.LITTLE_ENDIAN).asIntBuffer().get(row, 0, w * h)
        // the bytes are red, green, blue, alpha; a colour of Android has the blue in the lowest
        for (i in 0 until w * h) {
            val v = row[i]
            row[i] = (v and 0xFF00FF00.toInt()) or ((v and 0xFF) shl 16) or ((v ushr 16) and 0xFF)
        }
        target.setPixels(row, 0, w, x, y, w, h)
    }

    val width: Int @Synchronized get() = image?.width ?: 0
    val height: Int @Synchronized get() = image?.height ?: 0

    @Synchronized
    fun draw(canvas: Canvas, matrix: Matrix, paint: Paint) {
        image?.let { canvas.drawBitmap(it, matrix, paint) }
    }
}

/** Where the person has put the picture; it outlives the view, so a minimized session comes back as it was left. */
class SurfaceState {
    var width = 0
    var height = 0
    /** In pixels of the picture. */
    var pointerX = 0f
    var pointerY = 0f
    /** The scale a pinch has set, and where the picture was put. */
    var userScale: Float? = null
    var originX: Float? = null
    var originY: Float? = null
}

private class Ripple(val x: Float, val y: Float, val color: Int, val filled: Boolean, val start: Long)

@SuppressLint("ViewConstructor")
class RemoteSurfaceView(context: Context, private val picture: BitmapPicture, private val kept: SurfaceState, private val session: RemoteSession) : View(context) {
    private val dp = resources.displayMetrics.density
    private val pictureMatrix = Matrix()
    private val picturePaint = Paint(Paint.FILTER_BITMAP_FLAG)
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val arrow = Path().apply {
        val points = floatArrayOf(0f, 0f, 0f, 16f, 4f, 12.5f, 6.8f, 18.5f, 9f, 17.5f, 6.2f, 11.8f, 11f, 11.5f)
        moveTo(points[0] * dp, points[1] * dp)
        for (i in 2 until points.size step 2) lineTo(points[i] * dp, points[i + 1] * dp)
        close()
    }
    // the picture of the pointer of the computer, made once for every shape
    private var cursorOf: AssistCursor? = null
    private var cursorPicture: Bitmap? = null

    private fun cursorBitmap(shape: AssistCursor): Bitmap? {
        if (shape != cursorOf) {
            cursorOf = shape
            cursorPicture = runCatching {
                val bytes = android.util.Base64.decode(shape.png, android.util.Base64.DEFAULT)
                BitmapFactory.decodeByteArray(bytes, 0, bytes.size)
            }.getOrNull()
        }
        return cursorPicture
    }

    private val ripples = mutableListOf<Ripple>()
    private var pointerShown = false
    private val hidePointer = Runnable {
        pointerShown = false
        invalidate()
    }

    var zoom = RemoteZoom.FIT
        set(value) {
            if (field == value) return
            field = value
            kept.userScale = null
            kept.originX = null
            kept.originY = null
            invalidate()
        }
    var touch = RemoteTouch.DIRECT
        set(value) {
            if (field == value) return
            field = value
            invalidate()
        }
    /** A finger holds the left button from the moment it moves: a text is selected, a window is moved. */
    var selectMode = false
    private var leftInset = 0
    private var rightInset = 0
    private var bottomInset = 0
    private var openedAt = 0L

    /** The room taken by the cutouts of the screen at the sides, and by the keyboard and the extra keys at the bottom. */
    fun insets(left: Int, right: Int, bottom: Int) {
        val was = bottomInset
        if (left == leftInset && right == rightInset && bottom == was) return
        leftInset = left
        rightInset = right
        bottomInset = bottom
        if (bottom > 0) {
            if (was == 0) openedAt = SystemClock.uptimeMillis()
            // while the keyboard comes up the picture is put so that the pointer is in the middle of what is left above it, then it stays
            if (SystemClock.uptimeMillis() - openedAt < 700) {
                val s = scale
                kept.originX = areaLeft + areaWidth / 2 - kept.pointerX * s
                kept.originY = areaHeight / 2 - kept.pointerY * s
            }
            if (was == 0) Choreographer.getInstance().postFrameCallback(edge)
        } else if (was > 0) {
            kept.originX = null
            kept.originY = null
            Choreographer.getInstance().removeFrameCallback(edge)
        }
        invalidate()
    }

    /** A choice of the zoom in the menu, the one that is on too, takes away what a pinch has set. */
    fun resetZoom() {
        kept.userScale = null
        kept.originX = null
        kept.originY = null
        invalidate()
    }

    /** The picture has changed. A picture of another size starts anew. */
    fun refresh() {
        val w = picture.width
        val h = picture.height
        if (w != kept.width || h != kept.height) {
            kept.width = w
            kept.height = h
            kept.pointerX = w / 2f
            kept.pointerY = h / 2f
            kept.userScale = null
            kept.originX = null
            kept.originY = null
        }
        invalidate()
    }

    // geometry

    private val areaLeft get() = leftInset.toFloat()
    private val areaWidth get() = max(1, width - leftInset - rightInset).toFloat()
    private val areaHeight get() = max(1, height - bottomInset).toFloat()

    private val baseScale: Float
        get() {
            if (kept.width <= 0 || kept.height <= 0) return 1f
            return when (zoom) {
                RemoteZoom.FIT -> if (bottomInset > 0) areaWidth / kept.width else min(areaWidth / kept.width, areaHeight / kept.height)
                RemoteZoom.WIDTH -> areaWidth / kept.width
                RemoteZoom.ACTUAL -> dp
            }
        }

    private val minScale: Float
        get() = if (kept.width <= 0 || kept.height <= 0) 0.05f else min(areaWidth / kept.width, areaHeight / kept.height)

    private val scale: Float get() = max(minScale, min(max(minScale, 8 * dp), kept.userScale ?: baseScale))

    private fun originX(s: Float): Float {
        val w = kept.width * s
        if (w <= areaWidth) return areaLeft + (areaWidth - w) / 2
        return (kept.originX ?: areaLeft).coerceIn(areaLeft + areaWidth - w, areaLeft)
    }

    private fun originY(s: Float): Float {
        val h = kept.height * s
        if (h <= areaHeight) return (areaHeight - h) / 2
        return (kept.originY ?: 0f).coerceIn(areaHeight - h, 0f)
    }

    override fun onDraw(canvas: Canvas) {
        canvas.drawColor(Color.BLACK)
        if (kept.width <= 0) return
        val s = scale
        val x = originX(s)
        val y = originY(s)
        pictureMatrix.setScale(s, s)
        pictureMatrix.postTranslate(x, y)
        picture.draw(canvas, pictureMatrix, picturePaint)
        // the touchpad has its pointer on the screen all the time, the direct touch only shows where the finger was
        if (touch == RemoteTouch.PAD || pointerShown) {
            canvas.save()
            canvas.translate(x + kept.pointerX * s, y + kept.pointerY * s)
            val shape = session.cursor
            val image = shape?.let { cursorBitmap(it) }
            if (shape != null && image != null) {
                // a pixel of the shape is a dp; a large one (a scaled screen) is halved
                val k = if (shape.w > 48) dp / 2 else dp
                canvas.drawBitmap(image, null, android.graphics.RectF(-shape.x * k, -shape.y * k, (shape.w - shape.x) * k, (shape.h - shape.y) * k), picturePaint)
                canvas.restore()
            } else {
                paint.style = Paint.Style.FILL
                paint.color = Color.WHITE
                paint.setShadowLayer(1.5f * dp, 0f, 0f, 0x80000000.toInt())
                canvas.drawPath(arrow, paint)
                paint.clearShadowLayer()
                paint.style = Paint.Style.STROKE
                paint.strokeWidth = dp
                paint.color = Color.BLACK
                canvas.drawPath(arrow, paint)
                canvas.restore()
            }
        }
        val now = SystemClock.uptimeMillis()
        ripples.removeAll { now - it.start >= 500 }
        for (r in ripples) {
            val part = (now - r.start) / 500f
            val radius = 9 * dp * (0.5f + 2.1f * part)
            val alpha = ((1 - part) * 255).toInt()
            if (r.filled) {
                paint.style = Paint.Style.FILL
                paint.color = r.color
                paint.alpha = alpha * 3 / 10
                canvas.drawCircle(r.x, r.y, radius, paint)
            }
            paint.style = Paint.Style.STROKE
            paint.strokeWidth = 2 * dp
            paint.color = r.color
            paint.alpha = alpha
            canvas.drawCircle(r.x, r.y, radius, paint)
        }
        if (ripples.isNotEmpty()) postInvalidateOnAnimation()
    }

    private fun ripple(pictureX: Float, pictureY: Float, color: Int, filled: Boolean) {
        val s = scale
        ripples.add(Ripple(originX(s) + pictureX * s, originY(s) + pictureY * s, color, filled, SystemClock.uptimeMillis()))
        invalidate()
    }

    // the pointer and the buttons

    private class Spot(val x: Float, val y: Float)

    private fun toPicture(x: Float, y: Float): Spot {
        val s = scale
        return Spot(
            ((x - originX(s)) / s).roundToInt().toFloat().coerceIn(0f, max(0, kept.width - 1).toFloat()),
            ((y - originY(s)) / s).roundToInt().toFloat().coerceIn(0f, max(0, kept.height - 1).toFloat()),
        )
    }

    /** The point a touch means: under the finger, or where the pointer of the touchpad is. */
    private fun at(x: Float, y: Float) = if (touch == RemoteTouch.DIRECT) toPicture(x, y) else Spot(kept.pointerX, kept.pointerY)

    private var sentX = -1
    private var sentY = -1
    private var pending = false
    private var movedAt = 0L
    private val flush = Runnable { flushMove() }

    /** The moves are told no more often than every 16 ms; the last one always goes. */
    private fun movePointer(p: Spot) {
        kept.pointerX = p.x
        kept.pointerY = p.y
        pointerShown = true
        removeCallbacks(hidePointer)
        invalidate()
        if (p.x.toInt() == sentX && p.y.toInt() == sentY) return
        if (SystemClock.uptimeMillis() - movedAt >= 16) sendMove()
        else if (!pending) {
            pending = true
            postDelayed(flush, 16)
        }
    }

    private fun sendMove() {
        pending = false
        removeCallbacks(flush)
        sentX = kept.pointerX.toInt()
        sentY = kept.pointerY.toInt()
        movedAt = SystemClock.uptimeMillis()
        session.send(AssistInput.Move(sentX, sentY))
    }

    private fun flushMove() {
        if (pending) sendMove()
    }

    private fun button(b: Int, down: Boolean, p: Spot) = session.send(AssistInput.Button(b, down, p.x.toInt(), p.y.toInt()))

    private var clickAt = 0L
    private var clickSpot: Spot? = null

    private fun click(b: Int, p: Spot) {
        movePointer(p)
        flushMove()
        if (b == 0) {
            clickAt = SystemClock.uptimeMillis()
            clickSpot = p
        }
        button(b, true, p)
        button(b, false, p)
        performHapticFeedback(if (b == 0) HapticFeedbackConstants.CLOCK_TICK else HapticFeedbackConstants.LONG_PRESS)
        ripple(p.x, p.y, if (b == 2) 0xFFFF9500.toInt() else Color.WHITE, b == 2)
        scheduleHidingPointer()
    }

    private fun scheduleHidingPointer() {
        removeCallbacks(hidePointer)
        if (touch == RemoteTouch.DIRECT) postDelayed(hidePointer, 1500)
    }

    // the fingers

    private class Track(val startX: Float, val startY: Float, val began: Long) {
        var lastX = startX
        var lastY = startY
        var moved = false
        var down = false
        var armed = false
        var rightClicked = false
    }

    private var track: Track? = null
    private var tapAt = 0L
    private var tapX = 0f
    private var tapY = 0f
    private var pointerBefore: Spot? = null
    private val hold = Runnable {
        val t = track ?: return@Runnable
        if (!t.moved && !t.down && !t.armed) {
            t.rightClicked = true
            click(2, at(t.startX, t.startY))
        }
    }

    /** Several fingers: how many came down at once, where they are, what their movement was told to be. */
    private var most = 0
    private var multiAt = 0L
    private var multiMoved = false
    private var centreX = 0f
    private var centreY = 0f
    private var centreAt = 0L
    private var firstCentreX = 0f
    private var firstCentreY = 0f
    private val arbiter = TwoFingerArbiter()
    private var wheelX = 0f
    private var wheelY = 0f
    private var pinch: FloatArray? = null

    private fun centre(event: MotionEvent): Pair<Float, Float> {
        var x = 0f
        var y = 0f
        for (i in 0 until event.pointerCount) {
            x += event.getX(i)
            y += event.getY(i)
        }
        return x / event.pointerCount to y / event.pointerCount
    }

    private fun distance(event: MotionEvent) = hypot(event.getX(0) - event.getX(1), event.getY(0) - event.getY(1))

    private fun mark(event: MotionEvent) {
        val (x, y) = centre(event)
        centreX = x
        centreY = y
        centreAt = event.eventTime
    }

    @SuppressLint("ClickableViewAccessibility")
    override fun onTouchEvent(event: MotionEvent): Boolean {
        if (kept.width <= 0) return true
        when (event.actionMasked) {
            MotionEvent.ACTION_DOWN -> down(event)
            MotionEvent.ACTION_POINTER_DOWN -> more(event)
            MotionEvent.ACTION_MOVE -> if (most <= 1) move(event) else moveSeveral(event)
            MotionEvent.ACTION_POINTER_UP -> {
                // the centre of the fingers that stay is elsewhere: the next move counts from there
                val keep = (0 until event.pointerCount).filter { it != event.actionIndex }
                centreX = keep.map { event.getX(it) }.average().toFloat()
                centreY = keep.map { event.getY(it) }.average().toFloat()
                centreAt = event.eventTime
                if (event.pointerCount <= 2) endPinch()
            }
            MotionEvent.ACTION_UP -> up(event)
            MotionEvent.ACTION_CANCEL -> cancel()
        }
        return true
    }

    private fun down(event: MotionEvent) {
        val x = event.x
        val y = event.y
        most = 1
        multiMoved = false
        pointerBefore = Spot(kept.pointerX, kept.pointerY)
        val now = SystemClock.uptimeMillis()
        val t = Track(x, y, now)
        // a tap and at once a press, or the selection mode: the left button will be held, from the first move of the finger
        val second = now - tapAt < 500 && hypot(x - tapX, y - tapY) < 60 * dp
        if (second || selectMode) {
            tapAt = 0
            t.armed = true
            performHapticFeedback(HapticFeedbackConstants.VIRTUAL_KEY)
            val p = at(x, y)
            ripple(p.x, p.y, 0xFF2F6FED.toInt(), true)
        } else {
            // a long press is the right button
            postDelayed(hold, 500)
        }
        track = t
    }

    private fun more(event: MotionEvent) {
        val several = event.pointerCount
        if (most <= 1) {
            multiAt = SystemClock.uptimeMillis()
            removeCallbacks(hold)
            track?.let { t ->
                if (t.down) release()
                // the first finger moved the pointer a little before the second one came down: the pointer goes back
                if (t.moved && !t.down) pointerBefore?.let { movePointer(it); flushMove() }
            }
            track = null
        }
        most = max(most, several)
        if (several == 2) {
            arbiter.reset()
            pinch = null
            wheelX = 0f
            wheelY = 0f
        }
        mark(event)
        firstCentreX = centreX
        firstCentreY = centreY
        if (several >= 2) arbiter.update(distance(event) / dp, centreX / dp, centreY / dp)
    }

    private fun move(event: MotionEvent) {
        val t = track ?: return
        val x = event.x
        val y = event.y
        if (!t.moved) {
            if (hypot(x - t.startX, y - t.startY) <= 4 * dp) return // a tap does not move the pointer
            t.moved = true
            removeCallbacks(hold)
            if (t.armed && !t.down) beginDrag(t)
        }
        val dx = x - t.lastX
        val dy = y - t.lastY
        t.lastX = x
        t.lastY = y
        if (touch == RemoteTouch.DIRECT) {
            movePointer(toPicture(x, y))
        } else {
            // the touchpad: a little faster than the finger, and exactly as far as it while the button is held
            val s = scale
            val gain = if (t.down) 1f else 1.5f
            movePointer(
                Spot(
                    (kept.pointerX + dx * gain / s).coerceIn(0f, max(0, kept.width - 1).toFloat()),
                    (kept.pointerY + dy * gain / s).coerceIn(0f, max(0, kept.height - 1).toFloat()),
                ),
            )
        }
    }

    private fun moveSeveral(event: MotionEvent) {
        if (event.pointerCount < 2) return
        val (x, y) = centre(event)
        val tx = x - centreX
        val ty = y - centreY
        val millis = max(1L, event.eventTime - centreAt)
        if (hypot(x - firstCentreX, y - firstCentreY) > 10 * dp) multiMoved = true
        mark(event)
        if (most >= 3) {
            // three fingers move a picture that is larger than the screen
            if (event.pointerCount >= 3) pan(tx, ty)
            return
        }
        val before = arbiter.mode
        when (arbiter.update(distance(event) / dp, x / dp, y / dp)) {
            // two fingers that go side by side are the wheel of the mouse: the page of the computer scrolls under a pointer that stays
            TwoFingerArbiter.Mode.SCROLL -> if (before == TwoFingerArbiter.Mode.SCROLL) wheel(tx / dp, ty / dp, millis)
            TwoFingerArbiter.Mode.ZOOM -> zoomBy(x, y, distance(event))
            TwoFingerArbiter.Mode.UNDECIDED -> {}
        }
        if (arbiter.mode != TwoFingerArbiter.Mode.UNDECIDED) multiMoved = true
    }

    private fun wheel(tx: Float, ty: Float, millis: Long) {
        // a notch of the wheel for this many points of the fingers, and a quick swipe goes farther than a slow one
        val notch = (40 * scale / dp).coerceIn(5f, 24f)
        val boost = 1 + min(2f, hypot(tx, ty) / millis)
        val ax = abs(tx)
        val ay = abs(ty)
        wheelX += (if (ay > ax * 2) 0f else -tx) * boost / notch
        wheelY += (if (ax > ay * 2) 0f else -ty) * boost / notch
        val nx = wheelX.toInt()
        val ny = wheelY.toInt()
        if (nx != 0 || ny != 0) {
            wheelX -= nx
            wheelY -= ny
            session.send(AssistInput.Wheel(nx, ny))
        }
    }

    private fun pan(tx: Float, ty: Float) {
        val s = scale
        val w = kept.width * s
        val h = kept.height * s
        if (w <= areaWidth + 1 && h <= areaHeight + 1) return
        val x = originX(s)
        val y = originY(s)
        kept.originX = if (w > areaWidth + 1) (x + tx).coerceIn(areaLeft + areaWidth - w, areaLeft) else x
        kept.originY = if (h > areaHeight + 1) (y + ty).coerceIn(areaHeight - h, 0f) else y
        invalidate()
    }

    private fun zoomBy(x: Float, y: Float, distance: Float) {
        val start = pinch ?: run {
            val s = scale
            // the scale and the distance the zoom began with, and the point of the picture between the fingers
            floatArrayOf(s, distance, (x - originX(s)) / s, (y - originY(s)) / s).also { pinch = it }
        }
        if (start[1] <= 0) return
        val s = max(minScale, min(max(minScale, 8 * dp), start[0] * distance / start[1]))
        kept.userScale = s
        kept.originX = x - start[2] * s
        kept.originY = y - start[3] * s
        invalidate()
    }

    private fun endPinch() {
        pinch = null
        // a pinch back to the whole picture is the "fit" again
        val s = kept.userScale ?: return
        if (abs(s - baseScale) < 0.02f * dp) {
            kept.userScale = null
            kept.originX = null
            kept.originY = null
            invalidate()
        }
    }

    private fun up(event: MotionEvent) {
        removeCallbacks(hold)
        if (most >= 2) {
            // a short tap of two fingers is the right button
            if (most == 2 && !multiMoved && SystemClock.uptimeMillis() - multiAt < 300) click(2, at(firstCentreX, firstCentreY))
            endPinch()
            most = 0
            return
        }
        most = 0
        val t = track ?: return
        track = null
        flushMove()
        val now = SystemClock.uptimeMillis()
        when {
            t.down -> release()
            // the second tap lifted without a move: the second click of a double click, in the same point
            t.armed && !t.moved -> click(0, at(t.startX, t.startY))
            !t.moved && !t.rightClicked && now - t.began < 450 -> {
                click(0, at(t.startX, t.startY))
                tapAt = now
                tapX = t.startX
                tapY = t.startY
            }
        }
        scheduleHidingPointer()
    }

    private fun cancel() {
        removeCallbacks(hold)
        most = 0
        endPinch()
        val t = track ?: return
        track = null
        if (t.down) release()
    }

    private fun beginDrag(t: Track) {
        var p = at(t.startX, t.startY)
        // Windows takes a press near the last click, soon after it, for the second click of a double click, and what follows one is not a
        // drag: the press is moved four pixels aside, where it is a press of its own
        val last = clickSpot
        if (last != null && SystemClock.uptimeMillis() - clickAt < 1000 && abs(p.x - last.x) <= 4 && abs(p.y - last.y) <= 4) {
            p = Spot(p.x, p.y + if (p.y + 5 < kept.height) 4 else -4)
        }
        movePointer(p)
        flushMove()
        clickAt = SystemClock.uptimeMillis()
        clickSpot = p
        button(0, true, p)
        t.down = true
    }

    private fun release() {
        flushMove()
        button(0, false, Spot(kept.pointerX, kept.pointerY))
    }

    // with the keyboard up the picture goes under it: a pointer at an edge moves the picture

    private var edgeAt = 0L
    private val edge: Choreographer.FrameCallback = object : Choreographer.FrameCallback {
        override fun doFrame(nanos: Long) {
            if (bottomInset <= 0 || !isAttachedToWindow) return
            // a frame of another length than 1/60 s
            val k = if (edgeAt == 0L) 1f else ((nanos - edgeAt) / 16_666_667f).coerceIn(0.5f, 3f)
            edgeAt = nanos
            edgeTick(k)
            Choreographer.getInstance().postFrameCallback(this)
        }
    }

    private fun edgeTick(k: Float) {
        // the touchpad keeps its pointer, so one left at an edge goes on scrolling; the direct touch scrolls while the finger is down
        if (kept.width <= 0 || pinch != null || (touch != RemoteTouch.PAD && track == null) || SystemClock.uptimeMillis() - openedAt < 700) return
        val s = scale
        val fx = originX(s)
        val fy = originY(s)
        val atX = fx + kept.pointerX * s
        val atY = fy + kept.pointerY * s
        // a pointer under the keyboard is brought to the edge of what is seen
        val px = atX.coerceIn(areaLeft, areaLeft + areaWidth)
        val py = atY.coerceIn(0f, areaHeight)
        val vx = EdgeScroll.speed((px - areaLeft) / dp, areaWidth / dp) * dp * k
        val vy = EdgeScroll.speed(py / dp, areaHeight / dp) * dp * k
        val outside = abs(px - atX) > 0.5f || abs(py - atY) > 0.5f
        if (vx == 0f && vy == 0f && !outside) return
        val w = kept.width * s
        val h = kept.height * s
        val x = if (w > areaWidth) (fx - vx).coerceIn(areaLeft + areaWidth - w, areaLeft) else fx
        val y = if (h > areaHeight) (fy - vy).coerceIn(areaHeight - h, 0f) else fy
        if (x == fx && y == fy && !outside) return
        kept.originX = x
        kept.originY = y
        // the picture moved under a pointer that stands still on the screen: the computer is told where its pointer is now
        movePointer(
            Spot(
                ((px - x) / s).roundToInt().toFloat().coerceIn(0f, max(0, kept.width - 1).toFloat()),
                ((py - y) / s).roundToInt().toFloat().coerceIn(0f, max(0, kept.height - 1).toFloat()),
            ),
        )
    }

    override fun onDetachedFromWindow() {
        Choreographer.getInstance().removeFrameCallback(edge)
        removeCallbacks(hold)
        cancel()
        super.onDetachedFromWindow()
    }

    // the keyboard

    private val input get() = context.getSystemService(InputMethodManager::class.java)

    init {
        isFocusable = true
        isFocusableInTouchMode = true
        isHapticFeedbackEnabled = true
    }

    fun keyboard(show: Boolean) {
        if (show) {
            requestFocus()
            post { input.showSoftInput(this, 0) }
        } else {
            input.hideSoftInputFromWindow(windowToken, 0)
        }
    }

    override fun onCheckIsTextEditor() = true

    override fun onCreateInputConnection(attributes: EditorInfo): InputConnection {
        // what is typed goes to another computer as it is: no correction and no suggestions
        attributes.inputType = InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_VISIBLE_PASSWORD or InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS
        attributes.imeOptions = EditorInfo.IME_ACTION_DONE or EditorInfo.IME_FLAG_NO_EXTRACT_UI or EditorInfo.IME_FLAG_NO_FULLSCREEN or
            EditorInfo.IME_FLAG_NO_PERSONALIZED_LEARNING
        return Typing(this, session)
    }

    override fun onKeyDown(keyCode: Int, event: KeyEvent): Boolean = hardwareKey(session, event) || super.onKeyDown(keyCode, event)

    /** The text of a keyboard of the system. A word that is still being put together is typed as it grows. */
    private class Typing(view: View, private val session: RemoteSession) : BaseInputConnection(view, false) {
        private var composing = ""

        private fun replace(next: String) {
            val same = composing.commonPrefixWith(next).length
            repeat(composing.length - same) { session.press(ScanCodes.BACKSPACE) }
            if (next.length > same) session.typeText(next.substring(same))
        }

        override fun setComposingText(text: CharSequence, newCursorPosition: Int): Boolean {
            replace(text.toString())
            composing = text.toString()
            return true
        }

        override fun commitText(text: CharSequence, newCursorPosition: Int): Boolean {
            replace(text.toString())
            composing = ""
            return true
        }

        override fun finishComposingText(): Boolean {
            composing = ""
            return true
        }

        override fun setComposingRegion(start: Int, end: Int) = true

        override fun deleteSurroundingText(beforeLength: Int, afterLength: Int): Boolean {
            composing = ""
            repeat(beforeLength.coerceIn(0, 100)) { session.press(ScanCodes.BACKSPACE) }
            repeat(afterLength.coerceIn(0, 100)) { session.press(ScanCodes.DELETE) }
            return true
        }

        override fun performEditorAction(editorAction: Int): Boolean {
            composing = ""
            session.press(ScanCodes.ENTER)
            return true
        }

        override fun sendKeyEvent(event: KeyEvent): Boolean {
            if (event.action == KeyEvent.ACTION_DOWN) {
                composing = ""
                hardwareKey(session, event)
            }
            return true
        }
    }
}

private val NAMED = mapOf(
    KeyEvent.KEYCODE_DEL to ScanCodes.BACKSPACE, KeyEvent.KEYCODE_FORWARD_DEL to ScanCodes.DELETE, KeyEvent.KEYCODE_ENTER to ScanCodes.ENTER,
    KeyEvent.KEYCODE_NUMPAD_ENTER to ScanCodes.ENTER, KeyEvent.KEYCODE_TAB to ScanCodes.TAB, KeyEvent.KEYCODE_ESCAPE to ScanCodes.ESC,
    KeyEvent.KEYCODE_DPAD_UP to ScanCodes.UP, KeyEvent.KEYCODE_DPAD_DOWN to ScanCodes.DOWN, KeyEvent.KEYCODE_DPAD_LEFT to ScanCodes.LEFT,
    KeyEvent.KEYCODE_DPAD_RIGHT to ScanCodes.RIGHT, KeyEvent.KEYCODE_MOVE_HOME to ScanCodes.HOME, KeyEvent.KEYCODE_MOVE_END to ScanCodes.END,
    KeyEvent.KEYCODE_PAGE_UP to ScanCodes.PAGE_UP, KeyEvent.KEYCODE_PAGE_DOWN to ScanCodes.PAGE_DOWN, KeyEvent.KEYCODE_INSERT to ScanCodes.INSERT,
)

/** A key of a keyboard attached to the phone, or one a keyboard of the system sends as a key. False: not one for the computer ("back"). */
private fun hardwareKey(session: RemoteSession, event: KeyEvent): Boolean {
    val code = event.keyCode
    val named = NAMED[code] ?: if (code in KeyEvent.KEYCODE_F1..KeyEvent.KEYCODE_F12) ScanCodes.function(code - KeyEvent.KEYCODE_F1 + 1) else null
    val held = buildSet {
        if (event.isCtrlPressed) add(PcModifier.CTRL)
        if (event.isAltPressed) add(PcModifier.ALT)
        if (event.isMetaPressed) add(PcModifier.WIN)
    }
    if (named != null) {
        session.keys(named, if (event.isShiftPressed) held + PcModifier.SHIFT else held)
        return true
    }
    if (held.isNotEmpty()) {
        val letter = event.getUnicodeChar(0)
        val stroke = if (letter in 1..0xffff) ScanCodes.of(letter.toChar()) else null
        if (stroke != null) {
            session.keys(stroke, if (event.isShiftPressed) held + PcModifier.SHIFT else held)
            return true
        }
        return false
    }
    val typed = event.unicodeChar
    if (typed == 0 || Character.isISOControl(typed)) return false
    session.typeText(String(Character.toChars(typed)))
    return true
}

/** A key of the extra keyboard as a key of Windows (ios/App/RemoteKeyBar.swift). */
fun remoteKey(session: RemoteSession, id: String) {
    fun letter(c: Char, with: PcModifier, label: String) {
        ScanCodes.of(c)?.let { session.shortcut(it, setOf(with), label) }
    }
    val plain = mapOf(
        "esc" to ScanCodes.ESC, "tab" to ScanCodes.TAB, "enter" to ScanCodes.ENTER, "bksp" to ScanCodes.BACKSPACE, "left" to ScanCodes.LEFT,
        "right" to ScanCodes.RIGHT, "up" to ScanCodes.UP, "down" to ScanCodes.DOWN, "home" to ScanCodes.HOME, "end" to ScanCodes.END,
        "pgup" to ScanCodes.PAGE_UP, "pgdn" to ScanCodes.PAGE_DOWN, "ins" to ScanCodes.INSERT, "del" to ScanCodes.DELETE,
    )[id]
    when {
        plain != null -> session.press(plain)
        id == "ctrl" -> session.toggle(PcModifier.CTRL)
        id == "alt" -> session.toggle(PcModifier.ALT)
        id == "shift" -> session.toggle(PcModifier.SHIFT)
        id == "win" -> session.toggle(PcModifier.WIN)
        id == "stab" -> session.shortcut(ScanCodes.TAB, setOf(PcModifier.SHIFT), "Shift+Tab")
        id == "copy" -> letter('c', PcModifier.CTRL, "Ctrl+C")
        id == "paste" -> letter('v', PcModifier.CTRL, "Ctrl+V")
        id == "ab" -> letter('b', PcModifier.ALT, "Alt+B")
        id == "af" -> letter('f', PcModifier.ALT, "Alt+F")
        id.length == 2 && id[0] == 'c' && id[1] in "adeklorwxbczu" -> letter(id[1], PcModifier.CTRL, "Ctrl+" + id[1].uppercase())
        id.length > 1 && id[0] == 'f' && id.drop(1).toIntOrNull() != null -> ScanCodes.function(id.drop(1).toInt())?.let { session.press(it) }
        else -> session.typeText(id)
    }
}
