import LinagerKit
import SwiftUI

/// The settings: the server and the account, the lock and the keys, the look and the language, the sign-out; and a page about the application.
struct SettingsScreen: View {
    @Environment(AppModel.self) private var model
    @Environment(LockModel.self) private var lock
    @Environment(VaultModel.self) private var vault
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @Environment(ShellModel.self) private var shell
    @Environment(Selection.self) private var selection
    @AppStorage("app.theme") private var theme: AppTheme = .system
    @AppStorage(SystemMark.key) private var osIcons = true
    @AppStorage(TagMark.key) private var tagMarks = true
    @AppStorage("app.language") private var language: AppLanguage = .system

    private var page: SettingsPage? { shell.settingsPage }
    private var isAdmin: Bool { model.session?.role == "admin" }
    @State private var fingerprintOpen = false
    @State private var backgroundShown = false
    @State private var checking = false
    @State private var newRelease: AppRelease?

    var body: some View {
        // the list stays under its pages: the way back shows it, scrolled as it was left
        ZStack {
            screen(nil)
                .modifier(BackUnder(covered: page != nil))
            if let page {
                screen(page)
                    .modifier(BackPage())
                    .id(page)
                    .transition(.opacity)
            }
        }
        .animation(Theme.quick, value: page)
        .sheet(isPresented: $backgroundShown) { BackgroundWorkSheet(work: shell.connections.background) }
        .sheet(item: $newRelease) { NewReleaseSheet(release: $0) }
        .overlay(alignment: .bottom) {
            if selection.on {
                switch page {
                case .users: UsersPanel(model: shell.users)
                case .snippets: SnippetsPanel(model: shell.snippets)
                case .access: AccessPanel(model: shell.access)
                case .devices: DevicesPanel(model: shell.devices)
                case .updates: UpdatesPanel(updates: shell.updates)
                default: EmptyView()
                }
            } else if page == .access && shell.access.dirty {
                AccessDirtyBar(model: shell.access)
            } else if page == .warnings && shell.warnings.dirty {
                WarningsDirtyBar(model: shell.warnings)
            } else if page == .ddns && DdnsModel.shared.state.enabled {
                DdnsBar()
            }
        }
        .task(id: isAdmin) {
            // the row of the updates and the dot of the menu need to know what waits
            guard isAdmin else { return }
            shell.updates.attach(model)
            shell.devices.attach(model)
            shell.access.attach(model)
            shell.health.attach(model)
            async let u: Void = shell.updates.load(quiet: true)
            async let d: Void = shell.devices.load(quiet: true)
            async let h: Void = shell.health.load(quiet: true)
            _ = await (u, d, h)
        }
    }

    /// The head and the content of the list (nil) or of one of its pages.
    private func screen(_ shown: SettingsPage?) -> some View {
        VStack(spacing: 0) {
            ScreenHeader(icon: shown == nil ? "sliders" : nil, title: {
                ScreenTitle(text: L(title(shown)), note: shown == nil ? "Linager" : "")
            }, trailing: { EmptyView() })
            if shown == .health { HealthTabs(model: shell.health) }
            ScrollView {
                VStack(alignment: .leading, spacing: 0) {
                    switch shown {
                    case nil: list
                    case .about: AboutPage()
                    case .keys: KeysPage()
                    case .profile: ProfilePage()
                    case .servers: ServersPage()
                    case .warnings: WarningsPage(model: shell.warnings)
                    case .keyboard: KeyboardPage()
                    case .ddns: DdnsPage()
                    case .assistant: AssistantPage()
                    case .users: UsersPage(model: shell.users)
                    case .snippets: SnippetsPage(model: shell.snippets)
                    case .access: AccessPage(model: shell.access)
                    case .devices: DevicesPage(model: shell.devices)
                    case .health: ServerHealthPage(model: shell.health)
                    case .updates: UpdatesPage(updates: shell.updates)
                    case .journal: JournalPage(model: shell.journal)
                    }
                }
                .padding(.bottom, shell.connections.minimized.isEmpty ? 40 : 100)
            }
            .scrollIndicators(.hidden)
        }
    }

