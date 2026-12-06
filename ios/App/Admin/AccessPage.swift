import LinagerKit
import SwiftUI

enum AccessTab: String, CaseIterable, Hashable {
    case list, log
}

/// What the sheet over the page of the access shows.
enum AccessSheet: Identifiable, Equatable {
    case add
    case entry(String)
    case test
    case apply
    case event(Int64)

    var id: String {
        switch self {
        case .add: "add"
        case .entry(let c): "entry:" + c
        case .test: "test"
        case .apply: "apply"
        case .event(let i): "event:\(i)"
        }
    }
}

/// Who may connect to the application port of the server: the mode and the lists of addresses are edited as a draft, the server is asked what it
/// thinks of the draft (does it lock the person out, does a name exist), and only "Apply" changes the server.
@MainActor
@Observable
final class AccessModel {
    private(set) var state: AppAccessState?
    private(set) var check: AppAccessCheck?
    private(set) var loading = false
    private(set) var working = false
    private(set) var log: [AccessLogRow] = []
    private(set) var logLoaded = false
    var draft = AppAccessConfig()
    var error: String?
    var tab: AccessTab = .list
    var logFilter: AccessLogFilter = .all
    var sheet: AccessSheet?
    private weak var app: AppModel?
    private var checking: Task<Void, Never>?

    func attach(_ model: AppModel) { app = model }

    /// There are changes that the server has not got.
    var dirty: Bool { state.map { $0.config != draft } ?? false }

    /// The verdict on the address of the person with the draft; before the first answer, the one with what the server has.
    var you: AccessVerdict? { check?.you ?? state?.you }
    var problems: [AccessProblem] { check?.problems ?? [] }
    var hosts: [String: AccessHost] { (state?.hosts ?? [:]).merging(check?.hosts ?? [:]) { _, new in new } }

    func load(quiet: Bool = false) async {
        guard let app else { return }
        if !quiet { loading = true; error = nil }
        defer { loading = false }
        do {
            let s = try await app.appAccess()
            state = s
            if !dirty || draft == AppAccessConfig() { draft = s.config }
            await recheck()
        } catch {
            if !quiet || state == nil { self.error = adminErrorText(error) }
        }
    }

    /// Asks the server about the draft, a moment after the last change.
    func changed() {
        checking?.cancel()
        checking = Task { [weak self] in
            try? await Task.sleep(for: .milliseconds(350))
            guard !Task.isCancelled else { return }
            await self?.recheck()
        }
    }

    private func recheck() async {
        guard let app else { return }
        if let c = try? await app.appAccessCheck(draft) { check = c }
    }

    func setMode(_ m: AccessMode) {
        draft.mode = m
        changed()
    }

    func setInterval(_ seconds: Int) {
        draft.interval = seconds
        changed()
    }

    func remove(_ cidrs: [String]) {
        draft.rules.removeAll { cidrs.contains($0.cidr) }
        changed()
    }

    func setNote(_ cidr: String, _ note: String) {
        if let i = draft.rules.firstIndex(where: { $0.cidr == cidr }) {
            var r = draft.rules
            r[i].note = note
            draft.rules = r
        }
    }

    func addPrivateNetworks() -> Bool {
        let nets = ["10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"].filter { n in !draft.white.contains { $0.cidr == n } }
        draft.white.append(contentsOf: nets.map { AccessRule(cidr: $0, note: L("acc.rfc.note")) })
        changed()
        return !nets.isEmpty
    }

    /// Adds an address, a network or a name to the list of the mode. A name is looked up first: the list does not take one that DNS does not know.
    func add(_ raw: String, note: String) async -> String? {
        let a = raw.trimmingCharacters(in: .whitespaces)
        guard AccessAddress.kind(a) != nil else { return L("acc.err.addr") }
        if draft.rules.contains(where: { $0.cidr.lowercased() == a.lowercased() }) { return L(AccessAddress.isHost(a) ? "acc.err.dupHost" : "acc.err.dup") }
        if AccessAddress.isHost(a) {
            guard let app else { return nil }
            working = true
            defer { working = false }
            do {
                let h = try await app.accessResolve(host: a)
                if h.ips.isEmpty { return L("acc.err.unresolved", a) }
            } catch {
                return adminErrorText(error)
            }
        }
        draft.rules.append(AccessRule(cidr: a, note: note))
        changed()
        return nil
    }

