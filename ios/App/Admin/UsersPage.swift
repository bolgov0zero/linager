import LinagerKit
import SwiftUI

/// What the sheet over the page of the users shows.
enum UsersSheet: Identifiable, Equatable {
    case user(Int64)
    case access(Int64)
    /// "Role and access" at one of its steps, as the card of the user asks.
    case step(Int64, AccessStep)
    case password(Int64)
    case new

    var id: String {
        switch self {
        case .user(let i): "user:\(i)"
        case .access(let i): "access:\(i)"
        case .step(let i, let s): "step:\(i):\(s.rawValue)"
        case .password(let i): "password:\(i)"
        case .new: "new"
        }
    }
}

/// The users of the server: who they are, their role and what they may reach.
@MainActor
@Observable
final class UsersModel {
    private(set) var users: [UserRow] = []
    private(set) var loaded = false
    private(set) var loading = false
    private(set) var working = false
    private(set) var tags: [TagItem] = []
    private(set) var qsTags: [TagItem] = []
    var error: String?
    var filter: UserFilter = .all
    var sheet: UsersSheet?
    private weak var app: AppModel?

    func attach(_ model: AppModel) { app = model }

    var shown: [UserRow] { users.filter(filter.passes) }
    func user(_ id: Int64) -> UserRow? { users.first { $0.id == id } }
    func user(_ id: String) -> UserRow? { Int64(id).flatMap(user) }

    func load(quiet: Bool = false) async {
        guard let app else { return }
        if !quiet { loading = true; error = nil }
        defer { loading = false; loaded = true }
        do { users = try await app.users() } catch { if !quiet || !loaded { self.error = adminErrorText(error) } }
    }

    func loadTags() async {
        guard let app else { return }
        if tags.isEmpty { tags = (try? await app.tags()) ?? [] }
        if qsTags.isEmpty { qsTags = (try? await app.qsTags()) ?? [] }
    }

    /// Runs a change and reads the list again; returns whether the server took it.
    @discardableResult
    private func run(_ change: (AppModel) async throws -> Void) async -> Bool {
        guard let app else { return false }
        working = true
        defer { working = false }
        do {
            try await change(app)
            error = nil
            await load(quiet: true)
            return true
        } catch {
            self.error = adminErrorText(error)
            await load(quiet: true)
            return false
        }
    }

    func setDisabled(_ ids: [Int64], _ disabled: Bool) async -> Bool {
        await run { app in for id in ids { try await app.userDisable(id: id, disabled: disabled) } }
    }

    func setNotify(_ id: Int64, _ on: Bool) async -> Bool {
        await run { try await $0.userNotify(id: id, enabled: on) }
    }

    func delete(_ ids: [Int64]) async -> Bool {
        await run { app in for id in ids { try await app.userDelete(id: id) } }
    }

    func reset2fa(_ ids: [Int64]) async -> Bool {
        await run { app in for id in ids { try await app.userReset2fa(id: id) } }
    }

    func setPassword(_ id: Int64, _ password: String) async -> Bool {
        await run { try await $0.userSetPassword(id: id, password: password) }
    }

    /// Makes a user; returns whether the server took it.
    func create(login: String, name: String, password: String, role: UserRole, access: UserAccess, notify: Bool) async -> Bool {
        await run { try await $0.userCreate(login: login, name: name, password: password, role: role, access: access, notify: notify) }
    }

    func saveAccess(_ user: UserRow, name: String, role: UserRole, notify: Bool, access: UserAccess) async -> Bool {
        await run { app in
            if name != user.name { try await app.userRename(id: user.id, name: name) }
            let n = notify && role != .auditor
            if n != user.notify { try await app.userNotify(id: user.id, enabled: n) }
            try await app.userAccess(id: user.id, role: role, access: role == .admin ? UserAccess() : access)
        }
    }
}

// MARK: page

