import LinagerKit
import SwiftUI

/// The card of a user: who it is, what they may reach (a line for each step of "Role and access", which opens at that step), how they
/// sign in and what can be done with the account.
struct UserSheet: View {
    let model: UsersModel
    let id: Int64
    let ask: (AdminAsk) -> Void
    @Environment(AppModel.self) private var app
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster

    /// A long list of single devices is cut: "Role and access" has them all.
    private static let singles = 8

    var body: some View {
        if let u = model.user(id) {
            SheetFrame(title: u.displayName, subtitle: "\(u.login) · \(created(u.createdAt))") {
                VStack(alignment: .leading, spacing: 0) {
                    badges(u)
                    if u.userRole != .admin { stats(u) }
                    if u.disabled { UpdateNote(tone: .warn, icon: "lock", text: L("ucard.disabled")).padding(.horizontal, 16).padding(.top, 8) }
                    caption("ucard.access")
                    access(u)
                    caption("ucard.security")
                    security(u)
                }
            } footer: {
                ShortButton(title: L("common.close")) { dismiss() }
                if !u.current { ShortButton(title: L("ucard.edit"), icon: "pencil", primary: true) { edit(.review) } }
            }
            .task { await model.loadTags() }
        } else {
            SheetFrame(title: "—") { Color.clear.frame(height: 1) } footer: { ShortButton(title: L("common.close")) { dismiss() } }
        }
    }

    private func edit(_ step: AccessStep) {
        guard model.user(id)?.current == false else { return }
        model.sheet = .step(id, step)
    }

