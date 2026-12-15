import LinagerKit
import SwiftUI

/// The first screen: the address of the server. The certificate is read and compared before anything is kept.
struct ConnectView: View {
    @Environment(AppModel.self) private var model
    @State private var address = ""
    @State private var port = ""
    @FocusState private var focus: Field?

    private enum Field { case address, port }

    var body: some View {
        AuthPage {
            // a phone that has servers adds one more: the way back leads to the server that was open
            if !model.servers.isEmpty {
                HStack {
                    Button { Task { await model.cancelAddingServer() } } label: {
                        HStack(spacing: 6) {
                            Icon("left", 18)
                            Text("srv.addBack").font(.ub(16))
                        }
                        .foregroundStyle(Theme.accentT).padding(.vertical, 8)
                    }
                    .buttonStyle(.plain)
                    Spacer()
                }
            }
            AuthLogo(subtitle: "connect.subtitle")
            VStack(spacing: 10) {
                InputField(title: "connect.addressPlaceholder", text: $address, keyboard: .URL, content: .URL, submit: { focus = .port }, submitLabel: .next)
                    .focused($focus, equals: .address)
                InputField(title: "connect.portPlaceholder", text: $port, keyboard: .numberPad)
                    .focused($focus, equals: .port)
            }
            Text("connect.portHint").font(.ub(12.5)).foregroundStyle(Theme.mute)
            if let e = model.connectError { FormNote(text: e.text()).textSelection(.enabled) }
            PrimaryButton(title: LocalizedStringKey(model.probing ? "connect.checking" : "connect.button"), busy: model.probing,
                          enabled: !address.trimmingCharacters(in: .whitespaces).isEmpty, action: submit)
        }
        .sheet(item: Binding(get: { model.pending }, set: { if $0 == nil { model.cancelTrust() } })) { pending in
            TrustSheet(pending: pending)
        }
    }

    private func submit() {
        focus = nil
        Task { await model.connect(address: address, port: port) }
    }
}

/// The certificate of a server that is not known yet. Nothing is kept until the person has compared the fingerprint with the one
/// the server shows (the installer, Settings, Connection) and confirms.
struct TrustSheet: View {
    let pending: PendingTrust
    @Environment(AppModel.self) private var model
    @State private var copied = false

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                Text("trust.title").font(.ub(24, .bold, relativeTo: .title)).foregroundStyle(Theme.fg)
                Text(L("trust.text", pending.endpoint.display)).font(.ub(14.5)).foregroundStyle(Theme.fg2)
                FingerprintView(fingerprint: pending.fingerprint)
                SecondaryButton(title: LocalizedStringKey(copied ? "common.copied" : "common.copy"), icon: copied ? "check" : "copy") {
                    UIPasteboard.general.string = pending.fingerprint
                    copied = true
                }
                PrimaryButton(title: "trust.confirm") { model.trust() }.padding(.top, 4)
                Button { model.cancelTrust() } label: {
                    Text("common.cancel").font(.ub(16)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).frame(height: 44)
                }
                .buttonStyle(.plain)
            }
            .padding(24)
        }
        .background(Theme.bg.ignoresSafeArea())
        .presentationDetents([.medium, .large])
        .presentationCornerRadius(30)
        .presentationDragIndicator(.visible)
    }
}

// MARK: shared parts of the screens before the shell

/// A screen of the first run: the page, the column in the middle, the keyboard that scrolls it.
struct AuthPage<Content: View>: View {
    @ViewBuilder let content: () -> Content

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 14) {
                content()
            }
            .frame(maxWidth: 460)
            .padding(.horizontal, 24)
            .padding(.top, 40)
            .padding(.bottom, 30)
            .frame(maxWidth: .infinity)
        }
        .scrollIndicators(.hidden)
        .scrollDismissesKeyboard(.interactively)
        .background(Theme.bg.ignoresSafeArea())
    }
}

/// The logo and the name over a form.
struct AuthLogo: View {
    var subtitle: LocalizedStringKey?

    var body: some View {
        VStack(spacing: 6) {
            Image("Logo").resizable().interpolation(.none).frame(width: 84, height: 84)
                .clipShape(RoundedRectangle(cornerRadius: 22, style: .continuous))
                .accessibilityHidden(true)
            Text("Linager").font(.ub(32, .bold, relativeTo: .largeTitle)).foregroundStyle(Theme.fg).padding(.top, 8)
            if let subtitle { Text(subtitle).font(.ub(15)).foregroundStyle(Theme.mute).multilineTextAlignment(.center) }
        }
        .frame(maxWidth: .infinity)
        .padding(.bottom, 14)
    }
}
