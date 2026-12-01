import LinagerKit
import LocalAuthentication
import SwiftUI

/// The two actions that cannot be taken back: to restart the server and to remove it from Linager.
enum DangerKind: Identifiable {
    case reboot, delete
    var id: Self { self }
}

/// A dangerous action of one server that waits for the person to confirm it.
struct DangerRequest: Identifiable {
    let id = UUID()
    let kind: DangerKind
    let card: ServerCard
}

/// Whether the person is there: Face ID or Touch ID when the phone has them, at once, with no question before. Without them (or when the
/// person chooses it on the prompt) the name of the server has to be typed, as in the desktop application.
@MainActor
enum Presence {
    enum Result { case confirmed, cancelled, needsName }

    static func check(reason: String) async -> Result {
        let context = LAContext()
        context.localizedFallbackTitle = L("danger.useName")
        var error: NSError?
        guard context.canEvaluatePolicy(.deviceOwnerAuthenticationWithBiometrics, error: &error) else { return .needsName }
        do {
            return try await context.evaluatePolicy(.deviceOwnerAuthenticationWithBiometrics, localizedReason: reason) ? .confirmed : .cancelled
        } catch let e as LAError {
            switch e.code {
            case .userCancel, .systemCancel, .appCancel: return .cancelled
            default: return .needsName // the name instead of the face: the fallback button, no face enrolled, too many tries
            }
        } catch {
            return .needsName
        }
    }
}

extension ShellModel {
    /// Asks for a dangerous action: Face ID at once, or the name of the server typed. `run` goes on when the person is confirmed.
    func confirm(_ kind: DangerKind, _ card: ServerCard, run: @escaping @MainActor () async -> Void) {
        Task {
            switch await Presence.check(reason: L(kind == .reboot ? "danger.reason.reboot" : "danger.reason.delete", card.name)) {
            case .confirmed: await run()
            case .cancelled: break
            case .needsName:
                pendingName = DangerRequest(kind: kind, card: card)
                pendingRun = run
            }
        }
    }
}

/// "Type the name of the server": the confirmation for a phone that has no Face ID or Touch ID (or when the person did not want it).
struct NameConfirmSheet: View {
    let request: DangerRequest
    let confirm: () -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var typed = ""
    @FocusState private var focused: Bool

    private var kind: DangerKind { request.kind }
    private var name: String { request.card.name }
    private var matches: Bool { typed.trimmingCharacters(in: .whitespaces) == name }

    var body: some View {
        VStack(alignment: .leading, spacing: 16) {
            HStack {
                Text(LocalizedStringKey(kind == .reboot ? "srv.danger.reboot" : "srv.danger.delete")).font(.ub(22, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg)
                Spacer()
                IconButton(icon: "x", label: "common.cancel") { dismiss() }
            }
            Text(L(kind == .reboot ? "danger.reboot.text" : "danger.delete.text", name)).font(.ub(15)).foregroundStyle(Theme.fg2)
            TextField("", text: $typed, prompt: Text(name).foregroundStyle(Theme.mute))
                .font(.ubMono(17))
                .foregroundStyle(Theme.fg)
                .tint(Theme.accent)
                .textInputAutocapitalization(.never)
                .autocorrectionDisabled()
                .focused($focused)
                .submitLabel(.go)
                .onSubmit(go)
                .padding(.horizontal, 16).frame(height: 50)
                .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.chip))
            Text(L("danger.typeName", name)).font(.ub(12.5)).foregroundStyle(Theme.mute)
            Button(action: go) {
                Text(LocalizedStringKey(kind == .reboot ? "srv.danger.reboot.do" : "srv.danger.delete.do"))
                    .font(.ub(17, .medium))
                    .foregroundStyle(matches ? Theme.onAccent : Theme.mute)
                    .frame(maxWidth: .infinity).frame(height: 50)
                    .background(Capsule(style: .continuous).fill(matches ? Theme.crit : Theme.chip))
            }
            .buttonStyle(.plain)
            .disabled(!matches)
            Spacer(minLength: 0)
        }
        .padding(20)
        .background(Theme.bg.ignoresSafeArea())
        .presentationDetents([.medium])
        .presentationCornerRadius(30)
        .onAppear { focused = true }
    }

    private func go() {
        guard matches else { return }
        dismiss()
        confirm()
    }
}
