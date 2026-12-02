import LinagerKit
import SwiftUI

// The firewall (docs/design/ios/manage.html, variant B): one chain at a time with its policy and its rules; the ports, the address lists, the journal
// and the whole set of nftables behind buttons. Every change goes to the draft that the server keeps; "Apply" runs it with the rollback of the agent.

/// What a rule does, as a round mark: green lets through, red drops, amber refuses with an answer.
struct ActionMark: View {
    let action: FwVerdict

    var body: some View {
        let (icon, fg, bg, label): (String, Color, Color, String) = switch action {
        case .accept: ("check", Theme.okT, Theme.okS, L("srv.fw.accept"))
        case .drop: ("x", Theme.critT, Theme.critS, L("srv.fw.drop"))
        case .reject: ("minus", Theme.warnT, Theme.warnS, L("srv.fw.reject"))
        case .other: ("code", Theme.chipFg, Theme.chip, L("srv.fw.other"))
        }
        Icon(icon, 17).foregroundStyle(fg)
            .frame(width: 30, height: 30)
            .background(Circle().fill(bg))
            // the sign alone is read by VoiceOver
            .accessibilityElement(children: .ignore)
            .accessibilityLabel(Text(label))
    }
}

private struct RuleRef: Equatable {
    let chain: String
    let index: Int
    let text: String
    var id: String { "\(index)\u{1}\(text)" }
}

private enum FwSheet: Identifiable {
    case rule(RuleRef?), ports, lists, list(String?), journal, ruleset, apply, countdown(PendingChange)

    var id: String {
        switch self {
        case .rule(let r): "rule:" + (r?.id ?? "new")
        case .ports: "ports"
        case .lists: "lists"
        case .list(let n): "list:" + (n ?? "")
        case .journal: "journal"
        case .ruleset: "ruleset"
        case .apply: "apply"
        case .countdown(let p): "countdown:" + p.id
        }
    }
}

private struct ChangeID: Encodable, Sendable { let id: String }

