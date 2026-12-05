package app.linager.android.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import app.linager.android.core.*

/**
 * "Keyboard" of the Settings (ios/App/Settings/KeyboardPage.swift): the three blocks of the bar over the keyboard, the blocks of the person and
 * the presets. It is the account's own: every phone of the person shows the same.
 */
@Composable
fun KeyboardPage(state: ShellState) {
    val model = state.model
    val doc = model.keyboard
    val bar = doc.bar()
    // the place of the bar the next block goes to
    var slot by remember { mutableIntStateOf(0) }
    // the block in the editor; an empty id is a new one
    var editing by remember { mutableStateOf<KeyboardBlock?>(null) }
    var resetting by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { model.loadKeyboard() }

    fun change(next: KeyboardDoc, said: String? = null) {
        val base = if (next.slots.isEmpty()) next.copy(slots = bar.slots) else next
        model.saveKeyboard(base) { if (said != null) state.say(said) }
    }

    Column(Modifier.fillMaxWidth()) {
        Txt(L("kbd.hint"), 13.5f, theme.mute, Modifier.padding(start = 20.dp, end = 20.dp, top = 10.dp))
        Row(Modifier.padding(start = 20.dp, end = 20.dp, top = 22.dp, bottom = 6.dp), verticalAlignment = Alignment.CenterVertically) {
            Caption(L("kbd.bar"), Modifier.weight(1f))
            val saving = model.savingKeyboard > 0
            TextBadge(L(if (saving) "kbd.saving" else "kbd.synced"), if (saving) BadgeTone.WARN else BadgeTone.OK)
        }
        Preview(bar, slot) { slot = it }
        Txt(L("kbd.slotHint", slot + 1), 13f, theme.mute, Modifier.padding(start = 20.dp, end = 20.dp, top = 10.dp))
        model.keyboardError?.let { Box(Modifier.padding(start = 20.dp, end = 20.dp, top = 10.dp)) { FormNote(errorText(it)) } }

        Caption(L("kbd.own"), Modifier.padding(start = 20.dp, end = 20.dp, top = 22.dp, bottom = 4.dp))
        if (doc.blocks.isEmpty()) Txt(L("kbd.empty"), 14f, theme.mute, Modifier.padding(horizontal = 20.dp, vertical = 4.dp))
        fun put(b: KeyboardBlock) = change(doc.assign(b.id, slot))
        doc.blocks.forEach { b -> BlockRow(b, bar.slots.indexOf(b.id), slot, own = true, put = { put(b) }) { editing = b } }
        val room = doc.blocks.size < KeyboardCatalog.MAX_BLOCKS
        Row(
            Modifier.padding(horizontal = 8.dp).fillMaxWidth().height(48.dp).alpha(if (room) 1f else 0.4f)
                .press(rounded(14), enabled = room) { editing = KeyboardBlock("", "", emptyList()) }.padding(horizontal = 12.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp),
        ) {
            Icon("plus", 20, theme.accentT)
            Txt(L("kbd.add"), 16f, theme.accentT, weight = FontWeight.Medium)
        }

        Caption(L("kbd.presets"), Modifier.padding(start = 20.dp, end = 20.dp, top = 22.dp, bottom = 4.dp))
        KeyboardCatalog.presets.forEach { b ->
            // a preset is not changed: a block of one's own starts from a copy of it
            BlockRow(b, bar.slots.indexOf(b.id), slot, own = false, put = { put(b) }) {
                editing = KeyboardBlock("", (blockTitle(b) + " 2").take(KeyboardCatalog.MAX_NAME_LENGTH), b.keys)
            }
        }

        Row(
            Modifier.padding(start = 20.dp, end = 20.dp, top = 22.dp).fillMaxWidth().background(theme.chip, rounded(16)).padding(14.dp),
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Icon("wi-cloud", 20, theme.accentT)
            Txt(L("kbd.note"), 13.5f, theme.fg2)
        }
        Box(Modifier.padding(start = 20.dp, top = 6.dp).height(44.dp).press(Capsule) { resetting = true }, contentAlignment = Alignment.CenterStart) {
            Txt(L("kbd.reset"), 15f, theme.accentT, weight = FontWeight.Medium)
        }
    }

    editing?.let { block ->
        BlockEditor(
            block, { editing = null },
            delete = {
                editing = null
                change(doc.remove(block.id), L("kbd.deleted"))
            },
            save = { name, keys ->
                editing = null
                val id = block.id.ifEmpty { KeyboardCatalog.newId(doc) }
                change(doc.upsert(KeyboardBlock(id, name, keys)), L("kbd.saved"))
            },
        )
    }
    if (resetting) {
        Confirm(L("kbd.reset.title"), L("kbd.reset.text"), L("kbd.reset.button"), { resetting = false }) {
            slot = 0
            change(STANDARD_KEYBOARD, L("kbd.reset.done"))
        }
    }
}

