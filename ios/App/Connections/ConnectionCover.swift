import LinagerKit
import SwiftUI
import UIKit

extension EnvironmentValues {
    /// Minimizes the connection whose screen this is.
    @Entry var minimizeConnection: @MainActor @Sendable () -> Void = {}
}

/// The screen of a connection over the shell: it goes into the corner of the dock when it is minimized and grows out of it when it comes
/// back, and it is covered by the lock of the application as the rest of it is.
struct ConnectionCover: View {
    let connection: LiveConnection
    @Environment(ShellModel.self) private var shell
    @Environment(LockModel.self) private var lock
    @State private var away: Bool
    @State private var leaving = false

    /// Where the button of the dock stands.
    private static let corner = UnitPoint(x: 0.87, y: 0.9)

    init(connection: LiveConnection, arriving: Bool) {
        self.connection = connection
        _away = State(initialValue: arriving)
    }

    var body: some View {
        screen
            .environment(\.minimizeConnection) { minimize() }
            // a presented screen lies over the lock of the root, so it has its own
            .overlay { if lock.locked || lock.covering { LockOverlay() } }
            .scaleEffect(away ? 0.06 : 1, anchor: Self.corner)
            .opacity(away ? 0 : 1)
            // on its way into the corner the screen takes no more touches
            .allowsHitTesting(!leaving)
            .presentationBackground(.clear)
            .onAppear {
                guard away, !leaving else { return }
                shell.connections.arrived()
                withAnimation(.snappy(duration: 0.36)) { away = false }
            }
            .onDisappear { shell.connections.screenGone(connection) }
            .onChange(of: lock.locked) { _, locked in if locked { hideKeyboard() } }
    }

    @ViewBuilder private var screen: some View {
        switch connection.content {
        case .terminal(let card): TerminalScreen(connection: connection, card: card)
        case .rdp(let card, let params): RemoteScreen(connection: connection, card: card, rdp: params)
        case .assistant(let card, let session): RemoteScreen(connection: connection, card: card, session: session)
        case .web(let resource): WebScreen(connection: connection, resource: resource)
        }
    }

    private func hideKeyboard() {
        connection.keyboardWanted = false
        UIApplication.shared.sendAction(#selector(UIResponder.resignFirstResponder), to: nil, from: nil, for: nil)
    }

    private func minimize() {
        guard !leaving else { return }
        leaving = true
        shell.connections.keep(connection)
        hideKeyboard()
        Task {
            if connection.remote != nil {
                // the phone turns back first, then the screen goes into the corner
                Orientation.portrait()
                try? await Task.sleep(for: .milliseconds(450))
            }
            withAnimation(.snappy(duration: 0.34)) {
                away = true
            } completion: {
                shell.connections.shelve(connection)
            }
        }
    }
}
