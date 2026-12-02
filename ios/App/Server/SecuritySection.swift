import LinagerKit
import SwiftUI

// The security (docs/design/ios/manage.html, variant A): four tiles that open their sheets (SSH and the system, fail2ban, the failed sign-ins, the keys),
// then the SSH sessions and the successful sign-ins.

private enum SecSheet: Identifiable {
    case checks, f2b, f2bSettings, ban(String), bans, banned(String), attacks, keys, key(String)

    var id: String {
        switch self {
        case .checks: "checks"
        case .f2b: "f2b"
        case .f2bSettings: "f2bSettings"
        case .ban(let ip): "ban:" + ip
        case .bans: "bans"
        case .banned(let ip): "banned:" + ip
        case .attacks: "attacks"
        case .keys: "keys"
        case .key(let id): "key:" + id
        }
    }
}

private func checkText(_ check: SecCheck) -> (String, String) { (L(check.label), L(check.value)) }

/// "10 min", "1 h", "2 d" or "for good" for a time in seconds.
private func durationText(_ seconds: Int) -> String {
    if seconds < 0 { return L("srv.sec.dur.forever") }
    if seconds > 0 && seconds % 86400 == 0 { return L("srv.sec.dur.d", seconds / 86400) }
    if seconds > 0 && seconds % 3600 == 0 { return L("srv.sec.dur.h", seconds / 3600) }
    return L("srv.sec.dur.m", max(1, seconds / 60))
}

private func whenText(_ seconds: Int64) -> String {
    seconds > 0 ? Fmt.shortDate(Date(timeIntervalSince1970: TimeInterval(seconds))) : "—"
}

private struct Tile: View {
    let icon: String
    let title: String
    let value: String
    let sub: String
    var valueColor = Theme.fg
    var subColor = Theme.mute
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            VStack(alignment: .leading, spacing: 2) {
                HStack(spacing: 7) {
                    Icon(icon, 15)
                    Text(title).font(.ub(11)).tracking(1).textCase(.uppercase).lineLimit(1)
                }
                .foregroundStyle(Theme.mute)
                .padding(.bottom, 4)
                Text(value).font(.ub(21, .bold)).foregroundStyle(valueColor).lineLimit(1).minimumScaleFactor(0.6).monospacedDigit()
                Text(sub).font(.ub(12.5)).foregroundStyle(subColor).lineLimit(1).minimumScaleFactor(0.8)
            }
            .padding(14)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(RoundedRectangle(cornerRadius: 24, style: .continuous).fill(Theme.fg.opacity(0.04)))
            .overlay(RoundedRectangle(cornerRadius: 24, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
    }
}

struct SecuritySection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var state: SecState?
    @State private var failure: LinagerError?
    @State private var sheet: SecSheet?

    private var checks: [SecCheck] {
        guard let state else { return [] }
        let sample = shell.page?.detail?.sample
        return SecChecks.list(state, securityUpdates: sample?.securityUpdates ?? -1)
    }
    private var worries: Int { checks.filter { $0.tone == .warn || $0.tone == .crit }.count }
    private var f2b: SecFail2ban? { state?.fail2ban }
    private var canBan: Bool { card.online && f2b?.installed == true && f2b?.active == true }
    private var weakKeys: Int { (state?.keys ?? []).filter { $0.weak == true }.count }

    var body: some View {
        SectionScroll(ready: state != nil, failure: failure, retry: load) {
            if let state { page(state) }
        }
        .refreshing(every: 30) { await load() }
        .overlay(alignment: .bottom) { if selection.on { panel() } }
        .pageSheet($sheet, detents: { _ in [.medium, .large] }) { value in
            switch value {
            case .checks: checksSheet
            case .f2b: f2bSheet
            case .f2bSettings:
                if let settings = f2b?.settings { F2bSettingsSheet(settings: settings, selfIP: state?.selfIp, save: saveSettings) }
            case .ban(let ip): BanSheet(address: ip, selfIP: state?.selfIp, ban: ban)
            case .bans: bansSheet
            case .banned(let ip): bannedSheet(ip)
            case .attacks: attacksSheet
            case .keys: keysSheet
            case .key(let id): keySheet(id)
            }
        }
    }

    // MARK: the page

