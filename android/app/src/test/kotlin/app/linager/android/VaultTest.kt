package app.linager.android

import app.linager.android.core.*
import java.io.File
import java.text.Normalizer
import javax.crypto.Cipher
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec
import kotlin.coroutines.CoroutineContext
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.int
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import org.junit.Assert.*
import org.junit.Test

/** The vault of the keys against the files and the vectors of the desktop application (the fixtures of the tests of the iPhone one). */
@OptIn(ExperimentalCoroutinesApi::class)
class VaultTest {
    /** The tests run in android/app. */
    private val fixtures = File("../../ios/Tests/LinagerKitTests/Fixtures")

    private fun text(o: JsonObject, name: String) = o[name]!!.jsonPrimitive.content
    private val expected = Json.parseToJsonElement(File(fixtures, "vault-expected.json").readText()).jsonObject
    private val passphrase = text(expected, "passphrase")
    private fun small() = File(fixtures, "sample-small.lvault").readBytes()

    private fun hex(b: ByteArray) = b.joinToString("") { "%02x".format(it) }
    private fun bytes(hex: String) = ByteArray(hex.length / 2) { hex.substring(it * 2, it * 2 + 2).toInt(16).toByte() }

    @Test
    fun blake2bKnownAnswers() {
        assertEquals(
            "ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d17d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923",
            hex(Blake2b.hash("abc".toByteArray(), 64)),
        )
        assertEquals(
            "786a02f742015903c6c6fd852552d272912f4740e15847618a86e217f71f5419d25e1031afee585313896444934eb04b903a685b1448b755d56f701afe9be2ce",
            hex(Blake2b.hash(ByteArray(0), 64)),
        )
    }

    @Test
    fun theVectorsOfTheDesktopImplementation() {
        val vectors = Json.parseToJsonElement(File(fixtures, "argon2-vectors.json").readText()).jsonArray.map { it.jsonObject }
        assertEquals(5, vectors.size)
        // the last of them is the default cost of a vault: 64 MiB, 3 passes
        assertTrue(vectors.any { it["m"]!!.jsonPrimitive.int == 65536 })
        for (v in vectors) {
            val m = v["m"]!!.jsonPrimitive.int
            val tag = Argon2id.hash(text(v, "password").toByteArray(), bytes(text(v, "salt")), v["t"]!!.jsonPrimitive.int, m, v["p"]!!.jsonPrimitive.int)
            assertEquals("m=$m", text(v, "tag"), hex(tag!!))
        }
        val salt = ByteArray(16) { 1 }
        assertNull(Argon2id.hash("x".toByteArray(), salt, 0, 64, 1))
        assertNull(Argon2id.hash("x".toByteArray(), salt, 1, 7, 1))
        assertNull(Argon2id.hash("x".toByteArray(), salt, 1, 64, 0))
        assertNull(Argon2id.hash("x".toByteArray(), byteArrayOf(1, 2, 3), 1, 64, 1))
    }

    private fun problem(run: () -> Unit): VaultProblem = try {
        run()
        throw AssertionError("no error")
    } catch (e: VaultError) {
        e.problem
    }

    @Test
    fun aFileMadeByTheDesktopApplicationIsOpened() {
        val vault = VaultFile.open(small(), passphrase)
        val want = expected["entries"]!!.jsonArray.map { it.jsonObject }
        assertEquals(want.size, vault.entries.size)
        for ((got, w) in vault.entries.zip(want)) {
            assertEquals(text(w, "id"), got.id)
            assertEquals(text(w, "name"), got.name)
            assertEquals(text(w, "type"), got.type)
            assertEquals(text(w, "login"), got.login)
            assertEquals(text(w, "domain"), got.domain)
            assertEquals(text(w, "password"), got.password)
            assertEquals(text(w, "note"), got.note)
            assertEquals(w["groups"]!!.jsonArray.map { text(it.jsonObject, "id") }, got.groups.map { it.id })
            assertEquals(w["servers"]!!.jsonArray.map { text(it.jsonObject, "name") }, got.servers.map { it.name })
        }
        assertEquals("CORP\\admin", vault.entries[0].account)
        assertEquals("root", vault.entries[1].account)
        assertFalse(vault.entries[0].toString().contains(vault.entries[0].password))
        assertEquals(5, VaultFile.open(File(fixtures, "sample-default.lvault").readBytes(), passphrase).entries.size)
        // the file was made with a ligature, the second form is the plain letters
        val plain = text(expected, "normalized")
        assertNotEquals(passphrase, plain)
        assertEquals(5, VaultFile.open(small(), plain).entries.size)
    }

