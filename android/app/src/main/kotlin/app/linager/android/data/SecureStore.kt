package app.linager.android.data

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import app.linager.android.core.DeviceIdentity
import app.linager.android.core.Endpoint
import app.linager.android.core.KeyboardDoc
import app.linager.android.core.Profile
import app.linager.android.core.ProfileStore
import app.linager.android.core.Wire
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

private const val KEY_ALIAS = "linager.store"
private const val PROFILE = "profile"
private const val DDNS_TOKEN = "ddns:token"

/**
 * The pin, the session and the tokens of the device in the preferences of the application, encrypted (AES-GCM) with a key that the Android
 * Keystore holds and never gives out. Backups and moves to another phone are off for the application; a copy would not open there anyway.
 */
class SecureStore(context: Context) : ProfileStore {
    private val prefs = context.getSharedPreferences("secure", Context.MODE_PRIVATE)

    private fun key(): SecretKey {
        val keystore = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (keystore.getKey(KEY_ALIAS, null) as? SecretKey)?.let { return it }
        val generator = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        generator.init(
            KeyGenParameterSpec.Builder(KEY_ALIAS, KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM).setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).setKeySize(256).build(),
        )
        return generator.generateKey()
    }

    private fun put(name: String, value: String) {
        val cipher = Cipher.getInstance("AES/GCM/NoPadding").apply { init(Cipher.ENCRYPT_MODE, key()) }
        // the name is bound to the value: one entry cannot be put in the place of another
        cipher.updateAAD(name.toByteArray())
        val sealed = cipher.iv + cipher.doFinal(value.toByteArray())
        prefs.edit().putString(name, Base64.encodeToString(sealed, Base64.NO_WRAP)).apply()
    }

    /** Null also for what cannot be opened any more (the key is gone): the person connects again. */
    private fun get(name: String): String? = runCatching {
        val sealed = Base64.decode(prefs.getString(name, null) ?: return null, Base64.NO_WRAP)
        val cipher = Cipher.getInstance("AES/GCM/NoPadding")
        cipher.init(Cipher.DECRYPT_MODE, key(), GCMParameterSpec(128, sealed, 0, 12))
        cipher.updateAAD(name.toByteArray())
        String(cipher.doFinal(sealed, 12, sealed.size - 12))
    }.getOrNull()

    override fun load(): Profile? = get(PROFILE)?.let { runCatching { Wire.decodeFromString<Profile>(it) }.getOrNull() }

    override fun save(profile: Profile) = put(PROFILE, Wire.encodeToString(profile))

    override fun clear() = prefs.edit().remove(PROFILE).apply()

    override fun deviceToken(endpoint: Endpoint): String {
        val name = "device:" + endpoint.display
        get(name)?.takeIf { it.length >= 32 }?.let { return it }
        return DeviceIdentity.makeToken().also { put(name, it) }
    }

    override fun forgetDeviceToken(endpoint: Endpoint) = prefs.edit().remove("device:" + endpoint.display).apply()

    /** The token of DuckDNS (Settings, DDNS): empty when there is none. */
    fun ddnsToken(): String = get(DDNS_TOKEN).orEmpty()

    fun saveDdnsToken(token: String) {
        if (token.isEmpty()) prefs.edit().remove(DDNS_TOKEN).apply() else put(DDNS_TOKEN, token)
    }

    // no secret is in it: the names of keys
    private val plain = context.getSharedPreferences("keyboard", Context.MODE_PRIVATE)

    override fun loadKeyboard(account: String): KeyboardDoc? =
        plain.getString(account, null)?.let { runCatching { Wire.decodeFromString<KeyboardDoc>(it) }.getOrNull() }

    override fun saveKeyboard(account: String, doc: KeyboardDoc) = plain.edit().putString(account, Wire.encodeToString(doc)).apply()
}
