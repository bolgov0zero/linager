import LinagerKit
import Observation
import SwiftTerm
import SwiftUI
import UIKit
import WebKit

/// One open connection: what it connects to and everything that must live while it is minimized (the model, the view that draws it, the
/// look of its screen). The screen of a connection is built anew every time it comes back and takes all of this from here.
@MainActor
@Observable
final class LiveConnection: Identifiable, ShelvedConnection {
    enum Content {
        case terminal(ServerCard)
        case rdp(ServerCard, RdpParams)
        case assistant(ServerCard, session: String)
        case web(WebResource)
    }

    nonisolated let id = UUID()
    nonisolated let content: Content
    /// What the connection was asked for: the account of the terminal, the Windows session of the Assistant.
    @ObservationIgnored let requested: String

    // the terminal
    let terminal: TerminalModel?
    @ObservationIgnored var terminalView: SwiftTerm.TerminalView?
    @ObservationIgnored var terminalCoordinator: TerminalRepresentable.Coordinator?

    // the remote screen
    let remote: RemoteModel?
    @ObservationIgnored var surface: RemoteSurfaceView?
    var folded = false
    var autoFolded = false
    var fab: CGPoint?
    var selectMode = false
    var keyboardWanted = false

    // the web resource
    let web: WebSession?

    init(_ content: Content, user: String = "") {
        self.content = content
        var terminal: TerminalModel?
        var remote: RemoteModel?
        var web: WebSession?
        var requested = ""
        switch content {
        case .terminal:
            terminal = TerminalModel()
            requested = user
        case .rdp:
            remote = RemoteModel()
        case .assistant(_, let session):
            remote = RemoteModel()
            requested = session == "console" ? "" : session
        case .web(let resource):
            web = WebSession(resource: resource)
        }
        self.terminal = terminal
        self.remote = remote
        self.web = web
        self.requested = requested
    }

    nonisolated var type: ConnectionType {
        switch content {
        case .terminal: .terminal
        case .rdp: .rdp
        case .assistant: .assistant
        case .web: .web
        }
    }

    nonisolated var target: String {
        switch content {
        case .terminal(let c), .rdp(let c, _), .assistant(let c, _): c.id
        case .web(let w): String(w.id)
        }
    }

    /// The account of the terminal is the one it runs as now (another one may have been chosen on its screen).
    private var variant: String {
        guard let terminal else { return requested }
        return terminal.user.isEmpty && terminal.isNew ? requested : terminal.user
    }

    nonisolated var key: ConnectionKey {
        MainActor.assumeIsolated { ConnectionKey(type, target: target, variant: variant) }
    }

    var icon: String {
        switch type {
        case .terminal: "terminal"
        case .rdp: "monitor"
        case .assistant: "buoy"
        case .web: "globe"
        }
    }

    var typeName: String {
        switch type {
        case .terminal: L("kind.terminal")
        case .rdp: L("kind.rdp")
        case .assistant: L("kind.assistant")
        case .web: L("mode.web")
        }
    }

    /// The name beside the button of the dock: the server; for a web resource its own name.
    var title: String {
        switch content {
        case .terminal(let c), .rdp(let c, _), .assistant(let c, _): c.name
        case .web(let w): w.name
        }
    }

    /// The small line under the name: the connection broke, the account of a terminal, the server a web resource goes through.
    var note: String? {
        if isLost { return L("dock.lost") }
        if let terminal, !terminal.user.isEmpty { return terminal.user }
        if case .web(let w) = content, !w.serverName.isEmpty { return L("web.via", w.serverName) }
        return nil
    }

    /// The connection is no longer there (it broke, it was refused, the shell ended).
    var isLost: Bool {
        if let terminal { return terminal.isOver }
        if let remote { return remote.isOver }
        return web?.isOver ?? false
    }

    /// Ends the connection for good.
    func close() {
        terminal?.close()
        remote?.close()
        web?.close()
        terminalView = nil
        terminalCoordinator = nil
        surface = nil
    }
}