    private func title(_ page: SettingsPage?) -> String {
        switch page {
        case .about: "about.title"
        case .keys: "keys.title"
        case .profile: "prof.title"
        case .servers: "srv.title"
        case .warnings: "warn.title"
        case .keyboard: "kbd.title"
        case .ddns: "ddns.title"
        case .assistant: "kind.assistant"
        case .users: "users.title"
        case .snippets: "snip.title"
        case .access: "acc.title"
        case .devices: "dev.title"
        case .health: "health.title"
        case .updates: "upd.title"
        case .journal: "audit.title"
        case nil: "sec.settings"
        }
    }

    // MARK: the list

    @ViewBuilder private var list: some View {
        block("settings.connection") {
            FactRow("acc.address", model.endpoint?.display ?? "—", mono: true)
            FactRow("settings.status", model.offline ? L("st.off") : L("settings.connected"), tint: model.offline ? Theme.warnT : Theme.okT)
            if let fp = model.fingerprint {
                Button {
                    withAnimation(Theme.quick) { fingerprintOpen.toggle() }
                } label: {
                    FactRow("acc.fingerprint", fingerprintOpen ? "" : shortFingerprint(fp), mono: true)
                }
                .buttonStyle(.plain)
                if fingerprintOpen {
                    VStack(alignment: .leading, spacing: 10) {
                        Text(fp).font(.ubMono(13)).foregroundStyle(Theme.fg2).textSelection(.enabled)
                        Button {
                            UIPasteboard.general.string = fp
                            toaster.show(L("common.copied"))
                        } label: {
                            Text("common.copy").font(.ub(14, .medium)).foregroundStyle(Theme.accentT)
                        }
                        .buttonStyle(.plain)
                    }
                    .padding(.horizontal, 20).padding(.bottom, 10)
                }
            }
            FactRow("acc.login", model.session?.login ?? model.rememberedLogin ?? "—")
            if let role = model.session?.role { FactRow("acc.role", roleTitle(role)) }
        }
        block("settings.security") {
            ToggleRow(title: "acc.lock", isOn: Binding(get: { lock.enabled }, set: { on in Task { _ = await lock.setEnabled(on) } }))
            LinkRow(title: "keys.title", value: vault.state == .unlocked ? L("keys.state.unlocked") : (vault.fileName == nil ? L("keys.subtitle.none") : L("keys.state.locked"))) {
                withAnimation(Theme.snap) { shell.settingsPage = .keys }
            }
        }
        block("settings.sessions") {
            let state = shell.connections.background.state
            LinkRow(title: "bg.title", value: backgroundValue(state), tint: state == .denied || state == .servicesOff ? Theme.warnT : nil) { backgroundShown = true }
        }
        block("settings.look") {
            ChoiceRow(title: "acc.theme", value: $theme, options: [(.system, L("acc.theme.system")), (.light, L("theme.light")), (.dark, L("theme.dark"))])
            ChoiceRow(title: "settings.language", value: $language, options: [(.system, L("acc.theme.system")), (.ru, "Русский"), (.en, "English")])
            ToggleRow(title: "settings.osIcons", isOn: $osIcons)
            ToggleRow(title: "settings.tagMarks", isOn: $tagMarks)
        }
        block("settings.app") {
            LinkRow(title: "about.title", value: AppInfo.version) { withAnimation(Theme.snap) { shell.settingsPage = .about } }
            LinkRow(title: "appupd.check", value: checking ? L("appupd.checking") : "") { checkForUpdate() }
                .disabled(checking)
        }
        VStack(alignment: .leading, spacing: 0) {
            DangerRow(title: "acc.signout") {
                pop.ask(L("acc.signout.title"), button: L("acc.signout")) { Task { await model.signOut() } }
            }
            DangerRow(title: "acc.forget") {
                pop.ask(L("acc.forget.title"), message: L("acc.forget.text"), button: L("acc.forget")) { Task { await model.forgetServer() } }
            }
        }
        .padding(.top, 18)
        Text("w/ ❤️ by bolgov0zero")
            .font(.ub(11.5, .regular, relativeTo: .caption2))
            .foregroundStyle(Theme.mute)
            .frame(maxWidth: .infinity)
            .padding(.top, 30)
            .padding(.bottom, 10)
            .accessibilityHidden(true)
    }