struct UsersPage: View {
    @Bindable var model: UsersModel
    @Environment(AppModel.self) private var app
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            TopActions {
                PageButton(title: L("users.add"), icon: "userplus", primary: true) { model.sheet = .new }
            }
            PageNote(text: L("users.hint"))
            HStack(spacing: 4) {
                ForEach(UserFilter.allCases, id: \.self) { f in
                    CountChip(title: L("users.filter.\(f.rawValue)"), count: f.count(in: model.users), on: model.filter == f) {
                        selection.end()
                        model.filter = f
                    }
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 16).padding(.top, 14)
            if let e = model.error { FormNote(text: e).padding(.horizontal, 20).padding(.top, 10) }
            if !model.loaded || (model.loading && model.users.isEmpty) {
                ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 60)
            } else if model.shown.isEmpty {
                Text("users.empty").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 50)
            } else {
                ForEach(model.shown) { u in
                    SwipeRow(id: String(u.id), swipes: !u.current, multi: true) {
                        Button { model.sheet = .user(u.id) } label: { UserListRow(user: u) }.buttonStyle(.plain)
                    }
                }
            }
            Text("users.foot").font(.ub(11.5)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).multilineTextAlignment(.center).padding(.top, 24).padding(.horizontal, 20)
        }
        .padding(.bottom, selection.on ? 110 : 0)
        .task {
            model.attach(app)
            await model.load()
        }
        .onDisappear { selection.end() }
        .sheet(item: $model.sheet) { sheet in
            Group {
                switch sheet {
                case .user(let id): UserSheet(model: model, id: id, ask: ask)
                case .access(let id): AccessFlowSheet(model: model, id: id)
                case .step(let id, let step): AccessFlowSheet(model: model, id: id, start: step)
                case .password(let id): UserPasswordSheet(model: model, id: id)
                case .new: AccessFlowSheet(model: model, id: nil)
                }
            }
            .presentationDetents(Self.detents(sheet))
            .presentationDragIndicator(.visible)
            .presentationCornerRadius(32)
        }
    }

    private static func detents(_ sheet: UsersSheet) -> Set<PresentationDetent> {
        switch sheet {
        case .new, .access, .step, .user: [.large]
        default: [.medium, .large]
        }
    }

    private func ask(_ a: AdminAsk) {
        model.sheet = nil
        Task {
            try? await Task.sleep(for: .milliseconds(380))
            pop.ask(a.title, message: a.message, button: a.button, destructive: a.destructive, action: a.run)
        }
    }
}

extension UserRole {
    var title: String {
        switch self {
        case .admin: L("role.admin")
        case .operator: L("role.operator")
        case .auditor: L("role.auditor")
        }
    }

    var hint: String { L("users.roleHint.\(rawValue)") }
}

/// What a user may reach, in one line.
func accessSummary(_ u: UserRow) -> String {
    switch u.userRole {
    case .admin: L("users.full")
    case .operator: L("users.accessOp", u.access?.reach ?? 0, u.access?.agentModules.count ?? 0) + (u.access?.quickSupport == true ? " · Quick Support" : "")
            + (u.access?.devices == false ? " · " + L("acx.sum.console") : "")
    case .auditor: L("users.accessAud", u.access?.reach ?? 0)
    }
}

struct UserListRow: View {
    let user: UserRow

    var body: some View {
        HStack(spacing: 12) {
            Avatar(text: user.initials, off: user.disabled)
            VStack(alignment: .leading, spacing: 1) {
                HStack(spacing: 6) {
                    Text(user.displayName).font(.ub(15, .medium)).foregroundStyle(user.disabled ? Theme.mute : Theme.fg).lineLimit(1)
                    if user.current { TextBadge(text: L("users.you"), tone: .info) }
                }
                Text(user.login).font(.ubMono(12)).foregroundStyle(Theme.mute).lineLimit(1)
                HStack(spacing: 0) {
                    if user.disabled { Text(L("users.disabled") + " · ").foregroundStyle(Theme.warnT) }
                    Text(accessSummary(user))
                }
                .font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1)
            }
            Spacer(minLength: 8)
            VStack(alignment: .trailing, spacing: 4) {
                TextBadge(text: user.userRole.title, tone: user.userRole == .admin ? .mute : .info)
                TextBadge(text: L(user.totpEnabled ? "users.2fa.on" : "users.2fa.off"), tone: user.totpEnabled ? .ok : .mute)
            }
        }
        .padding(.horizontal, 12).padding(.vertical, 7)
        .frame(minHeight: 62)
        .contentShape(Rectangle())
    }
}