struct FirewallSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var info: FirewallInfo?
    @State private var failure: LinagerError?
    @State private var chain = "input"
    @State private var sheet: FwSheet?
    @State private var working = false

    private var shown: FwDraft { info?.shown ?? FwDraft(sets: [], chains: []) }
    private var sets: [FwSet] { shown.sets ?? [] }
    private func current(_ name: String) -> FwChain { shown.chains.first { $0.name == name } ?? FwChain(name: name, policy: "accept", rules: []) }
    private var allTexts: [String] { shown.chains.flatMap { ($0.rules ?? []).map(\.text) } }
    /// While a change waits for its confirmation nothing is edited.
    private var editable: Bool { card.online && info?.pending == nil }
    private var changes: [String] { info?.changes ?? [] }

    var body: some View {
        SectionScroll(ready: info != nil, failure: failure, retry: load) {
            if let info {
                if info.available == false {
                    EmptyNote(icon: "shieldok", title: "srv.fw.none")
                } else {
                    page(info)
                    if info.draft != nil { Color.clear.frame(height: 60) }
                }
            }
        }
        .refreshing { await load() }
        .overlay(alignment: .bottom) {
            if selection.on {
                panel()
            } else if info?.draft != nil && !changes.isEmpty && editable {
                DraftBar(text: L("srv.fw.changes", changes.count), busy: working, revert: askRevert) { sheet = .apply }
            }
        }
        .pageSheet($sheet, detents: detents) { value in
            switch value {
            case .rule(let ref):
                FwRuleSheet(chain: ref?.chain ?? chain, ref: ref?.text, lists: sets, save: { text in await saveRule(ref, text) },
                            delete: ref.map { r in { remove(r); sheet = nil } })
            case .ports: FwPortsSheet(serverID: card.id, canEdit: editable, add: addInputRules)
            case .lists: listsSheet
            case .list(let name):
                FwListSheet(existing: sets.first { $0.name == name }, taken: sets.map(\.name), uses: name.map { FwRules.uses(of: $0, in: allTexts) } ?? 0,
                            canEdit: editable, save: saveList, delete: removeList)
            case .journal: FwJournalSheet(serverID: card.id, logged: allTexts.filter(FwRules.isLogged).count)
            case .ruleset: rulesetSheet
            case .apply: applySheet
            case .countdown(let change):
                CountdownSheet(change: change, what: L("srv.fw.rulesWhat"), confirm: { await finish("firewall/confirm", change, done: "srv.apply.confirmed") },
                               rollback: { await finish("firewall/rollback", change, done: "srv.apply.reverted") },
                               expired: { toaster.show(L("srv.apply.rolledBack")); Task { await load() } })
            }
        }
    }

    private func detents(_ s: FwSheet) -> Set<PresentationDetent> {
        switch s {
        case .apply, .countdown: [.medium, .large]
        default: [.large]
        }
    }

    // MARK: the page

    @ViewBuilder private func page(_ info: FirewallInfo) -> some View {
        let c = current(chain)
        SegBar(options: FirewallInfo.chainNames.map { ($0, $0) }, selection: Binding(get: { chain }, set: { selection.end(); chain = $0 }))
            .padding(.horizontal, 16).padding(.top, 8)
        if info.ufwActive == true { NoteBlock(tone: .warn, icon: "alert", text: L("srv.fw.ufw")) }
        if let pending = info.pending {
            NoteBlock(tone: .warn, icon: "clock", text: L("srv.fw.pending"))
            TopActions { PageButton(title: L("srv.fw.pending.open"), icon: "clock", primary: true) { sheet = .countdown(pending) } }
        }
        SwitchLine(title: L("srv.fw.denyAll"), isOn: c.policy == "drop", enabled: editable) { askPolicy(c) }
            .padding(.top, 4)
        TopActions { PageButton(title: L("srv.fw.add"), icon: "plus", primary: true) { selection.end(); sheet = .rule(nil) }.disabled(!editable).opacity(editable ? 1 : 0.45) }
        let rules = c.rules ?? []
        if rules.isEmpty {
            Text("srv.fw.noRules").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 28)
        } else {
            VStack(spacing: 0) {
                ForEach(rules.indices, id: \.self) { i in row(RuleRef(chain: chain, index: i, text: rules[i].text)) }
            }
            .padding(.top, 8)
        }
        TopActions {
            PageButton(title: L("srv.fw.ports"), icon: "plug") { selection.end(); sheet = .ports }
            PageButton(title: L("srv.fw.lists"), icon: "lines") { selection.end(); sheet = .lists }
        }
        .padding(.top, 8)
        TopActions {
            PageButton(title: L("srv.fw.journal"), icon: "info") { selection.end(); sheet = .journal }
            PageButton(title: "nftables", icon: "code") { selection.end(); sheet = .ruleset }
        }
    }

    private func row(_ ref: RuleRef) -> some View {
        let v = FwRules.parse(ref.text)
        // what the mark and the two lines cannot tell is shown as the line of nft itself
        let raw = v.action == .other || (v.what.isEmpty && v.source.isEmpty && !v.extra.isEmpty)
        let source = v.source.isEmpty ? L("srv.fw.anySource") : v.source
        let sub = [source, v.iface.isEmpty ? "" : v.iface, v.comment, raw ? "" : v.extra].filter { !$0.isEmpty }.joined(separator: " · ")
        return SwipeRow(id: ref.id, swipes: editable) {
            Button { if editable { sheet = .rule(ref) } } label: {
                HStack(spacing: 12) {
                    ActionMark(action: v.action)
                    RecordLines(title: raw ? ref.text : (v.what.isEmpty ? L("srv.fw.any") : v.what), sub: raw ? v.comment : sub, mono: raw)
                    Spacer(minLength: 8)
                    if v.logged { Icon("info", 16).foregroundStyle(Theme.mute).accessibilityLabel(Text("srv.fw.logged")) }
                }
                .padding(.horizontal, 12).padding(.vertical, 8)
                .frame(minHeight: 52)
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
        }
    }

    private func panel() -> some View {
        let id = selection.ids.first ?? ""
        let rules = current(chain).rules ?? []
        let index = rules.indices.first { RuleRef(chain: chain, index: $0, text: rules[$0].text).id == id }
        let ref = index.map { RuleRef(chain: chain, index: $0, text: rules[$0].text) }
        func with(_ run: @escaping (RuleRef) -> Void) -> ([String]) -> Void {
            { _ in
                selection.end()
                if let ref { run(ref) }
            }
        }
        var actions = [PanelAction(icon: "pencil", title: L("srv.usr.edit"), run: with { sheet = .rule($0) })]
        if let index, index > 0 { actions.append(PanelAction(icon: "up", title: L("srv.fw.up"), run: with { move($0, -1) })) }
        if let index, index < rules.count - 1 { actions.append(PanelAction(icon: "down", title: L("srv.fw.down"), run: with { move($0, 1) })) }
        actions.append(PanelAction(icon: "copy", title: L("common.copy"), run: with { r in
            UIPasteboard.general.string = r.text
            toaster.show(L("common.copied"))
        }))
        actions.append(PanelAction(icon: "trash", title: L("common.delete"), destructive: true, run: with { r in
            pop.ask(L("srv.fw.delete.ask"), message: L("srv.fw.delete.text"), button: L("common.delete")) { remove(r) }
        }))
        return ActionPanel(main: actions)
    }

    // MARK: the sheets of the page

    private var listsSheet: some View {
        SheetFrame(title: L("srv.fw.lists.title")) {
            VStack(alignment: .leading, spacing: 0) {
                if sets.isEmpty { Text("srv.fw.lists.none").font(.ub(14)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 8) }
                ForEach(sets) { s in
                    ActionRow(icon: "lines", title: "@" + s.name, sub: L("srv.fw.lists.count", s.family == "ipv6" ? "IPv6" : "IPv4", s.elements.count)) { sheet = .list(s.name) }
                }
                if editable { ActionRow(icon: "plus", title: L("srv.fw.lists.new")) { sheet = .list(nil) } }
                NoteBlock(text: L("srv.fw.lists.help"))
            }
        } footer: {
            ShortButton(title: L("common.close")) { sheet = nil }
        }
    }

    private var rulesetSheet: some View {
        SheetFrameFill(title: "nftables") {
            ScrollView([.vertical, .horizontal]) {
                Text(info?.ruleset ?? "").font(.ubMono(12, relativeTo: .caption)).foregroundStyle(Theme.fg2).textSelection(.enabled).padding(14)
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
            .defaultScrollAnchor(.topLeading)
            .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.term))
            .padding(.horizontal, 16)
        } footer: {
            ShortButton(title: L("common.copy"), icon: "copy") {
                UIPasteboard.general.string = info?.ruleset
                toaster.show(L("common.copied"))
            }
            ShortButton(title: L("common.close")) { sheet = nil }
        }
    }

    private var applySheet: some View {
        SheetFrame(title: L("srv.fw.apply.title")) {
            VStack(alignment: .leading, spacing: 6) {
                ForEach(changes, id: \.self) { change in
                    Text(change).font(.ubMono(12.5)).foregroundStyle(Theme.fg2).padding(.horizontal, 20)
                }
                Text("srv.fw.apply.text").font(.ub(14)).foregroundStyle(Theme.mute).fixedSize(horizontal: false, vertical: true).padding(.horizontal, 20).padding(.top, 8)
            }
        } footer: {
            ShortButton(title: L("common.cancel"), enabled: !working) { sheet = nil }
            ShortButton(title: L("srv.draft.apply"), primary: true, busy: working) { Task { await apply(confirm: false) } }
        }
    }

    // MARK: editing the draft

    /// The draft of the server with one chain changed.
    private func changed(_ name: String, _ change: (inout FwChain) -> Void) -> FwDraft {
        var draft = shown
        if let i = draft.chains.firstIndex(where: { $0.name == name }) { change(&draft.chains[i]) }
        return draft
    }

    /// Shows the draft at once and gives it to the server.
    private func commit(_ draft: FwDraft) async -> String? {
        info?.draft = draft
        do {
            try await model.serverDo(card.id, "PUT", "firewall/draft", body: draft)
            await load()
            return nil
        } catch {
            await load()
            return failText(error)
        }
    }

    private func commitAndTell(_ draft: FwDraft) {
        Task { if let e = await commit(draft) { toaster.show(e) } }
    }

    /// Asks the server whether nft takes the draft, then keeps it.
    private func check(_ draft: FwDraft) async -> String? {
        do {
            let answer = try await model.server(card.id, "POST", "firewall/validate", body: draft, as: FwCheck.self)
            if answer.ok != true { return (answer.error ?? "").isEmpty ? L("srv.fw.invalid") : answer.error }
        } catch {
            return failText(error)
        }
        return await commit(draft)
    }

    /// The place of a rule now: the rules are read again every few seconds, so it is found by its text.
    private func find(_ ref: RuleRef) -> Int? {
        let rules = current(ref.chain).rules ?? []
        if rules.indices.contains(ref.index) && rules[ref.index].text == ref.text { return ref.index }
        return rules.firstIndex { $0.text == ref.text }
    }

    private func saveRule(_ ref: RuleRef?, _ text: String) async -> String? {
        if FwRules.isSystem(text) { return L("srv.fw.system") }
        let target = ref?.chain ?? chain
        if let ref {
            guard let at = find(ref) else { return L("srv.fw.moved") }
            return await check(changed(target) { $0.rules?[at] = FwRule(text: text) })
        }
        return await check(changed(target) { $0.rules = ($0.rules ?? []) + [FwRule(text: text)] })
    }

    private func addInputRules(_ texts: [String]) async -> String? {
        if texts.contains(where: FwRules.isSystem) { return L("srv.fw.system") }
        return await check(changed("input") { $0.rules = ($0.rules ?? []) + texts.map { FwRule(text: $0) } })
    }

    private func remove(_ ref: RuleRef) {
        guard let at = find(ref) else { return }
        commitAndTell(changed(ref.chain) { $0.rules?.remove(at: at) })
    }

    private func move(_ ref: RuleRef, _ delta: Int) {
        guard let at = find(ref) else { return }
        let to = at + delta
        guard (current(ref.chain).rules ?? []).indices.contains(to) else { return }
        commitAndTell(changed(ref.chain) { $0.rules?.swapAt(at, to) })
    }

    private func askPolicy(_ c: FwChain) {
        let deny = c.policy != "drop"
        pop.ask(L(deny ? "srv.fw.policy.deny.ask" : "srv.fw.policy.allow.ask", c.name), message: L(deny ? "srv.fw.policy.deny.text" : "srv.fw.policy.allow.text"),
                button: L("srv.fw.policy.change"), destructive: !deny) {
            commitAndTell(changed(c.name) { $0.policy = deny ? "drop" : "accept" })
        }
    }

    private func saveList(_ set: FwSet) async -> String? {
        var draft = shown
        var all = draft.sets ?? []
        if let i = all.firstIndex(where: { $0.name == set.name }) { all[i] = set } else { all.append(set) }
        draft.sets = all
        return await commit(draft)
    }

    private func removeList(_ name: String) async -> String? {
        var draft = shown
        draft.sets = (draft.sets ?? []).filter { $0.name != name }
        return await commit(draft)
    }

    private func askRevert() {
        pop.ask(L("srv.fw.revert.ask"), message: L("srv.fw.revert.text"), button: L("srv.draft.revert")) {
            Task {
                do { try await model.serverDo(card.id, "DELETE", "firewall/draft") } catch { toaster.show(failText(error)) }
                info?.draft = nil
                await load()
            }
        }
    }

    // MARK: application

    private func apply(confirm: Bool) async {
        struct Body: Encodable, Sendable { let confirm: Bool }
        working = true
        defer { working = false }
        do {
            let change = try await model.server(card.id, "POST", "firewall/apply", body: Body(confirm: confirm), as: PendingChange.self)
            sheet = .countdown(change)
            await load()
        } catch let warnings as ApplyWarnings {
            sheet = nil
            let text = warnings.messages.map { "• " + $0 }.joined(separator: "\n")
            askAfterSheet(pop, AdminAsk(title: L("srv.fw.warn.title"), message: text, button: L("srv.fw.warn.apply")) { Task { await apply(confirm: true) } })
        } catch {
            sheet = nil
            toaster.show(failText(error))
        }
    }

    private func finish(_ path: String, _ change: PendingChange, done: String) async -> String? {
        do {
            try await model.serverDo(card.id, "POST", path, body: ChangeID(id: change.id))
            toaster.show(L(done))
            await load()
            return nil
        } catch {
            return failText(error)
        }
    }

    private func load() async {
        do {
            info = try await model.server(card.id, "GET", "firewall", as: FirewallInfo.self)
            failure = nil
        } catch {
            if info == nil { failure = pageFailure(error) }
        }
    }
}

