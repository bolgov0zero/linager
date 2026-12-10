package app.linager.android

import app.linager.android.core.Successor
import java.io.ByteArrayInputStream
import java.io.File
import java.security.cert.CertificateFactory
import java.security.cert.X509Certificate
import java.util.Base64
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

// The certificates of internal/pki/testdata/successor.json are made by the server's own code: the phone must read them
// the same way.
class SuccessorTest {
    private fun cases() = generateSequence(File("").absoluteFile) { it.parentFile }
        .map { File(it, "internal/pki/testdata/successor.json") }
        .first { it.exists() }
        .let { Json.parseToJsonElement(it.readText()).jsonObject }

    private fun certificate(base64: String) = CertificateFactory.getInstance("X.509")
        .generateCertificate(ByteArrayInputStream(Base64.getDecoder().decode(base64))) as X509Certificate

    @Test
    fun anyEarlierCertificateLeadsToTheLast() {
        for ((kind, value) in cases()) {
            val c = value.jsonObject
            val pins = c.getValue("pins").jsonArray.map { it.jsonPrimitive.content }
            val leafs = c.getValue("leafs").jsonArray.map { certificate(it.jsonPrimitive.content) }
            assertEquals(kind, pins.last(), Successor.identity(leafs.last()))
            assertEquals(kind, pins.first(), Successor.identity(leafs.first()))
            for (pin in pins) assertEquals(kind, pins.last(), Successor.accept(leafs.last(), pin))
            assertNull("$kind: back to an older one", Successor.accept(leafs.first(), pins.last()))
            assertNull("$kind: another server", Successor.accept(leafs.last(), c.getValue("other").jsonPrimitive.content))
            assertNull("$kind: a damaged signature", Successor.accept(certificate(c.getValue("forged").jsonPrimitive.content), pins.first()))
        }
    }
}