    @Test
    fun aWrongPassphraseAndAChangedByteAreRefused() {
        assertEquals(VaultProblem.AUTH, problem { VaultFile.open(small(), "not the one") })
        assertEquals(VaultProblem.AUTH, problem { VaultFile.open(small(), "") })
        val good = small()
        for (at in listOf(18, 30, 34, 45, 46, 60, good.size - 1)) {
            val bad = good.copyOf().also { it[at] = (it[at].toInt() xor 1).toByte() }
            assertEquals("byte $at", VaultProblem.AUTH, problem { VaultFile.open(bad, passphrase) })
        }
    }

    @Test
    fun notAVaultFileAndWhatAsksTooMuch() {
        val good = small()
        fun changed(at: Int, value: Int) = good.copyOf().also { it[at] = value.toByte() }
        fun number(at: Int, value: Int) = good.copyOf().also { d -> for (k in 0 until 4) d[at + k] = (value ushr (8 * (3 - k))).toByte() }
        assertEquals(VaultProblem.FORMAT, problem { VaultFile.open(ByteArray(0), passphrase) })
        assertEquals(VaultProblem.FORMAT, problem { VaultFile.open(good.copyOf(40), passphrase) })
        assertEquals(VaultProblem.FORMAT, problem { VaultFile.open(changed(0, 0), passphrase) })
        assertEquals(VaultProblem.VERSION, problem { VaultFile.open(changed(4, 2), passphrase) })
        assertEquals(VaultProblem.VERSION, problem { VaultFile.open(changed(5, 2), passphrase) })
        assertEquals(VaultProblem.LIMIT, problem { VaultFile.open(ByteArray(VaultFile.MAX_FILE + 1), passphrase) })
        for ((at, value) in listOf(6 to 262_145, 6 to 8191, 10 to 0, 10 to 11, 14 to 0, 14 to 5)) {
            assertEquals("$at=$value", VaultProblem.FORMAT, problem { VaultFile.open(number(at, value), passphrase) })
        }
    }

    /** A vault made here: a test must be able to make a content that only a valid file carries. */
    private fun made(json: String, pass: String = "a test passphrase"): ByteArray {
        val salt = ByteArray(16) { 3 }
        val nonce = ByteArray(12) { 5 }
        var head = byteArrayOf(0x4c, 0x47, 0x52, 0x4b, 1, 1)
        for (v in intArrayOf(8192, 1, 1)) head += byteArrayOf((v ushr 24).toByte(), (v ushr 16).toByte(), (v ushr 8).toByte(), v.toByte())
        head += salt + nonce
        val key = Argon2id.hash(Normalizer.normalize(pass, Normalizer.Form.NFKC).toByteArray(), salt, 1, 8192, 1)!!
        val cipher = Cipher.getInstance("AES/GCM/NoPadding").apply {
            init(Cipher.ENCRYPT_MODE, SecretKeySpec(key, "AES"), GCMParameterSpec(128, nonce))
            updateAAD(head)
        }
        return head + cipher.doFinal(json.toByteArray())
    }

    private fun open(json: String) = VaultFile.open(made(json), "a test passphrase").entries