// MARK: the sheet of a rule

private struct FwRuleSheet: View {
    let chain: String
    /// The rule that is edited; nil: a new one.
    let ref: String?
    let lists: [FwSet]
    let save: (String) async -> String?
    let delete: (() -> Void)?

    /// The rule says more than the form can hold: it is edited as a line of nft.
    private let raw: Bool
    @State private var action: FwVerdict
    @State private var proto: FwProto
    @State private var port: String
    @State private var source: String
    @State private var comment: String
    @State private var line: String
    @State private var log: Bool
    @State private var working = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    init(chain: String, ref: String?, lists: [FwSet], save: @escaping (String) async -> String?, delete: (() -> Void)?) {
        self.chain = chain
        self.ref = ref
        self.lists = lists
        self.save = save
        self.delete = delete
        let form = ref.flatMap { FwRules.form(of: $0, lists: lists) }
        raw = ref != nil && form == nil
        let start = form ?? FwRuleForm()
        _action = State(initialValue: start.action)
        _proto = State(initialValue: start.proto)
        _port = State(initialValue: start.port)
        _source = State(initialValue: start.source)
        _comment = State(initialValue: start.comment)
        _line = State(initialValue: ref.map(FwRules.stripLog) ?? "")
        _log = State(initialValue: ref.map(FwRules.isLogged) ?? false)
    }

