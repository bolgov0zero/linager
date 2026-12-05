package app.linager.android.core

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue

/**
 * The connections of the application: the one on the screen and the minimized ones (ios/App/Connections/Connections.swift). There is one for a
 * `key` (a server): what is minimized comes back instead of a second one. They live apart from the screens.
 */
class ConnectionShelf<T : Any>(private val keyOf: (T) -> String, private val end: (T) -> Unit) {
    var active by mutableStateOf<T?>(null)
        private set
    /** In the order they were put away, the newest last. */
    var minimized by mutableStateOf(emptyList<T>())
        private set

    val all: List<T> get() = listOfNotNull(active) + minimized

    /** Brings back the minimized connection of this key, or opens a new one; nothing while another is on the screen. */
    fun open(key: String, create: () -> T) {
        if (active != null) return
        val found = minimized.lastOrNull { keyOf(it) == key }
        if (found != null) restore(found) else active = create()
    }

    fun restore(item: T) {
        if (active != null || item !in minimized) return
        minimized = minimized - item
        active = item
    }

    /** The screen goes away and the connection stays. */
    fun minimize() {
        val item = active ?: return
        active = null
        minimized = minimized + item
    }

    /** Ends a connection, on the screen or minimized. */
    fun close(item: T) {
        if (active === item) active = null else if (item in minimized) minimized = minimized - item else return
        end(item)
    }

    fun closeAll() {
        val every = all
        active = null
        minimized = emptyList()
        every.forEach(end)
    }
}
