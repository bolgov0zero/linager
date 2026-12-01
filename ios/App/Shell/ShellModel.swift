import LinagerKit
import SwiftUI

/// The three parts of the application (the section picker of the menu).
enum ShellSection: String, CaseIterable, Hashable {
    case console, servers, settings

    var icon: String {
        switch self {
        case .console: "terminal"
        case .servers: "server"
        case .settings: "sliders"
        }
    }

    var title: LocalizedStringKey {
        switch self {
        case .console: "sec.console"
        case .servers: "sec.servers"
        case .settings: "sec.settings"
        }
    }
}

/// What the console lists: the records that were marked, a way to connect, or the web resources.
enum ConsoleMode: String, CaseIterable, Hashable {
    case favorites, terminal, rdp, assistant, web

    var icon: String {
        switch self {
        case .favorites: "star"
        case .terminal: "terminal"
        case .rdp: "monitor"
        case .assistant: "buoy"
        case .web: "globe"
        }
    }

    var title: LocalizedStringKey {
        switch self {
        case .favorites: "mode.favorites"
        case .terminal: "kind.terminal"
        case .rdp: "kind.rdp"
        case .assistant: "kind.assistant"
        case .web: "mode.web"
        }
    }

    var titleText: String {
        switch self {
        case .favorites: L("mode.favorites")
        case .terminal: L("kind.terminal")
        case .rdp: L("kind.rdp")
        case .assistant: L("kind.assistant")
        case .web: L("mode.web")
        }
    }

    /// The way of connecting this mode stands for (nil: favorites and the web).
    var kind: ConnectKind? {
        switch self {
        case .terminal: .terminal
        case .rdp: .rdp
        case .assistant: .assistant
        default: nil
        }
    }
}

extension ConnectKind {
    /// The name of the way of connecting in the favorites of the server.
    var favoriteMode: String {
        switch self {
        case .terminal: "term"
        case .rdp: "rdp"
        case .assistant: "asst"
        }
    }

    init?(favoriteMode: String) {
        switch favoriteMode {
        case "term": self = .terminal
        case "rdp": self = .rdp
        case "asst": self = .assistant
        default: return nil
        }
    }

    var icon: String {
        switch self {
        case .terminal: "terminal"
        case .rdp: "monitor"
        case .assistant: "buoy"
        }
    }
}

/// The state of the shell: where the person is, what the menu is set to, what is open over it. What is worth keeping for the next start is kept.
@MainActor
@Observable
final class ShellModel {
    private let defaults = UserDefaults.standard

    var section: ShellSection {
        didSet {
            defaults.set(section.rawValue, forKey: "shell.section")
            folder = nil
            query = ""
            searching = false
        }
    }

    var mode: ConsoleMode {
        didSet {
            defaults.set(mode.rawValue, forKey: "shell.mode")
            folder = nil
        }
    }

    var filter: DashboardFilter {
        didSet {
            defaults.set(filter.rawValue, forKey: "shell.filter")
            folder = nil
        }
    }

    /// The folder the lists are narrowed to (nil: all).
    var folder: Int64?
    /// The folders of the tree of the menu that are opened.
    /// The folders opened in the tree of the menu (kept between launches).
    var expanded: Set<Int64> {
        didSet { defaults.set(Console.encode(expanded), forKey: "shell.expanded") }
    }
    /// The folders that are folded in the lists.
    var collapsed: Set<Int64> {
        didSet { defaults.set(Console.encode(collapsed), forKey: "shell.collapsed") }
    }

    var menuOpen = false
    var query = ""
    var searching = false

    /// The server whose page is open (the lists are under it).
    var pageID: String?
    var pageSection: ServerSection = .overview
    /// What the open page knows (its detail, its sections).
    var page: ServerPageModel?

    // what lies over the shell
    var terminal: ServerCard?
    var remote: ServerCard?
    var rdpLogin: ServerCard?
    var rdpPending: RdpTarget?
    var rdp: RdpTarget?
    var web: WebResource?
    /// A dangerous action that waits for the name of the server to be typed, and what to do then.
    var pendingName: DangerRequest?
    var pendingRun: (@MainActor () async -> Void)?

    struct RdpTarget: Identifiable {
        let card: ServerCard
        let params: RdpParams
        var id: String { card.id }
    }

    init() {
        section = ShellSection(rawValue: defaults.string(forKey: "shell.section") ?? "") ?? .console
        mode = ConsoleMode(rawValue: defaults.string(forKey: "shell.mode") ?? "") ?? .terminal
        filter = DashboardFilter(rawValue: defaults.string(forKey: "shell.filter") ?? "") ?? .all
        collapsed = Console.decode(defaults.string(forKey: "shell.collapsed") ?? "")
        expanded = Console.decode(defaults.string(forKey: "shell.expanded") ?? "")
    }

    func toggleFolded(_ id: Int64) {
        withAnimation(Theme.quick) {
            if collapsed.contains(id) { collapsed.remove(id) } else { collapsed.insert(id) }
        }
    }

    func openMenu() { withAnimation(Theme.drawer) { menuOpen = true } }

    /// Slides the main block back. `after` waits first (the time the new page needs to be drawn under the block that is still aside).
    func closeMenu(after delay: Double = 0) {
        guard delay > 0 else {
            withAnimation(Theme.drawer) { menuOpen = false }
            return
        }
        Task { @MainActor in
            try? await Task.sleep(for: .seconds(delay))
            withAnimation(Theme.drawer) { menuOpen = false }
        }
    }

    /// A change of what the main block shows. While the menu is open the change is made first, softly, under the block that is aside, and only
    /// then the block slides back: the person sees the new page appear and the block come to it, not both at once.
    func change(_ apply: () -> Void) {
        if menuOpen {
            withAnimation(Theme.quick) { apply() }
            closeMenu(after: Self.drawLead)
        } else {
            withAnimation(Theme.drawer) { apply() }
        }
    }

    static let drawLead = 0.24

    /// Goes to a part of the application and closes the menu.
    func go(_ s: ShellSection) {
        change {
            pageID = nil
            page = nil
            section = s
        }
    }

    func openPage(_ id: String) {
        withAnimation(Theme.drawer) {
            pageSection = .overview
            page = ServerPageModel(id: id)
            pageID = id
        }
    }

    /// Back to the list of servers. `keepMenu`: the menu stays open (the button of the menu of the page), and shows the menu of the list.
    func closePage(keepMenu: Bool = false) {
        if keepMenu {
            withAnimation(Theme.quick) {
                pageID = nil
                page = nil
            }
            return
        }
        change {
            pageID = nil
            page = nil
        }
    }
}
