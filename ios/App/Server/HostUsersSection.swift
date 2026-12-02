import LinagerKit
import SwiftUI

// The accounts of a server (docs/design/ios/manage.html, variant A): who is signed in now, "Add user", the filters and the list. The same page for
// Linux and Windows; what the two systems keep differently stands in the sheets.

// MARK: the shared pieces

/// An account as the list shows it, whatever the system.
struct AccountItem: Identifiable {
    let name: String
    let desc: String
    /// The badge of the rights of an administrator; nil for a plain account.
    let rights: String?
    var danger = false
    /// Why the account cannot sign in ("locked", "turned off"); empty when it can.
    let off: String
    var sessions = 0
    let system: Bool
    var id: String { name }
}

/// A session of the computer as the card at the top shows it.
struct AccountSession: Identifiable {
    let id: String
    let user: String
    let sub: String
    /// nil: it cannot be ended from here.
    var end: (() -> Void)?
}

enum AccountFilter: CaseIterable {
    case people, admins, system

    var title: String {
        switch self {
        case .people: L("srv.usr.f.people")
        case .admins: L("srv.usr.f.admins")
        case .system: L("srv.usr.f.system")
        }
    }

    func passes(_ a: AccountItem) -> Bool {
        switch self {
        case .people: !a.system
        case .admins: a.rights != nil && !a.system
        case .system: a.system
        }
    }
}

struct SessionsCard: View {
    let sessions: [AccountSession]

