import LinagerKit
import SwiftUI
import UniformTypeIdentifiers

/// The file and the passphrase: what is needed to open the vault.
struct VaultUnlockPanel: View {
    @Environment(VaultModel.self) private var vault
    @State private var passphrase = ""
    @State private var remember = false
    @State private var picking = false

    private static let fileType = UTType(filenameExtension: VaultFile.fileExtension) ?? .data

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            if vault.fileName == nil {
                Text("keys.intro").font(.ub(14)).foregroundStyle(Theme.mute)
                SecondaryButton(title: "keys.file.choose", icon: "folder") { picking = true }
            } else if let name = vault.fileName {
                HStack(spacing: 10) {
                    Icon("file", 20).foregroundStyle(Theme.accentT)
                    Text(name).font(.ubMono(14)).foregroundStyle(Theme.fg).lineLimit(1).truncationMode(.middle)
                    Spacer(minLength: 8)
                    Button("keys.file.change") { picking = true }.font(.ub(14)).foregroundStyle(Theme.accentT).buttonStyle(.plain)
                }
                .padding(.horizontal, 16).frame(height: 52)
                .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.chip))
                InputField(title: "keys.passphrase", text: $passphrase, secure: true, content: .password, submit: unlock, submitLabel: .go)
                    .onAppear { if vault.appLockOn { remember = true } } // the application is locked by the face: the keys follow it
                if vault.faceIDAvailable && !vault.faceIDOn {
                    ToggleRow(title: "keys.faceid.remember", isOn: $remember).padding(.horizontal, -20)
                }
                if let p = vault.problem { FormNote(text: p) }
                PrimaryButton(title: "keys.unlock", busy: vault.state == .unlocking, enabled: !passphrase.isEmpty, action: unlock)
                if vault.faceIDOn {
                    SecondaryButton(title: "keys.unlock.faceid", icon: "user") { Task { await vault.unlockWithFaceID() } }
                        .disabled(vault.state == .unlocking)
                }
            }
        }
        .padding(.horizontal, 20)
        .padding(.top, 12)
        // the picker hangs on a view of its own: on an empty one there is nothing for the system to present from
        .fileImporter(isPresented: $picking, allowedContentTypes: [Self.fileType, .data], onCompletion: picked)
    }

    private func picked(_ result: Result<URL, Error>) {
        if case .success(let url) = result { vault.chooseFile(url) }
    }

    private func unlock() {
        guard !passphrase.isEmpty else { return }
        let p = passphrase
        Task {
            await vault.unlock(passphrase: p, remember: remember)
            if vault.state == .unlocked { passphrase = "" }
        }
    }
}