    @Test
    fun theContentIsCheckedAsTheDesktopChecksIt() {
        assertEquals(1, open("""{"v":1,"entries":[{"id":"1","name":"n","type":"uac","login":"l"}]}""").size)
        assertEquals(0, open("""{"v":1,"entries":[]}""").size)
        fun refused(json: String) = problem { open(json) }
        assertEquals(VaultProblem.VERSION, refused("""{"v":2,"entries":[]}"""))
        assertEquals(VaultProblem.VERSION, refused("""{"entries":[]}"""))
        assertEquals(VaultProblem.VERSION, refused("""{"v":"1","entries":[]}"""))
        assertEquals(VaultProblem.FORMAT, refused("""{"v":1}"""))
        assertEquals(VaultProblem.FORMAT, refused("not json"))
        assertEquals(VaultProblem.FORMAT, refused("""{"v":1,"entries":[{"id":"1","name":"n","type":"ssh","login":"l"}]}"""))
        assertEquals(VaultProblem.FORMAT, refused("""{"v":1,"entries":[{"id":"","name":"n","type":"rdp","login":"l"}]}"""))
        assertEquals(VaultProblem.FORMAT, refused("""{"v":1,"entries":[{"id":"1","name":"n","type":"rdp"}]}"""))
        assertEquals(VaultProblem.FORMAT, refused("""{"v":1,"entries":[{"id":"1","name":5,"type":"rdp","login":"l"}]}"""))
        assertEquals(VaultProblem.FORMAT, refused("""{"v":1,"entries":[{"id":"1","name":"n","type":"rdp","login":"l","domain":null}]}"""))
        assertEquals(VaultProblem.FORMAT, refused("""{"v":1,"entries":[{"id":"1","name":"${"a".repeat(81)}","type":"rdp","login":"l"}]}"""))
        assertEquals(VaultProblem.FORMAT, refused("""{"v":1,"entries":[{"id":"1","name":"n","type":"rdp","login":"l","servers":[{"id":"s"},{"id":"s"}]}]}"""))
        val many = (0..500).joinToString(",") { """{"id":"$it","name":"n","type":"rdp","login":"l"}""" }
        assertEquals(VaultProblem.LIMIT, refused("""{"v":1,"entries":[$many]}"""))
        // the counts are of UTF-16 units: eighty letters pass, an emoji is two units
        assertEquals(1, open("""{"v":1,"entries":[{"id":"1","name":"${"я".repeat(80)}","type":"rdp","login":"l"}]}""").size)
        assertEquals(VaultProblem.FORMAT, refused("""{"v":1,"entries":[{"id":"1","name":"${"😀".repeat(41)}","type":"rdp","login":"l"}]}"""))
    }

    @Test
    fun whereAKeyIsUsed() {
        val entries = open(
            """{"v":1,"entries":[{"id":"a","name":"A","type":"any","uses":["rdp","uac"],"login":"l"},{"id":"b","name":"B","type":"any","uses":["web","rdp"],"login":"l"},
            {"id":"c","name":"C","type":"any","login":"l"},{"id":"d","name":"D","type":"any","web":true,"uses":["rdp","uac"],"login":"l"},
            {"id":"e","name":"E","type":"rdp","uses":["rdp","uac"],"login":"l"},{"id":"f","name":"F","type":"any","uses":["rdp"],"login":"l"}]}""",
        )
        assertEquals(listOf(listOf("rdp", "uac"), listOf("rdp", "web"), null, null, null, null), entries.map { it.uses })
        val none = VaultKnown(emptySet(), emptySet())
        assertEquals(listOf("a", "b", "c", "e", "f"), VaultKeys.sections(entries, "x", emptyList(), none, "rdp").all.map { it.id })
        assertEquals(listOf("a", "c", "f"), VaultKeys.sections(entries, "x", emptyList(), none, "uac").all.map { it.id })
        assertEquals(listOf("b", "c", "d", "e", "f"), VaultKeys.sectionsForResource(1, "x", entries, emptyList(), none).all.map { it.id })
        assertEquals(listOf("web"), entries[3].usesList)
        assertTrue(entries[2].matches("any") && entries[2].matches("web"))
        assertFalse(entries[3].matches("any"))
    }

    private fun key(id: String, type: String, groups: List<String> = emptyList(), servers: List<String> = emptyList(), name: String = id) =
        VaultEntry(id, name, type, "l", password = "p", groups = groups.map { VaultRef(it, "g") }, servers = servers.map { VaultRef(it, "s") })

    @Test
    fun theKeysOfAComputer() {
        val known = VaultKnown(setOf("srv-a", "srv-b"), setOf("2", "3"))
        val entries = listOf(
            key("other", "uac", servers = listOf("srv-b")), key("all", "uac"), key("folder", "uac", groups = listOf("3")), key("here", "uac", servers = listOf("srv-a")),
            key("rdp", "rdp"), key("any", "any"), key("lost", "uac", servers = listOf("gone")), key("parent", "uac", groups = listOf("2")),
        )
        val s = VaultKeys.sections(entries, "srv-a", listOf(3, 2), known, "uac")
        assertEquals(listOf("here"), s.here.map { it.id })
        assertEquals(listOf("folder", "parent"), s.group.map { it.id })
        assertEquals(listOf("all", "any", "lost"), s.all.map { it.id })
        assertEquals(listOf("other"), s.other.map { it.id })
        assertEquals(listOf("here", "folder", "parent", "all", "any", "lost"), s.fitting.map { it.id })
        assertEquals(listOf("alpha", "Key 2", "Key 10"), listOf(key("1", "uac", name = "Key 10"), key("2", "uac", name = "Key 2"), key("3", "uac", name = "alpha")).sortedWith(VaultKeys.byName).map { it.name })
        val folders = listOf(Folder(1, "a"), Folder(2, "b", 1), Folder(3, "c", 2))
        assertEquals(listOf(3L, 2L, 1L), VaultKeys.chain(3, folders))
        assertEquals(emptyList<Long>(), VaultKeys.chain(99, folders))
        assertEquals(listOf(1L), VaultKeys.chain(1, listOf(Folder(1, "loop", 1))))

        val office = VaultEntry("1", "Office", "uac", "admin", "CORP", "pw")
        assertEquals(listOf(SignInTyping("CORP\\admin", "tab", "Office"), SignInTyping("pw", "enter", "Office")), office.typing(SignInAction.SIGN_IN))
        // what is typed passes the check of the Assistant
        for (step in office.typing(SignInAction.SIGN_IN)) assertNotNull(AssistCommand.typing(step.text, step.after, step.label))
    }