    @ViewBuilder private func page(_ state: SecState) -> some View {
        let n = worries
        let bans = state.fail2ban?.bans?.count ?? 0
        let weak = weakKeys
        Grid(horizontalSpacing: 8, verticalSpacing: 8) {
            GridRow {
                Tile(icon: "shield", title: "SSH", value: "\(n)", sub: L(n == 0 ? "srv.sec.allGood" : "srv.sec.worries"),
                     valueColor: checks.contains { $0.tone == .crit } ? Theme.critT : (n > 0 ? Theme.warnT : Theme.okT)) { open(.checks) }
                Tile(icon: "shieldok", title: "fail2ban", value: f2bState, sub: L("srv.sec.banned", bans)) { open(.f2b) }
            }
            GridRow {
                Tile(icon: "alert", title: L("srv.sec.failures"), value: (state.failures?.total ?? 0).formatted(), sub: L("srv.sec.days", state.periodDays ?? 7)) { open(.attacks) }
                Tile(icon: "key", title: L("srv.sec.keys"), value: "\(state.keys?.count ?? 0)", sub: weak > 0 ? L("srv.sec.weak", weak) : L("srv.sec.noWeak"),
                     subColor: weak > 0 ? Theme.warnT : Theme.mute) { open(.keys) }
            }
        }
        .padding(.horizontal, 16).padding(.top, 8)

        BlockTitle(title: L("srv.sec.now"))
        let sessions = state.sessions ?? []
        if sessions.isEmpty { Text("srv.sec.noSessions").font(.ub(14.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 8) }
        ForEach(sessions) { s in
            SwipeRow(id: s.id, swipes: card.online) {
                ManageRecord(lead: { StateDot(color: Theme.ok) }, title: s.user, sub: ["SSH", s.ip ?? "", whenText(s.since ?? 0)].filter { !$0.isEmpty && $0 != "—" }.joined(separator: " · ")) { EmptyView() }
            }
        }

        let logins = Array((state.logins ?? []).prefix(30))
        if !logins.isEmpty {
            BlockTitle(title: L("srv.sec.logins"))
            ForEach(logins.indices, id: \.self) { i in
                let l = logins[i]
                ManageRecord(lead: { EmptyView() }, title: l.user, sub: [whenText(l.time), l.ip ?? ""].filter { !$0.isEmpty }.joined(separator: " · ")) {
                    if let before = l.priorFailures, before > 0 { TextBadge(text: L("srv.sec.priorFailures", before), tone: .warn) }
                }
                .padding(.horizontal, 8)
            }
        }
    }

    private var f2bState: String {
        guard let f = f2b, f.installed == true else { return L("srv.sec.f2b.none") }
        return L(f.active == true ? "srv.sec.f2b.on" : "srv.sec.f2b.off")
    }

    private func open(_ s: SecSheet) {
        selection.end()
        sheet = s
    }

    private func panel() -> some View {
        let s = (state?.sessions ?? []).first { $0.id == selection.ids.first }
        return ActionPanel(main: [
            PanelAction(icon: "x", title: L("srv.mng.end"), destructive: true) { _ in
                selection.end()
                if let s { askEnd(s) }
            },
            PanelAction(icon: "copy", title: L("srv.net.copyAddress")) { _ in
                UIPasteboard.general.string = s?.ip
                selection.end()
                toaster.show(L("common.copied"))
            },
        ])
    }

    // MARK: the sheets

    private var checksSheet: some View {
        SheetFrame(title: L("srv.sec.checks")) {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(checks.indices, id: \.self) { i in
                    let c = checks[i]
                    let (label, value) = checkText(c)
                    HStack(spacing: 12) {
                        Icon(c.tone == .ok ? "check" : "alert", 20).foregroundStyle(c.tone == .ok ? Theme.okT : (c.tone == .crit ? Theme.critT : (c.tone == .warn ? Theme.warnT : Theme.mute)))
                        Text(label).font(.ub(15)).foregroundStyle(Theme.fg)
                        Spacer(minLength: 8)
                        Text(value).font(.ub(13.5)).foregroundStyle(Theme.mute).multilineTextAlignment(.trailing)
                    }
                    .padding(.horizontal, 20).padding(.vertical, 9)
                    .accessibilityElement(children: .combine)
                }
                if let ports = state?.ssh?.ports, !ports.isEmpty { SheetFact(title: L("srv.sec.sshPorts"), value: ports.joined(separator: ", "), mono: true) }
            }
        } footer: {
            ShortButton(title: L("common.close")) { sheet = nil }
        }
    }