/// The connections of the application: the one on the screen and the minimized ones.
@MainActor
@Observable
final class Connections {
    /// One for the application: they outlive the screens and end when the person leaves the server.
    static let shared = Connections()

    /// The connection whose screen is open.
    var active: LiveConnection?
    private(set) var shelf = ConnectionShelf<LiveConnection>()
    /// The list of the dock is out.
    var dockOpen = false
    /// The connection that is being opened comes back from the dock: its screen grows out of the corner.
    @ObservationIgnored private(set) var arriving = false
    /// The connections that are being minimized now: their screen goes away and they live on.
    @ObservationIgnored private var kept: Set<UUID> = []
    @ObservationIgnored private var observers: [any NSObjectProtocol] = []

    let background = BackgroundWork()

    var minimized: [LiveConnection] { shelf.items }

    init() {
        let center = NotificationCenter.default
        observers = [
            center.addObserver(forName: UIApplication.didEnterBackgroundNotification, object: nil, queue: .main) { [weak self] _ in
                MainActor.assumeIsolated { self?.enteredBackground() }
            },
            center.addObserver(forName: UIApplication.didBecomeActiveNotification, object: nil, queue: .main) { [weak self] _ in
                MainActor.assumeIsolated { self?.becameActive() }
            },
        ]
        watch()
        // the DDNS update is held in the background by the same location as the connections
        DdnsModel.shared.onActiveChange = { [weak self] on in self?.background.update(ddns: on) }
    }

    private var all: [LiveConnection] { (active.map { [$0] } ?? []) + shelf.items.filter { $0 !== active } }

    // MARK: opening and closing

    /// Brings back the minimized connection that answers `content`; false when there is none.
    func restore(matching key: ConnectionKey) -> Bool {
        guard let found = shelf.match(key) else { return false }
        restore(found)
        return true
    }

    func open(_ content: LiveConnection.Content, user: String = "") {
        let new = LiveConnection(content, user: user)
        if restore(matching: new.key) { return }
        dockOpen = false
        arriving = false
        active = new
    }

    /// The minimized connection comes back to the screen.
    func restore(_ connection: LiveConnection) {
        guard active == nil else { return }
        dockOpen = false
        shelf.remove(connection)
        kept.remove(connection.id)
        connection.remote?.setPaused(false)
        arriving = true
        var transaction = Transaction()
        transaction.disablesAnimations = true
        withTransaction(transaction) { active = connection }
    }

    func arrived() { arriving = false }

    /// The first half of minimizing: from now on the screen may go away and the connection stays.
    func keep(_ connection: LiveConnection) { kept.insert(connection.id) }

    /// The second half: the screen has gone into the corner.
    func shelve(_ connection: LiveConnection) {
        connection.remote?.setPaused(true)
        shelf.put(connection)
        var transaction = Transaction()
        transaction.disablesAnimations = true
        withTransaction(transaction) { active = nil }
    }

    /// The screen of a connection has gone: unless it was minimized, the connection ends with it.
    func screenGone(_ connection: LiveConnection) {
        guard !kept.contains(connection.id) else { return }
        connection.close()
    }

    /// Closes a minimized connection (the swipe of the dock).
    func drop(_ connection: LiveConnection) {
        shelf.remove(connection)
        kept.remove(connection.id)
        connection.close()
        if shelf.isEmpty { dockOpen = false }
    }

    /// The person left the server.
    func closeAll() {
        all.forEach { $0.close() }
        shelf.removeAll()
        kept = []
        active = nil
        dockOpen = false
        background.update(connections: 0)
    }

    // MARK: the background

    /// The location runs while there is a connection to hold: it must be started with the application in front.
    private func watch() {
        withObservationTracking {
            background.update(connections: all.filter { !$0.isLost }.count)
        } onChange: { [weak self] in
            Task { @MainActor in self?.watch() }
        }
    }

    private func enteredBackground() {
        let holding = background.holding
        for c in all {
            c.terminal?.enteredBackground(holding: holding)
            c.remote?.setPaused(true)
        }
    }

    private func becameActive() {
        for c in all { c.terminal?.becameActive() }
        active?.remote?.setPaused(false)
        background.refresh()
    }
}