    func refreshHost(_ name: String) async {
        guard let app else { return }
        if let h = try? await app.accessResolve(host: name) {
            var s = state
            s?.hosts[name] = h
            state = s
        }
    }

    func revert() {
        if let s = state { draft = s.config }
        changed()
    }

    func apply() async -> Bool {
        guard let app else { return false }
        working = true
        defer { working = false }
        do {
            state = try await app.appAccessSave(draft)
            draft = state?.config ?? draft
            error = nil
            await recheck()
            return true
        } catch {
            self.error = adminErrorText(error)
            return false
        }
    }

    /// What the server does with an address now (the list it has, not the draft).
    func test(_ ip: String) async -> AccessVerdict? {
        guard let app, let cfg = state?.config else { return nil }
        do { return try await app.appAccessCheck(cfg, testIP: ip).test } catch {
            self.error = adminErrorText(error)
            return nil
        }
    }

    func loadLog() async {
        guard let app else { return }
        do { log = try await app.appAccessLog(filter: logFilter) } catch { self.error = adminErrorText(error) }
        logLoaded = true
    }

    /// Puts an address of the journal in the draft, in the list of the mode (the mode is turned on if it was off).
    func addFromLog(_ ip: String, to mode: AccessMode) -> Bool {
        if mode == .white && draft.white.contains(where: { $0.cidr == ip }) || mode == .black && draft.black.contains(where: { $0.cidr == ip }) { return false }
        draft.mode = mode
        draft.rules.append(AccessRule(cidr: ip))
        changed()
        return true
    }

    func event(_ id: Int64) -> AccessLogRow? { log.first { $0.id == id } }
}

func reasonText(_ code: String) -> String {
    let key = "acc.reason." + code
    let s = L(key)
    return s == key ? code : s
}

func problemText(_ p: AccessProblem) -> String {
    switch p.code {
    case "white_empty": L("acc.problem.white_empty")
    case "lockout": L("acc.problem.lockout", p.ip, reasonText(p.reason))
    case "host_unresolved": L("acc.problem.host_unresolved", p.host)
    default: p.code
    }
}

extension AccessMode {
    var title: String { L("acc.mode.\(rawValue)") }
}

// MARK: page