    private func caption(_ key: String) -> some View {
        Caption(verbatim: L(key)).frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 20).padding(.top, 16).padding(.bottom, 2)
    }

    private func badges(_ u: UserRow) -> some View {
        HStack(spacing: 6) {
            TextBadge(text: u.userRole.title, tone: u.userRole == .admin ? .info : .mute)
            TextBadge(text: L(u.totpEnabled ? "users.2fa.on" : "users.2fa.off"), tone: u.totpEnabled ? .ok : .mute)
            if u.current { TextBadge(text: L("users.you"), tone: .info) }
            if u.disabled { TextBadge(text: L("users.disabled"), tone: .warn) }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 20)
    }

    // MARK: what is given

    private var tree: DeviceTree { DeviceTree(folders: app.folders, cards: app.cards) }
    private func draft(_ u: UserRow) -> AccessDraft { AccessDraft(role: u.userRole, access: u.access) }

    private func stats(_ u: UserRow) -> some View {
        let d = draft(u)
        var cells: [(step: AccessStep, value: String, label: String)] = [(.devices, "\(tree.visible(d).count)", L("acx.step.devices"))]
        if u.userRole == .operator {
            cells.append((.modules, "\(d.modules.count)", L("acx.step.modules")))
            cells.append((.web, "\(d.web.count)", L("acx.step.web")))
        }
        return HStack(spacing: 6) {
            ForEach(cells, id: \.step) { c in
                Button { edit(c.step) } label: {
                    VStack(spacing: 0) {
                        Text(c.value).font(.ub(19, .bold)).foregroundStyle(c.value == "0" ? Theme.mute : Theme.fg).monospacedDigit()
                        Text(c.label).font(.ub(11)).foregroundStyle(Theme.mute).lineLimit(1)
                    }
                    .frame(maxWidth: .infinity).padding(.vertical, 9)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.chip))
                }
                .buttonStyle(.plain)
            }
        }
        .padding(.horizontal, 16).padding(.top, 10)
    }

    @ViewBuilder private func access(_ u: UserRow) -> some View {
        if u.userRole == .admin {
            UpdateNote(tone: .info, icon: "shieldok", text: L("ucard.full")).padding(.horizontal, 16).padding(.top, 6)
        } else {
            let d = draft(u)
            let seen = tree.visible(d).count
            let empty = d.groups.isEmpty && d.tags.isEmpty && d.servers.isEmpty
            row(.sections, icon: "grid", warn: false) {
                ChipFlow {
                    if u.userRole == .operator { chip(L("sec.console"), "terminal", main: true) }
                    if u.userRole == .auditor || d.devices { chip(L("sec.servers"), "computer", main: true) }
                }
            }
            row(.devices, icon: "computer", aside: L("ucard.visible", seen), warn: empty) {
                if empty {
                    line(L("acx.sum.none"), warn: true)
                } else {
                    ChipFlow {
                        ForEach(d.groups, id: \.self) { g in
                            let inside = tree.subtree(g)
                            chip((app.folders.first { $0.id == g }?.name ?? "#\(g)") + " · \(app.cards.filter { c in c.folderId.map(inside.contains) == true }.count)", "folder")
                        }
                        ForEach(d.tags, id: \.self) { t in
                            let tag = model.tags.first { $0.id == t }
                            dotChip((tag?.name ?? "#\(t)") + " · \(app.cards.filter { c in c.tags.contains { $0.id == t } }.count)", color: tag?.color)
                        }
                        ForEach(d.servers.prefix(Self.singles), id: \.self) { s in chip(app.cards.first { $0.id == s }?.name ?? "…", "monitor") }
                        if d.servers.count > Self.singles { chip(L("ucard.more", d.servers.count - Self.singles), nil) }
                    }
                }
            }
            if u.userRole == .operator {
                row(.modules, icon: "layers", warn: d.needsConnection) {
                    if d.modules.isEmpty {
                        line(L("acx.sum.needConnect"), warn: true)
                    } else {
                        let ordered = AdminModules.groups.flatMap(\.modules)
                        let connect = ordered.filter { AdminModules.connect.contains($0) && d.modules.contains($0) }
                        let rest = d.modules.filter { !AdminModules.connect.contains($0) }
                        ChipFlow {
                            ForEach(connect, id: \.self) { m in chip(L("admod.\(m)"), moduleIcon(m), main: true) }
                            ForEach(rest, id: \.self) { m in chip(L("admod.\(m)"), moduleIcon(m)) }
                        }
                        if d.needsConnection { line(L("acx.sum.needConnect"), warn: true) }
                    }
                }
                row(.web, icon: "waypoints", warn: false) {
                    if d.web.isEmpty {
                        line(L("acx.sum.noWeb"))
                    } else {
                        ChipFlow {
                            ForEach(d.web, id: \.self) { w in
                                let r = app.webResources.first { $0.id == w }
                                HStack(spacing: 5) {
                                    WebIcon(name: r?.icon ?? "globe", size: 13)
                                    Text(r?.name ?? "#\(w)").font(.ub(12))
                                }
                                .modifier(ChipShape(main: false))
                            }
                        }
                    }
                }
                row(.quickSupport, icon: "buoy", warn: d.quickSupport && d.qsTags.isEmpty) {
                    if !d.quickSupport {
                        line(L("qs.access.off"))
                    } else if d.qsTags.isEmpty {
                        line(L("ucard.qsNoTags"), warn: true)
                    } else {
                        ChipFlow {
                            ForEach(d.qsTags, id: \.self) { t in
                                let tag = model.qsTags.first { $0.id == t }
                                dotChip(tag?.name ?? "#\(t)", color: tag?.color)
                            }
                        }
                    }
                }
            }
        }
    }

    private func row<Content: View>(_ step: AccessStep, icon: String, aside: String = "", warn: Bool, @ViewBuilder _ content: () -> Content) -> some View {
        let body = content()
        return Button { edit(step) } label: {
            HStack(alignment: .top, spacing: 12) {
                Icon(icon, 18).foregroundStyle(warn ? Theme.warnT : Theme.fg2)
                    .frame(width: 34, height: 34)
                    .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(warn ? Theme.warnS : Theme.chip))
                VStack(alignment: .leading, spacing: 4) {
                    HStack(spacing: 6) {
                        Text(step == .quickSupport ? "Quick Support" : L("acx.step.\(step.rawValue)")).font(.ub(15)).foregroundStyle(Theme.fg)
                        if !aside.isEmpty { Text(aside).font(.ub(12)).foregroundStyle(Theme.mute) }
                    }
                    body
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                Icon("right", 14).foregroundStyle(Theme.mute).padding(.top, 10)
            }
            .padding(.horizontal, 20).padding(.vertical, 8)
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress())
    }

    private func line(_ text: String, warn: Bool = false) -> some View {
        Text(text).font(.ub(12.5)).foregroundStyle(warn ? Theme.warnT : Theme.mute).multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
    }

    private func chip(_ text: String, _ icon: String?, main: Bool = false) -> some View {
        HStack(spacing: 5) {
            if let icon { Icon(icon, 13) }
            Text(text).font(.ub(12)).lineLimit(1)
        }
        .modifier(ChipShape(main: main))
    }

    private func dotChip(_ text: String, color: String?) -> some View {
        HStack(spacing: 5) {
            RoundedRectangle(cornerRadius: 2).fill(Color(rgb: TagPalette.rgb(color ?? "gray"))).frame(width: 8, height: 8)
            Text(text).font(.ub(12)).lineLimit(1)
        }
        .modifier(ChipShape(main: false))
    }

    private func moduleIcon(_ m: String) -> String {
        switch m {
        case "terminal": "terminal"
        case "desktop": "monitor"
        case "assistant": "buoy"
        case "assistant_view": "eye"
        case "files": "folder"
        case "processes": "cpu"
        case "services": "checks"
        case "users": "users"
        case "logs": "log"
        case "apt": "update"
        case "disk": "disk"
        case "network": "network"
        case "firewall": "shield"
        case "security": "shieldok"
        case "docker": "container"
        case "virt": "boxes"
        default: "layers"
        }
    }

    // MARK: sign-in and account

    @ViewBuilder private func security(_ u: UserRow) -> some View {
        if u.current {
            UpdateNote(tone: .info, icon: "info", text: L("users.selfNote")).padding(.horizontal, 16).padding(.top, 6)
        } else {
            ActionRow(icon: "key", title: L("users.act.pw"), sub: L("users.sessionsEnd")) { model.sheet = .password(id) }
            ActionRow(icon: "lock", title: L("users.act.2fa"), sub: u.totpEnabled ? L("ucard.totpOn", u.recoveryLeft) : L("ucard.totpOff"), enabled: u.totpEnabled) {
                ask(AdminAsk(title: L("users.2fa.title"), message: L("users.2fa.text", u.login), button: L("users.act.2fa")) {
                    Task { if await model.reset2fa([id]) { toaster.show(L("users.toast.2fa")) } else { toaster.show(model.error ?? "") } }
                })
            }
            if u.userRole != .auditor {
                ToggleRow(title: "users.notify", isOn: Binding(get: { u.notify }, set: { on in
                    Task { if await !model.setNotify(id, on) { toaster.show(model.error ?? "") } }
                }))
            }
            caption("ucard.account")
            ActionRow(icon: "power", title: L(u.disabled ? "users.act.enable" : "users.act.disable"), sub: L(u.disabled ? "users.act.enable.sub" : "users.act.disable.sub")) {
                if u.disabled {
                    Task {
                        if await model.setDisabled([id], false) { toaster.show(L("users.toast.enabled", u.login)) } else { toaster.show(model.error ?? "") }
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
    }

    private func created(_ iso: String) -> String {
        guard let d = parseISO(iso) else { return iso.isEmpty ? "—" : iso }
        return d.formatted(date: .abbreviated, time: .omitted)
    }
}

/// The look of a chip of the card.
private struct ChipShape: ViewModifier {
    let main: Bool

    func body(content: Content) -> some View {
        content
            .foregroundStyle(main ? Theme.accentT : Theme.fg2)
            .padding(.horizontal, 8).frame(height: 24)
            .background(RoundedRectangle(cornerRadius: 8, style: .continuous).fill(main ? Theme.accentSoft : Theme.chip))
    }
}

/// Chips in lines: a new line when the next one does not fit.
struct ChipFlow: Layout {
    var spacing: CGFloat = 5

    private func place(_ subviews: Subviews, width: CGFloat, put: (Int, CGPoint, CGSize) -> Void) -> CGSize {
        var x: CGFloat = 0, y: CGFloat = 0, line: CGFloat = 0, widest: CGFloat = 0
        for (i, view) in subviews.enumerated() {
            var size = view.sizeThatFits(.unspecified)
            size.width = min(size.width, width)
            if x > 0 && x + size.width > width {
                x = 0
                y += line + spacing
                line = 0
            }
            put(i, CGPoint(x: x, y: y), size)
            x += size.width + spacing
            line = max(line, size.height)
            widest = max(widest, x - spacing)
        }
        return CGSize(width: widest, height: y + line)
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        place(subviews, width: proposal.width ?? .infinity) { _, _, _ in }
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        _ = place(subviews, width: bounds.width) { i, point, size in
            subviews[i].place(at: CGPoint(x: bounds.minX + point.x, y: bounds.minY + point.y), proposal: ProposedViewSize(size))
        }
    }
}
