import LinagerKit
import SwiftUI

/// What the sheet over the page of the users shows.
enum UsersSheet: Identifiable, Equatable {
    case user(Int64)
    case access(Int64)
    case password(Int64)
    case new

    var id: String {
        switch self {
        case .user(let i): "user:\(i)"
        case .access(let i): "access:\(i)"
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

    func delete(_ ids: [Int64]) async -> Bool {
        await run { app in for id in ids { try await app.userDelete(id: id) } }
    }

    func reset2fa(_ ids: [Int64]) async -> Bool {
        await run { app in for id in ids { try await app.userReset2fa(id: id) } }
    }

    func setPassword(_ id: Int64, _ password: String) async -> Bool {
        await run { try await $0.userSetPassword(id: id, password: password) }
    }

    /// Makes a user; returns its id (found again by the login), or nil when the server refused.
    func create(login: String, name: String, password: String, role: UserRole) async -> Int64? {
        let ok = await run { try await $0.userCreate(login: login, name: name, password: password, role: role, access: UserAccess(), notify: false) }
        return ok ? users.first { $0.login == login }?.id : nil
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
                case .access(let id): UserAccessSheet(model: model, id: id)
                case .password(let id): UserPasswordSheet(model: model, id: id)
                case .new: NewUserSheet(model: model)
                }
            }
            .presentationDetents(Self.detents(sheet))
            .presentationDragIndicator(.visible)
            .presentationCornerRadius(32)
        }
    }

    private static func detents(_ sheet: UsersSheet) -> Set<PresentationDetent> {
        switch sheet {
        case .new, .access, .user: [.large]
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

// MARK: the sheet of a user

struct UserSheet: View {
    let model: UsersModel
    let id: Int64
    let ask: (AdminAsk) -> Void
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster

    var body: some View {
        if let u = model.user(id) {
            SheetFrame(title: u.displayName, subtitle: "\(u.login) · \(u.userRole.title)") {
                VStack(alignment: .leading, spacing: 0) {
                    fact("users.f.2fa", L(u.totpEnabled ? "users.on" : "users.off"))
                    fact("users.f.access", accessSummary(u))
                    fact("users.f.notify", u.userRole == .auditor ? "—" : L(u.notify ? "users.notify.on" : "users.notify.off"))
                    fact("users.f.created", created(u.createdAt))
                    if u.disabled { note(.warn, L("users.disabledNote")) }
                    if u.current {
                        note(.info, L("users.selfNote"))
                    } else {
                        VStack(spacing: 0) {
                            ActionRow(icon: "shield", title: L("users.act.access"), sub: u.userRole.title) { model.sheet = .access(id) }
                            ActionRow(icon: "key", title: L("users.act.pw"), sub: L("users.sessionsEnd")) { model.sheet = .password(id) }
                            ActionRow(icon: "lock", title: L("users.act.2fa"), sub: L("users.sessionsEnd"), enabled: u.totpEnabled) {
                                ask(AdminAsk(title: L("users.2fa.title"), message: L("users.2fa.text", u.login), button: L("users.act.2fa")) {
                                    Task { if await model.reset2fa([id]) { toaster.show(L("users.toast.2fa")) } else { toaster.show(model.error ?? "") } }
                                })
                            }
                            ActionRow(icon: "power", title: L(u.disabled ? "users.act.enable" : "users.act.disable"), sub: L(u.disabled ? "users.act.enable.sub" : "users.act.disable.sub")) {
                                if u.disabled {
                                    Task {
                                        if await model.setDisabled([id], false) { toaster.show(L("users.toast.enabled", u.login)) } else { toaster.show(model.error ?? "") }
                                        dismiss()
                                    }
                                } else {
                                    ask(AdminAsk(title: L("users.disable.title"), message: L("users.disable.text", u.login), button: L("users.act.disable")) {
                                        Task { if await model.setDisabled([id], true) { toaster.show(L("users.toast.disabled", u.login)) } else { toaster.show(model.error ?? "") } }
                                    })
                                }
                            }
                            ActionRow(icon: "trash", title: L("common.delete"), sub: L("users.delete.sub"), danger: true) {
                                ask(AdminAsk(title: L("users.delete.title"), message: L("users.delete.text", u.login), button: L("common.delete")) {
                                    Task { if await model.delete([id]) { toaster.show(L("users.toast.deleted", u.login)) } else { toaster.show(model.error ?? "") } }
                                })
                            }
                        }
                        .padding(.top, 8)
                    }
                }
            } footer: {
                ShortButton(title: L("common.close")) { dismiss() }
            }
        } else {
            SheetFrame(title: "—") { Color.clear.frame(height: 1) } footer: { ShortButton(title: L("common.close")) { dismiss() } }
        }
    }

    private func fact(_ title: LocalizedStringKey, _ value: String) -> some View { FactRow(title, value) }

    private func note(_ tone: TextBadge.Tone, _ text: String) -> some View {
        UpdateNote(tone: tone, icon: tone == .warn ? "alert" : "info", text: text).padding(.horizontal, 16).padding(.top, 8)
    }

    private func created(_ iso: String) -> String {
        guard let d = parseISO(iso) else { return iso.isEmpty ? "—" : iso }
        return d.formatted(date: .abbreviated, time: .omitted)
    }
}

/// A time as the server writes it, with or without fractions of a second.
func parseISO(_ s: String) -> Date? {
    if let d = ISO8601DateFormatter().date(from: s) { return d }
    let f = ISO8601DateFormatter()
    f.formatOptions = [.withInternetDateTime, .withFractionalSeconds]
    return f.date(from: s)
}

// MARK: a new user and a new password

struct NewUserSheet: View {
    let model: UsersModel
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster
    @State private var name = ""
    @State private var login = ""
    @State private var password = ""
    @State private var role: UserRole = .operator
    @State private var problem: String?

    var body: some View {
        SheetFrame(title: L("users.new"), subtitle: nil) {
            VStack(spacing: 0) {
                AdminField(title: L("users.name"), text: $name)
                AdminField(title: L("users.login"), text: $login, mono: true)
                AdminField(title: L("users.password"), text: $password, secure: true)
                Caption("users.role").frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 20).padding(.bottom, 6)
                VStack(spacing: 6) {
                    ForEach(UserRole.allCases, id: \.self) { r in ChoiceCard(title: r.title, hint: r.hint, on: role == r) { role = r } }
                }
                .padding(.horizontal, 16).padding(.bottom, 12)
                InlineError(text: problem)
                if role != .admin { PageNote(text: L("users.new.access")) }
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("users.create"), primary: true, busy: model.working) {
                let n = name.trimmingCharacters(in: .whitespaces), l = login.trimmingCharacters(in: .whitespaces)
                if n.isEmpty { problem = L("users.err.name"); return }
                if !UserForm.loginValid(l) { problem = L("users.err.login"); return }
                if model.users.contains(where: { $0.login == l }) { problem = L("users.err.taken"); return }
                if !UserForm.passwordValid(password) { problem = L("users.err.password"); return }
                Task {
                    if let id = await model.create(login: l, name: n, password: password, role: role) {
                        toaster.show(L("users.toast.created"))
                        if role == .admin { dismiss() } else { model.sheet = .access(id) }
                    } else {
                        problem = model.error
                    }
                }
            }
        }
    }
}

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

// MARK: role and access

struct UserAccessSheet: View {
    let model: UsersModel
    let id: Int64
    @Environment(AppModel.self) private var app
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster

    private enum Step: Hashable { case main, servers, tags, web, modules, quickSupport }
    @State private var step: Step = .main
    @State private var name = ""
    @State private var role: UserRole = .operator
    @State private var notify = false
    @State private var access = UserAccess()
    @State private var problem: String?
    @State private var ready = false

    var body: some View {
        Group {
            switch step {
            case .main: main
            case .servers: servers
            case .tags: tagsStep
            case .web: webStep
            case .modules: modulesStep
            case .quickSupport: quickSupportStep
            }
        }
        .task {
            if !ready, let u = model.user(id) {
                ready = true
                name = u.name
                role = u.userRole
                notify = u.notify
                access = u.access ?? UserAccess()
            }
            await model.loadTags()
        }
    }

    // the first page

    private var main: some View {
        SheetFrame(title: L("users.access.title"), subtitle: model.user(id)?.login) {
            VStack(spacing: 0) {
                AdminField(title: L("users.name"), text: $name)
                Caption("users.role").frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 20).padding(.bottom, 6)
                VStack(spacing: 6) {
                    ForEach(UserRole.allCases, id: \.self) { r in ChoiceCard(title: r.title, hint: r.hint, on: role == r) { role = r } }
                }
                .padding(.horizontal, 16)
                if role != .admin {
                    Caption("users.accessCap").frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 20).padding(.top, 16).padding(.bottom, 2)
                    ActionRow(icon: "computer", title: L("users.servers"), trailing: "\(access.servers.count + access.groups.count)") { step = .servers }
                    ActionRow(icon: "tag", title: L("users.tags"), trailing: "\(access.tags.count)") { step = .tags }
                    if role == .operator {
                        ActionRow(icon: "waypoints", title: L("users.web"), trailing: "\(access.web.count)") { step = .web }
                        ActionRow(icon: "layers", title: L("users.modules"), trailing: "\(access.agentModules.count)") { step = .modules }
                        ActionRow(icon: "buoy", title: "Quick Support", trailing: access.quickSupport ? "\(access.qsTags.count)" : L("qs.access.off")) { step = .quickSupport }
                    }
                }
                if role != .auditor {
                    ToggleRow(title: "users.notify", isOn: $notify).padding(.top, 10)
                    PageNote(text: L("users.notify.hint"))
                }
                InlineError(text: problem).padding(.top, 8)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("users.apply"), primary: true, busy: model.working) {
                guard let u = model.user(id) else { dismiss(); return }
                let n = name.trimmingCharacters(in: .whitespaces)
                if n.isEmpty { problem = L("users.err.name"); return }
                Task {
                    if await model.saveAccess(u, name: n, role: role, notify: notify, access: access) {
                        toaster.show(L("users.toast.saved"))
                        dismiss()
                    } else {
                        problem = model.error
                    }
                }
            }
        }
    }

    // a page of choices

    private func choices<C: View>(_ title: String, _ sub: String, count: Int, @ViewBuilder _ content: () -> C) -> some View {
        SheetFrame(title: title, subtitle: sub) {
            VStack(alignment: .leading, spacing: 0) { content() }
        } footer: {
            // a check and how many are picked, no word
            ShortButton(title: count > 0 ? "\(count)" : "", icon: "check", primary: true) { step = .main }
                .accessibilityLabel(Text(L("users.done", count)))
        }
    }

    private func toggle<T: Equatable>(_ list: inout [T], _ v: T) {
        if let i = list.firstIndex(of: v) { list.remove(at: i) } else { list.append(v) }
    }

    private var servers: some View {
        let folders = app.folders
        return choices(L("users.servers"), L("users.servers.hint"), count: access.servers.count + access.groups.count) {
            if !folders.isEmpty {
                Caption("users.folders").padding(.horizontal, 20).padding(.top, 8).padding(.bottom, 2)
                ForEach(folders) { f in
                    PickRow(title: f.name, sub: f.parentId.flatMap { p in folders.first { $0.id == p }?.name }, on: access.groups.contains(f.id)) { toggle(&access.groups, f.id) }
                }
            }
            Caption("users.servers.cap").padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 2)
            ForEach(app.cards.sorted { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }) { c in
                PickRow(title: c.name, sub: c.folderId.flatMap { f in folders.first { $0.id == f }?.name }, on: access.servers.contains(c.id)) { toggle(&access.servers, c.id) }
            }
        }
    }

    private var tagsStep: some View {
        choices(L("users.tags"), L("users.tags.hint"), count: access.tags.count) {
            if model.tags.isEmpty { Text("users.tags.none").font(.ub(14)).foregroundStyle(Theme.mute).padding(20) }
            ForEach(model.tags) { t in PickRow(title: t.name, on: access.tags.contains(t.id)) { toggle(&access.tags, t.id) } }
        }
    }

    private var quickSupportStep: some View {
        choices("Quick Support", L("qs.access.hint"), count: access.qsTags.count) {
            PickRow(title: L("qs.access.allow"), sub: L("qs.access.allowHint"), on: access.quickSupport) { access.quickSupport.toggle() }
            if access.quickSupport {
                UpdateNote(tone: .warn, icon: "alert", text: L("qs.access.warn")).padding(.horizontal, 16).padding(.top, 8)
                Caption("users.tags").padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 2)
                if model.qsTags.isEmpty { Text("qs.access.noTags").font(.ub(14)).foregroundStyle(Theme.mute).padding(20) }
                ForEach(model.qsTags) { t in PickRow(title: t.name, on: access.qsTags.contains(t.id)) { toggle(&access.qsTags, t.id) } }
            }
        }
    }

    private var webStep: some View {
        choices(L("users.web"), L("users.web.hint"), count: access.web.count) {
            if app.webResources.isEmpty { Text("users.web.none").font(.ub(14)).foregroundStyle(Theme.mute).padding(20) }
            ForEach(app.webResources) { w in PickRow(title: w.name, sub: w.address, on: access.web.contains(w.id)) { toggle(&access.web, w.id) } }
        }
    }

    private var modulesStep: some View {
        choices(L("users.modules"), L("users.modules.hint"), count: access.agentModules.count) {
            ForEach(AdminModules.groups, id: \.key) { g in
                Caption(verbatim: L("admod.group.\(g.key)")).padding(.horizontal, 20).padding(.top, 12).padding(.bottom, 2)
                ForEach(g.modules, id: \.self) { m in
                    PickRow(title: L("admod.\(m)"), sub: AdminModules.root.contains(m) ? L("admod.root") : nil, on: access.modules.contains(m)) { toggle(&access.modules, m) }
                }
            }
            if AdminModules.hasRoot(access.modules) {
                UpdateNote(tone: .warn, icon: "alert", text: L("admod.rootWarn")).padding(.horizontal, 16).padding(.top, 14)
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