struct AccessPage: View {
    @Bindable var model: AccessModel
    @Environment(AppModel.self) private var app
    @Environment(Selection.self) private var selection
    @Environment(Toaster.self) private var toaster

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if model.state != nil {
                HStack(spacing: 6) {
                    ForEach(AccessTab.allCases, id: \.self) { t in
                        CountChip(title: L("acc.tab.\(t.rawValue)"), count: t == .log ? model.state?.denied24h : nil, on: model.tab == t) {
                            selection.end()
                            withAnimation(Theme.quick) { model.tab = t }
                        }
                    }
                    Spacer(minLength: 0)
                }
                .padding(.horizontal, 16).padding(.top, 8)
                if let e = model.error { FormNote(text: e).padding(.horizontal, 20).padding(.top, 10) }
                if model.tab == .list { limits } else { AccessLogList(model: model) }
            } else if model.loading {
                ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 80)
            } else {
                EmptyNote(icon: "alert", title: "acc.error.title", text: model.error.map { LocalizedStringKey($0) } ?? "acc.error.text",
                          action: ("common.retry", { Task { await model.load() } }))
                    .frame(maxWidth: .infinity).padding(.top, 60)
            }
        }
        .padding(.bottom, selection.on ? 110 : (model.dirty ? 90 : 0))
        .task {
            model.attach(app)
            await model.load()
        }
        .onDisappear { selection.end() }
        .sheet(item: $model.sheet) { sheet in
            Group {
                switch sheet {
                case .add: AccessAddSheet(model: model)
                case .entry(let c): AccessEntrySheet(model: model, cidr: c)
                case .test: AccessTestSheet(model: model)
                case .apply: AccessApplySheet(model: model)
                case .event(let id): AccessEventSheet(model: model, id: id)
                }
            }
            .presentationDetents([.medium, .large])
            .presentationDragIndicator(.visible)
            .presentationCornerRadius(32)
        }
    }

    // the mode, the verdict on the person, the list

    @ViewBuilder private var limits: some View {
        let d = model.draft
        VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 12) {
                Icon("shieldok", 22).foregroundStyle(Theme.accentT)
                    .frame(width: 42, height: 42)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.accentSoft))
                VStack(alignment: .leading, spacing: 2) {
                    Text("acc.port").font(.ub(16, .bold)).foregroundStyle(Theme.fg)
                    Text("acc.lead").font(.ub(12.5)).foregroundStyle(Theme.mute).fixedSize(horizontal: false, vertical: true)
                }
            }
            HStack(spacing: 4) {
                ForEach(AccessMode.allCases, id: \.self) { m in
                    Button {
                        if d.mode != m { Haptics.choose() }
                        selection.end()
                        withAnimation(Theme.quick) { model.setMode(m) }
                    } label: {
                        Text(m.title).font(.ub(13, d.mode == m ? .medium : .regular)).lineLimit(1).minimumScaleFactor(0.85)
                            .foregroundStyle(d.mode == m ? Theme.accentT : Theme.chipFg)
                            .frame(maxWidth: .infinity).frame(height: 40)
                            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(d.mode == m ? Theme.pop : .clear))
                            .shadow(color: d.mode == m ? Theme.shadow.opacity(0.18) : .clear, radius: 2, y: 1)
                    }
                    .buttonStyle(.plain)
                    .accessibilityAddTraits(d.mode == m ? .isSelected : [])
                }
            }
            .padding(4)
            .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.chip))
            .padding(.top, 14)
            Text(L("acc.mode.\(d.mode.rawValue).hint")).font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 2).padding(.top, 8)
            if let you = model.you {
                UpdateNote(tone: you.allowed ? .ok : .bad, icon: you.allowed ? "check" : "alert",
                           text: L("acc.you", you.ip, L(you.allowed ? "acc.allowed" : "acc.denied"), reasonText(you.reason)))
                    .padding(.top, 12)
            }
            ForEach(model.problems, id: \.self) { p in
                UpdateNote(tone: .bad, icon: "alert", text: problemText(p)).padding(.top, 8)
            }
        }
        .padding(16)
        .background(RoundedRectangle(cornerRadius: 24, style: .continuous).fill(Theme.fg.opacity(0.04)))
        .overlay(RoundedRectangle(cornerRadius: 24, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .padding(.horizontal, 16).padding(.top, 10)

        if d.mode == .off {
            Text("acc.off.note").font(.ub(14)).foregroundStyle(Theme.mute).multilineTextAlignment(.center).frame(maxWidth: .infinity).padding(.top, 36).padding(.horizontal, 30)
        } else {
            Caption(verbatim: L("acc.list.title", d.mode.title, d.rules.count)).padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 4)
            if d.rules.isEmpty {
                Text("acc.list.empty").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.vertical, 26)
            } else {
                ForEach(d.rules, id: \.cidr) { r in
                    SwipeRow(id: r.cidr, multi: true) {
                        Button { model.sheet = .entry(r.cidr) } label: { AccessRuleRow(rule: r, host: model.hosts[r.cidr]) }.buttonStyle(.plain)
                    }
                }
            }
            HStack(spacing: 8) {
                PageButton(title: L("acc.add"), icon: "plus") { model.sheet = .add }
                if d.mode == .white {
                    PageButton(title: L("acc.rfc")) {
                        toaster.show(L(model.addPrivateNetworks() ? "acc.toast.rfc" : "acc.toast.rfcHave"))
                    }
                }
            }
            .padding(.horizontal, 16).padding(.top, 12)
        }
        PageButton(title: L("acc.test"), icon: "search") { model.sheet = .test }
            .padding(.horizontal, 16).padding(.top, 8)
        if (d.white + d.black).contains(where: { AccessAddress.isHost($0.cidr) }) { interval(d.interval) }
        Text("acc.foot").font(.ub(11.5)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).multilineTextAlignment(.center).padding(.top, 22).padding(.horizontal, 20)
    }
}

