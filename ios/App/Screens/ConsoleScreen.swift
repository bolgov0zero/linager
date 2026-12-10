import LinagerKit
import SwiftUI

/// The console: the servers and the web resources to connect to, as the tree of the folders. The mode of the menu says what is listed.
struct ConsoleScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(Selection.self) private var selection
    @Environment(Toaster.self) private var toaster

    /// The mode of the menu, or the first one this account may use when the stored one is no longer allowed.
    private var mode: ConsoleMode {
        let allowed = Records.modes(model)
        return allowed.contains(shell.mode) ? shell.mode : (allowed.first { $0 != .favorites } ?? .favorites)
    }

    private var records: [ListRecord] { Records.console(model, mode: mode, query: shell.query) }

    /// The mode shows the computers of Quick Support: the Assistant, and the favourites (all that are connected, nothing to mark).
    private var listsQuickSupport: Bool { mode == .assistant || mode == .favorites }

    /// The computers of Quick Support stand on top of those modes; they belong to no folder.
    private var computers: [QSComputer] {
        listsQuickSupport && shell.folder == nil ? model.quickSupport.filter { $0.matches(shell.query) } : []
    }

    /// The key of the group of Quick Support among the folded folders (the ids of folders are positive).
    private static let quickSupportGroup: Int64 = -1

    var body: some View {
        @Bindable var shell = shell
        let all = records
        let rows = Records.rows(all, model: model, root: shell.folder, collapsed: shell.collapsed)
        VStack(spacing: 0) {
            ScreenHeader(icon: "terminal", title: { ScreenTitle(text: L("sec.console"), note: mode.titleText) }, trailing: { SearchButton() })
            if shell.searching {
                SearchBar(text: $shell.query, prompt: "console.search") {
                    withAnimation(Theme.snap) { shell.searching = false; shell.query = "" }
                }
            }
            RecordScroll(bottom: selection.on ? 120 : (shell.connections.minimized.isEmpty ? 40 : 100)) {
                if model.offline && !model.cards.isEmpty { OfflineNote(since: model.updatedAt) }
                let quick = computers
                if !quick.isEmpty {
                    let open = !shell.collapsed.contains(Self.quickSupportGroup)
                    GroupHead(name: "Quick Support", count: quick.count, depth: 0, open: open) { shell.toggleFolded(Self.quickSupportGroup) }
                    if open {
                        ForEach(quick) { pc in
                            SwipeRow(id: "qs:" + pc.id, swipes: false, tile: 0) {
                                QuickSupportRow(computer: pc, wayIcon: mode == .favorites) { shell.open(pc.card, .assistant, toast: toaster) }
                            }
                        }
                    }
                }
                if rows.isEmpty && quick.isEmpty { empty }
                ForEach(rows) { row in
                    switch row {
                    case .head(let id, let name, let depth, let count, let open):
                        GroupHead(name: name, count: count, depth: depth, open: open) { shell.toggleFolded(id) }
                    case .record(let rec, _, let depth):
                        SwipeRow(id: rec.id, tile: depth) { recordView(rec) }
                    }
                }
            }
        }
        .overlay(alignment: .bottom) {
            if selection.on { panel(all) }
        }
        // the mark of Quick Support blinks until a list with its computers has been on the screen
        .onChange(of: listsQuickSupport && shell.pageID == nil ? model.quickSupport.map(\.id) : [], initial: true) { _, ids in
            if !ids.isEmpty { model.markQuickSupportSeen() }
        }
    }

    // MARK: rows

    @ViewBuilder private func recordView(_ rec: ListRecord) -> some View {
        if let c = rec.card {
            ConsoleServerRow(card: c, kind: rec.kind) {
                shell.open(c, rec.kind ?? mode.kind ?? .terminal, toast: toaster)
            }
        } else if let w = rec.web {
            WebRecordRow(resource: w, wayIcon: mode == .favorites, nameOnly: true) { openWeb(w) }
        }
    }

    @ViewBuilder private var empty: some View {
        if model.cards.isEmpty && model.loading {
            ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 60)
        } else if model.cards.isEmpty && model.offline {
            EmptyNote(icon: "alert", title: "dash.offline.title", text: "dash.offline.empty", action: ("common.retry", { Task { await model.refresh() } }))
        } else if model.cards.isEmpty {
            EmptyNote(icon: "computer", title: "dash.empty.title", text: "dash.empty.text")
        } else if shell.searching && !shell.query.isEmpty {
            EmptyNote(icon: "search", title: "ui.noResults")
        } else if mode == .favorites {
            EmptyNote(icon: "star", title: "console.noFavorites", text: "console.noFavorites.text")
        } else if mode == .web {
            EmptyNote(icon: "waypoints", title: "console.noWeb", text: "console.noWeb.text")
        } else {
            EmptyNote(icon: "folder", title: shell.folder == nil ? "console.nothing.kind" : "ui.emptyFolder")
        }
    }

    private func openWeb(_ w: WebResource) {
        // a minimized one comes back whatever the list says of it now
        if shell.connections.restore(matching: ConnectionKey(.web, target: String(w.id))) { return }
        guard w.proxyOn, w.online else {
            toaster.show(L(w.online ? "web.proxyOff" : "console.offline.text", w.serverName))
            return
        }
        shell.connections.open(.web(w))
    }

    // MARK: the panel of the select mode

    private func panel(_ all: [ListRecord]) -> some View {
        let by = Dictionary(uniqueKeysWithValues: all.map { ($0.id, $0) })
        func picked(_ ids: [String]) -> [ListRecord] { ids.compactMap { by[$0] } }
        func first(_ ids: [String]) -> ListRecord? { ids.compactMap { by[$0] }.first }
        func finish(_ text: String? = nil) {
            selection.end()
            if let text { toaster.show(text) }
        }
        let copy = PanelAction(icon: mode == .web ? "copy" : "copy", title: L(mode == .web ? "act.copyLink" : "act.copyAddress")) { ids in
            let list = picked(ids).map { $0.web?.address ?? $0.card?.address ?? "" }.filter { !$0.isEmpty }
            UIPasteboard.general.string = list.joined(separator: "\n")
            finish(L("common.copied"))
        }
        let page = PanelAction(icon: "computer", title: L("ctx.page"), single: true) { ids in
            guard let r = first(ids), let id = r.card?.id ?? r.web?.serverId else { return }
            finish()
            shell.openPage(id)
        }

        // without the Devices section there is no page of a device to go to
        let pages = model.hasDevices ? [page] : []

        switch mode {
        case .favorites:
            let open = PanelAction(icon: "terminal", title: L("act.open"), single: true) { ids in
                guard let r = first(ids) else { return }
                finish()
                if let c = r.card { shell.open(c, r.kind ?? .terminal, toast: toaster) } else if let w = r.web { openWeb(w) }
            }
            let off = PanelAction(icon: "star", title: L("act.unfavorite")) { ids in
                let list = picked(ids)
                finish()
                Task {
                    for r in list {
                        if let c = r.card, let k = r.kind { try? await model.setFavorite(serverID: c.id, mode: k.favoriteMode, on: false) }
                        if let w = r.web { try? await model.setWebFavorite(resourceID: w.id, on: false) }
                    }
                }
            }
            return ActionPanel(main: [open], icons: [off], more: pages + [PanelAction(icon: "copy", title: L("act.copyAddress"), run: copy.run)])
        case .terminal, .rdp, .assistant:
            let kind = mode.kind ?? .terminal
            let connect = PanelAction(icon: kind.icon, title: L(mode == .terminal ? "kind.terminal" : mode == .rdp ? "kind.rdp" : "kind.assistant"), single: true) { ids in
                guard let c = first(ids)?.card else { return }
                finish()
                shell.open(c, kind, toast: toaster)
            }
            let fav = PanelAction(icon: "star", title: L("act.favorite")) { ids in
                let list = picked(ids)
                finish(L("act.favorited"))
                Task { for r in list { if let c = r.card { try? await model.setFavorite(serverID: c.id, mode: kind.favoriteMode, on: true) } } }
            }
            return ActionPanel(main: [connect], icons: [fav], more: pages + [copy])
        case .web:
            let open = PanelAction(icon: "globe", title: L("act.open"), single: true) { ids in
                guard let w = first(ids)?.web else { return }
                finish()
                openWeb(w)
            }
            let fav = PanelAction(icon: "star", title: L("act.favorite")) { ids in
                let list = picked(ids).compactMap(\.web)
                // all of them are marked: the mark is taken off; otherwise the rest get it
                let on = !list.allSatisfy(\.favorite)
                finish(L(on ? "act.favorited" : "act.unfavorited"))
                Task { for w in list where w.favorite != on { try? await model.setWebFavorite(resourceID: w.id, on: on) } }
            }
            return ActionPanel(main: [open], icons: [fav, copy], more: pages)
        }
    }
}