    var body: some View {
        VStack(spacing: 12) {
            ForEach(sessions) { s in
                HStack(spacing: 12) {
                    StateDot(color: Theme.ok)
                    VStack(alignment: .leading, spacing: 1) {
                        Text(s.user).font(.ub(15.5, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                        Text(s.sub).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle)
                    }
                    Spacer(minLength: 8)
                    if let end = s.end {
                        Button(action: end) {
                            Text("srv.usr.end").font(.ub(13.5, .medium)).foregroundStyle(Theme.critT).lineLimit(1)
                                .padding(.horizontal, 14).frame(height: 34)
                                .background(Capsule(style: .continuous).fill(Theme.critS))
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
        .padding(14)
        .background(RoundedRectangle(cornerRadius: 24, style: .continuous).fill(Theme.fg.opacity(0.04)))
        .overlay(RoundedRectangle(cornerRadius: 24, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .padding(.horizontal, 16).padding(.top, 8)
    }
}

struct AccountRowView: View {
    let item: AccountItem

    var body: some View {
        HStack(spacing: 12) {
            Avatar(text: String(item.name.prefix(1)).uppercased(), off: !item.off.isEmpty || item.system)
            VStack(alignment: .leading, spacing: 1) {
                Text(item.name).font(.ub(15.5, .medium)).foregroundStyle(item.off.isEmpty ? Theme.fg : Theme.mute).lineLimit(1)
                HStack(spacing: 0) {
                    if !item.off.isEmpty { Text(item.off + (item.desc.isEmpty ? "" : " · ")).foregroundStyle(Theme.warnT) }
                    Text(item.desc).foregroundStyle(Theme.mute)
                }
                .font(.ub(12.5)).lineLimit(1)
            }
            Spacer(minLength: 8)
            VStack(alignment: .trailing, spacing: 3) {
                TextBadge(text: item.rights ?? L("srv.usr.plain"), tone: item.rights == nil ? .mute : (item.danger ? .bad : .warn))
                if item.sessions > 0 {
                    Text(item.sessions > 1 ? L("srv.usr.sessionsN", item.sessions) : L("srv.usr.online")).font(.ub(11.5)).foregroundStyle(Theme.mute)
                }
            }
        }
        .padding(.horizontal, 12).padding(.vertical, 7)
        .frame(minHeight: 58)
        .contentShape(Rectangle())
    }
}

/// The page itself: the sessions, the button, the filters and the list.
struct AccountList: View {
    let accounts: [AccountItem]
    let sessions: [AccountSession]
    @Binding var filter: AccountFilter
    var canAdd = true
    let add: () -> Void
    let open: (String) -> Void
    @Environment(Selection.self) private var selection

    var body: some View {
        if !sessions.isEmpty { SessionsCard(sessions: sessions) }
        TopActions { PageButton(title: L("users.add"), icon: "userplus", primary: true) { selection.end(); add() }.disabled(!canAdd).opacity(canAdd ? 1 : 0.45) }
        HStack(spacing: 4) {
            ForEach(AccountFilter.allCases, id: \.self) { f in
                CountChip(title: f.title, count: accounts.filter(f.passes).count, on: filter == f) {
                    selection.end()
                    filter = f
                }
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 16).padding(.top, 12).padding(.bottom, 8)
        let shown = accounts.filter(filter.passes)
        if shown.isEmpty {
            Text("users.empty").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 30)
        }
        ForEach(shown) { a in
            SwipeRow(id: a.name, swipes: !a.system) {
                Button { open(a.name) } label: { AccountRowView(item: a) }.buttonStyle(.plain)
            }
        }
    }
}

/// A new password, typed twice.
struct PasswordSheet: View {
    let name: String
    /// The least length the server takes.
    var minimum = 8
    /// Returns the text of an error, or nil when the server took the password.
    let save: (String) async -> String?
    @State private var first = ""
    @State private var second = ""
    @State private var working = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    private var valid: Bool { first.count >= minimum && first.count <= 128 && first == second }

    var body: some View {
        SheetFrame(title: L("srv.usr.pw.title"), subtitle: name) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("srv.usr.f.password"), text: $first, secure: true)
                AdminField(title: L("srv.usr.pw.again"), text: $second, secure: true)
                if minimum > 1 { Text(L("srv.usr.pw.rule", minimum)).font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 22).padding(.bottom, 8) }
                InlineError(text: !second.isEmpty && first != second ? L("srv.usr.pw.differ") : error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("srv.usr.pw.change"), primary: true, busy: working, enabled: valid) {
                working = true
                Task {
                    error = await save(first)
                    working = false
                    if error == nil { dismiss() }
                }
            }
        }
    }
}

/// Removing an account: the name is typed.
struct DeleteAccountSheet: View {
    let name: String
    /// The home folder that may go with the account (Linux); nil: there is no such choice.
    var home: String?
    let delete: (_ removeHome: Bool) async -> String?
    @State private var removeHome = false
    @State private var typed = ""
    @State private var working = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        SheetFrame(title: L("srv.usr.del.title", name)) {
            VStack(alignment: .leading, spacing: 0) {
                Text("srv.usr.del.text").font(.ub(14)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.bottom, 8)
                if let home {
                    ToggleRow(title: "srv.usr.del.home", isOn: $removeHome)
                    Text(home).font(.ubMono(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.bottom, 10)
                }
                AdminField(title: L("srv.usr.del.type"), text: $typed, prompt: name, mono: true)
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("common.delete"), primary: true, danger: true, busy: working, enabled: typed == name) {
                working = true
                Task {
                    error = await delete(removeHome)
                    working = false
                    if error == nil { dismiss() }
                }
            }
        }
    }
}

// MARK: Linux

private enum HostSheet: Identifiable {
    case user(String), add, edit(String), password(String), delete(String)

    var id: String {
        switch self {
        case .user(let n): "user:" + n
        case .add: "add"
        case .edit(let n): "edit:" + n
        case .password(let n): "password:" + n
        case .delete(let n): "delete:" + n
        }
    }
}

private struct UserPatch: Encodable, Sendable {
    var groups: [String]?
    var sudo: String?
    var locked: Bool?
    var confirm = true
}

private struct Confirmed: Encodable, Sendable { var confirm = true }

private struct AddAnswer: Decodable, Sendable { var warnings: [String]? }

struct HostUsersSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var data: HostUsersState?
    @State private var ssh: [SecSession] = []
    @State private var failure: LinagerError?
    @State private var filter: AccountFilter = .people
    @State private var sheet: HostSheet?

    private var users: [HostUser] { data?.users ?? [] }
    private func user(_ name: String) -> HostUser? { users.first { $0.name == name } }
    /// The sessions of SSH come with the security of the server, where this account and this server have it.
    private var hasSecurity: Bool { shell.page?.available(card, session: model.session).contains(.security) ?? false }

    var body: some View {
        SectionScroll(ready: data != nil, failure: failure, retry: load) {
            AccountList(accounts: users.map(item), sessions: sessions, filter: $filter, canAdd: card.online, add: { sheet = .add }, open: { sheet = .user($0) })
        }
        .refreshing(every: 30) { await load() }
        .overlay(alignment: .bottom) { if selection.on { panel() } }
        .pageSheet($sheet, detents: { if case .password = $0 { [.medium, .large] } else { [.large] } }) { value in
            switch value {
            case .user(let name): userSheet(name)
            case .add:
                HostAddSheet(info: data ?? HostUsersState()) { add in await create(add) }
            case .edit(let name):
                if let u = user(name), let data {
                    HostEditSheet(user: u, info: data) { sudo, groups in
                        await change { try await model.serverDo(card.id, "PUT", "users/\(ServerJSON.escaped(name))", body: UserPatch(groups: groups, sudo: sudo)) } done: { L("srv.usr.saved", name) }
                    }
                }
            case .password(let name):
                PasswordSheet(name: name) { password in
                    struct Body: Encodable, Sendable { let password: String; var confirm = true }
                    return await change { try await model.serverDo(card.id, "POST", "users/\(ServerJSON.escaped(name))/password", body: Body(password: password)) } done: { L("srv.usr.pw.done", name) }
                }
            case .delete(let name):
                DeleteAccountSheet(name: name, home: user(name)?.home ?? "/home/\(name)") { removeHome in
                    struct Body: Encodable, Sendable { let removeHome: Bool; var confirm = true }
                    return await change { try await model.serverDo(card.id, "POST", "users/\(ServerJSON.escaped(name))/delete", body: Body(removeHome: removeHome)) } done: { L("srv.usr.del.done", name) }
                }
            }
        }
    }

    // MARK: what is shown

    private func rights(_ u: HostUser) -> String? {
        switch u.sudo ?? "none" {
        case "pw": "sudo"
        case "nopw": L("srv.usr.sudo.nopwBadge")
        case "root": "root"
        default: nil
        }
    }

    private func item(_ u: HostUser) -> AccountItem {
        let human = u.human ?? false
        let desc = (u.gecos ?? "").isEmpty ? (human ? "" : L("srv.usr.systemAccount")) : u.gecos!
        return AccountItem(name: u.name, desc: desc, rights: rights(u), danger: u.sudo == "nopw" || u.sudo == "root",
                           off: human && u.locked == true ? L("srv.usr.locked") : "", sessions: u.sessions ?? 0, system: !human)
    }

    /// The sessions of SSH one by one, then the accounts that are signed in some other way.
    private var sessions: [AccountSession] {
        var out = ssh.map { s in
            let since = (s.since ?? 0) > 0 ? Fmt.shortDate(Date(timeIntervalSince1970: TimeInterval(s.since!))) : ""
            return AccountSession(id: s.id, user: s.user, sub: ["SSH", s.ip ?? "", since].filter { !$0.isEmpty }.joined(separator: " · "),
                                  end: card.online ? { askEnd(s) } : nil)
        }
        for u in users where (u.sessions ?? 0) > 0 && !ssh.contains(where: { $0.user == u.name }) {
            out.append(AccountSession(id: "user:" + u.name, user: u.name, sub: L("srv.usr.sessionsN", u.sessions ?? 0),
                                      end: card.online && u.human == true ? { askKill(u) } : nil))
        }
        return out
    }

    /// Whether taking the rights or locking would leave nobody to administer the server.
    private func isOnlyAdmin(_ u: HostUser) -> Bool { u.isAdmin && (data?.isLastAdmin(u.name) ?? false) }

    // MARK: the panel

    private func panel() -> some View {
        let u = selection.ids.first.flatMap(user)
        func with(_ run: @escaping (HostUser) -> Void) -> ([String]) -> Void {
            { _ in
                selection.end()
                if let u { run(u) }
            }
        }
        let locked = u?.locked == true
        var actions = [
            PanelAction(icon: "pencil", title: L("srv.usr.edit"), run: with { sheet = .edit($0.name) }),
            PanelAction(icon: "key", title: L("srv.usr.pw.title"), run: with { sheet = .password($0.name) }),
        ]
        if let u, locked || !isOnlyAdmin(u) {
            actions.append(PanelAction(icon: "lock", title: L(locked ? "srv.usr.unlock" : "srv.usr.lock"), run: with { askLock($0, fromSheet: false) }))
        }
        if u?.protected != true { actions.append(PanelAction(icon: "trash", title: L("common.delete"), destructive: true, run: with { sheet = .delete($0.name) })) }
        return ActionPanel(main: actions, more: [PanelAction(icon: "copy", title: L("ctx.copyName")) { _ in
            UIPasteboard.general.string = u?.name
            selection.end()
            toaster.show(L("common.copied"))
        }])
    }

    // MARK: the sheet of an account

    @ViewBuilder private func userSheet(_ name: String) -> some View {
        if let u = user(name) {
            let human = u.human ?? false
            SheetFrame(title: u.name, subtitle: u.gecos) {
                VStack(alignment: .leading, spacing: 0) {
                    SheetFact(title: L("srv.usr.f.rights"), value: rights(u) ?? L("srv.usr.plain"), badge: rights(u) == nil ? .mute : .warn)
                    if let groups = u.groups, !groups.isEmpty { SheetFact(title: L("srv.usr.f.groups"), value: groups.joined(separator: ", ")) }
                    SheetFact(title: L("srv.usr.f.lastLogin"), value: lastLogin(u))
                    if let uid = u.uid { SheetFact(title: "UID", value: String(uid), mono: true) }
                    if let shellPath = u.shell { SheetFact(title: L("srv.usr.f.shell"), value: shellPath, mono: true) }
                    if let home = u.home { SheetFact(title: L("srv.usr.f.home"), value: home, mono: true) }
                    if !human { NoteBlock(text: L("srv.usr.systemNote")) }
                    if human && u.locked == true { NoteBlock(tone: .warn, icon: "lock", text: L("srv.usr.lockedNote")) }
                    VStack(spacing: 0) {
                        if human {
                            ActionRow(icon: "pencil", title: L("srv.usr.edit"), sub: L("srv.usr.edit.sub")) { sheet = .edit(name) }
                            ActionRow(icon: "key", title: L("srv.usr.pw.title")) { sheet = .password(name) }
                        }
                        if model.canUseTerminal && card.online && u.noShell != true {
                            ActionRow(icon: "terminal", title: L("srv.usr.terminal")) {
                                sheet = nil
                                Task {
                                    try? await Task.sleep(for: .milliseconds(380))
                                    shell.terminalUser = name
                                    shell.open(card, .terminal, toast: toaster)
                                }
                            }
                        }
                        if human {
                            if u.locked == true || !isOnlyAdmin(u) {
                                ActionRow(icon: "lock", title: L(u.locked == true ? "srv.usr.unlock" : "srv.usr.lock"), sub: L(u.locked == true ? "srv.usr.unlock.sub" : "srv.usr.lock.sub")) {
                                    sheet = nil
                                    askLock(u, fromSheet: true)
                                }
                            }
                            if (u.sessions ?? 0) > 0 {
                                ActionRow(icon: "x", title: L("srv.usr.kill")) { sheet = nil; askKill(u, fromSheet: true) }
                            }
                            if u.protected != true {
                                ActionRow(icon: "trash", title: L("common.delete"), danger: true) { sheet = .delete(name) }
                            }
                        }
                    }
                    .padding(.top, 8)
                }
            } footer: {
                ShortButton(title: L("common.close")) { sheet = nil }
            }
        }
    }

    private func lastLogin(_ u: HostUser) -> String {
        guard let at = u.lastLogin, at > 0 else { return "—" }
        let date = Date(timeIntervalSince1970: TimeInterval(at)).formatted(date: .abbreviated, time: .shortened)
        return (u.lastFrom ?? "").isEmpty ? date : "\(date) · \(u.lastFrom!)"
    }

    // MARK: what is asked first

    private func ask(_ question: AdminAsk, fromSheet: Bool) {
        if fromSheet { askAfterSheet(pop, question) } else { pop.ask(question.title, message: question.message, button: question.button, destructive: question.destructive, action: question.run) }
    }

    private func askLock(_ u: HostUser, fromSheet: Bool) {
        let lock = u.locked != true
        ask(AdminAsk(title: L(lock ? "srv.usr.lock.ask" : "srv.usr.unlock.ask", u.name), message: L(lock ? "srv.usr.lock.text" : "srv.usr.unlock.text"),
                     button: L(lock ? "srv.usr.lock" : "srv.usr.unlock"), destructive: lock) {
            Task { await act(L(lock ? "srv.usr.lock.done" : "srv.usr.unlock.done", u.name)) { try await model.serverDo(card.id, "PUT", "users/\(ServerJSON.escaped(u.name))", body: UserPatch(locked: lock)) } }
        }, fromSheet: fromSheet)
    }

    private func askKill(_ u: HostUser, fromSheet: Bool = false) {
        ask(AdminAsk(title: L("srv.usr.end.ask", u.name), message: L("srv.usr.end.text"), button: L("srv.usr.end")) {
            Task { await act(L("srv.usr.end.done")) { try await model.serverDo(card.id, "POST", "users/\(ServerJSON.escaped(u.name))/kill", body: Confirmed()) } }
        }, fromSheet: fromSheet)
    }

    private func askEnd(_ s: SecSession) {
        selection.end()
        pop.ask(L("srv.usr.end.ask", s.user), message: L("srv.usr.end.text"), button: L("srv.usr.end")) {
            struct Body: Encodable, Sendable { let session: String; var confirm = true }
            Task { await act(L("srv.usr.end.done")) { try await model.serverDo(card.id, "POST", "security/terminate", body: Body(session: s.id)) } }
        }
    }

    // MARK: calls

    /// A change from the panel or a popover: a toast tells how it went.
    private func act(_ done: String, _ call: () async throws -> Void) async {
        do {
            try await call()
            toaster.show(done)
        } catch {
            toaster.show(failText(error))
        }
        await load()
    }

    /// A change from a sheet: the error stays in the sheet.
    private func change(_ call: () async throws -> Void, done: () -> String) async -> String? {
        do {
            try await call()
            toaster.show(done())
            await load()
            return nil
        } catch {
            await load()
            return failText(error)
        }
    }

    private func create(_ add: HostUserAdd) async -> String? {
        do {
            let answer = try await model.server(card.id, "POST", "users", body: add, as: AddAnswer.self)
            let warnings = answer.warnings ?? []
            toaster.show(warnings.isEmpty ? L("srv.usr.add.done", add.name) : L("srv.usr.add.doneWarn", add.name, warnings.joined(separator: "; ")))
            await load()
            return nil
        } catch {
            return failText(error)
        }
    }

    private func load() async {
        // asked apart: the security overview reads the journal and may take long, the accounts do not wait for it
        if hasSecurity && card.online {
            Task { ssh = (try? await model.server(card.id, "GET", "security", as: SecState.self))?.sessions ?? [] }
        }
        do {
            data = try await model.server(card.id, "GET", "users", as: HostUsersState.self)
            failure = nil
        } catch {
            if data == nil { failure = pageFailure(error) }
        }
    }
}

private let sudoChoices: [(String, String)] = [("none", "srv.usr.sudo.none"), ("pw", "srv.usr.sudo.pw"), ("nopw", "srv.usr.sudo.nopw")]

private struct HostAddSheet: View {
    let info: HostUsersState
    let create: (HostUserAdd) async -> String?
    @State private var name = ""
    @State private var gecos = ""
    @State private var password = ""
    @State private var key = ""
    @State private var sudo = "none"
    @State private var groups: [String] = []
    @State private var working = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    private var nameValid: Bool { name.range(of: #"^[a-z_][a-z0-9_-]{0,31}$"#, options: .regularExpression) != nil }
    private var taken: Bool { (info.users ?? []).contains { $0.name == name } }
    private var passwordValid: Bool { password.isEmpty || (password.count >= 8 && password.count <= 128) }

    var body: some View {
        SheetFrame(title: L("srv.usr.add.title")) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("srv.usr.f.login"), text: $name, mono: true)
                InlineError(text: !name.isEmpty && !nameValid ? L("srv.usr.add.loginRule") : (taken ? L("srv.usr.add.taken") : nil))
                AdminField(title: L("srv.usr.f.gecos"), text: $gecos)
                AdminField(title: L("srv.usr.f.password"), text: $password, secure: true)
                Text("srv.usr.add.pwHint").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 22).padding(.bottom, 10)
                AdminField(title: L("srv.usr.f.key"), text: $key, prompt: "ssh-ed25519 AAAA…", mono: true, lines: 2)
                Caption("srv.usr.f.sudo").padding(.horizontal, 20).padding(.bottom, 6)
                SegBar(options: sudoChoices.map { ($0.0, L($0.1)) }, selection: $sudo).padding(.horizontal, 20)
                if sudo == "nopw" { NoteBlock(tone: .warn, icon: "alert", text: L("srv.usr.sudo.nopwHint")) }
                if !(info.groups ?? []).isEmpty {
                    Caption("srv.usr.f.groups").padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 2)
                    ForEach(info.groups ?? [], id: \.self) { g in
                        PickRow(title: g, on: groups.contains(g)) { groups.toggle(g) }
                    }
                }
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("srv.usr.add.create"), primary: true, busy: working, enabled: nameValid && !taken && passwordValid) {
                working = true
                let shells = info.shells ?? []
                let shellPath = shells.contains("/bin/bash") ? "/bin/bash" : (shells.first ?? "/bin/bash")
                let add = HostUserAdd(name: name, gecos: gecos.trimmingCharacters(in: .whitespaces), shell: shellPath, home: "", groups: groups, sudo: sudo,
                                      password: password, sshKey: key.trimmingCharacters(in: .whitespacesAndNewlines))
                Task {
                    error = await create(add)
                    working = false
                    if error == nil { dismiss() }
                }
            }
        }
    }
}

private struct HostEditSheet: View {
    let user: HostUser
    let info: HostUsersState
    /// Only what was changed is given; the rest is nil.
    let save: (_ sudo: String?, _ groups: [String]?) async -> String?
    @State private var sudo: String
    @State private var groups: [String]
    @State private var working = false
    @State private var error: String?
    private let startSudo: String
    private let startGroups: [String]
    @Environment(\.dismiss) private var dismiss