extension AccessPage {
    /// How often the server asks DNS about the names of the lists: the chips of the seconds, part of the same draft as the lists.
    @ViewBuilder fileprivate func interval(_ current: Int) -> some View {
        let options = Set(AppAccessConfig.intervals + [current]).sorted()
        VStack(alignment: .leading, spacing: 0) {
            Caption("acc.interval").padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 8)
            ScrollView(.horizontal) {
                HStack(spacing: 6) {
                    ForEach(options, id: \.self) { s in
                        CountChip(title: intervalTitle(s), on: current == s) { model.setInterval(s) }
                    }
                }
                .padding(.horizontal, 16)
            }
            .scrollIndicators(.hidden)
            Text("acc.interval.hint").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.top, 8)
        }
    }
}

func intervalTitle(_ seconds: Int) -> String {
    seconds % 60 == 0 ? L("acc.interval.m", seconds / 60) : L("acc.interval.s", seconds)
}

/// A name's line under its address: when it was looked up, or what is wrong.
func hostLine(_ h: AccessHost?) -> (text: String, warn: Bool) {
    guard let h, h.checkedAt > 0 else { return (L("acc.host.never") + (h?.error.isEmpty == false ? " (\(h!.error))" : ""), true) }
    let ago = Fmt.ago(Date(timeIntervalSince1970: Double(h.checkedAt)))
    if h.expired { return (L("acc.host.expired", ago), true) }
    if h.failing { return (L("acc.host.failing", ago), true) }
    return (L("acc.host.ok", h.ips.joined(separator: ", "), ago), false)
}

struct AccessRuleRow: View {
    let rule: AccessRule
    let host: AccessHost?

    var body: some View {
        let isHost = AccessAddress.isHost(rule.cidr)
        HStack(spacing: 12) {
            Icon(isHost ? "globe" : "shield", 18).foregroundStyle(Theme.fg2)
                .frame(width: 34, height: 34)
                .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(Theme.chip))
            VStack(alignment: .leading, spacing: 1) {
                HStack(spacing: 6) {
                    Text(rule.cidr).font(.ubMono(14)).foregroundStyle(Theme.fg).lineLimit(1)
                    if isHost { TextBadge(text: "DDNS", tone: .info) }
                }
                if isHost {
                    let l = hostLine(host)
                    Text(l.text).font(.ub(12.5)).foregroundStyle(l.warn ? Theme.warnT : Theme.mute).lineLimit(1)
                } else {
                    Text(rule.note.isEmpty ? L("acc.noNote") : rule.note).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1)
                }
            }
            Spacer(minLength: 8)
        }
        .padding(.horizontal, 12).padding(.vertical, 7)
        .frame(minHeight: 54)
        .contentShape(Rectangle())
    }
}

// MARK: the journal

