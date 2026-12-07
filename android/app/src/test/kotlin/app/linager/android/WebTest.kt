package app.linager.android

import app.linager.android.core.*
import java.io.File
import java.io.IOException
import java.io.InputStream
import java.io.OutputStream
import java.net.InetAddress
import java.net.ServerSocket
import java.net.Socket
import java.nio.file.Files
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate
import java.util.concurrent.LinkedBlockingQueue
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger
import org.junit.AfterClass
import org.junit.Assert.*
import org.junit.BeforeClass
import org.junit.Test

/** The web resources: the address, the head of a request, the sign-in, the intermediary on the phone and the judgement of a certificate. */
class WebTest {
    companion object {
        private lateinit var server: Process
        private lateinit var dir: File
        private var port = 0
        private lateinit var certificate: X509Certificate

        /** The stand-in server of the tests is a resource with https and a certificate it signed itself. */
        private val fixtures = File("../../ios/Tests/LinagerKitTests/Fixtures")

        @BeforeClass
        @JvmStatic
        fun start() {
            dir = Files.createTempDirectory("linager-web").toFile()
            val key = File(dir, "key.pem")
            val cert = File(dir, "cert.pem")
            val made = ProcessBuilder(
                "openssl", "req", "-x509", "-newkey", "ec", "-pkeyopt", "ec_paramgen_curve:prime256v1", "-pkeyopt", "ec_param_enc:named_curve", "-nodes", "-days", "1",
                "-subj", "/CN=resource.lan/O=Home", "-addext", "subjectAltName=DNS:resource.lan,DNS:*.lab.resource.lan,IP:127.0.0.1", "-keyout", key.path, "-out", cert.path,
            ).redirectErrorStream(true).start()
            made.inputStream.readBytes()
            assertEquals("openssl", 0, made.waitFor())
            server = ProcessBuilder(
                "python3", File(fixtures, "fake_server.py").path, cert.path, key.path, File(fixtures, "dashboard.json").path, File(fixtures, "groups.json").path,
            ).redirectError(File(dir, "server.log")).start()
            port = server.inputStream.bufferedReader().readLine().toInt()
            certificate = cert.inputStream().use { CertificateFactory.getInstance("X.509").generateCertificate(it) } as X509Certificate
        }

        @AfterClass
        @JvmStatic
        fun stop() {
            server.destroy()
            dir.deleteRecursively()
        }
    }

    @Test
    fun theAddressOfAResource() {
        assertEquals(WebTarget("http", "10.0.0.5", 80, "/"), WebTarget.of("10.0.0.5"))
        assertEquals(WebTarget("http", "router.lan", 8080, "/a%20b?x=1"), WebTarget.of("router.lan:8080/a b?x=1"))
        assertEquals(WebTarget("https", "pve.lan", 8006, "/"), WebTarget.of(" HTTPS://PVE.lan:8006 "))
        assertEquals("pve.lan:8006", WebTarget.of("https://pve.lan:8006")!!.hostHeader)
        assertEquals("pve.lan", WebTarget.of("https://pve.lan:443")!!.hostHeader)
        assertEquals("[fd00::1]:8080", WebTarget.of("http://[fd00::1]:8080")!!.hostHeader)
        assertNull(WebTarget.of("ftp://x"))
        assertNull(WebTarget.of(""))
    }

    private fun head(text: String) = text.replace("\n", "\r\n").toByteArray()

    @Test
    fun theHeadOfARequestIsRewrittenAndChecked() {
        val target = WebTarget.of("http://router.lan:8080")!!
        val request = head("GET /x HTTP/1.1\nhost: r1.localhost:4444\nCookie: sid=a; linager_web_key=secret; b=c\nConnection: keep-alive\nKeep-Alive: 5\nAccept: */*\n\n")
        assertEquals(request.size, WebHead.end(request))
        assertEquals(-1, WebHead.end(request, request.size - 1))
        val out = WebHead.rewrite(request, target, "secret")
        assertTrue(out.allowed)
        assertFalse(out.upgrade)
        assertEquals("GET /x HTTP/1.1\r\nHost: router.lan:8080\r\nCookie: sid=a; b=c\r\nAccept: */*\r\nConnection: close\r\n\r\n", String(out.data))

        // without the key, or with another one, nothing is carried
        assertFalse(WebHead.rewrite(head("GET / HTTP/1.1\nHost: x\n\n"), target, "secret").allowed)
        assertFalse(WebHead.rewrite(head("GET / HTTP/1.1\nCookie: linager_web_key=other\n\n"), target, "secret").allowed)
        // a cookie that was only ours leaves no empty line, and a request without a host gets one
        val alone = String(WebHead.rewrite(head("GET / HTTP/1.1\nCookie: linager_web_key=secret\n\n"), target, "secret").data)
        assertEquals("GET / HTTP/1.1\r\nHost: router.lan:8080\r\nConnection: close\r\n\r\n", alone)

        val upgrade = WebHead.rewrite(head("GET /ws HTTP/1.1\nHost: x\nUpgrade: websocket\nConnection: Upgrade\nCookie: linager_web_key=secret\n\n"), target, "secret")
        assertTrue(upgrade.upgrade)
        assertTrue(String(upgrade.data).contains("Connection: Upgrade\r\n"))
        assertFalse(String(upgrade.data).contains("Connection: close"))
    }