/** The bar as it is: a tap picks the place the next block goes to. */
@Composable
private fun Preview(bar: KeyboardBar, slot: Int, pick: (Int) -> Unit) {
    Column(Modifier.padding(horizontal = 14.dp).fillMaxWidth().background(theme.keyboard, rounded(20))) {
        Row(Modifier.padding(start = 6.dp, end = 6.dp, top = 8.dp), horizontalArrangement = Arrangement.spacedBy(5.dp)) {
            bar.blocks.forEachIndexed { i, b ->
                Row(
                    Modifier.weight(1f).height(42.dp).background(theme.keyBlock, rounded(12))
                        .border(2.dp, if (slot == i) theme.accent else Color.Transparent, rounded(12))
                        .semantics {
                            contentDescription = L("kbd.slot", i + 1) + ": " + blockTitle(b)
                            selected = slot == i
                        }
                        .press(rounded(12)) { pick(i) }.padding(horizontal = 2.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    b.keys.forEach { key -> Box(Modifier.weight(1f), contentAlignment = Alignment.Center) { KeyGlyph(key, theme.fg, compact = true) } }
                }
            }
        }
        Row(Modifier.padding(start = 6.dp, end = 6.dp, top = 6.dp, bottom = 10.dp), horizontalArrangement = Arrangement.spacedBy(5.dp)) {
            bar.blocks.forEachIndexed { i, b ->
                Txt(
                    "${i + 1}: " + blockTitle(b), 12.5f, if (slot == i) theme.accentT else theme.fg2, Modifier.weight(1f),
                    weight = if (slot == i) FontWeight.Medium else FontWeight.Normal, lines = 1, align = TextAlign.Center,
                )
            }
        }
    }
}

/** A block of the lists: a tap puts it on the chosen place; at the right the pencil (its own) or the copy (a preset). */
@Composable
private fun BlockRow(block: KeyboardBlock, at: Int, slot: Int, own: Boolean, put: () -> Unit, edit: () -> Unit) {
    val title = blockTitle(block)
    Row(
        Modifier.padding(start = 8.dp, end = 8.dp, bottom = 2.dp).fillMaxWidth().background(if (at == slot) theme.sel else Color.Transparent, rounded(14)),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Row(
            Modifier.weight(1f).heightIn(min = 58.dp).press(rounded(14), onClick = put).padding(start = 12.dp, end = 4.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Txt(title, 16f, theme.fg, weight = FontWeight.Medium, lines = 1)
                Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                    block.keys.forEach { key ->
                        Box(Modifier.height(20.dp).widthIn(min = 34.dp).background(theme.chip, rounded(5)).padding(horizontal = 4.dp), contentAlignment = Alignment.Center) {
                            KeyGlyph(key, theme.chipFg, compact = true)
                        }
                    }
                }
            }
            if (at >= 0) {
                Box(Modifier.size(24.dp).background(theme.accent, CircleShape), contentAlignment = Alignment.Center) {
                    Txt("${at + 1}", 12.5f, theme.onAccent, weight = FontWeight.Bold)
                }
            }
        }
        Box(
            Modifier.size(44.dp).semantics { contentDescription = L(if (own) "kbd.edit.a" else "kbd.copy.a", title) }.press(CircleShape, onClick = edit),
            contentAlignment = Alignment.Center,
        ) { Icon(if (own) "pencil" else "copy", 19, theme.fg2) }
    }
}

