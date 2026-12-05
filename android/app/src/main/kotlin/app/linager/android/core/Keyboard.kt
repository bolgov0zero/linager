package app.linager.android.core

import kotlinx.serialization.Serializable

// The extra keyboard (ios/Sources/LinagerKit/Keyboard.swift): the bar over the system keyboard holds three blocks of four keys and two buttons
// that stand still, the rest of the keys are in the full set. The blocks a person made and the three on the bar belong to the account and live on
// the server (`GET/PUT api/keyboard`), so every phone of the person shows the same. A change there is a change here.

/** A block of four keys. */
@Serializable
data class KeyboardBlock(val id: String, val name: String = "", val keys: List<String> = emptyList())

/** What the server keeps: the blocks the person made and the ids of the three blocks of the bar (none: the three of the application). */
@Serializable
data class KeyboardDoc(val blocks: List<KeyboardBlock> = emptyList(), val slots: List<String> = emptyList())

/** How a key looks. */
sealed interface KeyFace {
    data class Word(val text: String) : KeyFace
    data class Mono(val text: String) : KeyFace
    data class Glyph(val icon: String) : KeyFace
}

/** A group of keys in the full set; the strings are `kbd.cat.<id>`. */
data class KeyCategory(val id: String, val keys: List<String>)

object KeyboardCatalog {
    val symbols = listOf("~", "|", "/", "-", "\\", "`", "[", "]", "{", "}", "<", ">", "&", "*", "=", "+", "%", "$", "#", "@", "!", "^", "_", ":", ";", "\"", "'", "(", ")", "?", ",", ".")
    val functionKeys = (1..12).map { "f$it" }

    /** The keys that hold until the next key. */
    val sticky = setOf("ctrl", "alt", "shift")

    /** Keys that go on repeating while they are held. */
    val repeating = setOf("left", "right", "up", "down", "bksp", "del")

    val categories = listOf(
        KeyCategory("control", listOf("esc", "tab", "ctrl", "alt", "shift", "win", "stab")),
        KeyCategory("arrows", listOf("left", "down", "up", "right")),
        KeyCategory("input", listOf("enter", "bksp", "copy", "paste")),
        KeyCategory("navigation", listOf("home", "end", "pgup", "pgdn", "ins", "del")),
        KeyCategory("combos", listOf("cc", "cd", "cz", "cl", "ca", "ce", "cu", "cr", "cw", "ck", "cb", "cx", "co", "ab", "af")),
        KeyCategory("symbols", symbols),
        KeyCategory("function", functionKeys),
    )

    private val combos = setOf("cc", "cd", "cz", "cl", "ca", "ce", "cu", "cr", "cw", "ck", "cb", "cx", "co")

    /** A key this build does not know (a newer application made the block) has no face. */
    fun face(key: String): KeyFace? = when (key) {
        "esc", "tab", "ctrl", "alt", "win", "home", "end", "pgup", "pgdn", "ins", "del" -> KeyFace.Word(key)
        "shift" -> KeyFace.Word("⇧")
        "stab" -> KeyFace.Word("⇧⇥")
        "left", "down", "up", "right", "enter", "copy", "paste" -> KeyFace.Glyph(key)
        "bksp" -> KeyFace.Glyph("backspace")
        "ab" -> KeyFace.Word("M-b")
        "af" -> KeyFace.Word("M-f")
        in combos -> KeyFace.Word("^" + key.drop(1).uppercase())
        in symbols -> KeyFace.Mono(key)
        in functionKeys -> KeyFace.Word(key.uppercase())
        else -> null
    }

