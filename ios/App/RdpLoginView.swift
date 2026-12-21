import LinagerKit
import SwiftUI

/// The sign-in to a Windows computer for the remote desktop: the account (typed, or taken from a key of the vault) and the connect button.
/// The password is not kept: it goes into the connection and is gone with it. Only the login is remembered, per computer.
struct RdpLoginSheet: View {
    let card: ServerCard
    let onConnect: (RdpParams) -> Void

    var body: some View { RdpLoginForm(card: card, onConnect: onConnect).popHost() }
}

private struct RdpLoginForm: View {
    let card: ServerCard
    let onConnect: (RdpParams) -> Void
    @Environment(PopCenter.self) private var pop
    @Environment(VaultModel.self) private var vault
    @Environment(LockModel.self) private var lock
    @Environment(\.dismiss) private var dismiss
    @State private var login = ""
    @State private var password = ""
    @State private var domain = ""
    @State private var fromKey: String?
    /// The sound of the computer: off every time (it is agreed with the connection, so it is chosen here, not remembered).
    @State private var sound = false

    private var loginKey: String { "rdp.login.\(card.id)" }
    private var ready: Bool { !login.trimmingCharacters(in: .whitespaces).isEmpty && !password.isEmpty }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                HStack {
                    VStack(alignment: .leading, spacing: 2) {
                        Text("rdp.title").font(.ub(22, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg)
                        Text(verbatim: card.name).font(.ub(14)).foregroundStyle(Theme.mute)
                    }
                    Spacer()
                    IconButton(icon: "x", label: "common.cancel") { dismiss() }
                }
                InputField(title: "rdp.login", text: $login, content: .username, submitLabel: .next)
                InputField(title: "rdp.password", text: $password, secure: true, content: .password, submitLabel: .next)
                InputField(title: "rdp.domain", text: $domain, submit: { if ready { connect() } }, submitLabel: .go)
                Text(fromKey.map { L("rdp.fromKey.used", $0) } ?? L("rdp.hint")).font(.ub(12.5)).foregroundStyle(Theme.mute)
                ToggleRow(title: "rdp.sound", isOn: $sound)
                Text("rdp.sound.hint").font(.ub(12.5)).foregroundStyle(Theme.mute)
                SecondaryButton(title: "rdp.fromKey", icon: "key") { openKeys() }
                PrimaryButton(title: "rdp.connect", enabled: ready, action: connect)
            }
            .padding(20)
        }
        .scrollIndicators(.hidden)
        .scrollDismissesKeyboard(.interactively)
        .background(Theme.bg.ignoresSafeArea())
        .presentationCornerRadius(30)
        .presentationDetents([.large])
        .onAppear { login = UserDefaults.standard.string(forKey: loginKey) ?? "" }
    }

    /// The keys as a menu over the form. With the vault locked and Face ID on, the face is asked for at once.
    private func openKeys() {
        let show = {
            pop.show(.topCenter, width: 360) {
                RdpKeysPop(card: card) { e in
                    login = e.login
                    domain = e.domain
                    password = e.password
                    fromKey = e.name
                }
            }
        }
        guard vault.state == .locked, vault.faceIDOn else { show(); return }
        Task {
            await vault.unlockWithFaceID(context: lock.authenticated)
            show()
        }
    }

    private func connect() {
        let name = login.trimmingCharacters(in: .whitespaces)
        UserDefaults.standard.set(name, forKey: loginKey)
        // the computer is asked for the size of the screen of the phone in landscape (a wide one), so that the picture fills it
        let screen = UIScreen.main.bounds.size
        let long = max(screen.width, screen.height), short = min(screen.width, screen.height)
        let ratio = max(1.5, min(2.2, (long - 2 * 59) / short))
        let width = Int((720 * ratio / 4).rounded()) * 4
        let host = card.address.isEmpty ? card.name : card.address
        onConnect(RdpParams(username: name, password: password, domain: domain.trimmingCharacters(in: .whitespaces),
                            destination: "\(host):3389", width: width, height: 720, sound: sound))
    }
}