    private var f2bSheet: some View {
        SheetFrame(title: "fail2ban") {
            VStack(alignment: .leading, spacing: 0) {
                if f2b?.installed != true {
                    NoteBlock(tone: .warn, icon: "alert", text: L("srv.sec.f2b.install"))
                } else {
                    SheetFact(title: L("srv.dock.f.state"), value: f2bState, badge: f2b?.active == true ? .ok : .warn)
                    if let s = f2b?.settings { SheetFact(title: L("srv.sec.f2b.rule"), value: L("srv.sec.f2b.ruleText", s.maxretry, s.findtime / 60, durationText(s.bantime))) }
                    SheetFact(title: L("srv.sec.f2b.total"), value: (f2b?.totalBanned ?? 0).formatted())
                    VStack(spacing: 0) {
                        if canBan { ActionRow(icon: "plus", title: L("srv.sec.ban")) { sheet = .ban("") } }
                        ActionRow(icon: "lockc", title: L("srv.sec.bans"), sub: L("srv.sec.addresses", f2b?.bans?.count ?? 0)) { sheet = .bans }
                        if f2b?.settings != nil && card.online { ActionRow(icon: "sliders", title: L("srv.sec.f2b.settings"), sub: L("srv.sec.f2b.settings.sub")) { sheet = .f2bSettings } }
                    }
                    .padding(.top, 8)
                }
            }
        } footer: {
            ShortButton(title: L("common.close")) { sheet = nil }
        }
    }

    private var bansSheet: some View {
        SheetFrame(title: L("srv.sec.bans")) {
            VStack(alignment: .leading, spacing: 0) {
                let bans = f2b?.bans ?? []
                if bans.isEmpty { Text("srv.sec.noBans").font(.ub(14)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 8) }
                ForEach(bans) { b in ActionRow(icon: "lockc", title: b.ip, sub: banText(b)) { sheet = .banned(b.ip) } }
            }
        } footer: {
            ShortButton(title: L("common.close")) { sheet = nil }
            if canBan { ShortButton(title: L("srv.sec.ban"), icon: "plus", primary: true) { sheet = .ban("") } }
        }
    }

    private func banText(_ b: SecBan) -> String {
        let until = (b.unbanAt ?? 0) > 0 ? L("srv.sec.until", whenText(b.unbanAt!)) : L("srv.sec.dur.forever")
        return (b.attempts ?? 0) > 0 ? until + " · " + L("srv.sec.attempts", b.attempts!) : until
    }

    @ViewBuilder private func bannedSheet(_ ip: String) -> some View {
        if let b = (f2b?.bans ?? []).first(where: { $0.ip == ip }) {
            SheetFrame(title: b.ip) {
                VStack(alignment: .leading, spacing: 0) {
                    SheetFact(title: L("srv.sec.f.banned"), value: (b.unbanAt ?? 0) > 0 ? L("srv.sec.until", whenText(b.unbanAt!)) : L("srv.sec.dur.forever"))
                    if let n = b.attempts, n > 0 { SheetFact(title: L("srv.sec.f.attempts"), value: String(n)) }
                    if let jail = b.jail { SheetFact(title: "jail", value: jail, mono: true) }
                    if card.online {
                        ActionRow(icon: "check", title: L("srv.sec.unban")) {
                            sheet = nil
                            askAfterSheet(pop, AdminAsk(title: L("srv.sec.unban.ask", ip), message: L("srv.sec.unban.text"), button: L("srv.sec.unban"), destructive: false) { Task { await unban(ip) } })
                        }
                        .padding(.top, 8)
                    }
                }
            } footer: {
                ShortButton(title: L("common.back")) { sheet = .bans }
            }
        }
    }

    private var attacksSheet: some View {
        SheetFrame(title: L("srv.sec.attacks")) {
            VStack(alignment: .leading, spacing: 0) {
                SheetFact(title: L("srv.sec.days", state?.periodDays ?? 7), value: (state?.failures?.total ?? 0).formatted())
                SheetFact(title: L("srv.sec.f.addresses"), value: (state?.failures?.addresses ?? 0).formatted())
                let top = state?.failures?.topIps ?? []
                if !top.isEmpty { Caption("srv.sec.from").padding(.horizontal, 20).padding(.top, 12).padding(.bottom, 4) }
                ForEach(top, id: \.ip) { a in
                    HStack(spacing: 12) {
                        RecordLines(title: a.ip, sub: L("srv.sec.attempts", a.count), mono: true)
                        Spacer(minLength: 8)
                        if (f2b?.bans ?? []).contains(where: { $0.ip == a.ip }) {
                            TextBadge(text: L("srv.sec.f.banned"), tone: .bad)
                        } else if canBan && a.ip != state?.selfIp {
                            Button { sheet = .ban(a.ip) } label: {
                                Text("srv.sec.block").font(.ub(13.5, .medium)).foregroundStyle(Theme.critT).padding(.horizontal, 14).frame(height: 34)
                                    .background(Capsule(style: .continuous).fill(Theme.critS))
                            }
                            .buttonStyle(.plain)
                        }
                    }
                    .padding(.horizontal, 20).padding(.vertical, 6)
                }
            }
        } footer: {
            ShortButton(title: L("common.close")) { sheet = nil }
        }
    }

