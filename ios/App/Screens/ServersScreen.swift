import LinagerKit
import SwiftUI

/// The servers: each one with its badges and the load it carries. The menu filters them (all, with problems, offline) and narrows them to a folder.
struct ServersScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(Selection.self) private var selection
    @Environment(Toaster.self) private var toaster

    private var records: [ListRecord] { Records.servers(model, filter: shell.filter, query: shell.query) }

    private var isAdmin: Bool { model.session?.role == "admin" }

    var body: some View {
        @Bindable var shell = shell
        let all = records
        let rows = Records.rows(all, model: model, root: shell.folder, collapsed: shell.collapsed)
        let totals = summarize(model.cards)
        VStack(spacing: 0) {
            ScreenHeader(icon: "computer", title: {
                ScreenTitle(text: L("sec.servers"), note: totals.problems > 0 ? L("srv.countProblems", model.cards.count, totals.problems) : "\(model.cards.count)")
            }, trailing: { SearchButton() })
            if shell.searching {
                SearchBar(text: $shell.query, prompt: "dash.search") {
                    withAnimation(Theme.snap) { shell.searching = false; shell.query = "" }
                }
            }
            RecordScroll(bottom: selection.on ? 120 : (shell.connections.minimized.isEmpty ? 40 : 100)) {
                if model.offline && !model.cards.isEmpty { OfflineNote(since: model.updatedAt) }
                if rows.isEmpty { empty }
                ForEach(rows) { row in
                    switch row {
                    case .head(let id, let name, let depth, let count, let open):
                        GroupHead(name: name, count: count, depth: depth, open: open) { shell.toggleFolded(id) }
                    case .record(let rec, _, let depth):
                        if let c = rec.card {
                            SwipeRow(id: rec.id, tile: depth) { ServerCardRow(card: c) { shell.openPage(c.id) } }
                        }
                    }
                }
            }
        }
        .overlay(alignment: .bottom) {
            if selection.on { panel(all) }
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
        } else {
            EmptyNote(icon: "folder", title: shell.folder == nil ? "dash.nothing" : "ui.emptyFolder")
        }
    }

    // MARK: the panel of the select mode

    private func panel(_ all: [ListRecord]) -> some View {
        let by = Dictionary(uniqueKeysWithValues: all.map { ($0.id, $0) })
        func cards(_ ids: [String]) -> [ServerCard] { ids.compactMap { by[$0]?.card } }
        func finish(_ text: String? = nil) {
            selection.end()
            if let text { toaster.show(text) }
        }
        let terminal = PanelAction(icon: "terminal", title: L("kind.terminal"), single: true) { ids in
            guard let c = cards(ids).first else { return }
            finish()
            shell.open(c, .terminal, toast: toaster)
        }
        let reboot = PanelAction(icon: "power", title: L("srv.danger.reboot"), destructive: true, single: true) { ids in
            guard let c = cards(ids).first else { return }
            finish()
            shell.confirm(.reboot, c) {
                do {
                    try await model.reboot(serverID: c.id)
                    toaster.show(L("srv.danger.rebooting", c.name))
                } catch {
                    toaster.show((error as? LinagerError)?.text() ?? error.localizedDescription)
                }
            }
        }
        let fav = PanelAction(icon: "star", title: L("act.favorite")) { ids in
            let list = cards(ids)
            finish(L("act.favorited"))
            Task { for c in list { try? await model.setFavorite(serverID: c.id, mode: ConnectKind.terminal.favoriteMode, on: true) } }
        }
        let page = PanelAction(icon: "computer", title: L("ctx.page"), single: true) { ids in
            guard let c = cards(ids).first else { return }
            finish()
            shell.openPage(c.id)
        }
        let address = PanelAction(icon: "copy", title: L("act.copyAddress")) { ids in
            UIPasteboard.general.string = cards(ids).map(\.address).filter { !$0.isEmpty }.joined(separator: "\n")
            finish(L("common.copied"))
        }
        let name = PanelAction(icon: "copy", title: L("ctx.copyName")) { ids in
            UIPasteboard.general.string = cards(ids).map(\.name).joined(separator: "\n")
            finish(L("common.copied"))
        }
        return ActionPanel(main: [terminal], icons: isAdmin ? [reboot, fav] : [fav], more: [page, address, name])
    }
}
