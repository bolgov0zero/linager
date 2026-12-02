import LinagerKit
import SwiftUI

// The accounts of a Windows computer: the page of HostUsersSection with what Windows keeps (groups, a turned off account, the sessions).

private enum WinSheet: Identifiable {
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

private let adminGroups = ["Administrators", "Администраторы"]

private struct WinAdd: Encodable, Sendable {
    let name: String
    let fullName: String
    let password: String
    let groups: [String]
    var confirm = true
}

private struct WinUpdate: Encodable, Sendable {
    let name: String
    var enabled: Bool?
    var groups: [String]?
    var confirm = true
}

private struct WinName: Encodable, Sendable {
    let name: String
    var password: String?
    var confirm = true
}

/// The text of a state of a Windows session; the word of the agent when there is none.
func winSessionState(_ state: String?) -> String {
    switch (state ?? "").lowercased() {
    case "active": L("srv.winses.active")
    case "disconnected": L("srv.winses.disconnected")
    case "connected": L("srv.winses.connected")
    case "idle": L("srv.winses.idle")
    case let other: other
    }
}

/// "console · active", "RDP 10.0.2.15 · disconnected".
func winSessionText(_ s: WinSession) -> String {
    let kind: String = switch s.type {
    case "console": L("srv.winses.console")
    case "rdp": (s.client ?? "").isEmpty ? "RDP" : "RDP \(s.client!)"
    default: L("srv.winses.other")
    }
    return [kind, winSessionState(s.state)].filter { !$0.isEmpty }.joined(separator: " · ")
}

struct WinUsersSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var data: WinUsersState?
    @State private var failure: LinagerError?
    @State private var filter: AccountFilter = .people
    @State private var sheet: WinSheet?