    @Test
    fun theStepsOfTheScale() {
        assertEquals(1.1, WebZoom.next(1.0, true), 0.0)
        assertEquals(0.9, WebZoom.next(1.0, false), 0.0)
        assertEquals(3.0, WebZoom.next(3.0, true), 0.0)
        assertEquals(0.5, WebZoom.next(0.5, false), 0.0)
        // a value kept as a smaller number steps the same way
        assertEquals(0.75, WebZoom.next(0.67f.toDouble(), true), 0.0)
    }

    @Test
    fun theQuestionOfTheSignIn() {
        var shown: WebPrompt? = null
        val auth = WebAuth { shown = it }
        val got = mutableListOf<String>()
        fun answer(name: String): (Pair<String, String>?) -> Unit = { got.add("$name=${it?.first ?: "-"}") }

        // two requests of one realm: one question, one answer for both
        auth.handle("router", answer("a"))
        auth.handle("router", answer("b"))
        val first = shown!!
        assertEquals("router" to false, first.realm to first.wrong)
        auth.submit(first.id, "admin", "x")
        assertEquals(listOf("a=admin", "b=admin"), got)
        assertNull(shown)

        // asked again at once: what was typed did not fit
        got.clear()
        auth.handle("router", answer("c"))
        assertTrue(shown!!.wrong)
        auth.submit(shown!!.id, "admin", "y")
        // another page of the same resource is answered from memory
        auth.navigationStarted()
        auth.handle("router", answer("d"))
        assertNull(shown)
        assertEquals(listOf("c=admin", "d=admin"), got)

        // a closed question is not asked again until another page is asked for
        got.clear()
        auth.handle("other", answer("e"))
        auth.cancel(shown!!.id)
        auth.handle("other", answer("f"))
        assertNull(shown)
        auth.navigationStarted()
        auth.handle("other", answer("g"))
        assertNotNull(shown)
        auth.reset()
        assertNull(shown)
        assertEquals(listOf("e=-", "f=-", "g=-"), got)
    }

    @Test
    fun whatACertificateSays() {
        assertEquals("pve, one", CertInfo.nameOf("CN=pve\\, one,O=Home"))
        assertEquals("Home", CertInfo.nameOf("OU=x,O=Home"))
        assertEquals("x", CertInfo.nameOf("OU=x"))
        val info = CertInfo.of(certificate)
        assertEquals("resource.lan", info.subject)
        assertTrue(info.selfSigned)
        assertEquals(fingerprintOf(certificate.encoded), info.pin)

        assertTrue(nameMatches(certificate, "resource.lan"))
        assertTrue(nameMatches(certificate, "Resource.LAN."))
        assertTrue(nameMatches(certificate, "a.lab.resource.lan"))
        assertTrue(nameMatches(certificate, "127.0.0.1"))
        // a wildcard stands for one label only
        assertFalse(nameMatches(certificate, "a.b.lab.resource.lan"))
        assertFalse(nameMatches(certificate, "lab.resource.lan"))
        assertFalse(nameMatches(certificate, "other.lan"))
        assertFalse(nameMatches(certificate, "127.0.0.2"))
    }

    // the intermediary

    private class SocketStream(private val socket: Socket) : ByteStream {
        override val input: InputStream get() = socket.getInputStream()
        override val output: OutputStream get() = socket.getOutputStream()
        override fun close() = socket.close()
    }

    /** A resource with plain http that answers one request of a connection and says what it was sent. */
    private class Resource : AutoCloseable {
        private val listener = ServerSocket(0, 8, InetAddress.getByName("127.0.0.1"))
        val seen = LinkedBlockingQueue<String>()

        init {
            Thread {
                while (true) {
                    val client = try { listener.accept() } catch (e: IOException) { break }
                    Thread {
                        client.use {
                            val buffer = ByteArray(65536)
                            var length = 0
                            while (WebHead.end(buffer, length) < 0) length += it.getInputStream().read(buffer, length, buffer.size - length).also { n -> if (n < 0) return@Thread }
                            seen.add(String(buffer, 0, length))
                            it.getOutputStream().write("HTTP/1.1 200 OK\r\nContent-Length: 5\r\nConnection: close\r\n\r\nhello".toByteArray())
                        }
                    }.start()
                }
            }.apply { isDaemon = true }.start()
        }

        fun open(): ByteStream = SocketStream(Socket("127.0.0.1", listener.localPort))

        override fun close() = listener.close()
    }

