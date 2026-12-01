import LinagerKit
import SwiftUI

/// What the sheet over the page of the keyboard shows: the editor of a block (nil: a new one; a preset gives a copy of its own to start from).
enum KeyboardSheet: Identifiable, Equatable {
    case edit(KeyboardBlock?, isNew: Bool)

    var id: String {
        switch self {
        case .edit(let b, let isNew): isNew ? "new:" + (b?.id ?? "") : "edit:" + (b?.id ?? "")
        }
    }
}

/// "Keyboard" of the Settings: the three blocks of the bar over the keyboard (the terminal, the Assistant, RDP), the blocks of the person and the presets. It is the
/// account's own: every phone of the person shows the same.
struct KeyboardPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Toaster.self) private var toaster
    @Environment(PopCenter.self) private var pop
    /// The place of the bar the next block goes to (0 or 1).
    @State private var slot = 0
    @State private var sheet: KeyboardSheet?
    @State private var saving = false
    @State private var error: String?

    private var set: KeyboardSet { model.keyboard.resolved() }

    var body: some View {
        let set = self.set
        VStack(alignment: .leading, spacing: 0) {
            PageNote(text: L("kbd.hint")).padding(.top, 10)
            HStack(spacing: 8) {
                Caption("kbd.bar")
                Spacer(minLength: 8)
                TextBadge(text: L(saving ? "kbd.saving" : "kbd.synced"), tone: saving ? .warn : .ok)
            }
            .padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 6)
            preview(set)
            Text(L("kbd.slotHint", slot + 1)).font(.ub(13)).foregroundStyle(Theme.mute)
                .fixedSize(horizontal: false, vertical: true)
                .padding(.horizontal, 20).padding(.top, 10)
            if let e = error { FormNote(text: e).padding(.horizontal, 20).padding(.top, 10) }

            Caption("kbd.own").padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 4)
            if set.own.isEmpty {
                Text("kbd.empty").font(.ub(14)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 4)
            }
            ForEach(set.own) { b in row(b, set: set, own: true) }
            Button { sheet = .edit(nil, isNew: true) } label: {
                HStack(spacing: 14) {
                    Icon("plus", 20)
                    Text("kbd.add").font(.ub(16, .medium))
                    Spacer(minLength: 0)
                }
                .foregroundStyle(Theme.accentT)
                .padding(.horizontal, 12).frame(height: 48)
                .contentShape(Rectangle())
            }
            .buttonStyle(SoftPress(radius: 14))
            .padding(.horizontal, 8)
            .disabled(model.keyboard.blocks.count >= KeyboardCatalog.maxBlocks)

            Caption("kbd.presets").padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 4)
            ForEach(set.presets) { b in row(b, set: set, own: false) }

            HStack(alignment: .top, spacing: 12) {
                Icon("cloud", 20).foregroundStyle(Theme.accentT).padding(.top, 1)
                Text("kbd.note").font(.ub(13.5)).foregroundStyle(Theme.fg2).fixedSize(horizontal: false, vertical: true)
            }
            .padding(14)
            .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.chip))
            .padding(.horizontal, 20).padding(.top, 22)

            Button { askReset() } label: {
                Text("kbd.reset").font(.ub(15, .medium)).foregroundStyle(Theme.accentT)
                    .frame(minHeight: 44, alignment: .leading)
            }
            .buttonStyle(.plain)
            .padding(.horizontal, 20).padding(.top, 6)
        }
        .task { await model.loadKeyboard() }
        .sheet(item: $sheet) { sh in
            switch sh {
            case .edit(let block, let isNew):
                KeyBlockSheet(original: block, isNew: isNew, model: model, ask: ask, onDelete: delete) { saved in
                    change(toast: L("kbd.saved")) { $0.upsert(saved) }
                }
                .presentationDetents([.large])
                .presentationDragIndicator(.visible)
                .presentationCornerRadius(32)
            }
        }
    }

    // MARK: the bar

    /// The three blocks of the bar (a tap picks the place the next block goes to). On the phone held upright two of them are seen on the bar and
    /// the third is scrolled to; held sideways (the Assistant, RDP) all three are seen.
    private func preview(_ set: KeyboardSet) -> some View {
        VStack(spacing: 0) {
            HStack(spacing: 5) {
                ForEach(Array(set.bar.enumerated()), id: \.offset) { i, b in
                    Button { withAnimation(Theme.quick) { slot = i } } label: {
                        HStack(spacing: 0) {
                            ForEach(Array(b.keys.enumerated()), id: \.offset) { _, k in
                                KeyGlyph(id: k, compact: true).padding(.horizontal, 3).frame(maxWidth: .infinity).frame(height: 42).foregroundStyle(Theme.fg)
                            }
                        }
                        .padding(.horizontal, 2)
                        .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.keyBlock))
                        .overlay(RoundedRectangle(cornerRadius: 12, style: .continuous).strokeBorder(Theme.accent, lineWidth: slot == i ? 2 : 0))
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(Text(L("kbd.slot", i + 1) + ": " + BlockNames.title(b)))
                    .accessibilityAddTraits(slot == i ? .isSelected : [])
                }
            }
            .padding(.horizontal, 6).padding(.top, 8)
            HStack(spacing: 5) {
                ForEach(Array(set.bar.enumerated()), id: \.offset) { i, b in
                    Text(verbatim: "\(i + 1): " + BlockNames.title(b))
                        .font(.ub(12.5, slot == i ? .medium : .regular))
                        .foregroundStyle(slot == i ? Theme.accentT : Theme.fg2)
                        .lineLimit(1).minimumScaleFactor(0.7)
                        .frame(maxWidth: .infinity)
                }
            }
            .padding(.horizontal, 6).padding(.top, 6).padding(.bottom, 10)
            .accessibilityHidden(true)
        }
        .background(RoundedRectangle(cornerRadius: 20, style: .continuous).fill(Theme.keyboard))
        .padding(.horizontal, 14)
    }

    // MARK: the lists

    private func row(_ b: KeyboardBlock, set: KeyboardSet, own: Bool) -> some View {
        let at = set.slot(of: b.id)
        let title = BlockNames.title(b)
        return HStack(spacing: 0) {
            Button { put(b) } label: {
                HStack(spacing: 10) {
                    VStack(alignment: .leading, spacing: 4) {
                        Text(verbatim: title).font(.ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                        HStack(spacing: 4) {
                            ForEach(Array(b.keys.enumerated()), id: \.offset) { _, k in
                                KeyGlyph(id: k, compact: true)
                                    .foregroundStyle(Theme.chipFg)
                                    .frame(minWidth: 26).frame(height: 20).padding(.horizontal, 4)
                                    .background(RoundedRectangle(cornerRadius: 5, style: .continuous).fill(Theme.chip))
                            }
                        }
                    }
                    Spacer(minLength: 8)
                    if let at {
                        Text("\(at + 1)").font(.ub(12.5, .bold)).foregroundStyle(Theme.onAccent)
                            .frame(width: 24, height: 24).background(Circle().fill(Theme.accent))
                            .accessibilityHidden(true)
                    }
                }
                .padding(.leading, 12).padding(.trailing, 4).frame(minHeight: 58)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(Text(verbatim: title))
            .accessibilityValue(Text(verbatim: at.map { L("kbd.slot", $0 + 1) } ?? ""))
            .accessibilityHint(Text("kbd.put"))
            Button {
                if own { sheet = .edit(b, isNew: false) } else {
                    sheet = .edit(KeyboardBlock(id: "", name: title + " 2", keys: b.keys), isNew: true)
                }
            } label: {
                Icon(own ? "pencil" : "copy", 19).foregroundStyle(Theme.fg2).frame(width: 44, height: 44).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(Text(L(own ? "kbd.edit.a" : "kbd.copy.a", title)))
        }
        .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(at == slot ? Theme.sel : .clear))
        .padding(.horizontal, 8).padding(.bottom, 2)
    }

    // MARK: changes

    private func put(_ b: KeyboardBlock) {
        Haptics.choose()
        change { $0.assign(b.id, to: slot) }
    }

    /// Applies a change to the keyboard of the account: the screen shows it at once, the server keeps it.
    private func change(toast: String? = nil, _ edit: (inout KeyboardDoc) -> Void) {
        var doc = model.keyboard
        if doc.slots.isEmpty { doc.slots = set.slots }
        edit(&doc)
        error = nil
        saving = true
        Task {
            do {
                try await model.saveKeyboard(doc)
                if let toast { toaster.show(toast) }
            } catch {
                self.error = adminErrorText(error)
            }
            saving = false
        }
    }

    private func ask(_ a: AdminAsk) {
        sheet = nil
        Task {
            try? await Task.sleep(for: .milliseconds(380))
            pop.ask(a.title, message: a.message, button: a.button, destructive: a.destructive, action: a.run)
        }
    }

    private func askReset() {
        pop.ask(L("kbd.reset.title"), message: L("kbd.reset.text"), button: L("kbd.reset.button")) {
            slot = 0
            change(toast: L("kbd.reset.done")) { $0 = .standard }
        }
    }

    /// Deletes a block of the person (asked by the sheet, done here: the sheet goes down first).
    private func delete(_ id: String) {
        change(toast: L("kbd.deleted")) { $0.remove(id) }
    }
}

// MARK: the editor of a block

/// A block: a name and four keys. The place is chosen first, then the key (the next empty place is chosen by itself).
struct KeyBlockSheet: View {
    let original: KeyboardBlock?
    let isNew: Bool
    let model: AppModel
    let ask: (AdminAsk) -> Void
    let onDelete: (String) -> Void
    let onSave: (KeyboardBlock) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var name = ""
    @State private var keys: [String?] = Array(repeating: nil, count: KeyboardCatalog.keysInBlock)
    @State private var place = 0
    @State private var problem: String?
    @State private var ready = false
    private let columns = Array(repeating: GridItem(.flexible(), spacing: 6), count: 6)

    var body: some View {
        SheetFrame(title: L(isNew ? "kbd.new" : "kbd.edit"), subtitle: L("kbd.editHint")) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("kbd.name"), text: $name, prompt: "Vim")
                Caption("kbd.keys").padding(.horizontal, 20).padding(.bottom, 6)
                HStack(spacing: 8) {
                    ForEach(0..<KeyboardCatalog.keysInBlock, id: \.self) { i in placeButton(i) }
                }
                .padding(.horizontal, 20).padding(.bottom, 6)
                InlineError(text: problem)
                ForEach(KeyboardCatalog.categories) { cat in
                    Caption(LocalizedStringKey("kbd.cat." + cat.id)).padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 6)
                    LazyVGrid(columns: columns, spacing: 6) {
                        ForEach(cat.keys, id: \.self) { id in paletteKey(id) }
                    }
                    .padding(.horizontal, 20)
                }
            }
        } footer: {
            if !isNew, let o = original {
                ShortButton(title: "", icon: "trash", danger: true, fixed: true) {
                    ask(AdminAsk(title: L("kbd.delete.title"), message: L("kbd.delete.text"), button: L("common.delete")) { onDelete(o.id) })
                }
            }
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("common.save"), primary: true, enabled: keys.allSatisfy { $0 != nil }) { save() }
        }
        .onAppear {
            guard !ready else { return }
            ready = true
            name = original?.name ?? ""
            if let o = original { keys = o.keys.map { Optional($0) } }
            place = keys.firstIndex { $0 == nil } ?? 0
        }
    }

    private func placeButton(_ i: Int) -> some View {
        let id = keys[i]
        return Button { place = i } label: {
            Group {
                if let id { KeyGlyph(id: id) } else { Text(verbatim: "+").font(.ub(18, .medium)).foregroundStyle(Theme.mute) }
            }
            .foregroundStyle(Theme.fg)
            .frame(maxWidth: .infinity).frame(height: 52)
            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(place == i ? Theme.accentSoft : Theme.chip))
            .overlay(RoundedRectangle(cornerRadius: 14, style: .continuous).strokeBorder(Theme.accent, lineWidth: place == i ? 1.5 : 0))
        }
        .buttonStyle(.plain)
        .accessibilityLabel(Text(L("kbd.place", i + 1)))
        .accessibilityValue(Text(id.map { KeyboardCatalog.accessibilityLabelText($0) } ?? ""))
        .accessibilityAddTraits(place == i ? .isSelected : [])
    }

    private func paletteKey(_ id: String) -> some View {
        let used = keys.contains(id)
        return Button { pick(id) } label: {
            KeyGlyph(id: id)
                .foregroundStyle(used ? Theme.accentT : Theme.fg)
                .frame(maxWidth: .infinity).frame(height: 42)
                .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(used ? Theme.accentSoft : Theme.chip))
        }
        .buttonStyle(.plain)
        .accessibilityLabel(KeyboardCatalog.accessibilityLabel(id))
    }

    private func pick(_ id: String) {
        keys[place] = id
        problem = nil
        place = keys.firstIndex { $0 == nil } ?? min(place + 1, KeyboardCatalog.keysInBlock - 1)
    }

    private func save() {
        let n = name.trimmingCharacters(in: .whitespaces)
        if n.isEmpty { problem = L("kbd.err.name"); return }
        if n.count > KeyboardCatalog.maxNameLength { problem = L("kbd.err.long", KeyboardCatalog.maxNameLength); return }
        guard keys.allSatisfy({ $0 != nil }) else { problem = L("kbd.err.keys"); return }
        let id = isNew ? KeyboardCatalog.newID(in: model.keyboard) : (original?.id ?? KeyboardCatalog.newID(in: model.keyboard))
        onSave(KeyboardBlock(id: id, name: n, keys: keys.compactMap { $0 }))
        dismiss()
    }
}

extension KeyboardCatalog {
    /// The name of a key as plain text (for the value of a VoiceOver element).
    static func accessibilityLabelText(_ id: String) -> String {
        switch id {
        case "esc", "tab", "ctrl", "alt", "home", "end", "pgup", "pgdn", "del", "left", "right", "up", "down", "enter", "bksp", "copy", "paste", "shift", "stab", "ab", "af":
            L("key.\(id)")
        case "cc", "cd", "cz", "cl", "ca", "ce", "cu", "cr", "cw", "ck", "cb", "cx", "co":
            "Ctrl+" + id.dropFirst().uppercased()
        default:
            id.count == 1 ? id : id.uppercased()
        }
    }
}