    private var users: [WinUser] { data?.users ?? [] }
    private func user(_ name: String) -> WinUser? { users.first { $0.name == name } }
    private var adminGroup: String? { (data?.groups ?? []).first { adminGroups.contains($0) } }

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
                WinAddSheet(groups: data?.groups ?? [], adminGroup: adminGroup, taken: users.map(\.name)) { add in
                    await change(L("srv.usr.add.done", add.name)) { try await call("add", add) }
                }
            case .edit(let name):
                if let u = user(name) {
                    WinEditSheet(user: u, groups: data?.groups ?? [], adminGroup: adminGroup) { groups in
                        await change(L("srv.usr.saved", name)) { try await call("update", WinUpdate(name: name, groups: groups)) }
                    }
                }
            case .password(let name):
                PasswordSheet(name: name, minimum: 1) { password in
                    await change(L("srv.usr.pw.done", name)) { try await call("passwd", WinName(name: name, password: password)) }
                }
            case .delete(let name):
                DeleteAccountSheet(name: name) { _ in
                    await change(L("srv.usr.del.done", name)) { try await call("delete", WinName(name: name)) }
                }
            }
        }
    }

    // MARK: what is shown

    private func sessionsCount(_ name: String) -> Int {
        (data?.sessions ?? []).filter { ($0.user ?? "").caseInsensitiveCompare(name) == .orderedSame }.count
    }

    private func item(_ u: WinUser) -> AccountItem {
        let desc = [u.fullName, u.description].compactMap { $0 }.first { !$0.isEmpty } ?? (u.builtin == true ? L("srv.usr.builtin") : "")
        return AccountItem(name: u.name, desc: desc, rights: u.isAdmin ? L("srv.usr.admin") : nil, off: u.enabled == false ? L("srv.usr.disabled") : "",
                           sessions: sessionsCount(u.name), system: u.isSystem)
    }

    private var sessions: [AccountSession] {
        (data?.sessions ?? []).filter { !($0.user ?? "").isEmpty }.map { s in
            AccountSession(id: String(s.id), user: s.user ?? "", sub: winSessionText(s), end: card.online ? { askLogoff(s) } : nil)
        }
    }

    // MARK: the panel

    private func panel() -> some View {
        let u = selection.ids.first.flatMap(user)
        func with(_ run: @escaping (WinUser) -> Void) -> ([String]) -> Void {
            { _ in
                selection.end()
                if let u { run(u) }
            }
        }
        let off = u?.enabled == false
        var actions = [
            PanelAction(icon: "pencil", title: L("srv.usr.edit"), run: with { sheet = .edit($0.name) }),
            PanelAction(icon: "key", title: L("srv.usr.pw.title"), run: with { sheet = .password($0.name) }),
        ]
        if off || u?.builtin != true { actions.append(PanelAction(icon: "lock", title: L(off ? "srv.usr.enable" : "srv.usr.disable"), run: with { askEnabled($0, fromSheet: false) })) }
        if u?.builtin != true { actions.append(PanelAction(icon: "trash", title: L("common.delete"), destructive: true, run: with { sheet = .delete($0.name) })) }
        return ActionPanel(main: actions, more: [PanelAction(icon: "copy", title: L("ctx.copyName")) { _ in
            UIPasteboard.general.string = u?.name
            selection.end()
            toaster.show(L("common.copied"))
        }])
    }

    // MARK: the sheet of an account

    @ViewBuilder private func userSheet(_ name: String) -> some View {
        if let u = user(name) {
            SheetFrame(title: u.name, subtitle: u.fullName) {
                VStack(alignment: .leading, spacing: 0) {
                    SheetFact(title: L("srv.usr.f.rights"), value: u.isAdmin ? L("srv.usr.admin") : L("srv.usr.plain"), badge: u.isAdmin ? .warn : .mute)
                    if let groups = u.groups, !groups.isEmpty { SheetFact(title: L("srv.usr.f.groups"), value: groups.joined(separator: ", ")) }
                    SheetFact(title: L("srv.usr.f.lastLogin"), value: (u.lastLogon ?? 0) > 0 ? Date(timeIntervalSince1970: TimeInterval(u.lastLogon!)).formatted(date: .abbreviated, time: .shortened) : "—")
                    if let d = u.description, !d.isEmpty { SheetFact(title: L("srv.usr.f.gecos"), value: d) }
                    if u.enabled == false { NoteBlock(tone: .warn, icon: "lock", text: L("srv.usr.disabledNote")) }
                    VStack(spacing: 0) {
                        ActionRow(icon: "pencil", title: L("srv.usr.edit"), sub: L("srv.usr.edit.sub")) { sheet = .edit(name) }
                        ActionRow(icon: "key", title: L("srv.usr.pw.title")) { sheet = .password(name) }
                        if u.enabled == false || u.builtin != true {
                            ActionRow(icon: "lock", title: L(u.enabled == false ? "srv.usr.enable" : "srv.usr.disable"), sub: u.enabled == false ? nil : L("srv.usr.lock.sub")) {
                                sheet = nil
                                askEnabled(u, fromSheet: true)
                            }
                        }
                        if u.builtin != true {
                            ActionRow(icon: "trash", title: L("common.delete"), danger: true) { sheet = .delete(name) }
                        }
                    }
                    .padding(.top, 8)
                }
            } footer: {
                ShortButton(title: L("common.close")) { sheet = nil }
            }
        }
    }

    // MARK: what is asked first

    private func askEnabled(_ u: WinUser, fromSheet: Bool) {
        let enable = u.enabled == false
        let question = AdminAsk(title: L(enable ? "srv.usr.enable.ask" : "srv.usr.disable.ask", u.name), message: enable ? nil : L("srv.usr.disable.text"),
                                button: L(enable ? "srv.usr.enable" : "srv.usr.disable"), destructive: !enable) {
            Task { await act(L(enable ? "srv.usr.enable.done" : "srv.usr.disable.done", u.name)) { try await call("update", WinUpdate(name: u.name, enabled: enable)) } }
        }
        if fromSheet { askAfterSheet(pop, question) } else { pop.ask(question.title, message: question.message, button: question.button, destructive: question.destructive, action: question.run) }
    }

    private func askLogoff(_ s: WinSession) {
        selection.end()
        pop.ask(L("srv.usr.end.ask", s.user ?? ""), message: L("srv.winses.endText"), button: L("srv.usr.end")) {
            struct Body: Encodable, Sendable { let id: Int; var confirm = true }
            Task { await act(L("srv.usr.end.done")) { try await call("logoff", Body(id: s.id)) } }
        }
    }

    // MARK: calls

    private func call(_ action: String, _ body: any Encodable & Sendable) async throws {
        try await model.serverDo(card.id, "POST", "win/users/\(action)", body: body)
    }

    private func act(_ done: String, _ run: () async throws -> Void) async {
        do {
            try await run()
            toaster.show(done)
        } catch {
            toaster.show(failText(error))
        }
        await load()
    }

    private func change(_ done: String, _ run: () async throws -> Void) async -> String? {
        do {
            try await run()
            toaster.show(done)
            await load()
            return nil
        } catch {
            return failText(error)
        }
    }

    private func load() async {
        do {
            data = try await model.server(card.id, "POST", "win/users/state", body: [String: String](), as: WinUsersState.self)
            failure = nil
        } catch {
            if data == nil { failure = pageFailure(error) }
        }
    }
}

