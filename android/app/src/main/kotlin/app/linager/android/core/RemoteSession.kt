package app.linager.android.core

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/** Where the picture of the computer is put together. `apply` is called off the main thread. */
interface RemotePicture {
    fun resize(width: Int, height: Int)
    fun apply(tiles: List<AssistTile>)
    /** A frame of the video stream; false when it cannot be shown (a key frame is then asked for). */
    fun applyVideo(frame: AssistVideo): Boolean = false
    /** The connection is over: the decoder of the video is let go. */
    fun endVideo() {}
    /** A rectangle of the remote desktop: RGBA, rows packed. */
    fun applyRgba(x: Int, y: Int, w: Int, h: Int, rgba: ByteArray) {}
}

sealed interface RemoteState {
    data object Connecting : RemoteState
    data object Open : RemoteState
    /** The computer is waking its screen. */
    data object Waking : RemoteState
    data class Closed(val reason: String) : RemoteState
    /** The session is already open in another Assistant. */
    data object Busy : RemoteState
    data class Failed(val error: LinagerError) : RemoteState
}

private const val QUIET_PER_MINUTE = 12
private const val SILENCE = 9_000L

/**
 * One session of the Assistant (`RemoteModel` of ios/App/RemoteModel.swift): the state, what is sent, and when it connects again by itself
 * (after a sign-in on the computer, or while the way to it comes back).
 */
