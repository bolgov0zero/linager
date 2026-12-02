import LinagerKit
import SwiftUI

// The network (docs/design/ios/manage.html, variant A): the passport of the main connection, then the other interfaces, the routes and the
// configuration. On Linux a change of an interface goes to the draft that the server keeps and is applied with the rollback of the agent; on Windows
// a change is applied at once, with the same rollback.

private struct ChangeID: Encodable, Sendable { let id: String }

private enum NetSheet: Identifiable {
    case iface(String), edit(String), dns, routes, config, apply, countdown(PendingChange)

    var id: String {
        switch self {
        case .iface(let n): "iface:" + n
        case .edit(let n): "edit:" + n
        case .dns: "dns"
        case .routes: "routes"
        case .config: "config"
        case .apply: "apply"
        case .countdown(let p): "countdown:" + p.id
        }
    }
}

private func modeText(_ mode: String?) -> String {
    switch mode ?? "" {
    case "static": L("srv.net.static")
    case "dhcp": "DHCP"
    case "manual": L("srv.net.manual")
    default: "—"
    }
}

private func kindText(_ kind: String?) -> String {
    switch kind ?? "" {
    case "physical": L("srv.net.physical")
    case "virtual": L("srv.net.virtual")
    case "loopback": "loopback"
    default: ""
    }
}

/// The words of a list: names of DNS servers and the like, separated by commas or blanks.
private func words(_ text: String) -> [String] {
    text.split(whereSeparator: { $0.isWhitespace || $0 == "," || $0 == ";" }).map(String.init)
}

/// A row of an interface or of an adapter: the dot, the name and what it is, the address and the mode.
private struct NicRow: View {
    let up: Bool
    let name: String
    let sub: String
    let address: String
    let mode: String

    var body: some View {
        HStack(spacing: 12) {
            StateDot(color: up ? Theme.ok : Theme.off)
            RecordLines(title: name, sub: sub)
            Spacer(minLength: 8)
            VStack(alignment: .trailing, spacing: 1) {
                Text(address.isEmpty ? L("srv.net.noAddress") : address).font(address.isEmpty ? .ub(13) : .ubMono(13)).foregroundStyle(address.isEmpty ? Theme.mute : Theme.fg2).lineLimit(1)
                Text(mode).font(.ub(11.5)).foregroundStyle(Theme.mute).lineLimit(1)
            }
        }
        .padding(.horizontal, 12).padding(.vertical, 8)
        .frame(minHeight: 52)
        .contentShape(Rectangle())
    }
}

// MARK: Linux

