package app.linager.android.core

import kotlinx.serialization.Serializable

/**
 * The folder a file sent to a terminal goes into: the working folder of what runs in the terminal now (`ok` false with a reason when the
 * terminal is closed or its folder is gone). The computer finds it itself and writes as the account the shell runs as.
 */
@Serializable
data class TermDropDir(val ok: Boolean, val reason: String? = null, val path: String? = null, val user: String? = null) {
    /** The folder is there and a file can go into it. */
    val usable get() = ok && !path.isNullOrEmpty()
}

object TermDrop {
    /** The mark a terminal is opened with. The server takes letters, digits, "_" and "-", 16 to 64 of them. */
    fun newMark(): String = java.util.UUID.randomUUID().toString().replace("-", "")
}