    var body: some View {
        SheetFrame(title: L(ref == nil ? "srv.fw.rule.new" : "srv.fw.rule"), subtitle: L("srv.fw.chain", chain)) {
            VStack(alignment: .leading, spacing: 0) {
                if raw {
                    NoteBlock(text: L("srv.fw.rule.raw"))
                    AdminField(title: L("srv.fw.rule.line"), text: $line, mono: true, lines: 3)
                } else {
                    SegBar(options: [(FwVerdict.accept, L("srv.fw.accept")), (.drop, L("srv.fw.drop")), (.reject, L("srv.fw.reject"))], selection: $action)
                        .padding(.horizontal, 20).padding(.bottom, 12)
                    Caption("srv.fw.f.proto").padding(.horizontal, 20).padding(.bottom, 6)
                    SegBar(options: [(FwProto.tcp, "TCP"), (.udp, "UDP"), (.icmp, "ICMP"), (.any, L("srv.fw.f.anyProto"))], selection: $proto)
                        .padding(.horizontal, 20).padding(.bottom, 12)
                    if proto == .tcp || proto == .udp { AdminField(title: L("srv.fw.f.port"), text: $port, prompt: "22 / 80,443", mono: true) }
                    AdminField(title: L("srv.fw.f.source"), text: $source, prompt: L("srv.fw.f.sourceHint"), mono: true)
                    if !lists.isEmpty {
                        ScrollView(.horizontal) {
                            HStack(spacing: 6) {
                                ForEach(lists) { l in CountChip(title: "@" + l.name, on: source == "@" + l.name) { source = source == "@" + l.name ? "" : "@" + l.name } }
                            }
                            .padding(.horizontal, 20)
                        }
                        .scrollIndicators(.hidden)
                        .padding(.bottom, 12)
                    }
                    AdminField(title: L("srv.fw.f.comment"), text: $comment)
                }
                if !raw || FwRules.canLog(line) {
                    ToggleRow(title: "srv.fw.f.log", isOn: $log)
                }
                InlineError(text: error)
            }
        } footer: {
            if let delete {
                ShortButton(title: "", icon: "trash", danger: true, enabled: !working, fixed: true, action: delete)
                    .accessibilityLabel(Text("common.delete"))
            } else {
                ShortButton(title: L("common.cancel")) { dismiss() }
            }
            ShortButton(title: L("srv.fw.toDraft"), primary: true, busy: working, enabled: !raw || !line.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty, action: submit)
        }
    }

