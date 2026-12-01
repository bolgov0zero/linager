import Foundation

// The extra keyboard (the terminal, the Assistant and the remote desktop): the bar over the system keyboard holds three blocks of four keys (on a
// phone held upright two are seen and the third is scrolled to, on a phone held sideways all three are seen) and two buttons that stand still,
// the rest of the keys are in the full set. The blocks a person made and the three that stand on the bar belong to the account and live on the server
// (`GET/PUT api/keyboard`), so every phone of the person shows the same. What a key does is the business of the application (it knows the
// terminal); this file knows only which keys there are, how they are named and how the blocks are arranged.

/// A block of four keys.
public struct KeyboardBlock: Codable, Hashable, Sendable, Identifiable {
    public var id: String
    public var name: String
    public var keys: [String]

    public init(id: String, name: String, keys: [String]) {
        self.id = id
        self.name = name
        self.keys = keys
    }
}

/// What the server keeps: the blocks the person made and the ids of the three blocks of the bar (a preset is named by its id too; none means
/// the three of the application, and an older document with two gets the third of the application).
public struct KeyboardDoc: Codable, Hashable, Sendable {
    public var blocks: [KeyboardBlock]
    public var slots: [String]

    public init(blocks: [KeyboardBlock], slots: [String]) {
        self.blocks = blocks
        self.slots = slots
    }

    public static let empty = KeyboardDoc(blocks: [], slots: [])
}

/// How a key looks on the bar.
public enum KeyFace: Hashable, Sendable {
    case word(String)
    case mono(String)
    case icon(String)
}

/// A group of keys in the full set and in the editor of a block.
public struct KeyCategory: Hashable, Sendable, Identifiable {
    /// The id of the strings (`kbd.cat.<id>`).
    public let id: String
    public let keys: [String]
}

/// The keys the application has, the presets, and the arithmetic of the blocks.
public enum KeyboardCatalog {
    public static let symbols: [String] = ["~", "|", "/", "-", "\\", "`", "[", "]", "{", "}", "<", ">", "&", "*", "=", "+", "%", "$", "#", "@", "!", "^", "_", ":", ";", "\"", "'", "(", ")", "?", ",", "."]
    public static let functionKeys: [String] = (1...12).map { "f\($0)" }

    /// The keys that hold until the next key (Ctrl, Alt, Shift).
    public static let sticky: Set<String> = ["ctrl", "alt", "shift"]

    /// The keys, in the order of the full set.
    public static let categories: [KeyCategory] = [
        KeyCategory(id: "control", keys: ["esc", "tab", "ctrl", "alt", "shift", "win", "stab"]),
        KeyCategory(id: "arrows", keys: ["left", "down", "up", "right"]),
        KeyCategory(id: "input", keys: ["enter", "bksp", "copy", "paste"]),
        KeyCategory(id: "navigation", keys: ["home", "end", "pgup", "pgdn", "ins", "del"]),
        KeyCategory(id: "combos", keys: ["cc", "cd", "cz", "cl", "ca", "ce", "cu", "cr", "cw", "ck", "cb", "cx", "co", "ab", "af"]),
        KeyCategory(id: "symbols", keys: symbols),
        KeyCategory(id: "function", keys: functionKeys),
    ]

    public static let allKeys: [String] = categories.flatMap(\.keys)

    /// The face of a key; a key this build does not know (a newer application made the block) has none.
    public static func face(_ key: String) -> KeyFace? {
        switch key {
        case "esc", "tab", "ctrl", "alt", "win", "home", "end", "pgup", "pgdn", "ins", "del": return .word(key)
        case "shift": return .word("⇧")
        case "stab": return .word("⇧⇥")
        case "left", "down", "up", "right": return .icon(key)
        case "enter": return .icon("enter")
        case "bksp": return .icon("backspace")
        case "copy": return .icon("copy")
        case "paste": return .icon("paste")
        case "cc", "cd", "cz", "cl", "ca", "ce", "cu", "cr", "cw", "ck", "cb", "cx", "co": return .word("^" + key.dropFirst().uppercased())
        case "ab": return .word("M-b")
        case "af": return .word("M-f")
        default:
            if symbols.contains(key) { return .mono(key) }
            if functionKeys.contains(key) { return .word(key.uppercased()) }
            return nil
        }
    }

    // MARK: presets

    /// The blocks of the application. Their names are the English ones; the application shows them in the language of the person
    /// (`kbd.preset.<id>`).
    public static let presets: [KeyboardBlock] = [
        KeyboardBlock(id: "ctl", name: "Control", keys: ["esc", "tab", "ctrl", "alt"]),
        KeyboardBlock(id: "arr", name: "Arrows", keys: ["left", "down", "up", "right"]),
        KeyboardBlock(id: "inp", name: "Input and clipboard", keys: ["enter", "bksp", "copy", "paste"]),
        KeyboardBlock(id: "nav", name: "Navigation", keys: ["home", "end", "pgup", "pgdn"]),
        KeyboardBlock(id: "con", name: "Console", keys: ["cc", "cd", "cz", "cl"]),
        KeyboardBlock(id: "edt", name: "Editing", keys: ["paste", "ca", "ce", "del"]),
        KeyboardBlock(id: "wrd", name: "Words and search", keys: ["ab", "af", "cw", "cr"]),
        KeyboardBlock(id: "tmx", name: "tmux and nano", keys: ["cb", "cx", "co", "ck"]),
        KeyboardBlock(id: "sht", name: "Shift and Tab", keys: ["shift", "ctrl", "tab", "stab"]),
        KeyboardBlock(id: "win", name: "Windows", keys: ["win", "ctrl", "alt", "del"]),
        KeyboardBlock(id: "pth", name: "Paths", keys: ["~", "/", "-", "|"]),
        KeyboardBlock(id: "brk", name: "Brackets", keys: ["[", "]", "{", "}"]),
        KeyboardBlock(id: "prn", name: "Marks", keys: ["(", ")", "?", "."]),
        KeyboardBlock(id: "ops", name: "Operators", keys: ["&", "*", "<", ">"]),
        KeyboardBlock(id: "f14", name: "F1 – F4", keys: ["f1", "f2", "f3", "f4"]),
        KeyboardBlock(id: "f58", name: "F5 – F8", keys: ["f5", "f6", "f7", "f8"]),
        KeyboardBlock(id: "f9c", name: "F9 – F12", keys: ["f9", "f10", "f11", "f12"]),
    ]

