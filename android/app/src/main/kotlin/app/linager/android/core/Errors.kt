package app.linager.android.core

/** Everything that can go wrong between the phone and the server, in the terms the screens speak (ios/Sources/LinagerKit/Errors.swift). */
sealed class LinagerError : Exception() {
    /** No network, refused, timeout. The detail is shown under the words, to be read out. */
    data class Unreachable(val detail: String) : LinagerError()
    /** The server showed another certificate than the pinned one. */
    data class PinMismatch(val seen: String?) : LinagerError()
    /** The access restriction of the application port refused this address (a plain 403). */
    data object AccessDenied : LinagerError()
    data object InvalidCredentials : LinagerError()
    data object TotpRequired : LinagerError()
    /** The server requires two-step verification and this account has not turned it on. */
    data object TwoFactorSetupRequired : LinagerError()
    data object RateLimited : LinagerError()
    /** There is no session, or it has ended. */
    data object Unauthorized : LinagerError()
    data object NotFound : LinagerError()
    data class Server(val status: Int) : LinagerError()
    data object BadResponse : LinagerError()
    /** Signed in, but an administrator has not approved the device yet. */
    data object ApprovalPending : LinagerError()
    data object DeviceDenied : LinagerError()
    data object DeviceRequired : LinagerError()
    /** The account has no right to the terminal of this server. */
    data object NoPermission : LinagerError()
    /** The agent of the server is offline: there is no shell to open. */
    data object AgentOffline : LinagerError()
    /** The file was changed on the server since it was read (a save would wipe that change). */
    data object FileChanged : LinagerError()
    data object Exists : LinagerError()
    /** The server wants the action confirmed (a dangerous one). */
    data object ConfirmRequired : LinagerError()
    data object TooLarge : LinagerError()
    data object NotText : LinagerError()
    /** Why packing or unpacking failed, as the key of the words. */
    data class Archive(val key: String) : LinagerError()
    /** Applying a draft is risky: the server names the risks and waits for the word of the person. */
    data class Warnings(val messages: List<String>) : LinagerError()

    companion object {
        /** The status and the text of `{"error": "..."}` (or the plain text of the access guard). */
        fun fromStatus(status: Int, message: String): LinagerError = when {
            status == 401 && message == "totp_required" -> TotpRequired
            status == 401 && message == "invalid credentials" -> InvalidCredentials
            status == 401 -> Unauthorized
            status == 403 && message == "approval_pending" -> ApprovalPending
            status == 403 && message == "device_denied" -> DeviceDenied
            status == 403 && message == "device_required" -> DeviceRequired
            status == 403 && message == "2fa_required" -> TwoFactorSetupRequired
            status == 403 && message == "bad csrf token" -> Unauthorized
            status == 403 -> AccessDenied
            status == 404 && message == "not found" -> NotFound
            status == 409 && message == "file changed" -> FileChanged
            status == 409 && message == "already exists" -> Exists
            status == 409 && message == "confirmation required" -> ConfirmRequired
            status == 413 -> TooLarge
            status == 415 -> NotText
            status == 429 -> RateLimited
            else -> Server(status)
        }
    }
}