    private func submit() {
        var text = FwRules.normalized(line)
        if !raw {
            let withPort = proto == .tcp || proto == .udp
            switch FwRules.build(FwRuleForm(proto: proto, port: withPort ? port : "", source: source, action: action, comment: comment), lists: lists) {
            case .success(let built): text = built
            case .failure(let why):
                error = L("srv.fw.err." + why.rawValue)
                return
            }
        }
        if FwRules.canLog(text) { text = FwRules.setLogged(text, chain: chain, on: log) }
        working = true
        Task {
            error = await save(text)
            working = false
            if error == nil { dismiss() }
        }
    }
}

// MARK: the sheet of an address list

private struct FwListSheet: View {
    /// nil: a new list.
    let existing: FwSet?
    let taken: [String]
    let uses: Int
    let canEdit: Bool
    let save: (FwSet) async -> String?
    let delete: (String) async -> String?

    @State private var name = ""
    @State private var family = "ipv4"
    @State private var text = ""
    @State private var working = false
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    private var listName: String { existing?.name ?? name.trimmingCharacters(in: .whitespaces) }
    private var nameValid: Bool { existing != nil || (FwRules.isListName(listName) && !taken.contains(listName)) }

    var body: some View {
        SheetFrame(title: existing.map { "@" + $0.name } ?? L("srv.fw.lists.new"),
                   subtitle: existing.map { _ in uses > 0 ? L("srv.fw.lists.usedIn", uses) : L("srv.fw.lists.unused") }) {
            VStack(alignment: .leading, spacing: 0) {
                if existing == nil {
                    AdminField(title: L("srv.fw.lists.name"), text: $name, mono: true)
                    InlineError(text: !listName.isEmpty && !nameValid ? L(taken.contains(listName) ? "srv.fw.lists.exists" : "srv.fw.lists.badName") : nil)
                    SegBar(options: [("ipv4", "IPv4"), ("ipv6", "IPv6")], selection: $family).padding(.horizontal, 20).padding(.bottom, 12)
                }
                AdminField(title: L("srv.fw.lists.addresses"), text: $text, prompt: family == "ipv6" ? "2001:db8::/32" : "198.51.100.7", mono: true, lines: 5)
                if uses > 0 { NoteBlock(text: L("srv.fw.lists.inUse")) }
                InlineError(text: error)
            }
        } footer: {
            if existing != nil && uses == 0 && canEdit {
                ShortButton(title: "", icon: "trash", danger: true, enabled: !working, fixed: true) { run { await delete(listName) } }
                    .accessibilityLabel(Text("common.delete"))
            } else {
                ShortButton(title: L("common.cancel")) { dismiss() }
            }
            ShortButton(title: L("srv.fw.toDraft"), primary: true, busy: working, enabled: canEdit && nameValid) {
                let parsed = FwRules.addresses(text, family: family)
                if !parsed.bad.isEmpty {
                    error = L("srv.fw.lists.badAddresses", parsed.bad.prefix(3).joined(separator: ", "))
                    return
                }
                run { await save(FwSet(name: listName, family: family, elements: parsed.items)) }
            }
        }
        .onAppear {
            guard let existing, text.isEmpty else { return }
            family = existing.family
            text = existing.elements.joined(separator: "\n")
        }
    }

