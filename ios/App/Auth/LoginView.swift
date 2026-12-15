import LinagerKit
import SwiftUI

struct LoginView: View {
    @Environment(AppModel.self) private var model
    @Environment(PopCenter.self) private var pop
    @State private var login = ""
    @State private var password = ""
    @State private var code = ""
    @State private var backup = false
    @FocusState private var focus: Field?

    private enum Field { case login, password, backup }

    var body: some View {
        AuthPage {
            HStack {
                Button(action: back) {
                    HStack(spacing: 6) {
                        Icon("left", 18)
                        Text(LocalizedStringKey(model.needsCode ? "login.title" : "login.back")).font(.ub(16))
                    }
                    .foregroundStyle(Theme.accentT).padding(.vertical, 8)
                }
                .buttonStyle(.plain)
                Spacer()
            }
            VStack(alignment: .leading, spacing: 4) {
                Text(LocalizedStringKey(model.needsCode ? "totp.title" : "login.title")).font(.ub(32, .bold, relativeTo: .largeTitle)).foregroundStyle(Theme.fg)
                Text(model.needsCode ? L("totp.subtitle") : (model.endpoint?.display ?? "")).font(.ub(14.5)).foregroundStyle(Theme.mute)
            }
            .padding(.bottom, 8)
            if model.needsCode { codeStep } else { passwordStep }
        }
        .task { if login.isEmpty { login = model.rememberedLogin ?? "" } }
        .onChange(of: model.loginError) { _, e in
            // a refused code is typed again from scratch
            if e != nil, model.needsCode { code = "" }
        }
    }

    // MARK: steps

    @ViewBuilder private var passwordStep: some View {
        InputField(title: "login.user", text: $login, content: .username, submit: { focus = .password }, submitLabel: .next)
            .focused($focus, equals: .login)
        InputField(title: "login.password", text: $password, secure: true, content: .password, submit: submit, submitLabel: .go)
            .focused($focus, equals: .password)
        HStack(spacing: 8) {
            Icon("check", 16).foregroundStyle(Theme.okT)
            Text("login.pinned").font(.ub(12.5)).foregroundStyle(Theme.mute)
        }
        errorNote
        PrimaryButton(title: "login.button", busy: model.signingIn, enabled: !login.trimmingCharacters(in: .whitespaces).isEmpty && !password.isEmpty, action: submit)
    }

    @ViewBuilder private var codeStep: some View {
        if backup {
            InputField(title: "totp.backupPlaceholder", text: $code, submit: submit, submitLabel: .go).focused($focus, equals: .backup)
        } else {
            CodeField(text: $code, onComplete: submit).frame(maxWidth: .infinity).padding(.vertical, 8)
        }
        errorNote
        if backup {
            PrimaryButton(title: "login.button", busy: model.signingIn, enabled: !code.trimmingCharacters(in: .whitespaces).isEmpty, action: submit)
        }
        Button {
            backup.toggle()
            code = ""
            focus = backup ? .backup : nil
        } label: {
            Text(LocalizedStringKey(backup ? "totp.useApp" : "totp.backup")).font(.ub(15)).foregroundStyle(Theme.accentT).frame(maxWidth: .infinity).frame(height: 44)
        }
        .buttonStyle(.plain)
    }

    @ViewBuilder private var errorNote: some View {
        if let e = model.loginError { FormNote(text: e.text(codeStep: model.needsCode)).textSelection(.enabled) }
    }

    // MARK: actions

    private func submit() {
        guard !model.signingIn else { return }
        focus = nil
        Task { await model.signIn(login: login, password: password, code: model.needsCode ? code : nil) }
    }

    private func back() {
        if model.needsCode {
            model.restartLogin()
            code = ""
            backup = false
        } else if model.servers.count > 1 {
            // the phone has other servers: this one is left (a server just added is not kept), nothing is forgotten here
            Task { await model.leaveLogin() }
        } else if model.rememberedLogin != nil {
            // the server was used before: forgetting it erases the pin
            pop.ask(L("acc.forget.title"), message: L("acc.forget.text"), button: L("acc.forget")) { Task { await model.forgetServer() } }
        } else {
            Task { await model.forgetServer() }
        }
    }
}

/// Six boxes for the digits of a one-time code. A text field that cannot be seen takes the typing (and the code the phone
/// offers from its messages or from Passwords); the boxes show it.
struct CodeField: View {
    @Binding var text: String
    var onComplete: () -> Void
    @FocusState private var focused: Bool

    var body: some View {
        ZStack {
            TextField("", text: $text)
                .keyboardType(.numberPad)
                .textContentType(.oneTimeCode)
                .focused($focused)
                .frame(width: 1, height: 1)
                .opacity(0.01)
                .accessibilityLabel(Text("totp.title"))
            HStack(spacing: 8) {
                ForEach(0..<6, id: \.self) { i in
                    let chars = Array(text)
                    Text(i < chars.count ? String(chars[i]) : "")
                        .font(.ub(28, .bold))
                        .foregroundStyle(Theme.fg)
                        .frame(width: 46, height: 58)
                        .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.chip))
                        .overlay {
                            if focused && i == min(chars.count, 5) {
                                RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(Theme.accent, lineWidth: 2)
                            }
                        }
                }
            }
            .allowsHitTesting(false)
            .accessibilityHidden(true)
        }
        .contentShape(Rectangle())
        .onTapGesture { focused = true }
        .onAppear { focused = true }
        .onChange(of: text) { _, new in
            let digits = String(new.filter(\.isNumber).prefix(6))
            if digits != new { text = digits }
            if digits.count == 6 { onComplete() }
        }
    }
}