/// "Keys" of the account: the file, and when it is open the list of the keys (read only: they are made and edited in the desktop application).
/// It is a page of the settings.
struct KeysPage: View {
    @Environment(VaultModel.self) private var vault
    @Environment(AppModel.self) private var model
    @Environment(PopCenter.self) private var pop
    @State private var query = ""
    /// The chip of the filter: nil is all, else "rdp", "uac", "web" or "any" (all three).
    @State private var type: String?
    @State private var selected: VaultEntry?

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if vault.state == .unlocked, let v = vault.vault {
                if let e = selected { KeyDetail(entry: e) { withAnimation(Theme.quick) { selected = nil } } } else { list(v) }
            } else {
                VaultUnlockPanel()
            }
        }
    }

    private func list(_ v: Vault) -> some View {
        let shown = v.entries.filter { e in
            (type == nil || e.matches(type!)) && (query.isEmpty || e.name.localizedCaseInsensitiveContains(query) || e.login.localizedCaseInsensitiveContains(query))
        }
        .sorted { $0.name.localizedStandardCompare($1.name) == .orderedAscending }
        return VStack(alignment: .leading, spacing: 10) {
            HStack(spacing: 8) {
                chip(nil, "keys.type.all")
                ForEach(["rdp", "uac", "web", "any"], id: \.self) { chip($0, typeKey($0)) }
                Spacer(minLength: 0)
                IconButton(icon: "more", label: "common.more") { menu() }
            }
            .padding(.horizontal, 20).padding(.top, 8)
            HStack(spacing: 10) {
                Icon("search", 18).foregroundStyle(Theme.mute)
                TextField("", text: $query, prompt: Text("keys.search").foregroundStyle(Theme.mute))
                    .font(.ub(16)).foregroundStyle(Theme.fg).tint(Theme.accent).autocorrectionDisabled().textInputAutocapitalization(.never)
            }
            .padding(.horizontal, 14).frame(height: 44)
            .background(Capsule(style: .continuous).fill(Theme.chip))
            .padding(.horizontal, 20)
            if shown.isEmpty {
                EmptyNote(icon: "key", title: "keys.empty")
            } else {
                ForEach(shown) { e in
                    Button { withAnimation(Theme.quick) { selected = e } } label: {
                        HStack(spacing: 10) {
                            VStack(alignment: .leading, spacing: 1) {
                                Text(e.name).font(.ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                                Text(e.account).font(.ubMono(12.5)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle)
                            }
                            Spacer(minLength: 8)
                            TextBadge(text: e.useText)
                        }
                        .padding(.horizontal, 20).padding(.vertical, 9)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(SoftPress())
                }
            }
        }
    }

    /// The name of a type for a chip. The key is made as a whole string: an interpolation inside LocalizedStringKey("...") is a format ("keys.type.%@")
    /// that no table has, and the chip would show the bare key.
    private func typeKey(_ t: String) -> LocalizedStringKey {
        let key = "keys.type." + t
        return LocalizedStringKey(key)
    }

    private func chip(_ t: String?, _ title: LocalizedStringKey) -> some View {
        let on = type == t
        return Button { withAnimation(Theme.quick) { type = t } } label: {
            // one line and its own width, the same height and the same padding for all (as the chips of the choices in Settings)
            Text(title).font(.ub(13.5)).foregroundStyle(on ? Theme.accentT : Theme.chipFg).lineLimit(1).fixedSize()
                .padding(.horizontal, 12).padding(.vertical, 7)
                .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
    }

    private func menu() {
        pop.show(.topTrailing, width: 300) {
            PopRow(icon: "lock", title: L("keys.lock")) { vault.lock() }
            if vault.appLockOn {
                Text("keys.autolock.app").font(.ub(13)).foregroundStyle(Theme.mute).padding(.horizontal, 14).padding(.vertical, 8)
            } else {
                PopGap()
                ForEach([0, 1, 5, 15, 30, -1], id: \.self) { n in
                    PopRow(icon: "lock", title: n == 0 ? L("keys.autolock.0") : n < 0 ? L("keys.autolock.never") : L("keys.autolock.n", n), checked: vault.autolock == n) { vault.autolock = n }
                }
            }
            PopGap()
            if vault.faceIDOn { PopRow(icon: "user", title: L("keys.faceid.off")) { vault.turnFaceIDOff() } }
            PopRow(icon: "trash", title: L("keys.file.forget"), destructive: true) {
                pop.ask(L("keys.file.forget.title"), message: L("keys.file.forget.text"), button: L("keys.file.forget")) { vault.forgetFile() }
            }
        }
    }
}

/// One key: the fields, the password hidden until it is asked for. What is copied leaves the clipboard in a minute.
struct KeyDetail: View {
    let entry: VaultEntry
    let back: () -> Void
    @Environment(AppModel.self) private var model
    @State private var revealed = false
    @State private var copied = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Button(action: back) {
                HStack(spacing: 8) {
                    Icon("left", 18)
                    Text(entry.name).font(.ub(17, .medium)).lineLimit(1)
                }
                .foregroundStyle(Theme.accentT)
                .padding(.horizontal, 20).padding(.vertical, 10)
            }
            .buttonStyle(.plain)
            FactRow("keys.use", entry.useText)
            field("keys.login", entry.login, secret: false)
            if !entry.domain.isEmpty { field("keys.domain", entry.domain, secret: false) }
            field("keys.password", entry.password, secret: true)
            if copied { Text("keys.copied").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.top, 4) }
            if !entry.note.isEmpty {
                PageBlock("keys.note") { Text(entry.note).font(.ub(14.5)).foregroundStyle(Theme.fg).textSelection(.enabled).padding(.horizontal, 20) }
            }
            PageBlock("keys.bound") {
                if entry.groups.isEmpty && entry.servers.isEmpty {
                    Text("keys.bound.all").font(.ub(14.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 8)
                }
                ForEach(entry.servers, id: \.id) { r in bound("computer", r.name, current: model.cards.first { $0.id == r.id }?.name) }
                ForEach(entry.groups, id: \.id) { r in bound("folder", r.name, current: model.folders.first { String($0.id) == r.id }?.name) }
            }
        }
    }

    private func bound(_ icon: String, _ stored: String, current: String?) -> some View {
        HStack(spacing: 10) {
            Icon(icon, 18).foregroundStyle(Theme.mute)
            Text(current ?? stored).font(.ub(15)).foregroundStyle(Theme.fg)
            Spacer()
            if current == nil { TextBadge(text: L("keys.bound.lost"), tone: .warn) }
        }
        .padding(.horizontal, 20).padding(.vertical, 8)
    }

    private func field(_ title: LocalizedStringKey, _ value: String, secret: Bool) -> some View {
        HStack(spacing: 10) {
            Text(title).font(.ub(14.5)).foregroundStyle(Theme.mute)
            Spacer(minLength: 8)
            Text(secret && !revealed ? String(repeating: "•", count: 8) : value)
                .font(.ubMono(15)).foregroundStyle(Theme.fg).lineLimit(1).truncationMode(.middle)
            if secret {
                IconButton(icon: "key", label: LocalizedStringKey(revealed ? "keys.hide" : "keys.show"), on: revealed) { reveal() }.frame(width: 36, height: 36)
            }
            IconButton(icon: "copy", label: "common.copy") { copy(value, secret: secret) }.frame(width: 36, height: 36)
        }
        .padding(.horizontal, 20).padding(.vertical, 4)
    }

    private func reveal() {
        revealed.toggle()
        guard revealed else { return }
        Task {
            try? await Task.sleep(for: .seconds(10))
            revealed = false
        }
    }

    private func copy(_ value: String, secret: Bool) {
        // a password does not stay on the clipboard (and does not go to other devices)
        UIPasteboard.general.setItems([[UTType.plainText.identifier: value]], options: secret ? [.expirationDate: Date().addingTimeInterval(60), .localOnly: true] : [:])
        copied = secret
    }
}

