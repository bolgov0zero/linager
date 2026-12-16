import LinagerKit
import SwiftUI
import UIKit

/// The three parts of the application (the section picker of the menu).
enum ShellSection: String, CaseIterable, Hashable {
    case console, servers, settings

    var icon: String {
        switch self {
        case .console: "terminal"
        case .servers: "computer"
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

extension ShellSection {
    /// The parts the account has: an auditor only looks at the devices, an operator has them only when the section was given.
    @MainActor static func allowed(_ model: AppModel) -> [ShellSection] {
        if model.session?.role == "auditor" { return [.servers, .settings] }
        return model.hasDevices ? allCases : [.console, .settings]
    }
}

/// The pages the list of the Settings leads to.
enum SettingsPage: Hashable {
    case about, profile, keys, keyboard, ddns, assistant, servers, users, snippets, access, devices, warnings, health, updates, journal

    /// The pages of the administration: the menu of the Settings leads to them, the list of the Settings does not.
    static let server: [SettingsPage] = [.users, .snippets, .access, .devices, .warnings, .health, .updates, .journal]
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
        case .web: "waypoints"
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

    /// The page of the Settings that is open (nil: the list). The menu of the Settings leads to these as well.
    var settingsPage: SettingsPage?
    /// The updates of the server and of the agents (administrators): kept here because the row of the Settings and the menu show what waits.
    let updates = UpdatesModel()
    let users = UsersModel()
    let snippets = SnippetsModel()
    let access = AccessModel()
    let devices = DevicesModel()
    let warnings = WarningsModel()
    let health = HealthModel()
    let journal = JournalModel()

    var menuOpen = false
    /// The open menu of a page of a server shows its icons alone.
    var menuCompact = false
    /// Counts the times a drag has opened the whole menu of a server: the icon of the section on the screen hops.
    var menuBloom = 0
    /// The width of the menu of a server open as its icons alone.
    static let menuRail: CGFloat = 62
    var query = ""
    var searching = false

    /// The server whose page is open (the lists are under it).
    var pageID: String?
    var pageSection: ServerSection = .overview
    /// How far the sections of the server have slid away over the menu of the application, 0...1.
    var serverSlide: CGFloat = 0
    /// What the open page knows (its detail, its sections).
    var page: ServerPageModel?

    // what lies over the shell
    /// The connections: the one on the screen and the minimized ones.
    let connections = Connections.shared
    /// The account the next terminal starts as (the users page opens a shell as one of them); empty: the default one.
    var terminalUser = ""
    /// The Windows session the next Assistant looks at ("console" or its number).
    var assistantSession = "console"
    var rdpLogin: ServerCard?
    var rdpPending: RdpTarget?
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
        #if DEBUG
        // to look at a page of the Settings without a finger: LINAGER_PAGE=updates in the environment of the launch (the demo build)
        if let name = ProcessInfo.processInfo.environment["LINAGER_PAGE"] {
            settingsPage = ["about": .about, "profile": .profile, "warnings": .warnings, "keys": .keys, "keyboard": .keyboard, "users": .users, "snippets": .snippets, "access": .access, "devices": .devices, "updates": .updates, "journal": .journal][name]
            if settingsPage != nil { section = .settings }
        }
        // the page of a server: LINAGER_SERVER=web-01:docker
        if let target = ProcessInfo.processInfo.environment["LINAGER_SERVER"]?.split(separator: ":").map(String.init), let id = target.first {
            section = .servers
            pageID = id
            page = ServerPageModel(id: id)
            pageSection = target.count > 1 ? ServerSection(rawValue: target[1]) ?? .overview : .overview
        }
        // and a sheet of it: LINAGER_SHEET=users.new, users.user3, users.access3, snippets.edit1, snippets.order, access.apply, access.test, access.tab, devices.device5, devices.enable
        if let what = ProcessInfo.processInfo.environment["LINAGER_SHEET"] {
            Task { @MainActor in
                try? await Task.sleep(for: .seconds(3))
                switch what {
                case "users.new": users.sheet = .new
                case "users.user3": users.sheet = .user(3)
                case "users.access3": users.sheet = .access(3)
                case "snippets.edit1": snippets.sheet = .edit(snippets.items.first)
                case "snippets.order": snippets.ordering = true
                case "access.apply": access.sheet = .apply
                case "access.test": access.sheet = .test
                case "access.add": access.sheet = .add
                case "access.tab": access.tab = .log
                case "access.entry": access.sheet = .entry("home.example.duckdns.org")
                case "devices.device5": devices.sheet = .device(5)
                case "devices.enable": devices.sheet = .enable
                default: break
                }
            }
        }
        #endif
    }

    func toggleFolded(_ id: Int64) {
        withAnimation(Theme.quick) {
            if collapsed.contains(id) { collapsed.remove(id) } else { collapsed.insert(id) }
        }
    }

    func openMenu() {
        withAnimation(Theme.drawer) {
            menuCompact = false
            menuOpen = true
        }
    }

    /// Where the way back leads from the screen: the list of servers from a page, the list of the Settings from one of its pages. nil: nowhere.
    var back: (() -> Void)? {
        if pageID != nil { return { self.closePage() } }
        if section == .settings && settingsPage != nil { return { self.settingsPage = nil } }
        return nil
    }

    /// The way back once the page has gone off the screen by the swipe: nothing moves any more.
    func backNow() {
        if pageID != nil {
            pageID = nil
            page = nil
        } else if section == .settings {
            settingsPage = nil
        }
    }

    /// The menu has a rail of icons: the sections of a server, the pages of the Settings.
    var hasRail: Bool { pageID != nil || section == .settings }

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

    /// Opens a page of the Settings (from anywhere) and closes the menu.
    func openSettingsPage(_ page: SettingsPage?) {
        change {
            pageID = nil
            self.page = nil
            section = .settings
            settingsPage = page
        }
    }

    /// Goes to a part of the application and closes the menu.
    func go(_ s: ShellSection) {
        change {
            pageID = nil
            page = nil
            if s != section { settingsPage = nil }
            section = s
        }
    }

    func openPage(_ id: String) {
        // the list stays under the page: its keyboard must not stay over it
        UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
        serverSlide = 0
        withAnimation(Theme.drawer) {
            pageSection = .overview
            page = ServerPageModel(id: id)
            pageID = id
        }
    }

    /// Back to the list of servers. `keepMenu`: the menu stays open (the button of the menu of the page), and shows the menu of the list.
    /// The sections of the server slide all the way out and the page closes, or they come back.
    func leaveServerMenu(_ leave: Bool = true) {
        guard leave else {
            withAnimation(Theme.drawer) { serverSlide = 0 }
            return
        }
        // the layer stays out until another page is opened: it is gone from sight before it is gone from the tree
        withAnimation(Theme.drawer, completionCriteria: .logicallyComplete) {
            menuCompact = false
            serverSlide = 1
        } completion: {
            self.closePage(keepMenu: true)
        }
    }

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