    private class Place : VaultPlace {
        override var file: String? = null
        override var name: String? = null
        override var autolock = 5
    }

    @Test
    fun theVaultOnThePhone() = runTest {
        val place = Place()
        var clock = 0L
        var forgotten = 0
        var bytes = small()
        val model = VaultModel(place, { bytes }, forgetSecret = { forgotten++ }, now = { clock }, work = StandardTestDispatcher(testScheduler))
        assertEquals(VaultState.NO_FILE, model.state)
        assertFalse(model.unlock(passphrase))
        model.choose("content://keys", "keys.lvault")
        assertEquals(VaultState.LOCKED, model.state)
        assertEquals(1, forgotten)

        assertFalse(model.unlock("wrong"))
        assertEquals("keys.err.auth", model.problem)
        assertTrue(model.unlock(passphrase))
        assertEquals(VaultState.UNLOCKED, model.state)
        assertEquals(5, model.vault!!.entries.size)
        assertNull(model.problem)

        // five minutes in the background lock it, less do not
        model.left()
        clock += 4 * 60_000
        model.returned()
        assertEquals(VaultState.UNLOCKED, model.state)
        model.left()
        clock += 5 * 60_000 + 1
        model.returned()
        assertEquals(VaultState.LOCKED, model.state)
        assertNull(model.vault)

        model.autolock = 0
        assertEquals(0, place.autolock)
        model.unlock(passphrase)
        model.left()
        assertEquals(VaultState.LOCKED, model.state)
        // a locked application keeps the person out already: the keys are not locked apart
        model.appLockOn = true
        model.unlock(passphrase)
        model.left()
        assertEquals(VaultState.UNLOCKED, model.state)

        // the file is read again at every opening
        model.lock()
        bytes = byteArrayOf(1, 2, 3)
        assertFalse(model.unlock(passphrase))
        assertEquals("keys.err.format", model.problem)
        model.forget()
        assertEquals(VaultState.NO_FILE, model.state)
        assertNull(place.file)
        assertEquals(2, forgotten)

        val gone = VaultModel(Place().apply { file = "x"; name = "x" }, { throw java.io.IOException("gone") }, work = StandardTestDispatcher(testScheduler))
        assertFalse(gone.unlock(passphrase))
        assertEquals("keys.err.read", gone.problem)
    }

    @Test
    fun whatIsLockedWhileItOpensStaysLocked() = runTest {
        // the work of opening is held back, so that the vault can be locked while it waits
        val held = mutableListOf<Runnable>()
        val slow = object : CoroutineDispatcher() {
            override fun dispatch(context: CoroutineContext, block: Runnable) {
                held.add(block)
            }
        }
        val model = VaultModel(Place().apply { file = "x"; name = "x" }, { small() }, work = slow)
        var answer: Boolean? = null
        launch { answer = model.unlock(passphrase) }
        runCurrent()
        assertEquals(VaultState.UNLOCKING, model.state)
        model.lock()
        held.removeAt(0).run()
        runCurrent()
        assertEquals(false, answer)
        assertEquals(VaultState.LOCKED, model.state)
        assertNull(model.vault)
    }

    @Test
    fun theScriptOfTheFormTakesAnyPassword() {
        val script = WebLogin.fill("CORP\\admin", "a'\"</script>\u2028\n", true)
        // the values are literals of the script: nothing of them ends one
        assertTrue(script.endsWith("""("CORP\\admin","a'\"</script>\u2028\n",true)"""))
        assertTrue(WebLogin.fill(null, "x", false).endsWith("""(null,"x",false)"""))
    }
}

