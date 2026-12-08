package app.linager.android

import app.linager.android.core.KeyExchange
import app.linager.android.core.serverTls
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class TlsTest {
    /** Without the library the client would fall back to the TLS of the system and lose the post-quantum exchange. */
    @Test fun theConnectionsToTheServerUseConscrypt() {
        assertEquals("Conscrypt", serverTls?.name)
    }

    @Test fun theModeOfAConnectionIsNamed() {
        assertTrue(KeyExchange.isHybrid("X25519MLKEM768"))
        assertFalse(KeyExchange.isHybrid("X25519"))
        assertEquals("P256", KeyExchange.name("CurveP256"))
    }
}