struct AccessLogList: View {
    @Bindable var model: AccessModel

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Text(model.state?.denied24h ?? 0 > 0 ? L("acc.log.denied", model.state?.denied24h ?? 0) : L("acc.log.none"))
                .font(.ub(13)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.top, 12)
            HStack(spacing: 4) {
                ForEach(AccessLogFilter.allCases, id: \.self) { f in
                    CountChip(title: L("acc.log.f.\(f.rawValue)"), on: model.logFilter == f) {
                        model.logFilter = f
                        Task { await model.loadLog() }
                    }
                }
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 16).padding(.top, 10).padding(.bottom, 6)
            if model.log.isEmpty {
                Text(model.logLoaded ? "acc.log.empty" : "common.loading").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 30)
            }
            ForEach(model.log) { r in
                Button { model.sheet = .event(r.id) } label: {
                    HStack(spacing: 12) {
                        Icon(r.event == "login.ok" ? "check" : r.event == "login.fail" ? "lock" : "shield", 18).foregroundStyle(Theme.fg2)
                            .frame(width: 34, height: 34)
                            .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(Theme.chip))
                        VStack(alignment: .leading, spacing: 1) {
                            Text(r.clientIP).font(.ubMono(14)).foregroundStyle(Theme.fg).lineLimit(1)
                            Text(([logTime(r.ts), r.login].filter { !$0.isEmpty }).joined(separator: " · ")).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1)
                        }
                        Spacer(minLength: 8)
                        TextBadge(text: eventTitle(r.event), tone: eventTone(r.event))
                    }
                    .padding(.horizontal, 20).padding(.vertical, 7).frame(minHeight: 54)
                    .contentShape(Rectangle())
                }
                .buttonStyle(SoftPress())
            }
            Text("acc.log.foot").font(.ub(11.5)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).multilineTextAlignment(.center).padding(.top, 22).padding(.horizontal, 20)
        }
        .task { await model.loadLog() }
    }
}

func eventTitle(_ e: String) -> String {
    switch e {
    case "login.ok": L("acc.ev.login")
    case "login.fail": L("acc.ev.fail")
    case "denied": L("acc.ev.denied")
    default: L("acc.ev.page")
    }
}

func eventTone(_ e: String) -> TextBadge.Tone {
    switch e {
    case "login.ok": .ok
    case "login.fail": .bad
    case "denied": .warn
    default: .mute
    }
}

func logTime(_ ts: Int64) -> String {
    guard ts > 0 else { return "" }
    let d = Date(timeIntervalSince1970: Double(ts))
    return Calendar.current.isDateInToday(d) ? d.formatted(date: .omitted, time: .shortened) : d.formatted(date: .abbreviated, time: .shortened)
}

// MARK: sheets

struct AccessAddSheet: View {
    let model: AccessModel
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster
    @State private var address = ""
    @State private var note = ""
    @State private var problem: String?

    var body: some View {
        SheetFrame(title: L("acc.add.title"), subtitle: model.draft.mode.title) {
            VStack(spacing: 0) {
                AdminField(title: L("acc.add.address"), text: $address, prompt: "1.2.3.4, 1.2.3.0/24, my.duckdns.org", mono: true)
                AdminField(title: L("acc.add.note"), text: $note)
                InlineError(text: problem)
                PageNote(text: L("acc.add.hostNote"))
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("acc.add"), primary: true, busy: model.working) {
                Task {
                    if let e = await model.add(address, note: note.trimmingCharacters(in: .whitespaces)) {
                        problem = e
                    } else {
                        toaster.show(L("acc.toast.draft"))
                        dismiss()
                    }
                }
            }
        }
    }
}

struct AccessEntrySheet: View {
    let model: AccessModel
    let cidr: String
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster
    @State private var note = ""
    @State private var ready = false