// MARK: the keys as a menu

/// The menu of the keys: the heading, and the keys of the vault in groups (this server's first), or, while the vault is closed, the file and the
/// passphrase. Every place that takes a key (the Assistant, the remote desktop, a web resource) opens this one popover, not a window of its own.
struct KeysPop<Row: View>: View {
    let hint: LocalizedStringKey
    let hereTitle: LocalizedStringKey
    let sections: VaultSections
    var warning: String?
    var manual: (() -> Void)?
    @ViewBuilder let row: (VaultEntry) -> Row

    @Environment(VaultModel.self) private var vault
    @State private var showAll = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 10) {
                Icon("key", 20).foregroundStyle(Theme.accentT)
                Text("web.keys.title").font(.ub(18, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg)
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 14).padding(.top, 8).padding(.bottom, 6)
            // it grows with the keys, and scrolls when they are more than the screen has room for
            FitScroll { content }
        }
    }

    @ViewBuilder private var content: some View {
        VStack(alignment: .leading, spacing: 0) {
            if vault.state == .unlocked {
                keys
            } else {
                Text(hint).font(.ub(14)).foregroundStyle(Theme.mute).padding(.horizontal, 14).padding(.top, 2)
                VaultUnlockPanel().padding(.horizontal, -8)
            }
        }
    }

    @ViewBuilder private var keys: some View {
        let s = sections
        if let warning { FormNote(text: warning, tone: .warn).padding(.horizontal, 10).padding(.vertical, 6) }
        group(hereTitle, s.here)
        group("remote.signin.keys.group", s.group)
        group("remote.signin.keys.all", s.all)
        if !s.other.isEmpty {
            Button { withAnimation(Theme.quick) { showAll.toggle() } } label: {
                HStack(spacing: 8) {
                    Icon(showAll ? "up" : "down", 16)
                    Text(LocalizedStringKey(showAll ? "keys.hide" : "remote.signin.showall")).font(.ub(15))
                }
                .foregroundStyle(Theme.accentT).padding(.horizontal, 14).padding(.vertical, 10)
            }
            .buttonStyle(.plain)
            if showAll { group("remote.signin.keys.other", s.other) }
        }
        if s.fitting.isEmpty && s.other.isEmpty { EmptyNote(icon: "key", title: "keys.empty").padding(.top, -50) }
        if let manual {
            SecondaryButton(title: "remote.signin.manual", icon: "kbd", action: manual).padding(.horizontal, 10).padding(.top, 8)
        }
    }

    @ViewBuilder private func group(_ title: LocalizedStringKey, _ list: [VaultEntry]) -> some View {
        if !list.isEmpty {
            Caption(title).padding(.horizontal, 14).padding(.top, 12).padding(.bottom, 4)
            ForEach(list) { e in row(e) }
        }
    }
}

/// The name and the account of a key: the two lines every row of the menu starts with.
struct KeyLines: View {
    let entry: VaultEntry