/// A time as the server writes it, with or without fractions of a second.
func parseISO(_ s: String) -> Date? {
    if let d = ISO8601DateFormatter().date(from: s) { return d }
    let f = ISO8601DateFormatter()
    f.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
    return f.date(from: s)
}

// MARK: a new password

struct UserPasswordSheet: View {
    let model: UsersModel
    let id: Int64
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster
    @State private var password = ""
    @State private var problem: String?

    var body: some View {
        SheetFrame(title: L("users.pw.title"), subtitle: model.user(id)?.login) {
            VStack(spacing: 0) {
                AdminField(title: L("users.password"), text: $password, secure: true)
                InlineError(text: problem)
                PageNote(text: L("users.pw.note"))
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("users.act.pw"), primary: true, busy: model.working) {
                if !UserForm.passwordValid(password) { problem = L("users.err.password"); return }
                Task {
                    if await model.setPassword(id, password) {
                        toaster.show(L("users.toast.pw"))
                        dismiss()
                    } else {
                        problem = model.error
                    }
                }
            }
        }
    }
}

// MARK: the panel of the select mode

struct UsersPanel: View {
    let model: UsersModel
    @Environment(Selection.self) private var selection
    @Environment(Toaster.self) private var toaster
    @Environment(PopCenter.self) private var pop

    var body: some View {
        let access = PanelAction(icon: "shield", title: L("users.panel.access"), single: true) { ids in
            selection.end()
            if let id = ids.first.flatMap({ Int64($0) }) { model.sheet = .access(id) }
        }
        let disable = PanelAction(icon: "power", title: L("users.act.disable")) { ids in
            let list = ids.compactMap { model.user($0) }.filter { !$0.current }
            selection.end()
            guard !list.isEmpty else { return }
            if list.allSatisfy(\.disabled) {
                Task {
                    if await model.setDisabled(list.map(\.id), false) { toaster.show(L("users.toast.enabledMany", list.count)) } else { toaster.show(model.error ?? "") }
                }
            } else {
                pop.ask(L("users.disable.many", list.count), message: L("users.disable.textMany"), button: L("users.act.disable")) {
                    Task { if await model.setDisabled(list.map(\.id), true) { toaster.show(L("users.toast.disabledMany", list.count)) } else { toaster.show(model.error ?? "") } }
                }
            }
        }
        let delete = PanelAction(icon: "trash", title: L("common.delete"), destructive: true) { ids in
            let list = ids.compactMap { model.user($0) }.filter { !$0.current }
            selection.end()
            guard !list.isEmpty else { return }
            pop.ask(L("users.delete.many", list.count), message: L("users.delete.textMany"), button: L("common.delete")) {
                Task { if await model.delete(list.map(\.id)) { toaster.show(L("users.toast.deletedMany", list.count)) } else { toaster.show(model.error ?? "") } }
            }
        }
        let pw = PanelAction(icon: "key", title: L("users.act.pw"), single: true) { ids in
            selection.end()
            if let id = ids.first.flatMap({ Int64($0) }) { model.sheet = .password(id) }
        }
        let tfa = PanelAction(icon: "lock", title: L("users.act.2fa")) { ids in
            let list = ids.compactMap { model.user($0) }.filter { $0.totpEnabled && !$0.current }
            selection.end()
            if list.isEmpty { toaster.show(L("users.2fa.none")); return }
            pop.ask(L("users.2fa.title"), message: L("users.2fa.textMany"), button: L("users.act.2fa")) {
                Task { if await model.reset2fa(list.map(\.id)) { toaster.show(L("users.toast.2fa")) } else { toaster.show(model.error ?? "") } }
            }
        }
        ActionPanel(main: [access], icons: [disable, delete], more: [pw, tfa])
    }
}
