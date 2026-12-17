import LinagerKit
import SwiftUI

/// What the sheet over the profile shows.
enum ProfileSheet: Identifiable {
    case password, enable(TotpSetup), disable, recovery
    /// The recovery codes, shown once.
    case codes([String])

    var id: String {
        switch self {
        case .password: "password"
        case .enable: "enable"
        case .disable: "disable"
        case .recovery: "recovery"
        case .codes: "codes"
        }
    }
}

/// The own account: the name and the notice on the computers (an administrator), the password, the second step and the
/// recovery codes. The same as in the desktop application.
struct ProfilePage: View {
    @Environment(AppModel.self) private var model
    @Environment(Toaster.self) private var toaster
    @State private var account: Account?
    @State private var name = ""
    @State private var problem: String?
    @State private var busy = false
    @State private var sheet: ProfileSheet?

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let a = account {
                head(a)
                if let problem { FormNote(text: problem).padding(.horizontal, 20).padding(.top, 10) }
                if a.role == "admin" { person(a) }
                security(a)
            } else if let problem {
                FormNote(text: problem).padding(.horizontal, 20).padding(.top, 16)
            } else {
                ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 60)
            }
        }
        .task { await load() }
        .sheet(item: $sheet) { which in
            ProfileSheetView(sheet: which, done: done)
                .presentationDetents([.medium, .large])
                .presentationDragIndicator(.visible)
                .presentationCornerRadius(32)
        }
    }

    private func head(_ a: Account) -> some View {
        HStack(spacing: 14) {
            Avatar(text: String((a.name.isEmpty ? a.login : a.name).prefix(1)).uppercased(), size: 56)
            VStack(alignment: .leading, spacing: 5) {
                Text(a.name.isEmpty ? a.login : a.name).font(.ub(19, .bold)).foregroundStyle(Theme.fg).lineLimit(1)
                HStack(spacing: 8) {
                    // the server answers with the login for a name that was never given
                    if !a.name.isEmpty && a.name != a.login { Text(a.login).font(.ubMono(12.5)).foregroundStyle(Theme.mute).lineLimit(1) }
                    TextBadge(text: roleTitle(a.role), tone: .info)
                }
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 20).padding(.top, 14)
    }

    private func person(_ a: Account) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            Caption("prof.person").padding(.horizontal, 20).padding(.top, 24).padding(.bottom, 10)
            AdminField(title: L("prof.name"), text: $name)
            if name.trimmingCharacters(in: .whitespaces) != given(a) {
                HStack {
                    PageButton(title: L("common.save"), primary: true, busy: busy) { Task { await saveName() } }
                }
                .padding(.horizontal, 16).padding(.bottom, 6)
            }
            ToggleRow(title: "prof.notice", isOn: Binding(get: { a.notify }, set: { on in Task { await setNotice(on) } }))
            PageNote(text: L("prof.notice.hint")).padding(.top, -6)
        }
    }

    private func security(_ a: Account) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            Caption("settings.security").padding(.horizontal, 20).padding(.top, 24).padding(.bottom, 6)
            LinkRow(title: "prof.password", value: L("prof.change")) { sheet = .password }
            LinkRow(title: "prof.2fa", value: L(a.totpEnabled ? "common.on" : "common.off"), tint: a.totpEnabled ? Theme.okT : Theme.warnT) {
                if a.totpEnabled { sheet = .disable } else { Task { await startSetup() } }
            }
            if a.totpEnabled {
                LinkRow(title: "prof.codes", value: L("prof.codes.left", a.recoveryLeft), tint: a.recoveryLeft <= 2 ? Theme.warnT : nil) { sheet = .recovery }
            }
        }
    }

    /// The name a person gave themselves. The server answers with the login for a name that was never given, and the field must not show that.
    private func given(_ a: Account) -> String { a.name == a.login ? "" : a.name }

    private func roleTitle(_ role: String) -> String {
        switch role {
        case "admin": L("role.admin")
        case "operator": L("role.operator")
        case "auditor": L("role.auditor")
        default: role
        }
    }

    private func load() async {
        do {
            let a = try await model.account()
            account = a
            name = given(a)
            problem = nil
        } catch {
            problem = adminErrorText(error)
        }
    }

    private func saveName() async {
        guard let a = account else { return }
        busy = true
        defer { busy = false }
        do {
            try await model.userRename(id: a.id, name: name.trimmingCharacters(in: .whitespaces))
            toaster.show(L("prof.name.saved"))
        } catch {
            problem = adminErrorText(error)
        }
        await load()
    }

    private func setNotice(_ on: Bool) async {
        guard let a = account else { return }
        account?.notify = on
        do { try await model.userNotify(id: a.id, enabled: on) } catch { problem = adminErrorText(error) }
        await load()
    }

    private func startSetup() async {
        do { sheet = .enable(try await model.totpSetup()) } catch { problem = adminErrorText(error) }
    }

    /// A sheet is done: it goes down, the codes (if any) come up, and the account is read again.
    private func done(_ codes: [String]?) {
        sheet = nil
        Task {
            if let codes {
                try? await Task.sleep(for: .milliseconds(380))
                sheet = .codes(codes)
            }
            await load()
        }
    }
}