    var body: some View {
        let rule = model.draft.rules.first { $0.cidr == cidr }
        let isHost = AccessAddress.isHost(cidr)
        let h = model.hosts[cidr]
        SheetFrame(title: cidr, subtitle: L(isHost ? "acc.entry.host" : "acc.entry.addr")) {
            VStack(alignment: .leading, spacing: 0) {
                if isHost {
                    FactRow("acc.f.now", h?.ips.isEmpty == false ? h!.ips.joined(separator: ", ") : "—", mono: true)
                    FactRow("acc.f.checked", (h?.checkedAt ?? 0) > 0 ? Fmt.ago(Date(timeIntervalSince1970: Double(h!.checkedAt))) + " " + L("upd.ago") : L("acc.host.never")).padding(.top, 8)
                    UpdateNote(tone: .info, icon: "info", text: L("acc.host.note")).padding(.horizontal, 16).padding(.top, 10)
                }
                AdminField(title: L("acc.add.note"), text: $note).padding(.top, 14)
            }
        } footer: {
            ShortButton(title: "", icon: "trash", danger: true, fixed: true) {
                model.remove([cidr])
                toaster.show(L("acc.toast.removed"))
                dismiss()
            }
            if isHost {
                ShortButton(title: L("acc.host.refresh"), icon: "rotate") { Task { await model.refreshHost(cidr) } }
            }
            ShortButton(title: L("common.save"), primary: true) {
                model.setNote(cidr, note.trimmingCharacters(in: .whitespaces))
                dismiss()
            }
        }
        .onAppear {
            guard !ready else { return }
            ready = true
            note = rule?.note ?? ""
        }
    }
}

struct AccessTestSheet: View {
    let model: AccessModel
    @Environment(\.dismiss) private var dismiss
    @State private var ip = ""
    @State private var verdict: AccessVerdict?
    @State private var problem: String?
    @State private var busy = false

    var body: some View {
        SheetFrame(title: L("acc.test.title"), subtitle: L("acc.test.sub")) {
            VStack(spacing: 0) {
                AdminField(title: L("acc.test.field"), text: $ip, prompt: "203.0.113.7", mono: true)
                if let v = verdict {
                    UpdateNote(tone: v.allowed ? .ok : .bad, icon: v.allowed ? "check" : "alert", text: L("acc.test.result", v.ip, L(v.allowed ? "acc.allowed" : "acc.denied"), reasonText(v.reason)))
                        .padding(.horizontal, 16).padding(.bottom, 8)
                }
                InlineError(text: problem)
            }
        } footer: {
            ShortButton(title: L("common.close")) { dismiss() }
            ShortButton(title: L("acc.test.go"), primary: true, busy: busy) {
                let a = ip.trimmingCharacters(in: .whitespaces)
                guard let k = AccessAddress.kind(a), k != .host, !a.contains("/") else { problem = L("acc.test.err"); return }
                problem = nil
                busy = true
                Task {
                    verdict = await model.test(a)
                    if verdict == nil { problem = model.error }
                    busy = false
                }
            }
        }
    }
}

/// "Apply": the server's own check first. With a problem the change cannot be made; without one the person confirms it.
struct AccessApplySheet: View {
    let model: AccessModel
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster
    @State private var problem: String?

    var body: some View {
        let blocked = !model.problems.isEmpty
        SheetFrame(title: L(blocked ? "acc.apply.cannot" : "acc.apply.title"), subtitle: nil) {
            VStack(alignment: .leading, spacing: 10) {
                if blocked {
                    ForEach(model.problems, id: \.self) { p in UpdateNote(tone: .bad, icon: "alert", text: problemText(p)) }
                    Text("acc.apply.cannot.note").font(.ub(13)).foregroundStyle(Theme.mute)
                } else {
                    Text(L("acc.apply.text", model.draft.mode.title, model.draft.rules.count, model.you?.ip ?? "—"))
                        .font(.ub(14.5)).foregroundStyle(Theme.fg).fixedSize(horizontal: false, vertical: true)
                    Text("linager access reset").font(.ubMono(13)).foregroundStyle(Theme.fg2)
                        .padding(10).frame(maxWidth: .infinity, alignment: .leading)
                        .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.term))
                    Text("acc.apply.audit").font(.ub(13)).foregroundStyle(Theme.mute)
                }
                InlineError(text: problem).padding(.horizontal, -20)
            }
            .padding(.horizontal, 20)
        } footer: {
            if blocked {
                ShortButton(title: L("common.close"), primary: true) { dismiss() }
            } else {
                ShortButton(title: L("common.cancel")) { dismiss() }
                ShortButton(title: L("common.confirm"), primary: true, busy: model.working) {
                    Task {
                        if await model.apply() {
                            toaster.show(L("acc.toast.applied"))
                            dismiss()
                        } else {
                            problem = model.error
                        }
                    }
                }
            }
        }
    }
}