    private fun ask(at: Int, headers: String, host: String = "127.0.0.1"): String = Socket(InetAddress.getByName(host), at).use {
        it.soTimeout = 10_000
        it.getOutputStream().write("GET /api/me HTTP/1.1\r\nHost: r1.localhost\r\n$headers\r\n".toByteArray())
        it.getInputStream().readBytes().decodeToString()
    }

    @Test
    fun onlyARequestWithTheKeyIsCarried() {
        Resource().use { resource ->
            val opened = AtomicInteger()
            val target = WebTarget.of("http://router.lan:8080")!!
            val proxy = WebProxy(target, "off", "", "secret", open = { opened.incrementAndGet(); resource.open() })
            val at = proxy.start()
            try {
                assertNull(proxy.check())
                assertTrue(ask(at, "").startsWith("HTTP/1.1 403"))
                assertTrue(ask(at, "Cookie: linager_web_key=wrong\r\n").startsWith("HTTP/1.1 403"))
                assertEquals("nothing is opened for a stranger", 0, opened.get())

                val answer = ask(at, "Cookie: linager_web_key=secret\r\n")
                assertTrue(answer, answer.startsWith("HTTP/1.1 200") && answer.endsWith("hello"))
                assertEquals("GET /api/me HTTP/1.1\r\nHost: router.lan:8080\r\nConnection: close\r\n\r\n", resource.seen.poll(5, TimeUnit.SECONDS))
                // the web view may try the other address of the loopback: it is ours too
                if (runCatching { ServerSocket(0, 1, InetAddress.getByName("::1")).close() }.isSuccess) {
                    assertTrue(ask(at, "Cookie: linager_web_key=secret\r\n", "::1").startsWith("HTTP/1.1 200"))
                }
            } finally {
                proxy.close()
            }
            // On Linux the listening socket goes a moment after close() has returned, when the thread that waits in accept()
            // lets it go: a request made in that moment may still connect. The proxy drops it, so what must hold is that
            // nothing answers and nothing is opened, not that the connection is refused.
            val before = opened.get()
            val after = try { ask(at, "Cookie: linager_web_key=secret\r\n") } catch (e: IOException) { "" }
            assertEquals("a closed proxy answers nothing", "", after)
            assertEquals("a closed proxy opens nothing", before, opened.get())
        }
    }

    @Test
    fun aResourceOutOfReachIsTold() {
        val proxy = WebProxy(WebTarget.of("http://x")!!, "off", "", "k", open = { throw LinagerError.AgentOffline }, explain = { "the agent is away" })
        val at = proxy.start()
        try {
            val answer = ask(at, "Cookie: linager_web_key=k\r\n")
            assertTrue(answer, answer.startsWith("HTTP/1.1 502") && answer.endsWith("the agent is away"))
        } finally {
            proxy.close()
        }
    }

    private fun secure(mode: String, pin: String = "", trust: SystemTrust = DefaultTrust, host: String = "resource.lan") =
        WebProxy(WebTarget.of("https://$host:$port")!!, mode, pin, "k", open = { SocketStream(Socket("127.0.0.1", port)) }, system = trust)

    @Test
    fun theCertificateIsJudgedAsTheResourceSays() {
        val pin = fingerprintOf(certificate.encoded)
        secure("off").use { proxy ->
            val shown = proxy.check()!!
            assertFalse(shown.valid)
            assertEquals("resource.lan", shown.info!!.subject)
            assertEquals(pin, shown.info!!.pin)
        }
        secure("pin", pin).use { assertNotNull(it.check()) }
        secure("pin", "SHA256:other").use { assertThrows(WebTlsError.Changed::class.java) { it.check() } }
        secure("pin", "").use { assertThrows(WebTlsError.Changed::class.java) { it.check() } }
        secure("verify").use { assertThrows(WebTlsError.Untrusted::class.java) { it.check() } }
        // an authority the phone trusts and a name of the certificate
        secure("verify", trust = { chain, _, host -> nameMatches(chain[0], host) }).use { assertTrue(it.check()!!.valid) }
        secure("verify", trust = { chain, _, host -> nameMatches(chain[0], host) }, host = "other.lan").use { assertThrows(WebTlsError.Untrusted::class.java) { it.check() } }
    }

    @Test
    fun httpsGoesUnderTheIntermediary() {
        secure("pin", fingerprintOf(certificate.encoded)).use { proxy ->
            val at = proxy.start()
            // the page speaks plain http to the phone, the resource gets it under TLS
            val answer = ask(at, "Cookie: linager_web_key=k\r\n")
            assertTrue(answer, answer.startsWith("HTTP/1.1 401") && answer.contains("unauthorized"))
        }
        secure("pin", "SHA256:other").use { proxy ->
            val at = proxy.start()
            assertTrue(ask(at, "Cookie: linager_web_key=k\r\n").startsWith("HTTP/1.1 502"))
        }
    }
}
