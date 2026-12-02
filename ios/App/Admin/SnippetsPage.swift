import LinagerKit
import SwiftUI

/// What the sheet over the page of the snippets shows.
enum SnippetSheet: Identifiable, Equatable {
    case edit(Snippet?)

    var id: String {
        switch self {
        case .edit(let s): s.map { "edit:\($0.id)" } ?? "new"
        }
    }
}

/// The snippets of the server: the commands every user can type into a terminal.
@MainActor
@Observable
final class SnippetsModel {
    private(set) var items: [Snippet] = []
    private(set) var loaded = false
    private(set) var loading = false
    private(set) var working = false
    var error: String?
    var ordering = false
    var sheet: SnippetSheet?
    private weak var app: AppModel?

    func attach(_ model: AppModel) { app = model }

    func load(quiet: Bool = false) async {
        guard let app else { return }
        if !quiet { loading = true; error = nil }
        defer { loading = false; loaded = true }
        do { items = try await app.snippets() } catch { if !quiet || !loaded { self.error = adminErrorText(error) } }
    }

    /// Saves a new snippet (`id` nil) or a changed one. Returns whether the server took it.
    func save(id: Int64?, name: String, command: String) async -> Bool {
        guard let app else { return false }
        working = true
        defer { working = false }
        do {
            if let id {
                try await app.snippetUpdate(id: id, name: name, command: command)
            } else {
                _ = try await app.snippetCreate(name: name, command: command)
            }
            await load(quiet: true)
            return true
        } catch {
            self.error = adminErrorText(error)
            return false
        }
    }

    func delete(_ ids: [Int64]) async {
        guard let app else { return }
        working = true
        defer { working = false }
        do {
            for id in ids { try await app.snippetDelete(id: id) }
        } catch {
            self.error = adminErrorText(error)
        }
        await load(quiet: true)
    }

    /// A row was dragged: the order is changed at once and the server is told; if it refuses, the list is read again.
    func move(from: Int, to: Int) {
        let before = items
        items = Reorder.moved(items, from: from, to: to)
        guard let app else { return }
        let ids = items.map(\.id)
        Task {
            do { try await app.snippetsOrder(ids: ids) } catch {
                items = before
                self.error = adminErrorText(error)
            }
        }
    }

    func snippet(_ id: String) -> Snippet? { items.first { String($0.id) == id } }
}

struct SnippetsPage: View {
    @Bindable var model: SnippetsModel
    @Environment(AppModel.self) private var app
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            TopActions {
                PageButton(title: L("snip.add"), icon: "plus", primary: true) { model.sheet = .edit(nil) }
                if model.items.count > 1 {
                    PageButton(title: model.ordering ? "" : L("snip.order"), icon: model.ordering ? "check" : nil, fixed: true) {
                        selection.end()
                        withAnimation(Theme.quick) { model.ordering.toggle() }
                    }
                    .accessibilityLabel(Text(model.ordering ? "common.done" : "snip.order"))
                }
            }
            PageNote(text: L("snip.hint"))
            if let e = model.error { FormNote(text: e).padding(.horizontal, 20).padding(.top, 10) }
            if model.items.isEmpty {
                if model.loading || !model.loaded {
                    ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 60)
                } else {
                    Text("snip.empty").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 50)
                }
            } else if model.ordering {
                PageNote(text: L("snip.order.hint")).padding(.bottom, 4)
                ReorderRows(items: model.items, onMove: model.move) { SnippetRow(snippet: $0) }
            } else {
                ForEach(model.items) { s in
                    SwipeRow(id: String(s.id), multi: true) {
                        Button { model.sheet = .edit(s) } label: { SnippetRow(snippet: s) }.buttonStyle(.plain)
                    }
                }
            }
        }
        .padding(.bottom, selection.on ? 110 : 0)
        .task {
            model.attach(app)
            await model.load()
        }
        .onDisappear {
            selection.end()
            model.ordering = false
        }
        .sheet(item: $model.sheet) { sheet in
            SnippetEditSheet(model: model, sheet: sheet, ask: ask)
                .presentationDetents([.medium, .large])
                .presentationDragIndicator(.visible)
                .presentationCornerRadius(32)
        }
    }
}

