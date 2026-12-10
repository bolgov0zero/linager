import LinagerKit
import SwiftUI

/// A new user, or the role and the access of one. A new user goes through the steps of the role in order; an existing one opens at the
/// check of everything (a line for each step with what it holds) and opens any of them from there. The rules are in `AccessRules`.
struct AccessFlowSheet: View {
    let model: UsersModel
    /// Nil: a new user.
    let id: Int64?
    /// The step to open an existing user at; the check of everything when it is not one of the role.
    var start: AccessStep? = nil
    @Environment(AppModel.self) private var app
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster

    @State private var step: AccessStep = .user
    @State private var name = ""
    @State private var login = ""
    @State private var password = ""
    @State private var notify = false
    @State private var draft = AccessDraft()
    /// The user as it was when the sheet opened: the list may be read again under it.
    @State private var before = AccessDraft()
    @State private var beforeName = ""
    @State private var beforeNotify = false
    @State private var problem: String?
    @State private var ready = false
    @State private var open: Set<Int64> = []
    @State private var query = ""
    @State private var byTags = false

    private var isNew: Bool { id == nil }
    private var flow: [AccessStep] { AccessStep.flow(draft.role) }
    private var single: Bool { flow.count == 1 }
    private var tree: DeviceTree { DeviceTree(folders: app.folders, cards: app.cards) }

    private var userOk: Bool {
        let n = name.trimmingCharacters(in: .whitespaces)
        guard !n.isEmpty else { return false }
        return !isNew || (UserForm.loginValid(login) && !taken && UserForm.passwordValid(password))
    }
    private var taken: Bool { isNew && model.users.contains { $0.login == login } }
    private var valid: Bool { userOk && !draft.needsConnection }
    private var changed: Bool { draft != before || name.trimmingCharacters(in: .whitespaces) != beforeName || notify != beforeNotify }

    var body: some View {
        SheetFrame(title: title, subtitle: subtitle, back: back, note: total) {
            VStack(alignment: .leading, spacing: 0) {
                if isNew && !single { progress }
                switch step {
                case .user: userStep
                case .sections: sectionsStep
                case .devices: devicesStep
                case .modules: modulesStep
                case .web: webStep
                case .quickSupport: quickSupportStep
                case .review: reviewStep
                }
                InlineError(text: problem).padding(.top, 8)
            }
        } footer: {
            footer
        }
        .task {
            if !ready {
                ready = true
                if let id, let u = model.user(id) {
                    name = u.name
                    login = u.login
                    notify = u.notify
                    draft = AccessDraft(role: u.userRole, access: u.access)
                    step = u.userRole == .admin ? .user : (start.flatMap { AccessStep.flow(u.userRole).contains($0) ? $0 : nil } ?? .review)
                }
                before = draft
                beforeName = name.trimmingCharacters(in: .whitespaces)
                beforeNotify = notify
            }
            await model.loadTags()
        }
    }

    // MARK: frame

    private var title: String {
        if step == .review && !isNew { return L("users.access.title") }
        if single { return L(isNew ? "users.new" : "users.access.title") }
        return stepTitle(step)
    }

    private var subtitle: String {
        let who = [name.trimmingCharacters(in: .whitespaces), login].filter { !$0.isEmpty }.joined(separator: " · ")
        guard isNew && !single, let i = flow.firstIndex(of: step) else { return who }
        return L("acx.stepOf", i + 1, flow.count) + (who.isEmpty ? "" : " · " + who)
    }

    private var back: (() -> Void)? {
        !isNew && !single && step != .review ? { go(.review) } : nil
    }

    /// How many devices and modules the person would get, over the buttons of the steps that decide it.
    private var total: String? {
        guard step == .devices || step == .modules else { return nil }
        let devices = L("acx.total.devices", tree.visible(draft).count)
        return draft.role == .operator ? devices + " · " + L("acx.total.modules", draft.effectiveModules.count) : devices
    }

    private var progress: some View {
        HStack(spacing: 4) {
            ForEach(Array(flow.enumerated()), id: \.element) { n, s in
                Capsule().fill(n <= (flow.firstIndex(of: step) ?? 0) ? (n < (flow.firstIndex(of: step) ?? 0) && summary(s).bad ? Theme.warn : Theme.accent) : Theme.track)
                    .frame(height: 4)
            }
        }
        .padding(.horizontal, 20).padding(.bottom, 10)
        .accessibilityHidden(true)
    }

