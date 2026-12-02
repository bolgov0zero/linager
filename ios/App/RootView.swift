import LinagerKit
import SwiftUI

struct RootView: View {
    @Environment(AppModel.self) private var model
    @Environment(LockModel.self) private var lock
    @Environment(VaultModel.self) private var vault
    @State private var showPinAlert = false
    @State private var showPinSheet = false

    var body: some View {
        ZStack {
            Theme.bg.ignoresSafeArea()
            switch model.screen {
            case .launching: Splash()
            case .connect: ConnectView()
            case .login: LoginView()
            case .waiting: WaitingView()
            case .dashboard: Shell()
            }
            if lock.locked || lock.covering { LockOverlay() }
        }
        .popHost()
        .animation(.easeOut(duration: 0.25), value: model.screen)
        .animation(.easeOut(duration: 0.2), value: lock.locked || lock.covering)
        .onChange(of: model.pinProblem) { _, new in showPinAlert = new != nil }
        // the keys are forgotten and the connections end when the person leaves the server (a sign-out, a forgotten server)
        .onChange(of: model.screen) { _, new in
            if new != .dashboard { Connections.shared.closeAll() }
            if new != .dashboard { vault.lock() } else { Task { await vault.autoOpen(context: lock.authenticated) } }
        }
        .alert("pin.title", isPresented: $showPinAlert) {
            Button("pin.show") { showPinSheet = true }
            Button("common.cancel", role: .cancel) { model.dismissPinProblem() }
            Button("pin.forget", role: .destructive) { Task { await model.forgetServer() } }
        } message: {
            Text("pin.text")
        }
        .sheet(isPresented: $showPinSheet, onDismiss: { if model.pinProblem != nil { model.dismissPinProblem() } }) { PinChangeSheet() }
    }
}

/// The picture while the saved server is being read.
struct Splash: View {
    var body: some View {
        Image("Logo").resizable().scaledToFit().frame(width: 96, height: 96)
            .clipShape(RoundedRectangle(cornerRadius: 24, style: .continuous))
            .accessibilityHidden(true)
    }
}