extension SnippetsPage {
    private func ask(_ a: AdminAsk) {
        model.sheet = nil
        Task {
            try? await Task.sleep(for: .milliseconds(380))
            pop.ask(a.title, message: a.message, button: a.button, destructive: a.destructive, action: a.run)
        }
    }
}

struct SnippetRow: View {
    let snippet: Snippet

    var body: some View {
        HStack(spacing: 12) {
            Icon("code", 18).foregroundStyle(Theme.fg2)
                .frame(width: 34, height: 34)
                .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(Theme.chip))
            VStack(alignment: .leading, spacing: 1) {
                Text(snippet.name).font(.ub(15, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                Text(snippet.command.replacingOccurrences(of: "\n", with: " ")).font(.ubMono(12)).foregroundStyle(Theme.mute).lineLimit(1)
            }
            Spacer(minLength: 8)
        }
        .padding(.horizontal, 12).padding(.vertical, 7)
        .frame(minHeight: 54)
        .contentShape(Rectangle())
    }
}

struct SnippetEditSheet: View {
    let model: SnippetsModel
    let sheet: SnippetSheet
    let ask: (AdminAsk) -> Void
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster
    @State private var name = ""
    @State private var command = ""
    @State private var problem: String?
    @State private var ready = false

    private var existing: Snippet? { if case .edit(let s) = sheet { s } else { nil } }

    var body: some View {
        SheetFrame(title: L(existing == nil ? "snip.new" : "snip.edit"), subtitle: nil) {
            VStack(spacing: 0) {
                AdminField(title: L("snip.name"), text: $name)
                AdminField(title: L("snip.command"), text: $command, prompt: "sudo systemctl restart nginx", lines: 4)
                InlineError(text: problem)
            }
        } footer: {
            if let s = existing {
                ShortButton(title: "", icon: "trash", danger: true, fixed: true) {
                    ask(AdminAsk(title: L("snip.delete.title"), message: L("snip.delete.text"), button: L("common.delete")) {
                        Task {
                            await model.delete([s.id])
                            toaster.show(L("snip.deleted"))
                        }
                    })
                }
            }
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("common.save"), primary: true, busy: model.working) {
                let n = name.trimmingCharacters(in: .whitespaces), c = command.trimmingCharacters(in: .whitespacesAndNewlines)
                if n.isEmpty { problem = L("snip.err.name"); return }
                if c.isEmpty { problem = L("snip.err.command"); return }
                Task {
                    if await model.save(id: existing?.id, name: n, command: c) {
                        toaster.show(L("snip.saved"))
                        dismiss()
                    } else {
                        problem = model.error
                    }
                }
            }
        }
        .onAppear {
            guard !ready else { return }
            ready = true
            name = existing?.name ?? ""
            command = existing?.command ?? ""
        }
    }
}

/// The panel of the select mode of the snippets.
struct SnippetsPanel: View {
    let model: SnippetsModel
    @Environment(Selection.self) private var selection
    @Environment(Toaster.self) private var toaster
    @Environment(PopCenter.self) private var pop

    var body: some View {
        let edit = PanelAction(icon: "pencil", title: L("snip.edit.short"), single: true) { ids in
            selection.end()
            if let s = ids.first.flatMap(model.snippet) { model.sheet = .edit(s) }
        }
        let copy = PanelAction(icon: "copy", title: L("common.copy")) { ids in
            UIPasteboard.general.string = ids.compactMap { model.snippet($0)?.command }.joined(separator: "\n")
            selection.end()
            toaster.show(L("common.copied"))
        }
        let delete = PanelAction(icon: "trash", title: L("common.delete"), destructive: true) { ids in
            let list = ids.compactMap { model.snippet($0) }
            selection.end()
            guard !list.isEmpty else { return }
            pop.ask(L(list.count > 1 ? "snip.delete.many" : "snip.delete.title", list.count), message: L("snip.delete.text"), button: L("common.delete")) {
                Task {
                    await model.delete(list.map(\.id))
                    toaster.show(L("snip.deleted"))
                }
            }
        }
        ActionPanel(main: [edit], icons: [copy, delete])
    }
}
