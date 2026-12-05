package app.linager.android.core

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/** What the phone keeps of the vault: where the file is, never what is in it. */
interface VaultPlace {
    var file: String?
    var name: String?
    /** Minutes in the background after which the vault locks itself: 0 at once on leaving, -1 never. */
    var autolock: Int
}

enum class VaultState { NO_FILE, LOCKED, UNLOCKING, UNLOCKED }

/**
 * The vault of the keys on this phone (`VaultModel` of ios/App/VaultModel.swift): whether it is open and what is in it. The file is never
 * copied: its place is remembered and it is read again at every opening, so what is changed on the computer is what the phone sees.
 */
class VaultModel(
    private val place: VaultPlace,
    private val read: (String) -> ByteArray,
    /** Another file, or none: the passphrase kept for the old one goes. */
    private val forgetSecret: () -> Unit = {},
    /** Milliseconds of a clock that runs while the phone sleeps. */
    private val now: () -> Long = { System.nanoTime() / 1_000_000 },
    private val work: CoroutineDispatcher = Dispatchers.Default,
) {
    var state by mutableStateOf(if (place.file == null) VaultState.NO_FILE else VaultState.LOCKED)
        private set
    var vault by mutableStateOf<Vault?>(null)
        private set
    var fileName by mutableStateOf(place.name)
        private set
    /** Why the last opening failed: a key of the strings. */
    var problem by mutableStateOf<String?>(null)
        private set
    private var minutes by mutableStateOf(place.autolock)
    var autolock: Int
        get() = minutes
        set(value) {
            minutes = value
            place.autolock = value
        }
    /** The application itself is locked: the keys are not locked apart. */
    var appLockOn by mutableStateOf(false)

    private var leftAt: Long? = null
    private var generation = 0

    fun choose(file: String, name: String) {
        lock()
        forgetSecret()
        place.file = file
        place.name = name
        fileName = name
        problem = null
        state = VaultState.LOCKED
    }

    fun forget() {
        lock()
        forgetSecret()
        place.file = null
        place.name = null
        fileName = null
        problem = null
        state = VaultState.NO_FILE
    }

    /** Opens the file with the passphrase; the answer says whether it was right. */
    suspend fun unlock(passphrase: String): Boolean {
        val file = place.file ?: return false
        if (state == VaultState.UNLOCKING) return false
        val mine = ++generation
        state = VaultState.UNLOCKING
        problem = null
        val result = try {
            // reading and the derivation of the key are the slow part: away from the main thread
            Result.success(withContext(work) { VaultFile.open(read(file), passphrase) })
        } catch (e: CancellationException) {
            if (mine == generation) state = VaultState.LOCKED
            throw e
        } catch (e: Exception) {
            Result.failure(e)
        }
        // it was locked, or another file chosen, while this one was opened
        if (mine != generation) return false
        val opened = result.getOrNull()
        if (opened == null) {
            state = VaultState.LOCKED
            problem = when ((result.exceptionOrNull() as? VaultError)?.problem) {
                VaultProblem.AUTH -> "keys.err.auth"
                VaultProblem.FORMAT -> "keys.err.format"
                VaultProblem.VERSION -> "keys.err.version"
                VaultProblem.LIMIT -> "keys.err.limit"
                null -> "keys.err.read"
            }
            return false
        }
        vault = opened
        state = VaultState.UNLOCKED
        return true
    }

    /** Forgets what was read. */
    fun lock() {
        generation++
        vault = null
        leftAt = null
        if (state == VaultState.UNLOCKED || state == VaultState.UNLOCKING) state = if (fileName == null) VaultState.NO_FILE else VaultState.LOCKED
    }

    /** The application left the screen. */
    fun left() {
        if (appLockOn) return
        if (autolock == 0) lock() else leftAt = now()
    }

    /** It is on the screen again. */
    fun returned() {
        val left = leftAt
        leftAt = null
        if (left != null && !appLockOn && autolock > 0 && now() - left > autolock * 60_000L) lock()
    }
}
