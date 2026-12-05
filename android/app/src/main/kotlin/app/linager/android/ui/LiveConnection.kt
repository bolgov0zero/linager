package app.linager.android.ui

import app.linager.android.core.ServerCard

/** What can be open and minimized: a terminal, a session of the Assistant or of a remote desktop, a web resource (ios/App/Connections/Connections.swift). */
interface LiveConnection {
    val card: ServerCard
    /** The name beside its button. */
    val title: String get() = card.name
    /** There is one connection of a kind for a server: the next opening brings it back. */
    val key: String
    val icon: String
    /** The key of the strings with the name of the kind. */
    val kind: String
    /** The second line beside its button. */
    val note: String
    /** The connection is over; what was on its screen stays until it is closed. */
    val lost: Boolean
    /** There is something to hold open while the application is in the background. */
    val alive: Boolean
    fun close()
}
