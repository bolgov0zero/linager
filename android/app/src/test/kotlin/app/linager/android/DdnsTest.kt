package app.linager.android

import app.linager.android.core.*
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.IOException

class DdnsTest {
    private class Memory(var saved: DdnsSaved = DdnsSaved(), var secret: String = "") : DdnsStore {
        override fun load() = saved
        override fun save(saved: DdnsSaved) { this.saved = saved }
        override fun token() = secret
        override fun saveToken(token: String) { secret = token }
    }

    @Test
    fun theAnswerOfDuckDns() {
        assertEquals(DdnsReply.Updated("203.0.113.7"), DuckDns.parse("OK\n203.0.113.7\n\nUPDATED"))
        assertEquals(DdnsReply.Updated("2001:db8::1"), DuckDns.parse("OK\n\n2001:db8::1\nNOCHANGE\n"))
        assertEquals(DdnsReply.Updated(""), DuckDns.parse("OK"))
        assertEquals(DdnsReply.Rejected, DuckDns.parse("KO"))
        assertNull(DuckDns.parse("<html>"))
    }

    @Test
    fun theNameIsWhatDuckDnsKnows() {
        assertEquals("linager-pixel", DdnsName.normalize("  Linager-Pixel.DuckDNS.org "))
        assertEquals("linager-pixel", DdnsName.normalize("https://linager-pixel.duckdns.org/"))
        assertEquals("myphone", DdnsName.normalize("my phone"))
        assertTrue(DdnsName.isValid("a1-b2"))
        assertFalse(DdnsName.isValid("-a"))
        assertFalse(DdnsName.isValid("a,b"))
        assertFalse(DdnsName.isValid(""))
    }

    @Test
    fun theAccessConfigWithAndWithoutTheInterval() {
        assertEquals(60, Wire.decodeFromString<AccessConfig>("""{"mode":"white","white":[],"black":[]}""").interval)
        assertEquals(5, Wire.decodeFromString<AccessConfig>("""{"mode":"white","interval":5}""").interval)
        assertTrue(Full.encodeToString(AccessConfig.serializer(), AccessConfig(interval = 30)).contains("\"interval\":30"))
    }

    @Test
    fun backgroundWorkNeedsTheSwitchAndSomethingToHold() {
        assertTrue(holdsInBackground(true, 1, false))
        assertTrue(holdsInBackground(true, 0, true))
        assertFalse(holdsInBackground(true, 0, false))
        assertFalse(holdsInBackground(false, 3, true))
    }

    @Test
    fun theHistoryAndTheThrottle() = runTest {
        var clock = 1_000_000L
        var ip = "198.51.100.1"
        var calls = 0
        val fetch = DdnsFetch { _, _ -> calls++; DdnsReply.Updated(ip) }
        val model = DdnsModel(Memory(secret = "t"), fetch) { clock }
        model.rename("Phone.duckdns.org")
        assertEquals("phone", model.name)
        assertTrue(model.configured)

        model.refresh(DdnsSource.START)
        assertEquals(1, model.history.size)
        assertEquals(DdnsState.OK, model.state)
        // a call that nobody asked for, too soon: nothing is sent
        clock += 5_000
        model.refresh(DdnsSource.NETWORK)
        assertEquals(1, calls)
        // the button never waits, and it always writes a line
        model.refresh(DdnsSource.MANUAL)
        assertEquals(2, calls)
        assertEquals(2, model.history.size)
        // the network: the same address writes nothing, a new one does, and marks it
        clock += 30_000
        model.refresh(DdnsSource.NETWORK)
        assertEquals(2, model.history.size)
        assertEquals(clock, model.last)
        clock += 30_000
        ip = "198.51.100.9"
        model.refresh(DdnsSource.BACKGROUND)
        assertEquals(3, model.history.size)
        assertTrue(model.history.first().changed)
        assertEquals("198.51.100.9", model.ip)
    }

    @Test
    fun aRefusalAndALostNetwork() = runTest {
        var reply: DdnsReply? = DdnsReply.Rejected
        val fetch = DdnsFetch { _, _ -> reply ?: throw IOException("unreachable") }
        var clock = 1_000_000L
        val model = DdnsModel(Memory(secret = "t"), fetch) { clock }
        model.rename("phone")
        model.refresh(DdnsSource.MANUAL)
        assertEquals(DdnsState.ERROR, model.state)
        assertEquals(DdnsFailure.REJECTED, model.failure)
        // a new token is a new try
        model.retoken("u")
        assertEquals(DdnsState.WAITING, model.state)
        reply = DdnsReply.Updated("203.0.113.1")
        model.refresh(DdnsSource.MANUAL)
        assertEquals(DdnsState.OK, model.state)
        // the network goes while the page works: an automatic call does not turn it red, the button says so
        reply = null
        clock += 60_000
        model.refresh(DdnsSource.NETWORK)
        assertEquals(DdnsState.OK, model.state)
        model.refresh(DdnsSource.MANUAL)
        assertEquals(DdnsFailure.OFFLINE, model.failure)
    }
}
