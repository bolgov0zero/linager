package app.linager.android.data

import android.content.Context
import android.content.Intent
import android.hardware.biometrics.BiometricManager
import android.net.Uri
import android.os.Build
import android.provider.OpenableColumns
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyPermanentlyInvalidatedException
import android.security.keystore.KeyProperties
import android.util.Base64
import app.linager.android.core.VaultFile
import app.linager.android.core.VaultPlace
import java.io.ByteArrayOutputStream
import java.security.GeneralSecurityException
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

private fun prefs(context: Context) = context.getSharedPreferences("vault", Context.MODE_PRIVATE)

/** Where the file of the keys is: the address the picker of the system gave, with the right to read it later. */
class VaultPrefs(context: Context) : VaultPlace {
    private val store = prefs(context)
    override var file: String?
        get() = store.getString("file", null)
        set(value) = store.edit().putString("file", value).apply()
    override var name: String?
        get() = store.getString("name", null)
        set(value) = store.edit().putString("name", value).apply()
    override var autolock: Int
        get() = store.getInt("autolock", 5)
        set(value) = store.edit().putInt("autolock", value).apply()
}

object VaultFiles {
    /** Keeps the right to read the chosen file after the application is closed; says the name of the file. */
    fun keep(context: Context, uri: Uri): String {
        // a provider that gives no lasting right: the file is read while the application lives, and is chosen again after
        runCatching { context.contentResolver.takePersistableUriPermission(uri, Intent.FLAG_GRANT_READ_URI_PERMISSION) }
        val name = runCatching {
            context.contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { if (it.moveToFirst()) it.getString(0) else null }
        }.getOrNull()
        return name ?: uri.lastPathSegment ?: "lvault"
    }

    /** The bytes of the file, no more than a file of keys can be (a longer one is refused by its length). */
    fun read(context: Context, address: String): ByteArray {
        val input = context.contentResolver.openInputStream(Uri.parse(address)) ?: throw java.io.IOException("no file")
        input.use {
            val out = ByteArrayOutputStream()
            val chunk = ByteArray(64 * 1024)
            while (out.size() <= VaultFile.MAX_FILE) {
                val n = it.read(chunk)
                if (n < 0) break
                out.write(chunk, 0, n)
            }
            return out.toByteArray()
        }
    }
}

/**
 * The passphrase behind the biometrics of the phone: encrypted with a key of the Android Keystore that works only right after the person has
 * shown a finger (or a face of the strong class), and that is gone when a new one is added. It is optional and off until it is asked for.
 */
class VaultSecret(private val context: Context) {
    private val store = prefs(context)

    /** Android 11 and later, with strong biometrics set up: only those can be tied to a cipher. */
    val available: Boolean
        get() = Build.VERSION.SDK_INT >= 30 &&
            context.getSystemService(BiometricManager::class.java).canAuthenticate(BiometricManager.Authenticators.BIOMETRIC_STRONG) == BiometricManager.BIOMETRIC_SUCCESS

    val exists: Boolean get() = store.contains("secret")

    private fun keys() = KeyStore.getInstance(STORE).apply { load(null) }

    fun remove() {
        store.edit().remove("secret").remove("iv").apply()
        runCatching { keys().deleteEntry(ALIAS) }
    }

    /** A cipher to keep a passphrase with, under a new key; it works after the biometrics. Null: the phone cannot. */
    fun cipherToKeep(): Cipher? {
        if (Build.VERSION.SDK_INT < 30) return null
        remove()
        return try {
            val spec = KeyGenParameterSpec.Builder(ALIAS, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).setKeySize(256)
                .setUserAuthenticationRequired(true).setUserAuthenticationParameters(0, KeyProperties.AUTH_BIOMETRIC_STRONG)
                .setInvalidatedByBiometricEnrollment(true).build()
            val key = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, STORE).apply { init(spec) }.generateKey()
            Cipher.getInstance(TRANSFORM).apply { init(Cipher.ENCRYPT_MODE, key) }
        } catch (e: GeneralSecurityException) {
            null
        } catch (e: java.security.ProviderException) {
            null
        }
    }

    fun keep(cipher: Cipher, passphrase: String): Boolean = try {
        val sealed = cipher.doFinal(passphrase.toByteArray())
        store.edit().putString("secret", Base64.encodeToString(sealed, Base64.NO_WRAP)).putString("iv", Base64.encodeToString(cipher.iv, Base64.NO_WRAP)).apply()
        true
    } catch (e: GeneralSecurityException) {
        false
    }

    /** A cipher to read the kept passphrase with. Null: there is none, or the biometrics of the phone changed since (then it is forgotten). */
    fun cipherToRead(): Cipher? {
        val iv = store.getString("iv", null) ?: return null
        return try {
            val key = keys().getKey(ALIAS, null) as? SecretKey ?: throw KeyPermanentlyInvalidatedException()
            Cipher.getInstance(TRANSFORM).apply { init(Cipher.DECRYPT_MODE, key, GCMParameterSpec(128, Base64.decode(iv, Base64.NO_WRAP))) }
        } catch (e: GeneralSecurityException) {
            remove()
            null
        }
    }

    fun read(cipher: Cipher): String? = try {
        store.getString("secret", null)?.let { cipher.doFinal(Base64.decode(it, Base64.NO_WRAP)).toString(Charsets.UTF_8) }
    } catch (e: GeneralSecurityException) {
        null
    }

    private companion object {
        const val STORE = "AndroidKeyStore"
        const val ALIAS = "linager.vault"
        const val TRANSFORM = "AES/GCM/NoPadding"
    }
}