    var body: some View {
        VStack(alignment: .leading, spacing: 1) {
            Text(entry.name).font(.ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
            Text(entry.account).font(.ubMono(12.5)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle)
        }
    }
}

/// The keys for the sign-in or the UAC screen of a computer (the Assistant): the whole sign-in is the main thing, the login alone and the password
/// alone are behind the dots.
struct SignInKeysPop: View {
    let remote: RemoteModel
    let card: ServerCard
    let manual: () -> Void
    @Environment(AppModel.self) private var model
    @Environment(VaultModel.self) private var vault
    @Environment(PopCenter.self) private var pop
    @State private var more: String?

    private var sections: VaultSections {
        guard let v = vault.vault else { return VaultSections() }
        let known = VaultKnown(servers: Set(model.cards.map(\.id)), groups: Set(model.folders.map { String($0.id) }))
        return VaultKeys.sections(v.entries, serverId: card.id, groupChain: VaultKeys.chain(of: card.folderId, in: model.folders), known: known, use: .uac)
    }

    var body: some View {
        KeysPop(hint: "remote.signin.open", hereTitle: "remote.signin.keys.here", sections: sections,
                warning: remote.stats.isSignInDesktop ? nil : L("remote.signin.notnow"), manual: { pop.hide(); manual() }) { e in
            VStack(spacing: 0) {
                HStack(spacing: 8) {
                    KeyLines(entry: e)
                    Spacer(minLength: 8)
                    IconButton(icon: "more", label: "common.more") { withAnimation(Theme.quick) { more = more == e.id ? nil : e.id } }
                    Button { run(e, .signIn) } label: {
                        Text("remote.signin.act.signin").font(.ub(14.5, .medium)).foregroundStyle(Theme.onAccent)
                            .padding(.horizontal, 16).frame(height: 40).background(Capsule(style: .continuous).fill(Theme.accent))
                    }
                    .buttonStyle(.plain)
                }
                .padding(.horizontal, 10).padding(.vertical, 4)
                if more == e.id {
                    inline("user", "remote.signin.act.login") { run(e, .login) }
                    inline("key", "remote.signin.act.password") { run(e, .password) }
                }
            }
        }
    }

    private func inline(_ icon: String, _ title: LocalizedStringKey, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack(spacing: 14) {
                Icon(icon, 20).foregroundStyle(Theme.accentT)
                Text(title).font(.ub(16)).foregroundStyle(Theme.fg)
                Spacer()
            }
            .padding(.horizontal, 14).frame(height: 44).contentShape(Rectangle())
        }
        .buttonStyle(SoftPress(radius: 14))
        .transition(.opacity)
    }

    private func run(_ e: VaultEntry, _ a: SignInAction) {
        if !remote.signIn(e.typing(for: a)) { remote.show(L("remote.type.desktop")) }
        pop.hide()
    }
}

/// The keys for the remote desktop of a Windows computer (the type RDP and "any"): a tap fills the form.
struct RdpKeysPop: View {
    let card: ServerCard
    let pick: (VaultEntry) -> Void
    @Environment(AppModel.self) private var model
    @Environment(VaultModel.self) private var vault
    @Environment(PopCenter.self) private var pop

    private var sections: VaultSections {
        guard let v = vault.vault else { return VaultSections() }
        let known = VaultKnown(servers: Set(model.cards.map(\.id)), groups: Set(model.folders.map { String($0.id) }))
        return VaultKeys.sections(v.entries, serverId: card.id, groupChain: VaultKeys.chain(of: card.folderId, in: model.folders), known: known, use: .rdp)
    }

    var body: some View {
        KeysPop(hint: "rdp.keys.open", hereTitle: "remote.signin.keys.here", sections: sections) { e in
            Button { pop.hide(); pick(e) } label: {
                KeyLines(entry: e)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 14).padding(.vertical, 8)
                    .contentShape(Rectangle())
            }
            .buttonStyle(SoftPress(radius: 14))
        }
    }
}

/// The keys for the login form of a web resource: the keys bound to it first, then those of its server and its folder, then the rest. A key signs
/// in (the login, then the password, then the button of the form: a script of the page finds the fields as on the desktop), or fills only the login
/// or only the password; the login and the password can be copied (the password leaves the clipboard after a minute).
struct WebKeysPop: View {
    let resource: WebResource
    let page: WebPageState
    /// A word for the screen under the menu once it is gone.
    let done: (String) -> Void
    @Environment(AppModel.self) private var model
    @Environment(VaultModel.self) private var vault
    @Environment(PopCenter.self) private var pop
    @State private var form: WebForm?
    @State private var more: String?
    @State private var note: String?

    private var sections: VaultSections { webSections(resource, model: model, vault: vault) }

