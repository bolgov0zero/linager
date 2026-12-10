package app.linager.android.core

import java.io.ByteArrayInputStream
import java.security.Signature
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate

/**
 * A server may replace its certificate without the person pinning it again: the new certificate carries the signature of
 * the one before it. This is the verifying half of `internal/pki/successor.go` of the server; the format is described
 * there. Keep them alike.
 */
object Successor {
    private const val OID = "1.3.6.1.4.1.61183.1.1"
    private const val MAX_STEPS = 64
    private val CONTEXT = "linager-successor-v1\u0000".toByteArray(Charsets.US_ASCII)

    private class Step(val cert: ByteArray, val signature: ByteArray)
    private class History(val identity: ByteArray, val steps: List<Step>)

    /** The fingerprint a certificate is known by: of itself, or, for a replacement, of itself without its history. */
    fun identity(leaf: X509Certificate): String = fingerprintOf(history(leaf)?.identity ?: leaf.encoded)

    /**
     * The fingerprint to pin from now on when the certificate a server shows is the pinned one or the pinned one leads to it
     * through signatures; null otherwise.
     */
    fun accept(leaf: X509Certificate, pinned: String): String? {
        val history = history(leaf) ?: return null
        val identity = fingerprintOf(history.identity)
        if (identity == pinned) return identity
        val from = history.steps.indexOfLast { fingerprintOf(it.cert) == pinned }
        if (from < 0) return null
        for (i in from until history.steps.size) {
            val signer = parse(history.steps[i].cert) ?: return null
            val next = if (i + 1 < history.steps.size) parse(history.steps[i + 1].cert)?.publicKey?.encoded ?: return null else leaf.publicKey.encoded
            if (!verify(signer, CONTEXT + next, history.steps[i].signature)) return null
        }
        return identity
    }

    private fun parse(der: ByteArray): X509Certificate? = runCatching {
        CertificateFactory.getInstance("X.509").generateCertificate(ByteArrayInputStream(der)) as X509Certificate
    }.getOrNull()

    private fun verify(signer: X509Certificate, message: ByteArray, signature: ByteArray): Boolean = runCatching {
        val key = signer.publicKey
        val algorithm = if (key.algorithm.equals("EC", ignoreCase = true)) "SHA256withECDSA" else "Ed25519"
        Signature.getInstance(algorithm).run {
            initVerify(key)
            update(message)
            verify(signature)
        }
    }.getOrDefault(false)

    /** Null: the history of the certificate is damaged. */
    private fun history(leaf: X509Certificate): History? {
        // getExtensionValue gives the value wrapped in an OCTET STRING
        val wrapped = leaf.getExtensionValue(OID) ?: return History(leaf.encoded, emptyList())
        val ext = content(wrapped) ?: return null
        if (ext.isEmpty() || ext[0] != 1.toByte()) return null
        var at = 1
        fun next(): ByteArray? {
            if (at + 2 > ext.size) return null
            val n = (ext[at].toInt() and 0xFF shl 8) or (ext[at + 1].toInt() and 0xFF)
            if (n == 0 || at + 2 + n > ext.size) return null
            return ext.copyOfRange(at + 2, at + 2 + n).also { at += 2 + n }
        }
        val identity = next() ?: return null
        // the identity is the same server key as the certificate the handshake proved
        if (parse(identity)?.publicKey?.encoded?.contentEquals(leaf.publicKey.encoded) != true) return null
        val steps = mutableListOf<Step>()
        while (at < ext.size) {
            if (steps.size >= MAX_STEPS) return null
            val cert = next() ?: return null
            val signature = next() ?: return null
            steps += Step(cert, signature)
        }
        return History(identity, steps)
    }

    /** The content of one DER element. */
    private fun content(der: ByteArray): ByteArray? {
        if (der.size < 2) return null
        var length = der[1].toInt() and 0xFF
        var start = 2
        if (length and 0x80 != 0) {
            val n = length and 0x7F
            if (n == 0 || n > 4 || 2 + n > der.size) return null
            length = 0
            repeat(n) { length = (length shl 8) or (der[2 + it].toInt() and 0xFF) }
            start += n
        }
        return if (length < 0 || start + length > der.size) null else der.copyOfRange(start, start + length)
    }
}