/** A name and four keys. The place is chosen first, then the key; the next empty place is chosen by itself. */
@Composable
private fun BlockEditor(block: KeyboardBlock, close: () -> Unit, delete: () -> Unit, save: (String, List<String>) -> Unit) {
    var name by remember { mutableStateOf(block.name) }
    var keys by remember { mutableStateOf(List(KeyboardCatalog.KEYS_IN_BLOCK) { block.keys.getOrNull(it) }) }
    var place by remember { mutableIntStateOf(keys.indexOfFirst { it == null }.coerceAtLeast(0)) }
    var problem by remember { mutableStateOf<String?>(null) }
    var deleting by remember { mutableStateOf(false) }
    val isNew = block.id.isEmpty()
    val complete = keys.all { it != null }

    SheetWindow(close) {
        Column(
            Modifier.fillMaxWidth().fillMaxHeight(0.92f).background(theme.bg, RoundedCornerShape(topStart = 32.dp, topEnd = 32.dp))
                .pointerInput(Unit) { detectTapGestures { } }.imePadding().navigationBarsPadding(),
        ) {
            Column(Modifier.padding(start = 20.dp, end = 20.dp, top = 22.dp, bottom = 12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Txt(L(if (isNew) "kbd.new" else "kbd.edit"), 22f, theme.fg, weight = FontWeight.Bold)
                Txt(L("kbd.editHint"), 13.5f, theme.mute)
            }
            Column(Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(bottom = 16.dp)) {
                Caption(L("kbd.name"), Modifier.padding(start = 20.dp, end = 20.dp, bottom = 6.dp))
                Box(Modifier.padding(horizontal = 20.dp)) {
                    InputField("Vim", name, {
                        name = it
                        problem = null
                    }, action = androidx.compose.ui.text.input.ImeAction.Done)
                }
                Caption(L("kbd.keys"), Modifier.padding(start = 20.dp, end = 20.dp, top = 16.dp, bottom = 6.dp))
                Row(Modifier.padding(horizontal = 20.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    keys.forEachIndexed { i, key ->
                        Box(
                            Modifier.weight(1f).height(52.dp).background(if (place == i) theme.accentSoft else theme.chip, rounded(14))
                                .border(1.5.dp, if (place == i) theme.accent else Color.Transparent, rounded(14))
                                .semantics {
                                    contentDescription = L("kbd.place", i + 1) + (key?.let { ": $it" } ?: "")
                                    selected = place == i
                                }
                                .press(rounded(14)) { place = i },
                            contentAlignment = Alignment.Center,
                        ) { if (key != null) KeyGlyph(key, theme.fg) else Txt("+", 18f, theme.mute, weight = FontWeight.Medium) }
                    }
                }
                problem?.let { Box(Modifier.padding(start = 20.dp, end = 20.dp, top = 8.dp)) { FormNote(it) } }
                KeyboardCatalog.categories.forEach { category ->
                    Caption(L("kbd.cat." + category.id), Modifier.padding(start = 20.dp, end = 20.dp, top = 14.dp, bottom = 6.dp))
                    Column(Modifier.padding(horizontal = 20.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                        category.keys.chunked(6).forEach { row ->
                            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                                row.forEach { id ->
                                    val used = id in keys
                                    Box(
                                        Modifier.weight(1f).height(42.dp).background(if (used) theme.accentSoft else theme.chip, rounded(12))
                                            .semantics { contentDescription = id }
                                            .press(rounded(12)) {
                                                keys = keys.toMutableList().also { it[place] = id }
                                                problem = null
                                                val empty = keys.indexOfFirst { it == null }
                                                place = if (empty >= 0) empty else minOf(place + 1, KeyboardCatalog.KEYS_IN_BLOCK - 1)
                                            },
                                        contentAlignment = Alignment.Center,
                                    ) { KeyGlyph(id, if (used) theme.accentT else theme.fg) }
                                }
                                repeat(6 - row.size) { Spacer(Modifier.weight(1f)) }
                            }
                        }
                    }
                }
            }
            Row(Modifier.padding(horizontal = 20.dp, vertical = 12.dp), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                if (!isNew) {
                    Box(Modifier.size(52.dp).background(theme.critS, Capsule).press(Capsule) { deleting = true }, contentAlignment = Alignment.Center) {
                        Icon("trash", 20, theme.critT)
                    }
                }
                Box(Modifier.weight(1f).height(52.dp).background(theme.chip, Capsule).press(Capsule, onClick = close), contentAlignment = Alignment.Center) {
                    Txt(L("common.cancel"), 16f, theme.fg, weight = FontWeight.Medium, lines = 1)
                }
                Box(Modifier.weight(1f)) {
                    PrimaryButton(L("common.save"), enabled = complete) {
                        val clean = name.trim()
                        when {
                            clean.isEmpty() -> problem = L("kbd.err.name")
                            clean.length > KeyboardCatalog.MAX_NAME_LENGTH -> problem = L("kbd.err.long", KeyboardCatalog.MAX_NAME_LENGTH)
                            !complete -> problem = L("kbd.err.keys")
                            else -> save(clean, keys.filterNotNull())
                        }
                    }
                }
            }
        }
    }
    if (deleting) Confirm(L("kbd.delete.title"), L("kbd.delete.text"), L("common.delete"), { deleting = false }, delete)
}