    private var keysSheet: some View {
        SheetFrame(title: L("srv.sec.keys.title")) {
            VStack(alignment: .leading, spacing: 0) {
                let keys = state?.keys ?? []
                if keys.isEmpty { Text("srv.sec.noKeys").font(.ub(14)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 8) }
                ForEach(keys) { k in
                    ActionRow(icon: "key", title: k.user, sub: [k.typeName, k.comment ?? ""].filter { !$0.isEmpty }.joined(separator: " · "),
                              trailing: k.weak == true ? L("srv.sec.weakBadge") : nil) { sheet = .key(k.id) }
                }
            }
        } footer: {
            ShortButton(title: L("common.close")) { sheet = nil }
        }
    }

    @ViewBuilder private func keySheet(_ id: String) -> some View {
        if let k = (state?.keys ?? []).first(where: { $0.id == id }) {
            SheetFrame(title: L("srv.sec.keyOf", k.user)) {
                VStack(alignment: .leading, spacing: 0) {
                    SheetFact(title: L("srv.sec.f.type"), value: k.typeName)
                    SheetFact(title: L("srv.fw.f.comment"), value: (k.comment ?? "").isEmpty ? "—" : k.comment!)
                    SheetFact(title: L("srv.sec.f.file"), value: k.file, mono: true)
                    SheetFact(title: L("srv.sec.f.fingerprint"), value: k.fingerprint, mono: true)
                    if k.weak == true { NoteBlock(tone: .warn, icon: "alert", text: L("srv.sec.weakNote")) }
                    VStack(spacing: 0) {
                        ActionRow(icon: "copy", title: L("srv.sec.copyFingerprint")) {
                            UIPasteboard.general.string = k.fingerprint
                            toaster.show(L("common.copied"))
                        }
                        if card.online {
                            ActionRow(icon: "trash", title: L("srv.sec.removeKey"), sub: L("srv.sec.removeKey.sub"), danger: true) {
                                sheet = nil
                                askAfterSheet(pop, AdminAsk(title: L("srv.sec.removeKey.ask", k.user), message: L("srv.sec.removeKey.text"), button: L("common.delete")) { Task { await remove(k) } })
                            }
                        }
                    }
                    .padding(.top, 8)
                }
            } footer: {
                ShortButton(title: L("common.back")) { sheet = .keys }
            }
        }
    }

    // MARK: calls

    private func askEnd(_ s: SecSession) {
        pop.ask(L("srv.usr.end.ask", s.user), message: L("srv.usr.end.text"), button: L("srv.usr.end")) {
            struct Body: Encodable, Sendable { let session: String; var confirm = true }
            Task { await act(L("srv.usr.end.done")) { try await model.serverDo(card.id, "POST", "security/terminate", body: Body(session: s.id)) } }
        }
    }

    private func ban(_ ip: String, _ seconds: Int) async -> String? {
        struct Body: Encodable, Sendable { let ip: String; let duration: Int; var confirm = true }
        do {
            try await model.serverDo(card.id, "POST", "security/ban", body: Body(ip: ip, duration: seconds))
            toaster.show(L("srv.sec.banDone", ip))
            await load()
            return nil
        } catch {
            return failText(error)
        }
    }

    private func unban(_ ip: String) async {
        struct Body: Encodable, Sendable { let ips: [String]; var confirm = true }
        await act(L("srv.sec.unbanDone", ip)) { try await model.serverDo(card.id, "POST", "security/unban", body: Body(ips: [ip])) }
    }

    private func saveSettings(_ settings: F2bSettings) async -> String? {
        struct Body: Encodable, Sendable {
            let maxretry: Int, findtime: Int, bantime: Int
            let increment: Bool, recidive: Bool
            let ignore: [String]
            var confirm = true
        }
        let body = Body(maxretry: settings.maxretry, findtime: settings.findtime, bantime: settings.bantime,
                        increment: settings.increment ?? false, recidive: settings.recidive ?? false, ignore: settings.ignore ?? [])
        do {
            try await model.serverDo(card.id, "PUT", "security/fail2ban", body: body)
            toaster.show(L("srv.sec.f2b.saved"))
            await load()
            return nil
        } catch {
            return failText(error)
        }
    }