private struct WinAddSheet: View {
    let groups: [String]
    let adminGroup: String?
    let taken: [String]
    let create: (WinAdd) async -> String?
    @State private var name = ""
    @State private var full = ""
    @State private var password = ""
    @State private var admin = false
    @State private var picked: [String] = []
    @State private var working = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    private var login: String { name.trimmingCharacters(in: .whitespaces) }
    private var exists: Bool { taken.contains { $0.caseInsensitiveCompare(login) == .orderedSame } }

    var body: some View {
        SheetFrame(title: L("srv.usr.add.title")) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("srv.usr.f.login"), text: $name, mono: true)
                InlineError(text: login.count > 20 ? L("srv.usr.add.winLong") : (exists ? L("srv.usr.add.taken") : nil))
                AdminField(title: L("srv.usr.f.fullName"), text: $full)
                AdminField(title: L("srv.usr.f.password"), text: $password, secure: true)
                Text("srv.usr.add.winPwHint").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 22).padding(.bottom, 6)
                if adminGroup != nil { ToggleRow(title: "srv.usr.adminRights", isOn: $admin) }
                let others = groups.filter { $0 != adminGroup }
                if !others.isEmpty {
                    Caption("srv.usr.f.groups").padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 2)
                    ForEach(others, id: \.self) { g in PickRow(title: g, on: picked.contains(g)) { picked.toggle(g) } }
                }
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("srv.usr.add.create"), primary: true, busy: working, enabled: !login.isEmpty && login.count <= 20 && !exists && !password.isEmpty) {
                working = true
                var all = picked
                if admin, let adminGroup { all.append(adminGroup) }
                let add = WinAdd(name: login, fullName: full.trimmingCharacters(in: .whitespaces), password: password, groups: all)
                Task {
                    error = await create(add)
                    working = false
                    if error == nil { dismiss() }
                }
            }
        }
        .onAppear { if picked.isEmpty { picked = groups.filter { $0 == "Users" || $0 == "Пользователи" } } }
    }
}

private struct WinEditSheet: View {
    let user: WinUser
    let groups: [String]
    let adminGroup: String?
    let save: ([String]) async -> String?
    @State private var picked: [String]
    @State private var working = false
    @State private var error: String?
    private let start: [String]
    @Environment(\.dismiss) private var dismiss

    init(user: WinUser, groups: [String], adminGroup: String?, save: @escaping ([String]) async -> String?) {
        self.user = user
        self.groups = groups
        self.adminGroup = adminGroup
        self.save = save
        start = user.groups ?? []
        _picked = State(initialValue: user.groups ?? [])
    }

    var body: some View {
        SheetFrame(title: L("srv.usr.edit.title", user.name)) {
            VStack(alignment: .leading, spacing: 0) {
                if let adminGroup {
                    ToggleRow(title: "srv.usr.adminRights", isOn: Binding(get: { picked.contains(adminGroup) }, set: { _ in picked.toggle(adminGroup) }))
                }
                let others = groups.filter { $0 != adminGroup }
                if !others.isEmpty {
                    Caption("srv.usr.f.groups").padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 2)
                    ForEach(others, id: \.self) { g in PickRow(title: g, on: picked.contains(g)) { picked.toggle(g) } }
                }
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("common.save"), primary: true, busy: working, enabled: Set(picked) != Set(start)) {
                working = true
                Task {
                    error = await save(picked)
                    working = false
                    if error == nil { dismiss() }
                }
            }
        }
    }
}