struct AccessEventSheet: View {
    let model: AccessModel
    let id: Int64
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster

    var body: some View {
        if let r = model.event(id) {
            SheetFrame(title: r.clientIP, subtitle: ([logTime(r.ts), r.login].filter { !$0.isEmpty }).joined(separator: " · ")) {
                VStack(alignment: .leading, spacing: 0) {
                    FactRow("acc.f.event", eventTitle(r.event), tint: r.event == "login.fail" ? Theme.critT : r.event == "denied" ? Theme.warnT : nil)
                    if !r.reason.isEmpty { FactRow("acc.f.reason", reasonText(r.reason)).padding(.top, 8) }
                    PageNote(text: L("acc.event.note")).padding(.top, 10)
                }
            } footer: {
                ShortButton(title: L("acc.toWhite")) { put(r.clientIP, .white) }
                ShortButton(title: L("acc.toBlack")) { put(r.clientIP, .black) }
            }
        } else {
            SheetFrame(title: "—") { Color.clear.frame(height: 1) } footer: { ShortButton(title: L("common.close")) { dismiss() } }
        }
    }

    private func put(_ ip: String, _ mode: AccessMode) {
        if model.addFromLog(ip, to: mode) {
            model.tab = .list
            toaster.show(L("acc.toast.logAdded", ip))
        } else {
            toaster.show(L("acc.toast.logHave"))
        }
        dismiss()
    }
}

// MARK: the bar of the changes and the panel of the select mode

/// At the bottom of the screen while the list has changes that the server has not got.
struct AccessDirtyBar: View {
    let model: AccessModel
    @Environment(\.shellInsets) private var insets

    var body: some View {
        HStack(spacing: 8) {
            Text("acc.dirty").font(.ub(13)).foregroundStyle(Theme.fg2).padding(.leading, 8).lineLimit(2)
            Spacer(minLength: 4)
            Button { model.revert() } label: {
                Text("acc.revert").font(.ub(14.5, .medium)).foregroundStyle(Theme.fg).padding(.horizontal, 16).frame(height: 40)
                    .background(Capsule().fill(Theme.chip))
            }
            .buttonStyle(.plain)
            Button { model.sheet = .apply } label: {
                Text("acc.apply").font(.ub(14.5, .medium)).foregroundStyle(Theme.onAccent).padding(.horizontal, 16).frame(height: 40)
                    .background(Capsule().fill(Theme.accent))
            }
            .buttonStyle(.plain)
        }
        .padding(8)
        .background(Capsule(style: .continuous).fill(Theme.pop))
        .overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .shadow(color: Theme.shadow.opacity(0.25), radius: 14, y: 6)
        .padding(.horizontal, 12).padding(.bottom, 14)
        // the dock of the minimized connections makes way for it
        .preference(key: BottomBarKey.self, value: true)
    }
}

struct AccessPanel: View {
    let model: AccessModel
    @Environment(Selection.self) private var selection
    @Environment(Toaster.self) private var toaster

    var body: some View {
        let delete = PanelAction(icon: "trash", title: L("common.delete"), destructive: true) { ids in
            selection.end()
            model.remove(ids)
            toaster.show(L("acc.toast.removed"))
        }
        let copy = PanelAction(icon: "copy", title: L("common.copy")) { ids in
            UIPasteboard.general.string = ids.joined(separator: "\n")
            selection.end()
            toaster.show(L("common.copied"))
        }
        ActionPanel(main: [delete], icons: [copy])
    }
}