    /// The places of the bar.
    public static let barSlots = 3

    /// The three blocks of the bar until the person chooses.
    public static let defaultSlots = ["ctl", "arr", "nav"]

    public static func isPreset(_ id: String) -> Bool { presets.contains { $0.id == id } }

    // MARK: limits (the server checks the same)

    public static let keysInBlock = 4
    public static let maxBlocks = 40
    public static let maxNameLength = 24

    /// A block the server will take: a name and four keys of the catalog.
    public static func isValid(_ block: KeyboardBlock) -> Bool {
        let name = block.name.trimmingCharacters(in: .whitespaces)
        return !name.isEmpty && name.count <= maxNameLength && block.keys.count == keysInBlock && block.keys.allSatisfy { face($0) != nil }
    }

    /// An id for a new block of the person: it differs from every id in use, and from the ids of the presets.
    public static func newID(in doc: KeyboardDoc, random: () -> UInt32 = { UInt32.random(in: 0...UInt32.max) }) -> String {
        var id = "u" + String(random(), radix: 36)
        while doc.blocks.contains(where: { $0.id == id }) || isPreset(id) { id = "u" + String(random(), radix: 36) }
        return id
    }
}

// MARK: the arrangement

/// The set of a person made ready for the screen: every block there is, and the three that stand on the bar.
public struct KeyboardSet: Hashable, Sendable {
    /// Blocks of the person, then the presets.
    public let own: [KeyboardBlock]
    public let presets: [KeyboardBlock]
    /// The three blocks of the bar.
    public let bar: [KeyboardBlock]
    /// The ids of the three blocks of the bar.
    public let slots: [String]

    public func slot(of id: String) -> Int? { slots.firstIndex(of: id) }
}

public extension KeyboardDoc {
    /// The blocks the person has and the presets, by id.
    private var index: [String: KeyboardBlock] {
        var all = Dictionary(KeyboardCatalog.presets.map { ($0.id, $0) }, uniquingKeysWith: { a, _ in a })
        for b in blocks { all[b.id] = b }
        return all
    }

    /// The three blocks of the bar. A slot the server names with a block that is gone (or that a newer application made), and a slot an older
    /// document does not have, fall back to the first of the defaults that is not in use, so the bar always has three different blocks.
    func resolved() -> KeyboardSet {
        let all = index
        var chosen: [String] = []
        for i in 0..<KeyboardCatalog.barSlots {
            let want = i < slots.count ? slots[i] : KeyboardCatalog.defaultSlots[i]
            if all[want] != nil, !chosen.contains(want) { chosen.append(want); continue }
            let fallback = (KeyboardCatalog.defaultSlots + KeyboardCatalog.presets.map(\.id)).first { all[$0] != nil && !chosen.contains($0) }
            chosen.append(fallback ?? KeyboardCatalog.defaultSlots[i])
        }
        return KeyboardSet(own: blocks, presets: KeyboardCatalog.presets, bar: chosen.compactMap { all[$0] }, slots: chosen)
    }

    /// Puts a block on a place of the bar; a block that stood on another place changes places with the one it replaces.
    mutating func assign(_ id: String, to slot: Int) {
        guard (0..<KeyboardCatalog.barSlots).contains(slot) else { return }
        var s = resolved().slots
        if let other = s.firstIndex(of: id), other != slot { s[other] = s[slot] }
        s[slot] = id
        slots = s
    }

    /// Adds a block, or changes the one with the same id.
    mutating func upsert(_ block: KeyboardBlock) {
        var b = block
        b.name = b.name.trimmingCharacters(in: .whitespaces)
        if let i = blocks.firstIndex(where: { $0.id == b.id }) { blocks[i] = b } else { blocks.append(b) }
    }

    /// Deletes a block of the person. If it stood on the bar, the first preset that is not on it takes its place.
    mutating func remove(_ id: String) {
        let before = resolved().slots
        blocks.removeAll { $0.id == id }
        guard before.contains(id) else { return }
        var s = before
        for i in 0..<KeyboardCatalog.barSlots where s[i] == id {
            s[i] = KeyboardCatalog.presets.map(\.id).first { !s.contains($0) } ?? KeyboardCatalog.defaultSlots[i]
        }
        slots = s
    }

    /// The set of the application: no blocks of the person, the default three on the bar.
    static var standard: KeyboardDoc { KeyboardDoc(blocks: [], slots: KeyboardCatalog.defaultSlots) }
}