private struct ProfileSheetView: View {
    let sheet: ProfileSheet
    let done: ([String]?) -> Void
    @Environment(AppModel.self) private var model
    @Environment(Toaster.self) private var toaster
    @Environment(\.dismiss) private var dismiss
    @Environment(\.openURL) private var openURL
    @State private var current = ""
    @State private var password = ""
    @State private var again = ""
    @State private var code = ""
    @State private var problem: String?
    @State private var busy = false

    private static let minPassword = 12

    var body: some View {
        SheetFrame(title: title, subtitle: nil) {
            VStack(alignment: .leading, spacing: 0) {
                content
                InlineError(text: problem)
            }
        } footer: {
            footer
        }
    }

    private var title: String {
        switch sheet {
        case .password: L("prof.password.title")
        case .enable: L("prof.2fa.enable")
        case .disable: L("prof.2fa.disable")
        case .recovery: L("prof.codes.new")
        case .codes: L("prof.codes")
        }
    }

    @ViewBuilder private var content: some View {
        switch sheet {
        case .password:
            AdminField(title: L("prof.password.current"), text: $current, secure: true)
            AdminField(title: L("prof.password.new"), text: $password, prompt: L("prof.password.min"), secure: true)
            AdminField(title: L("prof.password.again"), text: $again, secure: true)
        case .enable(let setup):
            PageNote(text: L("prof.2fa.hint")).padding(.bottom, 12)
            VStack(spacing: 8) {
                Text(grouped(setup.secret)).font(.ubMono(16)).foregroundStyle(Theme.fg).multilineTextAlignment(.center).textSelection(.enabled)
                HStack(spacing: 8) {
                    ShortButton(title: L("common.copy"), icon: "copy") { copy(setup.secret) }
                    ShortButton(title: L("prof.2fa.open"), icon: "key") { if let url = URL(string: setup.uri) { openURL(url) } }
                }
            }
            .padding(14)
            .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.chip.opacity(0.5)))
            .padding(.horizontal, 20).padding(.bottom, 14)
            AdminField(title: L("prof.2fa.code"), text: $code, prompt: "123456", mono: true)
        case .disable:
            PageNote(text: L("prof.2fa.disable.hint")).padding(.bottom, 12)
            AdminField(title: L("prof.password"), text: $current, secure: true)
        case .recovery:
            PageNote(text: L("prof.codes.regen.hint")).padding(.bottom, 12)
            AdminField(title: L("prof.password"), text: $current, secure: true)
        case .codes(let codes):
            NoteBlock(text: L("prof.codes.once")).padding(.bottom, 12)
            LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 8) {
                ForEach(codes, id: \.self) { c in
                    Text(c).font(.ubMono(14)).foregroundStyle(Theme.fg).frame(maxWidth: .infinity).padding(.vertical, 9)
                        .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.chip))
                }
            }
            .padding(.horizontal, 20)
        }
    }

    @ViewBuilder private var footer: some View {
        switch sheet {
        case .codes(let codes):
            ShortButton(title: L("common.copy"), icon: "copy") { copy(codes.joined(separator: "\n")) }
            ShortButton(title: L("prof.codes.saved"), primary: true) { dismiss() }
        case .password:
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("prof.change"), primary: true, busy: busy, enabled: !current.isEmpty && !password.isEmpty) { changePassword() }
        case .enable:
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("prof.enable"), primary: true, busy: busy, enabled: code.trimmingCharacters(in: .whitespaces).count == 6) {
                run("prof.err.code") { done(try await model.totpEnable(code: code.trimmingCharacters(in: .whitespaces))) }
            }
        case .disable:
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("prof.disable"), primary: true, danger: true, busy: busy, enabled: !current.isEmpty) {
                run("prof.err.password") {
                    try await model.totpDisable(password: current)
                    toaster.show(L("prof.2fa.disabled"))
                    done(nil)
                }
            }
        case .recovery:
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("prof.codes.create"), primary: true, busy: busy, enabled: !current.isEmpty) {
                run("prof.err.password") { done(try await model.newRecoveryCodes(password: current)) }
            }
        }
    }

    private func changePassword() {
        if password.count < Self.minPassword { problem = L("prof.err.short"); return }
        if password != again { problem = L("prof.err.mismatch"); return }
        run("prof.err.password") {
            try await model.changePassword(current: current, new: password)
            toaster.show(L("prof.password.done"))
            done(nil)
        }
    }

    /// Runs one request. The server answers a wrong password or code with a refusal, which here is that and not the
    /// access restriction.
    private func run(_ refused: String, _ work: @escaping () async throws -> Void) {
        guard !busy else { return }
        busy = true
        problem = nil
        Task {
            defer { busy = false }
            do {
                try await work()
            } catch LinagerError.accessDenied {
                problem = L(refused)
            } catch LinagerError.server(status: 422, message: _) {
                problem = L(refused)
            } catch {
                problem = adminErrorText(error)
            }
        }
    }

    private func copy(_ text: String) {
        UIPasteboard.general.string = text
        toaster.show(L("common.copied"))
    }

    /// "ABCD EFGH …": easier to type into an authenticator by hand.
    private func grouped(_ secret: String) -> String {
        stride(from: 0, to: secret.count, by: 4).map { String(secret.dropFirst($0).prefix(4)) }.joined(separator: " ")
    }
}