    private func block<C: View>(_ title: LocalizedStringKey, @ViewBuilder _ content: () -> C) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            Caption(title).padding(.horizontal, 20).padding(.top, 24).padding(.bottom, 6)
            content()
        }
    }

    private func backgroundValue(_ state: BackgroundWorkState) -> String {
        switch state {
        case .notSet: L("bg.row.notSet")
        case .on: L("bg.row.on")
        case .off: L("bg.row.off")
        case .denied, .servicesOff: L("bg.row.denied")
        }
    }

    private func roleTitle(_ role: String) -> String {
        switch role {
        case "admin": L("role.admin")
        case "operator": L("role.operator")
        case "auditor": L("role.auditor")
        default: role
        }
    }

    /// Asks GitHub whether a newer release is out: only on this press.
    private func checkForUpdate() {
        guard !checking else { return }
        checking = true
        Task {
            defer { checking = false }
            do {
                if let release = try await AppUpdate.check(current: AppInfo.version) {
                    newRelease = release
                } else {
                    toaster.show(L("appupd.none", AppInfo.version.versionLabel))
                }
            } catch {
                toaster.show(L("appupd.failed"))
            }
        }
    }

    /// "9F:2A…C1": the start and the end of a fingerprint, to know it by.
    private func shortFingerprint(_ fp: String) -> String {
        let raw = fp.replacingOccurrences(of: "SHA256:", with: "")
        guard raw.count > 12 else { return raw }
        return raw.prefix(6) + "…" + raw.suffix(4)
    }
}

// MARK: rows

/// A line with a switch at the end.
struct ToggleRow: View {
    let title: LocalizedStringKey
    @Binding var isOn: Bool

    var body: some View {
        Button { isOn.toggle() } label: {
            HStack {
                Text(title).font(.ub(15.5)).foregroundStyle(Theme.fg)
                Spacer(minLength: 12)
                PillSwitch(isOn: isOn)
            }
            .padding(.horizontal, 20).padding(.vertical, 9)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(Text(title))
        .accessibilityValue(Text(isOn ? "common.on" : "common.off"))
        .accessibilityAddTraits(.isButton)
    }
}

/// The switch: a track and a white knob, in the accent when it is on.
struct PillSwitch: View {
    let isOn: Bool

    var body: some View {
        ZStack(alignment: isOn ? .trailing : .leading) {
            Capsule(style: .continuous).fill(isOn ? Theme.accent : Theme.track).frame(width: 46, height: 28)
            Circle().fill(.white).frame(width: 22, height: 22).shadow(color: .black.opacity(0.28), radius: 1.5, y: 1).padding(3)
        }
        .animation(Theme.snap, value: isOn)
    }
}

/// A line that leads to another page: the name, a note, a chevron.
struct LinkRow: View {
    let title: LocalizedStringKey
    var value: String = ""
    /// The colour of the note when it asks for attention.
    var tint: Color?
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 10) {
                Text(title).font(.ub(15.5)).foregroundStyle(Theme.fg)
                Spacer(minLength: 12)
                Text(value).font(.ub(14)).foregroundStyle(tint ?? Theme.mute).lineLimit(1)
                Icon("right", 16).foregroundStyle(Theme.mute)
            }
            .padding(.horizontal, 20).padding(.vertical, 13)
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress())
        .padding(.horizontal, 0)
    }
}

/// A line with a few chips to choose from.
struct ChoiceRow<V: Hashable>: View {
    let title: LocalizedStringKey
    @Binding var value: V
    let options: [(V, String)]

    var body: some View {
        HStack(spacing: 10) {
            Text(title).font(.ub(15.5)).foregroundStyle(Theme.fg).lineLimit(1)
            Spacer(minLength: 8)
            HStack(spacing: 6) {
                ForEach(options, id: \.0) { o in
                    let on = o.0 == value
                    Button {
                        if !on { Haptics.choose() }
                        withAnimation(Theme.quick) { value = o.0 }
                    } label: {
                        Text(o.1).font(.ub(13.5)).foregroundStyle(on ? Theme.accentT : Theme.chipFg).lineLimit(1)
                            .padding(.horizontal, 12).padding(.vertical, 7)
                            .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
                    }
                    .buttonStyle(.plain)
                    .accessibilityAddTraits(on ? .isSelected : [])
                }
            }
        }
        .padding(.horizontal, 20).padding(.vertical, 9)
    }
}

/// A line of a dangerous action: red, no icon.
struct DangerRow: View {
    let title: LocalizedStringKey
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            Text(title).font(.ub(15.5)).foregroundStyle(Theme.critT)
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 20).padding(.vertical, 13)
                .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress())
    }
}