    var body: some View {
        KeysPop(hint: "web.keys.open", hereTitle: "web.keys.here", sections: sections,
                warning: note ?? (form?.found == false ? L("web.keys.noform") : nil)) { e in
            VStack(spacing: 0) {
                HStack(spacing: 8) {
                    KeyLines(entry: e)
                    Spacer(minLength: 8)
                    IconButton(icon: "more", label: "common.more") { withAnimation(Theme.quick) { more = more == e.id ? nil : e.id } }
                    Button { run(e, user: true, password: true, submit: true) } label: {
                        Text("web.keys.signin").font(.ub(14.5, .medium)).foregroundStyle(Theme.onAccent)
                            .padding(.horizontal, 16).frame(height: 40).background(Capsule(style: .continuous).fill(Theme.accent))
                    }
                    .buttonStyle(.plain)
                    .disabled(form?.found != true)
                    .opacity(form?.found == true ? 1 : 0.4)
                }
                .padding(.horizontal, 10).padding(.vertical, 4)
                if more == e.id {
                    inline("user", "web.keys.onlyLogin", on: form?.user == true) { run(e, user: true, password: false, submit: false) }
                    inline("key", "web.keys.onlyPassword", on: form?.password == true) { run(e, user: false, password: true, submit: false) }
                    inline("copy", "web.keys.copyLogin", on: true) { copy(e.account, secret: false) }
                    inline("copy", "web.keys.copyPassword", on: !e.password.isEmpty) { copy(e.password, secret: true) }
                }
            }
        }
        .task { form = await page.probe() }
    }

    private func inline(_ icon: String, _ title: LocalizedStringKey, on: Bool, _ action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack(spacing: 14) {
                Icon(icon, 20).foregroundStyle(on ? Theme.accentT : Theme.mute)
                Text(title).font(.ub(16)).foregroundStyle(on ? Theme.fg : Theme.mute)
                Spacer()
            }
            .padding(.horizontal, 14).frame(height: 44).contentShape(Rectangle())
        }
        .buttonStyle(SoftPress(radius: 14))
        .disabled(!on)
        .transition(.opacity)
    }

    private func run(_ e: VaultEntry, user: Bool, password: Bool, submit: Bool) {
        Task {
            let ok = await page.fill(user: user ? e.account : nil, password: password ? e.password : nil, submit: submit)
            if ok {
                pop.hide()
                done(L(submit ? "web.keys.signedIn" : "web.keys.filled"))
            } else {
                withAnimation(Theme.quick) { note = L("web.keys.noform") }
            }
        }
    }

    private func copy(_ value: String, secret: Bool) {
        // a password does not stay on the clipboard (and does not go to other devices)
        UIPasteboard.general.setItems([[UTType.plainText.identifier: value]], options: secret ? [.expirationDate: Date().addingTimeInterval(60), .localOnly: true] : [:])
        UIImpactFeedbackGenerator(style: .light).impactOccurred(intensity: 0.6)
        pop.hide()
        done(L("common.copied"))
    }
}

/// The keys that fit a web resource: those bound to it first, then those of its server and its folder, then the rest.
@MainActor private func webSections(_ resource: WebResource, model: AppModel, vault: VaultModel) -> VaultSections {
    guard let v = vault.vault else { return VaultSections() }
    let folder = resource.folderId ?? model.cards.first { $0.id == resource.serverId }?.folderId
    let known = VaultKnown(servers: Set(model.cards.map(\.id) + model.webResources.map { "web:\($0.id)" }), groups: Set(model.folders.map { String($0.id) }))
    return VaultKeys.sections(forResource: resource.id, serverId: resource.serverId, entries: v.entries, groupChain: VaultKeys.chain(of: folder, in: model.folders), known: known)
}

/// The keys for the HTTP sign-in of a web resource: a tap fills the form.
struct WebAuthKeysPop: View {
    let resource: WebResource
    let pick: (VaultEntry) -> Void
    @Environment(AppModel.self) private var model
    @Environment(VaultModel.self) private var vault
    @Environment(PopCenter.self) private var pop

    var body: some View {
        KeysPop(hint: "web.keys.open", hereTitle: "web.keys.here", sections: webSections(resource, model: model, vault: vault)) { e in
            Button { pop.hide(); pick(e) } label: {
                KeyLines(entry: e)
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.horizontal, 14).padding(.vertical, 8)
                    .contentShape(Rectangle())
            }
            .buttonStyle(SoftPress(radius: 14))
        }
    }
}

extension VaultEntry {
    /// Where the key is used, as the lists show it: "RDP", "UAC", "Web", "Any" (all three), and for two of the three "RDP · UAC".
    var useText: String {
        let u = usesList
        if u.count == 3 { return L("keys.type.any") }
        return u.map { L("keys.type.\($0)") }.joined(separator: " · ")
    }
}