    init(user: HostUser, info: HostUsersState, save: @escaping (String?, [String]?) async -> String?) {
        self.user = user
        self.info = info
        self.save = save
        // the draft starts from the account as it is when the sheet opens: the list refreshed in the background does not reset it
        let sudo = user.sudo == "root" || user.sudo == nil ? "none" : user.sudo!
        let groups = (info.groups ?? []).filter { (user.groups ?? []).contains($0) }
        startSudo = sudo
        startGroups = groups
        _sudo = State(initialValue: sudo)
        _groups = State(initialValue: groups)
    }

    private var groupsChanged: Bool { Set(groups) != Set(startGroups) }
    private var blocked: Bool { startSudo != "none" && sudo == "none" && info.isLastAdmin(user.name) }

    var body: some View {
        SheetFrame(title: L("srv.usr.edit.title", user.name)) {
            VStack(alignment: .leading, spacing: 0) {
                Caption("srv.usr.f.sudo").padding(.horizontal, 20).padding(.bottom, 6)
                SegBar(options: sudoChoices.map { ($0.0, L($0.1)) }, selection: $sudo).padding(.horizontal, 20)
                if sudo == "nopw" { NoteBlock(tone: .warn, icon: "alert", text: L("srv.usr.sudo.nopwHint")) }
                if blocked { NoteBlock(tone: .warn, icon: "alert", text: L("srv.usr.lastAdmin")) }
                if !(info.groups ?? []).isEmpty {
                    Caption("srv.usr.f.groups").padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 2)
                    ForEach(info.groups ?? [], id: \.self) { g in
                        PickRow(title: g, on: groups.contains(g)) { groups.toggle(g) }
                    }
                }
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("common.save"), primary: true, busy: working, enabled: !blocked && (sudo != startSudo || groupsChanged)) {
                working = true
                Task {
                    error = await save(sudo != startSudo ? sudo : nil, groupsChanged ? groups : nil)
                    working = false
                    if error == nil { dismiss() }
                }
            }
        }
    }
}

extension Array where Element: Equatable {
    /// Puts the element in, or takes it out.
    mutating func toggle(_ element: Element) {
        if let i = firstIndex(of: element) { remove(at: i) } else { append(element) }
    }
}