struct NetworkSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var info: NetworkInfo?
    @State private var failure: LinagerError?
    @State private var sheet: NetSheet?
    @State private var working = false

    private var ifaces: [NetInterface] { info?.interfaces ?? [] }
    private func iface(_ name: String) -> NetInterface? { ifaces.first { $0.name == name } }
    private var changes: [NetChange] { info?.draft?.changes ?? [] }
    private var editable: Bool { card.online && info?.editable == true && info?.pending == nil }
    private func canEdit(_ i: NetInterface) -> Bool { editable && i.editable == true }

    var body: some View {
        SectionScroll(ready: info != nil, failure: failure, retry: load) {
            if let info { page(info) }
            if !changes.isEmpty { Color.clear.frame(height: 60) }
        }
        .refreshing { await load() }
        .overlay(alignment: .bottom) {
            if selection.on {
                panel()
            } else if !changes.isEmpty && info?.pending == nil && card.online {
                DraftBar(text: L("srv.net.draft", changes.map(\.iface).joined(separator: ", ")), busy: working, revert: askRevert) { sheet = .apply }
            }
        }
        .pageSheet($sheet, detents: detents) { value in
            switch value {
            case .iface(let name): ifaceSheet(name)
            case .edit(let name):
                if let i = iface(name) {
                    NetEditSheet(iface: i, start: changes.first { $0.iface == name } ?? NetChange(i), save: saveChange)
                }
            case .dns: NetDnsSheet(servers: info?.dns?.nameservers ?? [], search: info?.dns?.search ?? [], apply: askDns)
            case .routes: routesSheet
            case .config:
                NetConfigSheet(netplan: info?.backend == "netplan", files: info?.netplanFiles ?? [], preview: info?.configPreview ?? "",
                               canEdit: card.online && info?.pending == nil && (info?.configEditable ?? info?.editable ?? false), apply: askConfig)
            case .apply: applySheet
            case .countdown(let change):
                CountdownSheet(change: change, what: L("srv.net.what"), confirm: { await finish("network/confirm", change, done: "srv.apply.confirmed") },
                               rollback: { await finish("network/rollback", change, done: "srv.apply.reverted") },
                               expired: { toaster.show(L("srv.apply.rolledBack")); Task { await load() } })
            }
        }
    }

    private func detents(_ s: NetSheet) -> Set<PresentationDetent> {
        switch s {
        case .dns, .routes, .apply, .countdown: [.medium, .large]
        default: [.large]
        }
    }

    // MARK: the page

    @ViewBuilder private func page(_ info: NetworkInfo) -> some View {
        if let pending = info.pending {
            NoteBlock(tone: .warn, icon: "clock", text: L("srv.fw.pending"))
            TopActions { PageButton(title: L("srv.fw.pending.open"), icon: "clock", primary: true) { sheet = .countdown(pending) } }
        }
        if let m = info.main {
            let address = m.addresses?.first ?? L("srv.net.noAddress")
            InfoCard(icon: "globe", title: address, sub: [m.name, kindText(m.kind)].filter { !$0.isEmpty }.joined(separator: " · "), mono: true) {
                VStack(alignment: .leading, spacing: 6) {
                    CardLine(icon: "arrowr", text: L("srv.net.gatewayLine", (m.gateway ?? "").isEmpty ? "—" : m.gateway!, modeText(m.mode)))
                    CardLine(icon: "globe", text: "DNS " + ((info.dns?.nameservers ?? []).isEmpty ? "—" : (info.dns?.nameservers ?? []).joined(separator: ", ")))
                    CardLine(icon: "plug", text: m.mac ?? "—", mono: true)
                }
                let dns = info.dnsEditable == true && card.online && info.pending == nil
                if dns || canEdit(m) {
                    HStack(spacing: 8) {
                        if dns { PageButton(title: "DNS") { selection.end(); sheet = .dns } }
                        if canEdit(m) { PageButton(title: L("srv.usr.edit"), icon: "pencil", primary: true) { selection.end(); sheet = .edit(m.name) } }
                    }
                }
            }
            let others = ifaces.filter { $0.name != m.name }
            if !others.isEmpty {
                BlockTitle(title: L("srv.net.others"))
                ForEach(others) { i in
                    SwipeRow(id: i.name) {
                        Button { sheet = .iface(i.name) } label: {
                            NicRow(up: i.up, name: i.name, sub: kindText(i.kind) + (changes.contains { $0.iface == i.name } ? " · " + L("srv.net.inDraft") : ""),
                                   address: i.addresses?.first ?? "", mode: modeText(i.mode))
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        }
        BlockTitle(title: L("srv.net.more"))
        NavRow(icon: "arrowr", title: L("srv.net.routes"), sub: routeSummary) { selection.end(); sheet = .routes }
        NavRow(icon: "code", title: L("srv.net.config"), sub: info.backend == "netplan" ? "netplan" : info.backend) { selection.end(); sheet = .config }
    }

    private var routeSummary: String {
        let routes = info?.routes ?? []
        guard let def = routes.first(where: { $0.dst == "default" }) else { return String(routes.count) }
        return L("srv.net.routes.default", (def.gateway ?? "").isEmpty ? (def.dev ?? "") : def.gateway!)
    }

    private func panel() -> some View {
        let i = selection.ids.first.flatMap(iface)
        var actions: [PanelAction] = []
        if let i, canEdit(i) {
            actions.append(PanelAction(icon: "pencil", title: L("srv.usr.edit")) { _ in selection.end(); sheet = .edit(i.name) })
            actions.append(PanelAction(icon: "power", title: L(i.up ? "srv.net.turnOff" : "srv.net.turnOn")) { _ in selection.end(); askToggle(i) })
        }
        actions.append(PanelAction(icon: "copy", title: L("srv.net.copyAddress")) { _ in
            UIPasteboard.general.string = i?.addresses?.first ?? i?.mac
            selection.end()
            toaster.show(L("common.copied"))
        })
        return ActionPanel(main: actions)
    }

    // MARK: the sheets

    @ViewBuilder private func ifaceSheet(_ name: String) -> some View {
        if let i = iface(name) {
            SheetFrame(title: i.name, subtitle: kindText(i.kind)) {
                VStack(alignment: .leading, spacing: 0) {
                    SheetFact(title: L("srv.dock.f.state"), value: L(i.up ? "srv.net.up" : "srv.net.down"), badge: i.up ? .ok : .mute)
                    SheetFact(title: L("srv.net.mode"), value: modeText(i.mode))
                    SheetFact(title: "IP", value: (i.addresses ?? []).isEmpty ? "—" : (i.addresses ?? []).joined(separator: "\n"), mono: true)
                    SheetFact(title: L("srv.net.gateway"), value: (i.gateway ?? "").isEmpty ? "—" : i.gateway!, mono: true)
                    SheetFact(title: "MAC", value: i.mac ?? "—", mono: true)
                    SheetFact(title: "MTU", value: String(i.mtu ?? 0), mono: true)
                    SheetFact(title: L("srv.net.traffic"), value: "↓ \(Fmt.bytes(i.rxBytes ?? 0))  ↑ \(Fmt.bytes(i.txBytes ?? 0))")
                    if i.editable != true { NoteBlock(text: L("srv.net.readonly")) }
                }
            } footer: {
                ShortButton(title: L("common.close")) { sheet = nil }
                if canEdit(i) { ShortButton(title: L("srv.usr.edit"), icon: "pencil", primary: true) { sheet = .edit(name) } }
            }
        }
    }

    private var routesSheet: some View {
        SheetFrame(title: L("srv.net.routes")) {
            VStack(alignment: .leading, spacing: 0) {
                let routes = info?.routes ?? []
                ForEach(routes.indices, id: \.self) { i in
                    let r = routes[i]
                    SheetFact(title: r.dst, value: [r.gateway ?? "", r.dev ?? ""].filter { !$0.isEmpty }.joined(separator: " · "), mono: true)
                }
            }
        } footer: {
            ShortButton(title: L("common.close")) { sheet = nil }
        }
    }

    private var applySheet: some View {
        SheetFrame(title: L("srv.net.apply.title")) {
            VStack(alignment: .leading, spacing: 8) {
                ForEach(changes, id: \.iface) { c in
                    VStack(alignment: .leading, spacing: 1) {
                        Text(c.iface).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
                        Text(describe(c)).font(.ubMono(12.5)).foregroundStyle(Theme.mute)
                    }
                    .padding(.horizontal, 20)
                }
                Text("srv.net.apply.text").font(.ub(14)).foregroundStyle(Theme.mute).fixedSize(horizontal: false, vertical: true).padding(.horizontal, 20).padding(.top, 6)
            }
        } footer: {
            ShortButton(title: L("common.cancel"), enabled: !working) { sheet = nil }
            ShortButton(title: L("srv.draft.apply"), primary: true, busy: working) { Task { await apply(confirm: false) } }
        }
    }

    private func describe(_ c: NetChange) -> String {
        var parts = [modeText(c.mode)]
        if c.mode != "dhcp" { parts.append(c.address.isEmpty ? "—" : c.address) }
        if c.mode != "dhcp" && !c.gateway.isEmpty { parts.append("gw " + c.gateway) }
        parts.append("MTU \(c.mtu)")
        parts.append(c.up ? "UP" : "DOWN")
        return parts.joined(separator: " · ")
    }

    // MARK: the draft

    /// The draft with the change of one interface, checked and kept by the server.
    private func saveChange(_ change: NetChange) async -> String? {
        let draft = NetDraft(changes: changes.filter { $0.iface != change.iface } + [change.cleaned])
        do {
            let checked = try await model.server(card.id, "POST", "network/validate", body: draft, as: NetCheck.self)
            let errors = (checked.errors ?? []).filter { $0.iface == nil || $0.iface == change.iface || $0.iface == "" }
            if !errors.isEmpty { return errors.map(\.message).joined(separator: "\n") }
            try await model.serverDo(card.id, "PUT", "network/draft", body: draft)
            await load()
            return nil
        } catch {
            return failText(error)
        }
    }

    private func askToggle(_ i: NetInterface) {
        var change = changes.first { $0.iface == i.name } ?? NetChange(i)
        change.up.toggle()
        pop.ask(L(change.up ? "srv.net.turnOn.ask" : "srv.net.turnOff.ask", i.name), message: L("srv.net.toDraftNote"), button: L("srv.fw.toDraft"), destructive: false) {
            Task { if let e = await saveChange(change) { toaster.show(e) } }
        }
    }

    private func askRevert() {
        pop.ask(L("srv.fw.revert.ask"), message: L("srv.fw.revert.text"), button: L("srv.draft.revert")) {
            Task {
                do { try await model.serverDo(card.id, "DELETE", "network/draft") } catch { toaster.show(failText(error)) }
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
            let change = try await model.server(card.id, "POST", "network/apply", body: Body(confirm: confirm), as: PendingChange.self)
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

    /// A change that is applied with the countdown right after the person's word (the DNS, the configuration as text).
    private func applyNow(_ path: String, _ body: any Encodable & Sendable) async {
        do {
            let change = try await model.server(card.id, "POST", path, body: body, as: PendingChange.self)
            sheet = .countdown(change)
        } catch {
            toaster.show(failText(error))
        }
        await load()
    }

    private func askDns(_ servers: [String], _ search: [String]) {
        struct Body: Encodable, Sendable { let nameservers: [String]; let search: [String]; var confirm = true }
        sheet = nil
        askAfterSheet(pop, AdminAsk(title: L("srv.net.dns.ask"), message: L("srv.net.apply.text"), button: L("srv.draft.apply")) {
            Task { await applyNow("network/dns", Body(nameservers: servers, search: search)) }
        })
    }

    private func askConfig(_ text: String, _ file: String?) {
        struct Body: Encodable, Sendable { let text: String; let file: String?; var confirm = true }
        sheet = nil
        askAfterSheet(pop, AdminAsk(title: L("srv.net.config.ask"), message: L("srv.net.apply.text"), button: L("srv.draft.apply")) {
            Task { await applyNow("network/config", Body(text: text, file: file)) }
        })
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
            info = try await model.server(card.id, "GET", "network", as: NetworkInfo.self)
            failure = nil
        } catch {
            if info == nil { failure = pageFailure(error) }
        }
    }
}

private struct NetEditSheet: View {
    let iface: NetInterface
    let save: (NetChange) async -> String?
    @State private var change: NetChange
    @State private var mtu: String
    @State private var working = false
    @State private var error: String?
    private let start: NetChange
    @Environment(\.dismiss) private var dismiss

    init(iface: NetInterface, start: NetChange, save: @escaping (NetChange) async -> String?) {
        self.iface = iface
        self.start = start
        self.save = save
        _change = State(initialValue: start)
        _mtu = State(initialValue: String(start.mtu))
    }

    private var result: NetChange {
        var c = change
        c.mtu = Int(mtu.trimmingCharacters(in: .whitespaces)) ?? 0
        return c
    }

    var body: some View {
        SheetFrame(title: L("srv.net.edit.title", iface.name)) {
            VStack(alignment: .leading, spacing: 0) {
                if iface.primary == true { NoteBlock(tone: .warn, icon: "alert", text: L("srv.net.primaryNote")) }
                SegBar(options: [("static", L("srv.net.static")), ("dhcp", "DHCP")], selection: $change.mode).padding(.horizontal, 20).padding(.vertical, 12)
                if change.mode != "dhcp" {
                    AdminField(title: L("srv.net.address"), text: $change.address, prompt: "192.168.1.40/24", mono: true)
                    AdminField(title: L("srv.net.gateway"), text: $change.gateway, prompt: "192.168.1.1", mono: true)
                }
                AdminField(title: "MTU", text: $mtu, mono: true)
                ToggleRow(title: "srv.net.enabled", isOn: $change.up)
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("srv.fw.toDraft"), primary: true, busy: working, enabled: result != start && result.mtu > 0) {
                working = true
                Task {
                    error = await save(result)
                    working = false
                    if error == nil { dismiss() }
                }
            }
        }
    }
}

private struct NetDnsSheet: View {
    let apply: ([String], [String]) -> Void
    @State private var servers: String
    @State private var search: String
    @Environment(\.dismiss) private var dismiss

    init(servers: [String], search: [String], apply: @escaping ([String], [String]) -> Void) {
        self.apply = apply
        _servers = State(initialValue: servers.joined(separator: ", "))
        _search = State(initialValue: search.joined(separator: ", "))
    }

    var body: some View {
        SheetFrame(title: "DNS") {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("srv.net.dns.servers"), text: $servers, prompt: "192.168.1.1, 1.1.1.1", mono: true)
                AdminField(title: L("srv.net.dns.search"), text: $search, mono: true)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("srv.draft.apply"), primary: true, enabled: !words(servers).isEmpty) { apply(words(servers), words(search)) }
        }
    }
}

/// The configuration as text: a file of netplan or the file of ifupdown.
private struct NetConfigSheet: View {
    let netplan: Bool
    let files: [NetworkInfo.File]
    let preview: String
    let canEdit: Bool
    let apply: (String, String?) -> Void
    @State private var file = ""
    @State private var text = ""
    @Environment(\.dismiss) private var dismiss

    private var original: String { netplan ? (files.first { $0.name == file }?.text ?? "") : preview }

    var body: some View {
        SheetFrameFill(title: L("srv.net.config"), subtitle: netplan ? file : nil) {
            VStack(spacing: 8) {
                if netplan && files.count > 1 {
                    ScrollView(.horizontal) {
                        HStack(spacing: 6) {
                            ForEach(files, id: \.name) { f in CountChip(title: f.name, on: f.name == file) { file = f.name; text = f.text ?? "" } }
                        }
                        .padding(.horizontal, 16)
                    }
                    .scrollIndicators(.hidden)
                }
                TextEditor(text: $text)
                    .font(.ubMono(13, relativeTo: .caption))
                    .foregroundStyle(Theme.fg)
                    .tint(Theme.accent)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
                    .scrollContentBackground(.hidden)
                    .padding(8)
                    .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.term))
                    .padding(.horizontal, 16)
                    .disabled(!canEdit)
                if canEdit { Text("srv.net.apply.text").font(.ub(12.5)).foregroundStyle(Theme.mute).fixedSize(horizontal: false, vertical: true).padding(.horizontal, 20) }
            }
        } footer: {
            ShortButton(title: L(canEdit ? "common.cancel" : "common.close")) { dismiss() }
            if canEdit {
                ShortButton(title: L("srv.draft.apply"), primary: true, enabled: text != original && !text.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty) {
                    apply(text, netplan ? (file.isEmpty ? "90-linager.yaml" : file) : nil)
                }
            }
        }
        .onAppear {
            guard text.isEmpty else { return }
            // the last file that netplan reads wins: it is the one most likely to hold what is looked for
            file = files.last?.name ?? ""
            text = original
        }
    }
}

// MARK: Windows

private enum WinNetSheet: Identifiable {
    case adapter(Int), edit(Int), countdown(PendingChange)

    var id: String {
        switch self {
        case .adapter(let i): "adapter:\(i)"
        case .edit(let i): "edit:\(i)"
        case .countdown(let p): "countdown:" + p.id
        }
    }
}

private struct WinApply: Encodable, Sendable {
    let index: Int
    let mode: String
    var ip: String?
    var prefix: Int?
    var gateway: String?
    let dns: [String]
    var confirm = true
}

struct WinNetworkSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var data: WinNetState?
    @State private var failure: LinagerError?
    @State private var sheet: WinNetSheet?

    private var adapters: [WinAdapter] { data?.adapters ?? [] }
    private func adapter(_ index: Int) -> WinAdapter? { adapters.first { $0.index == index } }
    private var editable: Bool { card.online && data?.pending == nil }

    var body: some View {
        SectionScroll(ready: data != nil, failure: failure, retry: load) {
            if let data { page(data) }
        }
        .refreshing(every: 15) { await load() }
        .overlay(alignment: .bottom) { if selection.on { panel() } }
        .pageSheet($sheet, detents: { if case .countdown = $0 { [.medium, .large] } else { [.large] } }) { value in
            switch value {
            case .adapter(let index): adapterSheet(index)
            case .edit(let index):
                if let a = adapter(index) { WinEditSheet(adapter: a, isMain: data?.main?.index == index, apply: askApply) }
            case .countdown(let change):
                CountdownSheet(change: change, what: L("srv.net.what"), confirm: { await finish("confirm", change, done: "srv.apply.confirmed") },
                               rollback: { await finish("rollback", change, done: "srv.apply.reverted") },
                               expired: { toaster.show(L("srv.apply.rolledBack")); Task { await load() } })
            }
        }
    }

    private func mode(_ a: WinAdapter) -> String { a.dhcp == true ? "DHCP" : L("srv.net.static") }
    private func gateway(_ a: WinAdapter) -> String { a.hasGateway ? a.gateway! : "—" }

    @ViewBuilder private func page(_ data: WinNetState) -> some View {
        if let pending = data.pending {
            NoteBlock(tone: .warn, icon: "clock", text: L("srv.fw.pending"))
            TopActions { PageButton(title: L("srv.fw.pending.open"), icon: "clock", primary: true) { sheet = .countdown(pending) } }
        }
        if let m = data.main {
            InfoCard(icon: "globe", title: m.ipv4?.first ?? L("srv.net.noAddress"), sub: [m.name, m.description ?? ""].filter { !$0.isEmpty }.joined(separator: " · "), mono: true) {
                VStack(alignment: .leading, spacing: 6) {
                    CardLine(icon: "arrowr", text: L("srv.net.gatewayLine", gateway(m), mode(m)))
                    CardLine(icon: "globe", text: "DNS " + ((m.dns ?? []).isEmpty ? "—" : (m.dns ?? []).joined(separator: ", ")))
                    CardLine(icon: "plug", text: m.mac ?? "—", mono: true)
                }
                if editable { PageButton(title: L("srv.usr.edit"), icon: "pencil", primary: true) { selection.end(); sheet = .edit(m.index) } }
            }
            let others = adapters.filter { $0.index != m.index }
            if !others.isEmpty {
                BlockTitle(title: L("srv.net.others"))
                ForEach(others) { a in
                    SwipeRow(id: String(a.index)) {
                        Button { sheet = .adapter(a.index) } label: {
                            NicRow(up: a.up == true, name: a.name, sub: a.description ?? "", address: a.ipv4?.first ?? "", mode: mode(a))
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
        } else {
            EmptyNote(icon: "globe", title: "srv.net.noAdapters")
        }
    }

    private func panel() -> some View {
        let a = selection.ids.first.flatMap { Int($0) }.flatMap(adapter)
        var actions: [PanelAction] = []
        if let a, editable { actions.append(PanelAction(icon: "pencil", title: L("srv.usr.edit")) { _ in selection.end(); sheet = .edit(a.index) }) }
        actions.append(PanelAction(icon: "copy", title: L("srv.net.copyAddress")) { _ in
            UIPasteboard.general.string = a?.ipv4?.first ?? a?.mac
            selection.end()
            toaster.show(L("common.copied"))
        })
        return ActionPanel(main: actions)
    }

    @ViewBuilder private func adapterSheet(_ index: Int) -> some View {
        if let a = adapter(index) {
            SheetFrame(title: a.name, subtitle: a.description) {
                VStack(alignment: .leading, spacing: 0) {
                    SheetFact(title: L("srv.dock.f.state"), value: L(a.up == true ? "srv.net.up" : "srv.net.down"), badge: a.up == true ? .ok : .mute)
                    SheetFact(title: L("srv.net.mode"), value: mode(a))
                    SheetFact(title: "IPv4", value: (a.ipv4 ?? []).isEmpty ? "—" : (a.ipv4 ?? []).joined(separator: "\n"), mono: true)
                    SheetFact(title: L("srv.net.gateway"), value: gateway(a), mono: true)
                    SheetFact(title: "DNS", value: (a.dns ?? []).isEmpty ? "—" : (a.dns ?? []).joined(separator: "\n"), mono: true)
                    SheetFact(title: "MAC", value: a.mac ?? "—", mono: true)
                    SheetFact(title: "MTU", value: String(a.mtu ?? 0), mono: true)
                    if let speed = a.speedMbps, speed > 0 { SheetFact(title: L("srv.net.speed"), value: L("srv.net.mbps", speed)) }
                }
            } footer: {
                ShortButton(title: L("common.close")) { sheet = nil }
                if editable { ShortButton(title: L("srv.usr.edit"), icon: "pencil", primary: true) { sheet = .edit(index) } }
            }
        }
    }

    private func askApply(_ request: WinApply) {
        sheet = nil
        askAfterSheet(pop, AdminAsk(title: L("srv.net.apply.title"), message: L("srv.net.apply.text"), button: L("srv.draft.apply")) {
            Task {
                do {
                    sheet = .countdown(try await model.server(card.id, "POST", "win/network/apply", body: request, as: PendingChange.self))
                } catch {
                    // the answer may never arrive if the change cut the connection: the agent undoes it by itself
                    if case LinagerError.server(let status, _) = error, status < 500 { toaster.show(failText(error)) } else { toaster.show(L("srv.net.lost")) }
                }
                await load()
            }
        })
    }

    private func finish(_ action: String, _ change: PendingChange, done: String) async -> String? {
        do {
            try await model.serverDo(card.id, "POST", "win/network/\(action)", body: ChangeID(id: change.id))
            toaster.show(L(done))
            await load()
            return nil
        } catch {
            return failText(error)
        }
    }

    private func load() async {
        do {
            data = try await model.server(card.id, "POST", "win/network/state", body: [String: String](), as: WinNetState.self)
            failure = nil
        } catch {
            if data == nil { failure = pageFailure(error) }
        }
    }
}

private struct WinEditSheet: View {
    let adapter: WinAdapter
    let isMain: Bool
    let apply: (WinApply) -> Void
    @State private var mode: String
    @State private var address: String
    @State private var gateway: String
    @State private var dns: String
    @State private var error: String?
    @Environment(\.dismiss) private var dismiss

    init(adapter: WinAdapter, isMain: Bool, apply: @escaping (WinApply) -> Void) {
        self.adapter = adapter
        self.isMain = isMain
        self.apply = apply
        _mode = State(initialValue: adapter.dhcp == true ? "dhcp" : "static")
        _address = State(initialValue: adapter.ipv4?.first ?? "")
        _gateway = State(initialValue: adapter.hasGateway ? adapter.gateway! : "")
        _dns = State(initialValue: (adapter.dns ?? []).joined(separator: ", "))
    }

    var body: some View {
        SheetFrame(title: L("srv.net.edit.title", adapter.name)) {
            VStack(alignment: .leading, spacing: 0) {
                if isMain { NoteBlock(tone: .warn, icon: "alert", text: L("srv.net.primaryNote")) }
                SegBar(options: [("static", L("srv.net.static")), ("dhcp", "DHCP")], selection: $mode).padding(.horizontal, 20).padding(.vertical, 12)
                if mode == "static" {
                    AdminField(title: L("srv.net.address"), text: $address, prompt: "192.168.1.45/24", mono: true)
                    AdminField(title: L("srv.net.gateway"), text: $gateway, prompt: "192.168.1.1", mono: true)
                }
                AdminField(title: L("srv.net.dns.servers"), text: $dns, prompt: "192.168.1.1, 1.1.1.1", mono: true)
                InlineError(text: error)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("srv.draft.apply"), primary: true) {
                var request = WinApply(index: adapter.index, mode: mode, dns: words(dns))
                if mode == "static" {
                    let parts = address.trimmingCharacters(in: .whitespaces).split(separator: "/").map(String.init)
                    guard parts.count == 2, FwRules.isIPv4(parts[0]), let prefix = Int(parts[1]), (1...32).contains(prefix) else {
                        error = L("srv.net.badAddress")
                        return
                    }
                    request.ip = parts[0]
                    request.prefix = prefix
                    request.gateway = gateway.trimmingCharacters(in: .whitespaces)
                }
                apply(request)
            }
        }
    }
}