    private func run(_ action: @escaping () async -> String?) {
        working = true
        Task {
            error = await action()
            working = false
            if error == nil { dismiss() }
        }
    }
}

// MARK: the listening ports

private struct FwPortsSheet: View {
    let serverID: String
    let canEdit: Bool
    /// Appends rules to the input chain of the draft.
    let add: ([String]) async -> String?

    private enum Step: Equatable { case list, port(String), restrict(String) }

    @Environment(AppModel.self) private var model
    @Environment(Toaster.self) private var toaster
    @Environment(\.dismiss) private var dismiss
    @State private var ports: [FwListener]?
    @State private var step: Step = .list
    @State private var source = ""
    @State private var working = false
    @State private var error: String?

    private func port(_ id: String) -> FwListener? { ports?.first { $0.id == id } }

    var body: some View {
        switch step {
        case .list: list
        case .port(let id): if let p = port(id) { detail(p) } else { list }
        case .restrict(let id): if let p = port(id) { restrict(p) } else { list }
        }
    }

    private var list: some View {
        SheetFrame(title: L("srv.fw.ports.title")) {
            VStack(alignment: .leading, spacing: 0) {
                if let ports {
                    if ports.isEmpty { Text("srv.fw.ports.none").font(.ub(14)).foregroundStyle(Theme.mute).padding(.horizontal, 20) }
                    ForEach(ports) { p in
                        Button { error = nil; step = .port(p.id) } label: {
                            HStack(spacing: 12) {
                                RecordLines(title: "\(p.port)/\(p.proto)", sub: p.process, mono: true)
                                Spacer(minLength: 8)
                                TextBadge(text: stateText(p), tone: tone(p))
                            }
                            .padding(.horizontal, 20).padding(.vertical, 8)
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(SoftPress())
                    }
                } else if let error {
                    InlineError(text: error)
                } else {
                    ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 40)
                }
            }
        } footer: {
            ShortButton(title: L("common.close")) { dismiss() }
        }
        .task { await load() }
    }

