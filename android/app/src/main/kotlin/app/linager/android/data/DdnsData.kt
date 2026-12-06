package app.linager.android.data

import android.content.Context
import app.linager.android.core.DdnsSaved
import app.linager.android.core.DdnsStore
import app.linager.android.core.Wire

/** DDNS on the phone: the name, the address and the history in the preferences, the token in the secure store. */
class DdnsData(context: Context, private val secrets: SecureStore) : DdnsStore {
    private val prefs = context.getSharedPreferences("ddns", Context.MODE_PRIVATE)

    override fun load(): DdnsSaved = prefs.getString("state", null)?.let { runCatching { Wire.decodeFromString<DdnsSaved>(it) }.getOrNull() } ?: DdnsSaved()

    override fun save(saved: DdnsSaved) = prefs.edit().putString("state", Wire.encodeToString(saved)).apply()

    override fun token() = secrets.ddnsToken()

    override fun saveToken(token: String) = secrets.saveDdnsToken(token)
}
