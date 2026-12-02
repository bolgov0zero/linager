import LinagerKit
import SwiftUI

/// The sign-in a web resource asks for itself (HTTP Basic or Digest): the name and the password, typed or taken from a key of the vault.
/// Nothing is kept on the phone: the credential lives while the screen of the resource is open.
struct WebAuthSheet: View {
    let resource: WebResource
    let prompt: WebAuthPrompt
    let auth: WebAuth

    var body: some View { WebAuthForm(resource: resource, prompt: prompt, auth: auth).popHost() }
}

private struct WebAuthForm: View {
    let resource: WebResource
    let prompt: WebAuthPrompt
    let auth: WebAuth
    @Environment(PopCenter.self) private var pop
    @Environment(VaultModel.self) private var vault
    @Environment(LockModel.self) private var lock
    @State private var user = ""
    @State private var password = ""
    @State private var fromKey: String?

    private var ready: Bool { !user.isEmpty }

    /// The host of the resource, with the realm it names when it names one.
    private var who: String {
        let host = resource.target?.host ?? resource.address
        return prompt.realm.isEmpty ? host : "\(host) (\(prompt.realm))"
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                HStack {
                    VStack(alignment: .leading, spacing: 2) {
                        Text("web.auth.title").font(.ub(22, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg)
                        Text(verbatim: resource.name).font(.ub(14)).foregroundStyle(Theme.mute)
                    }
                    Spacer()
                    IconButton(icon: "x", label: "common.cancel") { auth.cancel(prompt.id) }
                }
                Text(L("web.auth.asks", who)).font(.ub(14)).foregroundStyle(Theme.mute)
                if prompt.wrong { FormNote(text: L("web.auth.wrong"), tone: .warn) }
                InputField(title: "web.auth.user", text: $user, content: .username, submitLabel: .next)
                InputField(title: "web.auth.password", text: $password, secure: true, content: .password, submit: { if ready { signIn() } }, submitLabel: .go)
                if let fromKey { Text(L("rdp.fromKey.used", fromKey)).font(.ub(12.5)).foregroundStyle(Theme.mute) }
                SecondaryButton(title: "rdp.fromKey", icon: "key") { openKeys() }
                PrimaryButton(title: "web.keys.signin", enabled: ready, action: signIn)
            }
            .padding(20)
        }
        .scrollIndicators(.hidden)
        .scrollDismissesKeyboard(.interactively)
        .background(Theme.bg.ignoresSafeArea())
        .presentationCornerRadius(30)
        .presentationDetents([.large])
        .interactiveDismissDisabled()
    }

    /// The keys as a menu over the form. With the vault locked and Face ID on, the face is asked for at once.
    private func openKeys() {
        let show = {
            pop.show(.topCenter, width: 360) {
                WebAuthKeysPop(resource: resource) { e in
                    user = e.account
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

    private func signIn() { auth.submit(prompt.id, user: user, password: password) }
}