    private func detail(_ p: FwListener) -> some View {
        SheetFrame(title: L("srv.fw.port", "\(p.port)/\(p.proto)")) {
            VStack(alignment: .leading, spacing: 0) {
                SheetFact(title: L("srv.fw.ports.program"), value: p.process ?? "—")
                SheetFact(title: L("srv.fw.ports.listens"), value: (p.addrs ?? []).joined(separator: ", "), mono: true)
                SheetFact(title: L("srv.fw.title"), value: stateText(p), badge: tone(p))
                if let n = p.conns { SheetFact(title: L("srv.fw.ports.conns"), value: String(n)) }
                if canEdit && (p.proto == "tcp" || p.proto == "udp") && p.firewall != "local" {
                    VStack(spacing: 0) {
                        ActionRow(icon: "lock", title: L("srv.fw.ports.close"), sub: L("srv.fw.ports.close.sub")) { submit(p, allow: "") }
                        ActionRow(icon: "shield", title: L("srv.fw.ports.restrict"), sub: L("srv.fw.ports.restrict.sub")) { error = nil; step = .restrict(p.id) }
                    }
                    .padding(.top, 8)
                }
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.back")) { step = .list }
        }
    }

    private func restrict(_ p: FwListener) -> some View {
        SheetFrame(title: L("srv.fw.ports.restrict")) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("srv.fw.f.source"), text: $source, prompt: "192.168.1.0/24", mono: true)
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.back")) { error = nil; step = .port(p.id) }
            ShortButton(title: L("srv.fw.toDraft"), primary: true, busy: working, enabled: !source.trimmingCharacters(in: .whitespaces).isEmpty) {
                submit(p, allow: source.trimmingCharacters(in: .whitespaces))
            }
        }
    }

    /// `allow`: the source that keeps the access; empty: the port is closed for all.
    private func submit(_ p: FwListener, allow: String) {
        let proto: FwProto = p.proto == "udp" ? .udp : .tcp
        var forms: [FwRuleForm] = []
        if !allow.isEmpty { forms.append(FwRuleForm(proto: proto, port: String(p.port), source: allow, action: .accept)) }
        forms.append(FwRuleForm(proto: proto, port: String(p.port), action: .drop))
        var texts: [String] = []
        for form in forms {
            switch FwRules.build(form) {
            case .success(let text): texts.append(text)
            case .failure(let why):
                error = L("srv.fw.err." + why.rawValue)
                return
            }
        }
        working = true
        Task {
            error = await add(texts)
            working = false
            if error == nil {
                toaster.show(L("srv.fw.ports.added"))
                dismiss()
            }
        }
    }

    private func stateText(_ p: FwListener) -> String {
        switch p.firewall ?? "" {
        case "open": L(p.risky == true ? "srv.fw.st.openRisky" : "srv.fw.st.open")
        case let state where ["allowed", "restricted", "blocked", "policy", "local", "docker"].contains(state): L("srv.fw.st." + state)
        case let other: other
        }
    }

    private func tone(_ p: FwListener) -> TextBadge.Tone {
        switch p.firewall ?? "" {
        case "allowed", "restricted": .ok
        case "open": p.risky == true ? .bad : .warn
        default: .mute
        }
    }

    private func load() async {
        do {
            ports = try await model.server(serverID, "GET", "firewall/ports", as: FwPortsState.self).listeners ?? []
        } catch {
            self.error = failText(error)
        }
    }
}