    @ViewBuilder private var footer: some View {
        let blocked = (step == .user && !userOk) || ((step == .modules || step == .review) && draft.needsConnection)
        if isNew && !single {
            let i = flow.firstIndex(of: step) ?? 0
            ShortButton(title: L(i > 0 ? "acx.back" : "common.cancel")) { if i > 0 { go(flow[i - 1]) } else { dismiss() } }
            if step == .review {
                ShortButton(title: L("users.create"), primary: true, busy: model.working, enabled: valid) { save() }
            } else {
                ShortButton(title: L("acx.next"), primary: true, enabled: !blocked) { go(flow[i + 1]) }
            }
        } else if !isNew && !single && step != .review {
            // a check and no word: back to the lines of everything
            ShortButton(title: "", icon: "check", primary: true, enabled: !blocked) { go(.review) }
                .accessibilityLabel(Text("common.done"))
        } else {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L(isNew ? "users.create" : "acx.save"), primary: true, busy: model.working, enabled: valid && (isNew || changed)) { save() }
        }
    }

    private func go(_ s: AccessStep) {
        problem = nil
        query = ""
        step = s
    }

    private func save() {
        let n = name.trimmingCharacters(in: .whitespaces)
        Task {
            if let id {
                guard let u = model.user(id) else { dismiss(); return }
                if await model.saveAccess(u, name: n, role: draft.role, notify: notify, access: draft.access) {
                    toaster.show(L("users.toast.saved"))
                    dismiss()
                } else {
                    problem = model.error
                }
            } else {
                if await model.create(login: login, name: n, password: password, role: draft.role, access: draft.access, notify: notify && draft.role != .auditor) {
                    toaster.show(L("users.toast.created"))
                    dismiss()
                } else {
                    problem = model.error
                }
            }
        }
    }

    // MARK: summaries

    private func stepTitle(_ s: AccessStep) -> String {
        s == .quickSupport ? "Quick Support" : L("acx.step.\(s.rawValue)")
    }

    private func stepIcon(_ s: AccessStep) -> String {
        switch s {
        case .user: "user"
        case .sections: "grid"
        case .devices: "computer"
        case .modules: "layers"
        case .web: "waypoints"
        case .quickSupport: "buoy"
        case .review: "check"
        }
    }

    /// What a step holds, in one line, and whether it needs a look.
    private func summary(_ s: AccessStep) -> (text: String, bad: Bool) {
        switch s {
        case .user: return ([draft.role.title, login].filter { !$0.isEmpty }.joined(separator: " · "), false)
        case .sections: return (L(draft.devices ? "acx.sum.both" : "acx.sum.console"), false)
        case .devices:
            var how: [String] = []
            if !draft.groups.isEmpty { how.append(L("acx.sum.folders", draft.groups.count)) }
            if !draft.servers.isEmpty { how.append(L("acx.sum.single", draft.servers.count)) }
            if !draft.tags.isEmpty { how.append(L("acx.sum.tags", draft.tags.count)) }
            let n = tree.visible(draft).count
            if how.isEmpty && n == 0 { return (L("acx.sum.none"), true) }
            return (([L("acx.total.devices", n)] + how).joined(separator: " · "), false)
        case .modules:
            if draft.needsConnection { return (L("acx.sum.needConnect"), true) }
            let list = draft.effectiveModules
            let first = list.prefix(3).map { L("admod.\($0)") }.joined(separator: ", ")
            return (list.count > 3 ? L("acx.sum.more", first, list.count - 3) : first, false)
        case .web: return (draft.web.isEmpty ? L("acx.sum.noWeb") : L("acx.sum.web", draft.web.count), false)
        case .quickSupport:
            if !draft.quickSupport { return (L("qs.access.off"), false) }
            return draft.qsTags.isEmpty ? (L("acx.sum.qsNoTags"), true) : (L("acx.sum.qsOn", draft.qsTags.count), false)
        case .review: return (L("acx.sum.review"), false)
        }
    }

    // MARK: steps

    private func caption(_ text: String) -> some View {
        Caption(verbatim: text).frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 4)
    }

    private func note(_ tone: TextBadge.Tone, _ text: String) -> some View {
        UpdateNote(tone: tone, icon: tone == .info ? "info" : "alert", text: text).padding(.horizontal, 16).padding(.top, 8)
    }

    @ViewBuilder private var userStep: some View {
        AdminField(title: L("users.name"), text: $name)
        if isNew {
            AdminField(title: L("users.login"), text: $login, mono: true)
            if !login.isEmpty && (taken || !UserForm.loginValid(login)) { InlineError(text: L(taken ? "users.err.taken" : "users.err.login")) }
            AdminField(title: L("users.password"), text: $password, secure: true)
        }
        caption(L("users.role"))
        VStack(spacing: 6) {
            ForEach(UserRole.allCases, id: \.self) { r in ChoiceCard(title: r.title, hint: L("acx.roleShort.\(r.rawValue)"), on: draft.role == r) { draft.role = r } }
        }
        .padding(.horizontal, 16)
        PageNote(text: draft.role.hint)
        if !isNew && before.role == .operator && draft.role != .operator { note(.warn, L("acx.roleDrop")) }
        if draft.role != .auditor {
            ToggleRow(title: "users.notify", isOn: $notify).padding(.top, 6)
            PageNote(text: L("users.notify.hint"))
        }
    }

    @ViewBuilder private var sectionsStep: some View {
        sectionLine(icon: "terminal", title: L("sec.console"), sub: L("acx.sec.console")) { TextBadge(text: L("acx.sec.always")) }
        Button {
            Haptics.choose()
            draft.devices.toggle()
        } label: {
            sectionLine(icon: "computer", title: L("sec.servers"), sub: L("acx.sec.devices")) { PillSwitch(isOn: draft.devices) }
        }
        .buttonStyle(.plain)
        .accessibilityValue(Text(draft.devices ? "common.on" : "common.off"))
        note(.info, L(draft.devices ? "acx.sec.pageOn" : "acx.sec.pageOff"))
        PageNote(text: L("acx.sec.webNote"))
    }

    private func sectionLine<T: View>(icon: String, title: String, sub: String, @ViewBuilder _ trailing: () -> T) -> some View {
        HStack(spacing: 12) {
            tile(icon, warn: false)
            VStack(alignment: .leading, spacing: 0) {
                Text(title).font(.ub(15)).foregroundStyle(Theme.fg)
                Text(sub).font(.ub(12.5)).foregroundStyle(Theme.mute).multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
            }
            Spacer(minLength: 8)
            trailing()
        }
        .frame(minHeight: 64)
        .padding(.horizontal, 20)
        .contentShape(Rectangle())
    }

    private func tile(_ icon: String, warn: Bool) -> some View {
        Icon(icon, 18).foregroundStyle(warn ? Theme.warnT : Theme.fg2)
            .frame(width: 34, height: 34)
            .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(warn ? Theme.warnS : Theme.chip))
    }

    // MARK: devices

    @ViewBuilder private var devicesStep: some View {
        HStack(spacing: 4) {
            CountChip(title: L("acx.dev.tree"), count: draft.groups.count + draft.servers.count, on: !byTags) { byTags = false }
            CountChip(title: L("users.tags"), count: draft.tags.count, on: byTags) { byTags = true }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 16).padding(.bottom, 8)
        if byTags {
            if model.tags.isEmpty { Text("users.tags.none").font(.ub(14)).foregroundStyle(Theme.mute).padding(20) }
            ForEach(model.tags) { t in
                PickRow(title: t.name, sub: L("acx.total.devices", app.cards.filter { c in c.tags.contains { $0.id == t.id } }.count), on: draft.tags.contains(t.id)) { toggle(&draft.tags, t.id) }
            }
            PageNote(text: L("acx.dev.tagsHint"))
        } else {
            search
            let rows = tree.rows(open: open, query: query, looseName: L("list.noFolder"))
            if rows.isEmpty { Text("ui.noResults").font(.ub(14)).foregroundStyle(Theme.mute).padding(20) }
            LazyVStack(spacing: 0) {
                ForEach(rows) { row in
                    switch row {
                    case .folder(let fid, let folderName, let depth, let isOpen): folderRow(fid, folderName, depth, isOpen)
                    case .device(let card, let depth): deviceRow(card, depth)
                    }
                }
            }
            PageNote(text: L("acx.dev.folderHint"))
        }
    }

    private var search: some View {
        HStack(spacing: 8) {
            Icon("search", 16).foregroundStyle(Theme.mute)
            TextField("", text: $query, prompt: Text("acx.dev.search").foregroundStyle(Theme.mute))
                .font(.ub(14.5)).foregroundStyle(Theme.fg).tint(Theme.accent)
                .textInputAutocapitalization(.never).autocorrectionDisabled()
        }
        .padding(.horizontal, 13).frame(height: 40)
        .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.chip))
        .padding(.horizontal, 16).padding(.bottom, 4)
    }

    private func folderRow(_ fid: Int64, _ folderName: String, _ depth: Int, _ isOpen: Bool) -> some View {
        let st = tree.state(draft, folder: fid)
        let sub = st.whole && fid != FolderRows.looseId ? L("acx.dev.whole") : st.visible > 0 ? L("acx.dev.part", st.visible, st.total) : st.total > 0 ? L("acx.total.devices", st.total) : L("acx.dev.empty")
        return HStack(spacing: 6) {
            Button {
                if !open.insert(fid).inserted { open.remove(fid) }
            } label: {
                HStack(spacing: 8) {
                    Icon("right", 14).foregroundStyle(Theme.mute).rotationEffect(.degrees(isOpen ? 90 : 0)).frame(width: 22, height: 34)
                    VStack(alignment: .leading, spacing: 0) {
                        Text(folderName).font(.ub(15, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                        Text(sub).font(.ub(12.5)).foregroundStyle(st.whole || st.visible > 0 ? Theme.accentT : Theme.mute).lineLimit(1)
                    }
                    Spacer(minLength: 0)
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityValue(Text(isOpen ? "dash.expanded" : "dash.collapsed"))
            Button {
                Haptics.choose()
                tree.toggle(&draft, folder: fid)
            } label: {
                CheckBox(on: st.whole, mixed: st.mixed, dimmed: st.inherited).frame(width: 44, height: 44).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .disabled(st.inherited || (fid == FolderRows.looseId && st.total == 0))
            .accessibilityLabel(Text(folderName))
            .accessibilityAddTraits(st.whole ? .isSelected : [])
        }
        .frame(minHeight: 46)
        .padding(.leading, 12 + CGFloat(depth) * 18).padding(.trailing, 10)
    }

    private func deviceRow(_ card: ServerCard, _ depth: Int) -> some View {
        let why = tree.why(draft, card)
        let fixed = why != nil && why != .own
        let sub: String
        switch why {
        case .folder: sub = L("acx.dev.byFolder")
        case .tag(let t): sub = L("acx.dev.byTag", model.tags.first { $0.id == t }?.name ?? "#\(t)")
        default: sub = card.address
        }
        return Button {
            Haptics.choose()
            toggle(&draft.servers, card.id)
        } label: {
            HStack(spacing: 6) {
                VStack(alignment: .leading, spacing: 0) {
                    Text(card.name).font(.ub(15)).foregroundStyle(Theme.fg).lineLimit(1)
                    Text(sub).font(.ub(12.5)).foregroundStyle(fixed ? Theme.accentT : Theme.mute).lineLimit(1)
                }
                Spacer(minLength: 8)
                CheckBox(on: why != nil || draft.servers.contains(card.id), mixed: false, dimmed: fixed).frame(width: 44, height: 44)
            }
            .frame(minHeight: 46)
            .padding(.leading, 42 + CGFloat(depth) * 18).padding(.trailing, 10)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(fixed)
        .accessibilityAddTraits(why != nil ? .isSelected : [])
    }

    private func toggle<T: Equatable>(_ list: inout [T], _ v: T) {
        if let i = list.firstIndex(of: v) { list.remove(at: i) } else { list.append(v) }
    }

    // MARK: modules, web, Quick Support, check

    @ViewBuilder private var modulesStep: some View {
        if draft.needsConnection { note(.warn, L("acx.mod.needConnect")) }
        ForEach(draft.devices ? AdminModules.groups : AdminModules.consoleGroups, id: \.key) { g in
            caption(L("admod.group.\(g.key)") + (g.key == "connect" ? " · " + L("acx.mod.required") : ""))
            ForEach(g.modules, id: \.self) { m in
                PickRow(title: L("admod.\(m)"), sub: AdminModules.root.contains(m) ? L("admod.root") : nil, on: draft.modules.contains(m)) { toggle(&draft.modules, m) }
            }
        }
        if !draft.devices { note(.info, L("acx.mod.pageOnly")) }
        if AdminModules.hasRoot(draft.effectiveModules) { note(.warn, L("admod.rootWarn")) }
    }

    @ViewBuilder private var webStep: some View {
        PageNote(text: L("users.web.hint"))
        if app.webResources.isEmpty { Text("users.web.none").font(.ub(14)).foregroundStyle(Theme.mute).padding(20) }
        ForEach(app.webResources) { w in PickRow(title: w.name, sub: w.address, on: draft.web.contains(w.id)) { toggle(&draft.web, w.id) } }
    }

    @ViewBuilder private var quickSupportStep: some View {
        PickRow(title: L("qs.access.allow"), sub: L("qs.access.allowHint"), on: draft.quickSupport) { draft.quickSupport.toggle() }
        if draft.quickSupport {
            note(.warn, L("qs.access.warn"))
            caption(L("users.tags"))
            if model.qsTags.isEmpty { Text("qs.access.noTags").font(.ub(14)).foregroundStyle(Theme.mute).padding(20) }
            ForEach(model.qsTags) { t in PickRow(title: t.name, on: draft.qsTags.contains(t.id)) { toggle(&draft.qsTags, t.id) } }
        }
    }

    private struct Warning: Identifiable {
        let id: AccessStep
        let text: String
        let stop: Bool
    }

    /// What is worth a second look before saving; the one that stops it comes first.
    private var warnings: [Warning] {
        var out: [Warning] = []
        guard draft.role != .admin else { return out }
        if draft.needsConnection { out.append(Warning(id: .modules, text: L("acx.mod.needConnect"), stop: true)) }
        let other = draft.role == .operator && (!draft.web.isEmpty || (draft.quickSupport && !draft.qsTags.isEmpty))
        if tree.visible(draft).isEmpty && !other { out.append(Warning(id: .devices, text: L("acx.warn.noDevices"), stop: false)) }
        if draft.role == .operator && draft.quickSupport && draft.qsTags.isEmpty { out.append(Warning(id: .quickSupport, text: L("acx.warn.qs"), stop: false)) }
        return out
    }

    @ViewBuilder private var reviewStep: some View {
        ForEach(warnings) { w in
            Button { go(w.id) } label: { UpdateNote(tone: w.stop ? .bad : .warn, icon: "alert", text: w.text) }
                .buttonStyle(.plain)
                .padding(.horizontal, 16).padding(.bottom, 8)
        }
        ForEach(flow.filter { $0 != .review }, id: \.self) { s in
            let sum = summary(s)
            Button { go(s) } label: {
                HStack(spacing: 12) {
                    tile(stepIcon(s), warn: sum.bad)
                    VStack(alignment: .leading, spacing: 0) {
                        Text(stepTitle(s)).font(.ub(15)).foregroundStyle(Theme.fg)
                        Text(sum.text).font(.ub(12.5)).foregroundStyle(sum.bad ? Theme.warnT : Theme.mute).lineLimit(2).multilineTextAlignment(.leading)
                    }
                    Spacer(minLength: 8)
                    if !isNew && stepChanged(s) { Circle().fill(Theme.accent).frame(width: 7, height: 7) }
                    Icon("right", 14).foregroundStyle(Theme.mute)
                }
                .frame(minHeight: 56)
                .padding(.horizontal, 20)
                .contentShape(Rectangle())
            }
            .buttonStyle(SoftPress())
        }
    }

    private func stepChanged(_ s: AccessStep) -> Bool {
        func same<T: Hashable>(_ a: [T], _ b: [T]) -> Bool { Set(a) == Set(b) }
        switch s {
        case .user: return name.trimmingCharacters(in: .whitespaces) != beforeName || draft.role != before.role || notify != beforeNotify
        case .sections: return draft.devices != before.devices
        case .devices: return !same(draft.groups, before.groups) || !same(draft.servers, before.servers) || !same(draft.tags, before.tags)
        case .modules: return !same(draft.modules, before.modules)
        case .web: return !same(draft.web, before.web)
        case .quickSupport: return draft.quickSupport != before.quickSupport || !same(draft.qsTags, before.qsTags)
        case .review: return false
        }
    }
}

/// The box of a choice: ticked, partly (a line), or empty; dimmed when it is decided elsewhere.
struct CheckBox: View {
    let on: Bool
    let mixed: Bool
    let dimmed: Bool

    var body: some View {
        ZStack {
            RoundedRectangle(cornerRadius: 8, style: .continuous).fill(on || mixed ? Theme.accent : .clear)
            RoundedRectangle(cornerRadius: 8, style: .continuous).strokeBorder(on || mixed ? Theme.accent : Theme.fg.opacity(0.2), lineWidth: 2)
            if on { Icon("check", 14).foregroundStyle(Theme.onAccent) } else if mixed { Icon("minus", 14).foregroundStyle(Theme.onAccent) }
        }
        .frame(width: 24, height: 24)
        .opacity(dimmed ? 0.45 : 1)
    }
}