    /** The blocks of the application; they are named in the language of the person (`kbd.preset.<id>`). */
    val presets = listOf(
        KeyboardBlock("ctl", "Control", listOf("esc", "tab", "ctrl", "alt")),
        KeyboardBlock("arr", "Arrows", listOf("left", "down", "up", "right")),
        KeyboardBlock("inp", "Input and clipboard", listOf("enter", "bksp", "copy", "paste")),
        KeyboardBlock("nav", "Navigation", listOf("home", "end", "pgup", "pgdn")),
        KeyboardBlock("con", "Console", listOf("cc", "cd", "cz", "cl")),
        KeyboardBlock("edt", "Editing", listOf("paste", "ca", "ce", "del")),
        KeyboardBlock("wrd", "Words and search", listOf("ab", "af", "cw", "cr")),
        KeyboardBlock("tmx", "tmux and nano", listOf("cb", "cx", "co", "ck")),
        KeyboardBlock("sht", "Shift and Tab", listOf("shift", "ctrl", "tab", "stab")),
        KeyboardBlock("win", "Windows", listOf("win", "ctrl", "alt", "del")),
        KeyboardBlock("pth", "Paths", listOf("~", "/", "-", "|")),
        KeyboardBlock("brk", "Brackets", listOf("[", "]", "{", "}")),
        KeyboardBlock("prn", "Marks", listOf("(", ")", "?", ".")),
        KeyboardBlock("ops", "Operators", listOf("&", "*", "<", ">")),
        KeyboardBlock("f14", "F1 – F4", listOf("f1", "f2", "f3", "f4")),
        KeyboardBlock("f58", "F5 – F8", listOf("f5", "f6", "f7", "f8")),
        KeyboardBlock("f9c", "F9 – F12", listOf("f9", "f10", "f11", "f12")),
    )

    const val BAR_SLOTS = 3
    val defaultSlots = listOf("ctl", "arr", "nav")

    fun isPreset(id: String) = presets.any { it.id == id }

    // the limits (the server checks the same)
    const val KEYS_IN_BLOCK = 4
    const val MAX_BLOCKS = 40
    const val MAX_NAME_LENGTH = 24

    /** An id for a new block of the person: it differs from every id in use and from the ids of the presets. */
    fun newId(doc: KeyboardDoc, random: () -> Long = { kotlin.random.Random.nextLong(0, 1L shl 32) }): String {
        var id: String
        do id = "u" + random().toString(36) while (doc.blocks.any { it.id == id } || isPreset(id))
        return id
    }
}

/** Puts a block on a place of the bar; a block that stood on another place changes places with the one it replaces. */
fun KeyboardDoc.assign(id: String, slot: Int): KeyboardDoc {
    if (slot !in 0 until KeyboardCatalog.BAR_SLOTS) return this
    val next = bar().slots.toMutableList()
    val other = next.indexOf(id)
    if (other >= 0 && other != slot) next[other] = next[slot]
    next[slot] = id
    return copy(slots = next)
}

/** Adds a block, or changes the one with the same id. */
fun KeyboardDoc.upsert(block: KeyboardBlock): KeyboardDoc {
    val clean = block.copy(name = block.name.trim())
    return copy(blocks = if (blocks.any { it.id == clean.id }) blocks.map { if (it.id == clean.id) clean else it } else blocks + clean)
}

/** Deletes a block of the person. If it stood on the bar, the first preset that is not on it takes its place. */
fun KeyboardDoc.remove(id: String): KeyboardDoc {
    val before = bar().slots
    val next = copy(blocks = blocks.filter { it.id != id })
    if (id !in before) return next
    val slots = before.toMutableList()
    for (i in slots.indices) {
        if (slots[i] == id) slots[i] = KeyboardCatalog.presets.map { it.id }.firstOrNull { it !in slots } ?: KeyboardCatalog.defaultSlots[i]
    }
    return next.copy(slots = slots)
}

/** The set of the application: no blocks of the person, the default three on the bar. */
val STANDARD_KEYBOARD = KeyboardDoc(emptyList(), KeyboardCatalog.defaultSlots)

/** The three blocks of the bar and their ids. */
data class KeyboardBar(val blocks: List<KeyboardBlock>, val slots: List<String>)

/** A slot naming a block that is gone, or that an older document does not have, takes the first default that is not in use. */
fun KeyboardDoc.bar(): KeyboardBar {
    val all = (KeyboardCatalog.presets + blocks).associateBy { it.id }
    val chosen = mutableListOf<String>()
    for (i in 0 until KeyboardCatalog.BAR_SLOTS) {
        val want = slots.getOrNull(i) ?: KeyboardCatalog.defaultSlots[i]
        chosen += if (want in all && want !in chosen) want
        else (KeyboardCatalog.defaultSlots + KeyboardCatalog.presets.map { it.id }).first { it in all && it !in chosen }
    }
    return KeyboardBar(chosen.map { all.getValue(it) }, chosen)
}
