import LinagerKit
import SwiftUI

/// A record of a list of the console or of the servers: a server (with the way it is opened when it comes from the favorites), or a web resource.
struct ListRecord: Identifiable, Hashable {
    let id: String
    let folder: Int64?
    let card: ServerCard?
    let web: WebResource?
    /// The way a favorite is opened.
    let kind: ConnectKind?

    static func server(_ c: ServerCard, kind: ConnectKind? = nil) -> ListRecord {
        ListRecord(id: kind.map { c.id + ":" + $0.favoriteMode } ?? c.id, folder: c.folderId, card: c, web: nil, kind: kind)
    }

    static func resource(_ w: WebResource) -> ListRecord {
        ListRecord(id: "w:\(w.id)", folder: w.folderId, card: nil, web: w, kind: nil)
    }
}

/// What the lists show, before the folder is chosen: the same for the screen and for the menu, whose tree counts these records.
@MainActor
enum Records {
    /// The modes of the picker of the menu, in its order: the ones this account may use and that have something to list (a device that
    /// opens that way, a resource). The favorites stay. Until the lists are read, an empty one hides nothing.
    static func modes(_ model: AppModel) -> [ConsoleMode] {
        ConsoleMode.allCases.filter { m in
            guard m != .favorites, model.session != nil else { return true }
            switch m {
            case .favorites: return true
            case .terminal: return model.canUseTerminal && (!model.listsRead || model.cards.contains(where: ConnectKind.terminal.offers))
            case .rdp: return model.canUseDesktop && (!model.listsRead || model.cards.contains(where: ConnectKind.rdp.offers))
            case .assistant:
                guard model.canUseAssistant || model.canUseQuickSupport else { return false }
                return !model.listsRead || (model.canUseAssistant && model.cards.contains(where: ConnectKind.assistant.offers))
                    || (model.canUseQuickSupport && !model.quickSupport.isEmpty)
            case .web: return !model.listsRead || !model.webResources.isEmpty
            }
        }
    }

    static func console(_ model: AppModel, mode: ConsoleMode, query: String) -> [ListRecord] {
        let q = query.trimmingCharacters(in: .whitespaces)
        let folders = Dictionary(uniqueKeysWithValues: model.folders.map { ($0.id, $0.name) })
        func hit(_ name: String, _ extra: String...) -> Bool {
            q.isEmpty || name.localizedCaseInsensitiveContains(q) || extra.contains { $0.localizedCaseInsensitiveContains(q) }
        }
        switch mode {
        case .favorites:
            return model.favorites.compactMap { f -> ListRecord? in
                guard let kind = ConnectKind(favoriteMode: f.mode), let c = model.cards.first(where: { $0.id == f.serverId }), kind.offers(c) else { return nil }
                guard hit(c.name, c.address, c.os, c.folderId.flatMap { folders[$0] } ?? "") else { return nil }
                return .server(c, kind: kind)
            } + model.webResources.filter { $0.favorite && hit($0.name, $0.address, $0.serverName, $0.folderId.flatMap { folders[$0] } ?? "") }.map { .resource($0) }
        case .terminal, .rdp, .assistant:
            guard let kind = mode.kind else { return [] }
            // an operator of Quick Support only has no servers to open this way
            if kind == .assistant, model.session != nil, !model.canUseAssistant { return [] }
            return model.cards.filter { kind.offers($0) && hit($0.name, $0.address, $0.os, $0.folderId.flatMap { folders[$0] } ?? "") }.map { .server($0) }
        case .web:
            return model.webResources.filter { hit($0.name, $0.address, $0.serverName, $0.folderId.flatMap { folders[$0] } ?? "") }.map { .resource($0) }
        }
    }

    static func servers(_ model: AppModel, filter: DashboardFilter, query: String) -> [ListRecord] {
        Dashboard.visible(model.cards, filter: filter, query: query, folder: nil, folders: model.folders, order: .dashboard).map { .server($0) }
    }

    /// The records laid out by the tree of folders.
    static func rows(_ records: [ListRecord], model: AppModel, root: Int64?, collapsed: Set<Int64>) -> [FolderRow<ListRecord>] {
        FolderRows.build(items: records, folderOf: \.folder, idOf: \.id, folders: model.folders, root: root, collapsed: collapsed, looseName: L("list.noFolder"))
    }
}

// MARK: opening

extension ShellModel {
    /// Opens a server the way asked for. A connection of this kind that is minimized comes back instead of a second one; a server that
    /// does not answer is told, not opened.
    func open(_ card: ServerCard, _ kind: ConnectKind, toast: Toaster) {
        // the account or the session that was asked for is for this opening only
        let user = terminalUser, session = assistantSession
        terminalUser = ""
        assistantSession = "console"
        let key: ConnectionKey
        switch kind {
        case .terminal: key = ConnectionKey(.terminal, target: card.id, variant: user)
        case .rdp: key = ConnectionKey(.rdp, target: card.id)
        case .assistant: key = ConnectionKey(.assistant, target: card.id, variant: session == "console" ? "" : session)
        }
        if connections.restore(matching: key) { return }
        guard card.online else {
            toast.show(L("console.offline.text", card.name))
            return
        }
        switch kind {
        case .terminal: connections.open(.terminal(card), user: user)
        case .assistant: connections.open(.assistant(card, session: session))
        case .rdp: rdpLogin = card
        }
    }
}