// MARK: the journal

private struct FwJournalSheet: View {
    let serverID: String
    /// How many rules write into the journal.
    let logged: Int
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @State private var events: [FwLogEvent]?
    @State private var error: String?

    var body: some View {
        SheetFrame(title: L("srv.fw.journal")) {
            VStack(alignment: .leading, spacing: 0) {
                if logged == 0 { NoteBlock(text: L("srv.fw.journal.off")) }
                if let events {
                    if events.isEmpty && logged > 0 { Text("srv.fw.journal.empty").font(.ub(14)).foregroundStyle(Theme.mute).padding(.horizontal, 20) }
                    LazyVStack(spacing: 0) {
                        ForEach(events.indices, id: \.self) { i in row(events[i]) }
                    }
                } else if let error {
                    InlineError(text: error)
                } else {
                    ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 40)
                }
            }
        } footer: {
            ShortButton(title: L("common.close")) { dismiss() }
        }
        .refreshing { await load() }
    }

    private func row(_ e: FwLogEvent) -> some View {
        let time = Date(timeIntervalSince1970: e.time).formatted(date: .omitted, time: .standard)
        let port = (e.dport ?? 0) > 0 ? L("srv.fw.journal.port", e.dport ?? 0) : (e.proto ?? "").uppercased()
        let action = e.action ?? ""
        return HStack(spacing: 12) {
            ActionMark(action: FwVerdict(rawValue: action) ?? .other)
            RecordLines(title: e.src ?? "—", sub: [time, port, e.chain ?? ""].filter { !$0.isEmpty }.joined(separator: " · "), mono: true)
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 20).padding(.vertical, 6)
    }

    private func load() async {
        do {
            let all = try await model.server(serverID, "GET", "firewall/log", as: FwLogState.self).events ?? []
            // the newest first, no more than a screen can use
            events = Array(all.sorted { $0.time > $1.time }.prefix(200))
        } catch {
            if events == nil { self.error = failText(error) }
        }
    }
}