    private func remove(_ k: SecAuthorizedKey) async {
        struct Body: Encodable, Sendable { let user: String; let file: String; let fingerprint: String; var confirm = true }
        await act(L("srv.sec.keyRemoved")) { try await model.serverDo(card.id, "POST", "security/keys/remove", body: Body(user: k.user, file: k.file, fingerprint: k.fingerprint)) }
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

    private func load() async {
        do {
            state = try await model.server(card.id, "GET", "security", as: SecState.self)
            failure = nil
        } catch {
            if state == nil { failure = pageFailure(error) }
        }
    }
}

/// Blocking an address in the jail of sshd.
private struct BanSheet: View {
    let selfIP: String?
    let ban: (String, Int) async -> String?
    @State private var address: String
    @State private var duration = 0
    @State private var working = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    init(address: String, selfIP: String?, ban: @escaping (String, Int) async -> String?) {
        self.selfIP = selfIP
        self.ban = ban
        _address = State(initialValue: address)
    }

    private var ip: String { address.trimmingCharacters(in: .whitespaces) }
    private var own: Bool { !ip.isEmpty && ip == selfIP }
    private var valid: Bool { (FwRules.isIPv4(ip) || FwRules.isIPv6(ip)) && !own }

    var body: some View {
        SheetFrame(title: L("srv.sec.ban")) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("srv.sec.f.address"), text: $address, prompt: "198.51.100.7", mono: true)
                Caption("srv.sec.term").padding(.horizontal, 20).padding(.bottom, 6)
                SegBar(options: [(0, L("srv.sec.term.default")), (3600, durationText(3600)), (86400, L("srv.sec.dur.h", 24)), (604800, durationText(604800))], selection: $duration)
                    .padding(.horizontal, 20)
                Text("srv.sec.ownNote").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 22).padding(.vertical, 10)
                InlineError(text: own ? L("srv.sec.ownAddress") : error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("srv.sec.banAction"), primary: true, danger: true, busy: working, enabled: valid) {
                working = true
                Task {
                    error = await ban(ip, duration)
                    working = false
                    if error == nil { dismiss() }
                }
            }
        }
    }
}

private struct F2bSettingsSheet: View {
    let settings: F2bSettings
    let selfIP: String?
    let save: (F2bSettings) async -> String?
    @State private var tries: String
    @State private var window: String
    @State private var term: String
    @State private var ignore: String
    @State private var working = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    init(settings: F2bSettings, selfIP: String?, save: @escaping (F2bSettings) async -> String?) {
        self.settings = settings
        self.selfIP = selfIP
        self.save = save
        _tries = State(initialValue: String(settings.maxretry))
        _window = State(initialValue: String(max(1, settings.findtime / 60)))
        _term = State(initialValue: settings.bantime < 0 ? "-1" : String(max(1, settings.bantime / 60)))
        _ignore = State(initialValue: (settings.ignore ?? []).joined(separator: " "))
    }

    private var values: (Int, Int, Int)? {
        guard let t = Int(tries), t > 0, let w = Int(window), w > 0, let b = Int(term), b > 0 || b == -1 else { return nil }
        return (t, w * 60, b == -1 ? -1 : b * 60)
    }

    var body: some View {
        SheetFrame(title: L("srv.sec.f2b.settings.title")) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("srv.sec.f2b.tries"), text: $tries, mono: true)
                AdminField(title: L("srv.sec.f2b.window"), text: $window, mono: true)
                AdminField(title: L("srv.sec.f2b.term"), text: $term, mono: true)
                AdminField(title: L("srv.sec.f2b.ignore"), text: $ignore, mono: true, lines: 2)
                if let selfIP, !selfIP.isEmpty { Text(L("srv.sec.f2b.selfNote", selfIP)).font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 22) }
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("common.save"), primary: true, busy: working, enabled: values != nil) {
                guard let (t, w, b) = values else { return }
                var next = settings
                next.maxretry = t
                next.findtime = w
                next.bantime = b
                next.ignore = ignore.split(whereSeparator: { $0.isWhitespace || $0 == "," }).map(String.init)
                working = true
                Task {
                    error = await save(next)
                    working = false
                    if error == nil { dismiss() }
                }
            }
        }
    }
}
