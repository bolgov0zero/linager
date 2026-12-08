package app.linager.android.core

/**
 * The TLS key exchange the server saw on a connection ("X25519MLKEM768", "X25519"): hybrid post-quantum when ML-KEM is part of it.
 * It is about the encryption of the traffic only, not about how the two sides prove who they are.
 */
object KeyExchange {
    fun isHybrid(kex: String) = "MLKEM" in kex
    fun name(kex: String) = kex.removePrefix("Curve")
}