class RemoteSession(
    private val scope: CoroutineScope,
    private val api: LinagerApi,
    val serverId: String,
    private val session: String,
    private val picture: RemotePicture,
    /** The words of a key of the strings of the application. */
    private val words: (String) -> String,
    private val copy: (String) -> Unit,
    private val now: () -> Long = { System.nanoTime() / 1_000_000 },
    private val decode: CoroutineDispatcher = Dispatchers.Default,
    /** The remote desktop: the same screen, another connection. Null: the Assistant. */
    private val desktop: (suspend ((RdpEvent) -> Unit) -> RdpConnection)? = null,
    /** Opens the sound output when the person turns the sound of the computer on; null: this build has none. */
    private val soundOut: (() -> SoundSink?)? = null,
) {
    val isRdp get() = desktop != null
    private var rdp: RdpConnection? = null
    var state by mutableStateOf<RemoteState>(RemoteState.Connecting)
        private set
    var hello by mutableStateOf<AssistHello?>(null)
        private set
    /** The shape of the pointer of the computer; null is the ordinary arrow of the phone. */
    var cursor by mutableStateOf<AssistCursor?>(null)
        private set
    var stats by mutableStateOf(AssistStats())
        private set
    var settings by mutableStateOf<AssistSettings?>(null)
        private set
    var notice by mutableStateOf<String?>(null)
        private set
    var modifiers by mutableStateOf(emptySet<PcModifier>())
        private set
    var hasPicture by mutableStateOf(false)
    /** The sound of the computer is on. It is off at every connection and until the button is pressed. */
    var soundOn by mutableStateOf(false)
        private set
    /** Who has blocked the keyboard and the mouse of the computer itself (the name, empty when it is not given); null when they are free. */
    var lockedBy by mutableStateOf<String?>(null)
        private set
    private var sink: SoundSink? = null
        private set
    /** Connecting again by itself: the picture stays and nothing is asked. */
    var reconnecting by mutableStateOf(false)
        private set
    /** A computer of Quick Support asks the person at it. */
    var asking by mutableStateOf(false)
        private set
    /** Goes up with every change of the picture. */
    var frames by mutableStateOf(0)
        private set
    var onPicture: () -> Unit = {}

    val isOver get() = state is RemoteState.Closed || state is RemoteState.Failed || state == RemoteState.Busy

    private sealed interface Out {
        class Frame(val bytes: ByteArray) : Out
        class Clipboard(val bytes: ByteArray) : Out
    }

    /** The mark of this screen: a computer of Quick Support lets the same one back without a question. */
    private val resume = java.util.UUID.randomUUID().toString()
    private var connection: AssistConnection? = null
    private var output: Channel<Out>? = null
    private val jobs = mutableListOf<Job>()
    private var noticeJob: Job? = null
    private var started = false
    private var closed = false
    private var awaitingClip = false
    private var paused = false
    private var signInSeen: Long? = null
    private var typedAt: Long? = null
    private val quiet = ArrayDeque<Long>()
    private var lostAt: Long? = null

    fun start() {
        if (started) return
        started = true
        if (desktop != null) {
            connectDesktop()
            return
        }
        connect(false)
        scope.launch {
            settings = try {
                api.assistantSettings(serverId)
            } catch (e: LinagerError) {
                null
            }
        }
    }

    private fun connect(silently: Boolean) {
        if (!silently) {
            state = RemoteState.Connecting
            hasPicture = false
        }
        jobs += scope.launch {
            val events = Channel<AssistEvent>(Channel.UNLIMITED)
            val opened = try {
                api.openAssistant(serverId, session, resume) { events.trySend(it) }
            } catch (e: LinagerError) {
                connectFailed(e, silently)
                return@launch
            }
            if (closed) {
                opened.close()
                return@launch
            }
            opened(opened)
            for (event in events) {
                if (connection !== opened) break
                handle(event)
            }
        }
    }

    private fun connectDesktop() {
        val open = desktop ?: return
        state = RemoteState.Connecting
        hasPicture = false
        jobs += scope.launch {
            val events = Channel<RdpEvent>(Channel.UNLIMITED)
            val opened = try {
                open { events.trySend(it) }
            } catch (e: LinagerError) {
                state = RemoteState.Failed(e)
                return@launch
            }
            if (closed) {
                opened.close()
                return@launch
            }
            rdp = opened
            var next: RdpEvent? = events.receive()
            while (next != null && rdp === opened) {
                val event = next
                next = null
                when (event) {
                    is RdpEvent.Connected -> {
                        hello = AssistHello(event.width, event.height)
                        withContext(decode) { picture.resize(event.width, event.height) }
                        state = RemoteState.Open
                        changed()
                    }
                    is RdpEvent.Frame -> {
                        // the rectangles that have gathered are put in together and drawn once
                        val frames = mutableListOf(event)
                        while (frames.size < 200) {
                            val more = events.tryReceive().getOrNull() ?: break
                            if (more is RdpEvent.Frame) frames.add(more) else {
                                next = more
                                break
                            }
                        }
                        withContext(decode) { frames.forEach { picture.applyRgba(it.x, it.y, it.w, it.h, it.rgba) } }
                        hasPicture = true
                        changed()
                    }
                    is RdpEvent.Closed -> {
                        rdp = null
                        state = RemoteState.Closed(if (event.limit) words("rdp.limit") else event.reason.ifEmpty { words("remote.ended") })
                        return@launch
                    }
                    is RdpEvent.Ended -> {}
                }
                if (next == null) next = events.receive()
            }
        }
    }

    private fun mayComeBack() = lostAt?.let { now() - it < 10_000 } ?: false

    private fun connectFailed(e: LinagerError, silently: Boolean) {
        val gone = e is LinagerError.Unreachable
        when {
            silently && gone && lostAt != null -> {
                if (mayComeBack()) scheduleQuietReconnect()
                else {
                    lostAt = null
                    reconnecting = false
                    state = RemoteState.Closed(words("remote.lost"))
                }
            }
            silently && (gone || e == LinagerError.AgentOffline) && quietAllowed() -> scheduleQuietReconnect()
            else -> {
                reconnecting = false
                state = RemoteState.Failed(e)
            }
        }
    }

    private fun signInIsRecent(): Boolean {
        val last = listOfNotNull(signInSeen, typedAt).maxOrNull() ?: return false
        return now() - last < 30_000
    }

    private fun quietAllowed(): Boolean {
        quiet.removeAll { now() - it > 60_000 }
        return quiet.size < QUIET_PER_MINUTE
    }

    private fun scheduleQuietReconnect() {
        quiet.add(now())
        reconnecting = true
        jobs += scope.launch {
            delay(2000)
            connect(true)
        }
    }

    private fun opened(opened: AssistConnection) {
        connection = opened
        reconnecting = false
        val out = Channel<Out>(Channel.UNLIMITED)
        output = out
        jobs += scope.launch {
            for (o in out) {
                when (o) {
                    is Out.Frame -> opened.send(o.bytes)
                    is Out.Clipboard -> {
                        opened.send(o.bytes)
                        delay(150) // the computer has the text before Ctrl+V comes
                    }
                }
            }
        }
        jobs += scope.launch {
            while (isActive) {
                delay(1000)
                if (opened.beats && opened.silentMillis > SILENCE && connection === opened) {
                    opened.close()
                    // ahead of this watcher, which ending the connection cancels
                    scope.launch { ended(AssistEvent.Closed(""), opened) }
                }
            }
        }
        if (paused) opened.send(AssistCommand.pause(true))
    }

    private suspend fun handle(event: AssistEvent) {
        when (event) {
            is AssistEvent.Hello -> {
                if (event.hello.noInput && hello?.noInput != true) show(words("remote.noInput"))
                hello = event.hello
                withContext(decode) { picture.resize(event.hello.w, event.hello.h) }
                lostAt = null
                if (state == RemoteState.Connecting) state = RemoteState.Open
                changed()
            }
            is AssistEvent.Video -> {
                if (withContext(decode) { picture.applyVideo(event.frame) }) {
                    hasPicture = true
                    changed()
                } else {
                    connection?.send(AssistCommand.ack(0, key = true))
                }
            }
            is AssistEvent.Cursor -> {
                cursor = event.shape.takeIf { it.drawable }
                changed()
            }
            // the events come one after another: the picture before this mark is drawn
            is AssistEvent.Mark -> connection?.send(AssistCommand.ack(event.seq))
            is AssistEvent.Tiles -> {
                withContext(decode) { picture.apply(event.tiles) }
                hasPicture = true
                changed()
            }
            is AssistEvent.Stats -> {
                stats = event.stats
                if (event.stats.isSignInDesktop) signInSeen = now()
            }
            is AssistEvent.Waking -> state = if (event.on) RemoteState.Waking else RemoteState.Open
            is AssistEvent.Consent -> asking = event.waiting
            is AssistEvent.Peers -> lockedBy = event.lockedBy
            is AssistEvent.Audio -> if (soundOn) {
                if (event.block.isEmpty()) {
                    stopSound() // the computer has no sound to take: the button goes back to off
                    show(words("remote.sound.none"))
                } else {
                    AssistAudio.unpack(event.block)?.let { sink?.play(it.samples, it.rate) }
                }
            }
            is AssistEvent.Clip -> if (awaitingClip) {
                awaitingClip = false
                copy(event.text)
                show(words("remote.clip.got"))
            }
            is AssistEvent.Typed -> show(words(if (event.ok) "remote.type.ok" else if (event.reason == "desktop") "remote.type.desktop" else "remote.type.failed"))
            is AssistEvent.End, is AssistEvent.Closed -> ended(event, connection ?: return)
        }
    }

    private fun changed() {
        frames++
        onPicture()
    }

    private fun ended(event: AssistEvent, which: AssistConnection) {
        if (connection !== which) return
        val beats = which.beats && which.silentMillis < 12_000
        endConnection()
        asking = false
        if (event is AssistEvent.End) {
            when {
                event.reason in QS_END_REASONS -> {
                    reconnecting = false
                    state = RemoteState.Closed(words("qs.end.${event.reason}"))
                }
                (event.reconnect || signInIsRecent()) && quietAllowed() -> scheduleQuietReconnect()
                else -> {
                    reconnecting = false
                    state = RemoteState.Closed(event.reason.ifEmpty { words("remote.ended") })
                }
            }
        } else if (event is AssistEvent.Closed) {
            if (!event.busy && beats && lostAt == null) lostAt = now()
            if (!event.busy && (mayComeBack() || signInIsRecent()) && quietAllowed()) scheduleQuietReconnect()
            else {
                reconnecting = false
                state = if (event.busy) RemoteState.Busy else RemoteState.Closed(event.reason.ifEmpty { words("remote.lost") })
            }
        }
    }

    private fun endConnection() {
        stopSound() // the next connection is a new helper on the computer: its sound is off until it is asked for again
        lockedBy = null
        output?.close()
        output = null
        connection = null
        picture.endVideo()
        cursor = null
        // the one that runs now finishes its turn and finds nothing left
        jobs.forEach { it.cancel() }
        jobs.clear()
    }

    fun reconnect() {
        if (state !is RemoteState.Closed) return
        quiet.clear()
        lostAt = null
        if (desktop != null) connectDesktop() else connect(false)
    }

    /** Leaves: the Assistant on the computer stops with the connection. */
    fun close() {
        closed = true
        noticeJob?.cancel()
        connection?.close()
        rdp?.close()
        rdp = null
        endConnection()
    }

    // what goes to the computer

    private fun frame(bytes: ByteArray) {
        output?.trySend(Out.Frame(bytes))
    }

    fun send(input: AssistInput) {
        if (desktop != null) rdp?.input(input) else frame(input.frame())
    }

    private fun play(steps: List<AssistTyping.Step>) {
        for (step in steps) {
            when (step) {
                is AssistTyping.Step.Input -> send(step.input)
                is AssistTyping.Step.Clipboard -> AssistCommand.clipSet(step.text)?.let { output?.trySend(Out.Clipboard(it)) }
            }
        }
    }

    /** A key with what is held; the held keys are let go. */
    fun press(key: KeyStroke) {
        keys(key, modifiers)
        modifiers = emptySet()
    }

    fun typeText(text: String) {
        if (desktop != null) RdpTyping.steps(text, modifiers).forEach(::send) else play(AssistTyping.plan(text, modifiers))
        modifiers = emptySet()
    }

    /** A key of a keyboard of its own, with what that keyboard holds. */
    fun keys(key: KeyStroke, with: Set<PcModifier>) {
        if (desktop != null) RdpTyping.press(key, with).forEach(::send) else play(AssistTyping.press(key, with))
    }

    fun toggle(modifier: PcModifier) {
        modifiers = if (modifier in modifiers) modifiers - modifier else modifiers + modifier
    }

    /** A combination of its own, whatever is held; its name is shown. */
    fun shortcut(key: KeyStroke, with: Set<PcModifier> = emptySet(), label: String) {
        keys(key, with)
        show(label)
    }

    fun ctrlAltDel() {
        if (desktop != null) {
            // Windows keeps Ctrl+Alt+Del for itself: the way of the remote desktop is Ctrl+Alt+End
            shortcut(ScanCodes.END, setOf(PcModifier.CTRL, PcModifier.ALT), "Ctrl+Alt+End")
            return
        }
        send(AssistInput.CtrlAltDel)
        show("Ctrl+Alt+Del")
    }

    /** A session that is not looked at gets no pictures. */
    fun setPaused(on: Boolean) {
        paused = on
        connection?.send(AssistCommand.pause(on))
    }

    fun sendClipboard(text: String?) {
        if (text.isNullOrEmpty()) {
            show(words("remote.clip.empty"))
            return
        }
        val bytes = AssistCommand.clipSet(text)
        val to = connection
        if (bytes != null && to != null) to.send(bytes)
        show(words(if (bytes != null && to != null) "remote.clip.sent" else "remote.clip.big"))
    }

    fun fetchClipboard() {
        awaitingClip = true
        connection?.send(AssistCommand.clipGet())
    }

    /** Turns the sound of the computer on or off (off at every connection). Only the Assistant of a Windows computer has one. */
    fun toggleSound() {
        val to = connection ?: return
        if (hello?.audio != true) return
        if (soundOn) {
            stopSound()
            to.send(AssistCommand.audio(false))
            return
        }
        val out = soundOut?.invoke()
        if (out == null) {
            show(words("remote.sound.noOutput"))
            return
        }
        sink = out
        soundOn = true
        to.send(AssistCommand.audio(true))
    }

    private fun stopSound() {
        sink?.stop()
        sink = null
        soundOn = false
    }

    /** Blocks or frees the keyboard and the mouse of the computer itself; the state comes back with the message about the people in the session. */
    fun setLock(on: Boolean) {
        if (hello?.lock != true) return
        connection?.send(AssistCommand.lock(on))
    }

    fun selectMonitor(index: Int) {
        connection?.send(AssistCommand.monitor(index))
    }

    /** Text for the sign-in screen of the computer, with Tab or Enter after it. */
    fun typeOnSignIn(text: String, after: String): Boolean {
        if (!stats.isSignInDesktop) return false
        val bytes = AssistCommand.typing(text, after, "Android") ?: run {
            show(words("remote.type.failed"))
            return false
        }
        typedAt = now()
        connection?.send(bytes)
        return true
    }

    /**
     * Signs in with a key: what the key says to type, one thing after another, on the sign-in or UAC screen. Nothing is shown of the text.
     * False when the screen is not one a text can be typed on.
     */
    fun signIn(steps: List<SignInTyping>): Boolean {
        val to = connection
        if (!stats.isSignInDesktop || to == null || steps.isEmpty()) return false
        typedAt = now()
        jobs += scope.launch {
            for ((i, step) in steps.withIndex()) {
                if (i > 0) delay(250) // the screen takes the focus to the next field
                val bytes = AssistCommand.typing(step.text, step.after, step.label)
                if (bytes == null) {
                    show(words("remote.type.failed"))
                    return@launch
                }
                to.send(bytes)
                typedAt = now()
            }
        }
        return true
    }

    fun show(text: String) {
        notice = text
        noticeJob?.cancel()
        noticeJob = scope.launch {
            delay(1700)
            notice = null
        }
    }
}
