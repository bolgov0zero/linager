import LinagerKit
import SwiftUI
import UIKit

// Virtual machines of a hypervisor (docs/design/vm/ios.html): the machines by node, a swipe picks one for the panel of actions, a tap opens its sheet
// with the load, the facts and the actions, and the tree of its snapshots.

private struct VirtSheetID: Identifiable {
    var machine: String
    var tab: String
    var id: String { machine }
}

/// The words of the state of a machine; a container has its own word for "off".
private func stateText(_ m: VirtMachine) -> String {
    if m.isBusy { return L("virt.busy." + (m.task?.action ?? "")) }
    if m.state == "stopped" && m.isContainer { return L("virt.state.stoppedLxc") }
    return L("virt.state." + m.state)
}

private func stateColor(_ state: String) -> Color {
    switch state {
    case "running": Theme.ok
    case "paused", "saved": Theme.warn
    default: Theme.off
    }
}

/// VM and LXC look alike and differ in colour only.
private struct KindBadge: View {
    let machine: VirtMachine
    private static let teal = Color(red: 14 / 255, green: 154 / 255, blue: 167 / 255)

    var body: some View {
        Text(machine.isContainer ? "LXC" : L("virt.kind.vm"))
            .font(.ub(11.5, .medium, relativeTo: .caption))
            .frame(width: 38, height: 20)
            .foregroundStyle(machine.isContainer ? Theme.accentT : Self.teal)
            .background(RoundedRectangle(cornerRadius: 5, style: .continuous).fill(machine.isContainer ? Theme.accentSoft : Self.teal.opacity(0.15)))
            .fixedSize()
    }
}

private func detailLine(_ m: VirtMachine) -> String {
    if m.state == "running" { return L("virt.row.load", Int(m.cpu.rounded()), Fmt.bytes(m.mem), Fmt.bytes(m.maxMem)) }
    return m.disk > 0 ? L("virt.row.size", Fmt.bytes(m.maxMem), Fmt.bytes(m.disk)) : L("virt.row.memory", Fmt.bytes(m.maxMem))
}

struct VirtSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @Environment(\.shellInsets) private var insets
    @State private var list: VirtList?
    @State private var failure: LinagerError?
    @State private var filter = "all"
    @State private var sheet: VirtSheetID?
    @State private var told: Set<String> = []

    private var machines: [VirtMachine] { list?.machines ?? [] }
    private var busy: [VirtMachine] { machines.filter(\.isBusy) }
    private var hyperV: Bool { list?.isHyperV ?? false }
    private func shown(_ node: String) -> [VirtMachine] { machines.filter { $0.node == node && (filter == "all" || $0.kind == filter) } }

    var body: some View {
        VStack(spacing: 0) {
            // the choice of the kind stands over the list and does not move
            if list != nil, !hyperV, list?.available != false {
                SegBar(options: [("all", L("virt.filter.all")), ("vm", L("virt.filter.vm")), ("lxc", "LXC")], selection: $filter)
                    .padding(.horizontal, 16).padding(.top, 6).padding(.bottom, 4)
                    .onChange(of: filter) { selection.end() }
            }
            SectionScroll(ready: list != nil, failure: failure, retry: load) {
                if let list {
                    if list.available == false {
                        EmptyNote(icon: "boxes", title: "virt.disabled")
                    } else {
                        if !card.online { NoteBlock(tone: .warn, text: L("virt.offline")).padding(.top, 6) }
                        ForEach(busy) { m in NoteBlock(icon: "rotate", text: "\(m.name): \(stateText(m))").padding(.top, 2) }
                        if list.machines.isEmpty { Text("virt.none").font(.ub(14.5)).foregroundStyle(Theme.mute).padding(20) }
                        ForEach(list.nodes) { node in nodeBlock(node) }
                    }
                }
            }
        }
        // the data comes while the page is open, more often while something is being done
        .task {
            while !Task.isCancelled {
                await load()
                try? await Task.sleep(for: .seconds(busy.isEmpty ? (hyperV ? 10 : 5) : 2))
            }
        }
        .overlay(alignment: .bottom) { if selection.on { panel() } }
        .pageSheet($sheet) { value in
            VirtMachineSheet(card: card, list: $list, machineID: value.machine, tab: value.tab, reload: load)
                .popHost()
        }
    }

    @ViewBuilder private func nodeBlock(_ node: VirtNode) -> some View {
        let rows = shown(node.name)
        if !node.online || !rows.isEmpty {
            HStack(alignment: .firstTextBaseline) {
                Caption(verbatim: node.name)
                Spacer(minLength: 8)
                Text(node.online ? L("virt.node.load", Int(node.cpu.rounded()), node.maxMem > 0 ? Int((Double(node.mem) / Double(node.maxMem) * 100).rounded()) : 0) : L("virt.node.offline"))
                    .font(.ub(12.5)).foregroundStyle(Theme.mute).monospacedDigit()
            }
            .padding(.horizontal, 20).padding(.top, 20).padding(.bottom, 6)
            if node.online {
                ForEach(rows) { row($0) }
            } else {
                Text("virt.node.offlineText").font(.ub(14.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 8)
            }
        }
    }

    private func row(_ m: VirtMachine) -> some View {
        SwipeRow(id: m.id, swipes: !m.isTemplate) {
            Button { sheet = VirtSheetID(machine: m.id, tab: "info") } label: {
                ManageRecord(lead: {
                    if m.isBusy { ProgressView().controlSize(.small).frame(width: 14) } else { StateDot(color: stateColor(m.state)) }
                }, title: m.name,
                sub: [hyperV ? "" : m.id, stateText(m), m.uptime > 0 && !m.isBusy ? Fmt.duration(TimeInterval(m.uptime)) : ""].filter { !$0.isEmpty }.joined(separator: " · "),
                third: detailLine(m)) { KindBadge(machine: m) }
            }
            .buttonStyle(.plain)
        }
    }

    private func panel() -> some View {
        let m = machines.first { $0.id == selection.ids.first }
        let acts = m.map { VirtAction.offered(hyperV: hyperV, state: $0.state, container: $0.isContainer) } ?? []
        let usable = (m?.isBusy == false) && card.online
        func button(_ a: VirtAction) -> PanelAction {
            PanelAction(icon: a.icon, title: L("virt.act." + a.rawValue), destructive: a.isDanger) { _ in
                selection.end()
                if usable, let m { run(m, a) }
            }
        }
        var more = acts.filter { $0 == .pause || $0 == .save }.map(button)
        more.append(PanelAction(icon: "camera", title: L(hyperV ? "virt.point.many" : "virt.snap.many")) { _ in
            selection.end()
            if let m { sheet = VirtSheetID(machine: m.id, tab: "snaps") }
        })
        more.append(PanelAction(icon: "copy", title: L("ctx.copyName")) { _ in
            UIPasteboard.general.string = m?.name ?? ""
            selection.end()
            toaster.show(L("common.copied"))
        })
        return ActionPanel(main: usable ? acts.filter { $0 != .pause && $0 != .save }.map(button) : [], more: more)
    }

    private func run(_ m: VirtMachine, _ action: VirtAction) {
        let go = {
            Task {
                do {
                    try await model.virtAction(serverID: card.id, machine: m, action: action)
                    toaster.show("\(L("virt.act." + action.rawValue)): \(m.name)")
                } catch {
                    toaster.show("\(m.name): \(failText(error))")
                }
                await load()
            }
            return
        }
        guard action.needsAsk else { return go() }
        pop.ask(L("virt.ask.title", L("virt.act." + action.rawValue), m.name), message: L("virt.ask." + action.rawValue), button: L("virt.act." + action.rawValue),
                destructive: action.isDanger, action: go)
    }

    private func load() async {
        do {
            let next = try await model.virtList(serverID: card.id)
            list = next
            failure = nil
            // how a task failed is told once
            for m in next.machines {
                let key = "\(m.id):\(m.task?.since ?? 0)"
                if let e = m.task?.error, !e.isEmpty, !told.contains(key) {
                    told.insert(key)
                    toaster.show("\(m.name): \(e)")
                }
            }
        } catch {
            if list == nil { failure = pageFailure(error) }
        }
    }
}

// MARK: the sheet of a machine

private struct SnapshotForm: Equatable {
    var name = ""
    var description = ""
    var memory = false
    var error: String?
}

private struct RollbackForm: Equatable {
    var snapshot: VirtSnapshot
    var first = true
    var start = true
}

private struct VirtMachineSheet: View {
    let card: ServerCard
    @Binding var list: VirtList?
    let machineID: String
    @State var tab: String
    let reload: () async -> Void
    @Environment(AppModel.self) private var model
    @Environment(PopCenter.self) private var pop
    @Environment(\.dismiss) private var dismiss
    @State private var info: VirtInfo?
    @State private var failure: String?
    @State private var form: SnapshotForm?
    @State private var roll: RollbackForm?
    @State private var note: String?
    @State private var working = false
    /// The snapshot that is picked by a swipe, apart from the selection of the page under the sheet.
    @State private var picked = Selection()

    private var machine: VirtMachine? { list?.machines.first { $0.id == machineID } }
    private var hyperV: Bool { list?.isHyperV ?? false }

    var body: some View {
        if let m = machine {
            if let roll { rollbackSheet(m, roll) } else if form != nil { formSheet(m) } else { mainSheet(m) }
        } else {
            SheetFrame(title: L("virt.gone")) { EmptyView() } footer: { ShortButton(title: L("common.close")) { dismiss() } }
        }
    }

    /// The list does not always know of a pause: the details of the machine do.
    private func state(_ m: VirtMachine) -> String {
        if !m.isBusy, !m.isTemplate, let s = info?.state, s != "template" { return s }
        return m.state
    }

    private func locked(_ m: VirtMachine) -> Bool { !card.online || m.isBusy || working }

    private func mainSheet(_ m: VirtMachine) -> some View {
        var shown = m
        shown.state = state(m)
        let sub = [stateText(shown), m.uptime > 0 && !m.isBusy ? Fmt.duration(TimeInterval(m.uptime)) : ""].filter { !$0.isEmpty }.joined(separator: " · ")
        return SheetFrameFill(title: m.name, subtitle: sub) {
            VStack(spacing: 0) {
                if !m.isTemplate {
                    SegBar(options: [("info", L("virt.tab.info")), ("snaps", snapsTitle())], selection: $tab)
                        .padding(.horizontal, 16).padding(.bottom, 6)
                        .onChange(of: tab) { picked.end() }
                }
                ScrollView {
                    VStack(alignment: .leading, spacing: 0) {
                        InlineError(text: failure)
                        if let note { NoteBlock(text: note) }
                        if tab == "info" || m.isTemplate { overview(m, shown.state) } else { snapshots(m) }
                    }
                    .padding(.bottom, picked.on ? 90 : 8)
                }
                .scrollIndicators(.hidden)
            }
            .environment(picked)
            .simultaneousGesture(SpatialTapGesture(coordinateSpace: .global).onEnded { picked.tapped(at: $0.location) })
            .overlay(alignment: .bottom) { if picked.on { snapshotPanel(m).environment(picked) } }
        } footer: {
            if tab == "snaps" && !m.isTemplate {
                ShortButton(title: L(hyperV ? "virt.point.add" : "virt.snap.add"), icon: "plus", primary: true, enabled: !locked(m) && info?.canSnapshot == true) {
                    picked.end()
                    form = SnapshotForm()
                }
            } else {
                actionButtons(m, shown.state)
            }
        }
        // read when the sheet opens, when the machine changes and now and then
        .task(id: "\(m.state):\(m.isBusy)") {
            while !Task.isCancelled {
                await loadInfo(m)
                try? await Task.sleep(for: .seconds(15))
            }
        }
    }

    private func snapsTitle() -> String {
        let t = L(hyperV ? "virt.point.short" : "virt.snap.many")
        if let info, info.canSnapshot { return "\(t) · \(info.snapshots.count)" }
        return t
    }

    /// The actions of the state, two in a row; a task that runs is shown in their place.
    @ViewBuilder private func actionButtons(_ m: VirtMachine, _ state: String) -> some View {
        let acts = VirtAction.offered(hyperV: hyperV, state: state, container: m.isContainer)
        if m.isBusy {
            if m.task?.action == "shutdown" {
                ShortButton(title: L("virt.forceStop"), icon: "square", danger: true, enabled: card.online) { ask(m, .stop, force: true) }
            } else {
                ShortButton(title: stateText(m), busy: true) {}
            }
        } else if acts.isEmpty {
            ShortButton(title: L("common.close")) { dismiss() }
        } else {
            LazyVGrid(columns: [GridItem(.flexible(), spacing: 8), GridItem(.flexible(), spacing: 8)], spacing: 8) {
                ForEach(acts, id: \.self) { a in
                    ShortButton(title: a == .shutdown || a == .save ? L("virt.act.short." + a.rawValue) : L("virt.act." + a.rawValue), icon: a.icon, danger: a.isDanger, enabled: !locked(m)) {
                        if a.needsAsk { ask(m, a) } else { send(m, a) }
                    }
                }
            }
        }
    }

    private func ask(_ m: VirtMachine, _ a: VirtAction, force: Bool = false) {
        pop.ask(L("virt.ask.title", L("virt.act." + a.rawValue), m.name), message: L("virt.ask." + a.rawValue), button: L("virt.act." + a.rawValue), destructive: a.isDanger) {
            send(m, a, force: force)
        }
    }

    private func send(_ m: VirtMachine, _ a: VirtAction, force: Bool = false) {
        perform("\(L("virt.act." + a.rawValue)): \(m.name)") { try await model.virtAction(serverID: card.id, machine: m, action: a, force: force) }
    }

    private func perform(_ done: String, _ call: @escaping () async throws -> Void) {
        working = true
        failure = nil
        note = nil
        Task {
            do {
                try await call()
                note = done
                form = nil
                roll = nil
            } catch {
                failure = failText(error)
            }
            working = false
            await reload()
            if let m = machine { await loadInfo(m) }
        }
    }

    private func loadInfo(_ m: VirtMachine) async {
        do {
            info = try await model.virtInfo(serverID: card.id, machine: m)
        } catch {
            if info == nil { failure = failText(error) }
        }
    }

    // MARK: overview

    @ViewBuilder private func overview(_ m: VirtMachine, _ state: String) -> some View {
        let running = state == "running"
        let memory = running || state == "paused"
        HStack(spacing: 8) {
            tile(L("virt.cpu"), running ? "\(Int(m.cpu.rounded()))%" : "—", L("virt.cores", m.cores), running ? m.cpu : 0)
            tile(L("virt.memory"), memory ? Fmt.bytes(m.mem) : "—", L("virt.ofSize", Fmt.bytes(m.maxMem)), memory ? m.memoryPercent : 0)
            tile(L("virt.disks"), sizeText(info.map { $0.disk > 0 ? $0.disk : m.disk } ?? m.disk), info?.storage ?? (hyperV ? "VHDX" : " "), nil)
        }
        .padding(.horizontal, 16).padding(.top, 2).padding(.bottom, 6)
        SheetFact(title: L("virt.type"), value: hyperV && (info?.generation ?? 0) > 0 ? L("virt.type.hvGen", info?.generation ?? 0) : L(m.isContainer ? "virt.type.lxc" : hyperV ? "virt.type.hv" : "virt.type.qemu") + (hyperV ? "" : " · \(m.id)"))
        SheetFact(title: L(hyperV ? "virt.host" : "virt.node"), value: m.node)
        SheetFact(title: L("virt.address"), value: info?.addresses.isEmpty == false ? info!.addresses.joined(separator: "\n") : "—", mono: true)
        SheetFact(title: L("virt.system"), value: info?.system ?? "—")
        if let networks = info?.networks, !networks.isEmpty { SheetFact(title: L("virt.network"), value: networks.joined(separator: "\n")) }
        if let info { SheetFact(title: L("virt.autostart"), value: L(info.autostart ? "virt.on" : "virt.off")) }
        if let tags = info?.tags, !tags.isEmpty { SheetFact(title: L("virt.tags"), value: tags.joined(separator: ", ")) }
        if let d = info?.description, !d.isEmpty { SheetFact(title: L("virt.description"), value: d) }
    }

    private func tile(_ title: String, _ value: String, _ sub: String, _ percent: Double?) -> some View {
        VStack(alignment: .leading, spacing: 1) {
            Text(title).font(.ub(11.5)).foregroundStyle(Theme.mute)
            Text(value).font(.ub(19, .bold)).foregroundStyle(Theme.fg).monospacedDigit().lineLimit(1).minimumScaleFactor(0.6)
            Text(sub).font(.ub(11.5)).foregroundStyle(Theme.mute).lineLimit(1)
            if let percent {
                GeometryReader { g in
                    ZStack(alignment: .leading) {
                        Capsule().fill(Theme.fg.opacity(0.09))
                        Capsule().fill(percent >= 90 ? Theme.crit : percent >= 75 ? Theme.warn : Theme.accent).frame(width: g.size.width * min(1, percent / 100))
                    }
                }
                .frame(height: 3).padding(.top, 5)
            }
        }
        .padding(.horizontal, 11).padding(.vertical, 10)
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.fg.opacity(0.05)))
    }

    // MARK: snapshots

    @ViewBuilder private func snapshots(_ m: VirtMachine) -> some View {
        if let info {
            if !info.canSnapshot {
                hint("virt.snap.unsupported")
            } else if info.snapshots.isEmpty {
                hint(hyperV ? "virt.point.none" : "virt.snap.none")
            } else {
                VStack(alignment: .leading, spacing: 0) { branch(info, parent: "", depth: 0) }
                    .padding(.horizontal, 4).padding(.top, 4)
            }
        } else if failure == nil {
            ProgressView().frame(maxWidth: .infinity).padding(30)
        }
    }

    private func hint(_ key: String) -> some View {
        Text(L(key)).font(.ub(14.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 12)
    }

    /// The snapshots made after one another, joined by lines; "now" stands under the snapshot the running state was made after.
    private func branch(_ info: VirtInfo, parent: String, depth: Int) -> AnyView {
        let kids = info.children(of: parent)
        let here = !parent.isEmpty && info.current == parent
        let name = info.snapshots.first { $0.id == parent }?.name ?? ""
        return AnyView(ForEach(Array(0..<(kids.count + (here ? 1 : 0))), id: \.self) { i in
            let last = i == kids.count + (here ? 1 : 0) - 1
            VStack(alignment: .leading, spacing: 0) {
                if i < kids.count {
                    TreeRow(depth: depth, last: last) { snapshotRow(kids[i]) }
                    VStack(alignment: .leading, spacing: 0) { branch(info, parent: kids[i].id, depth: depth + 1) }
                        .padding(.leading, 28)
                        .background(alignment: .topLeading) {
                            // the line of this level goes on past the branches under it
                            if depth > 0 && !last { Rectangle().fill(Theme.fg.opacity(0.24)).frame(width: 1.5).padding(.leading, -10) }
                        }
                } else {
                    TreeRow(depth: depth, last: true) { nowCard(name) }
                }
            }
        })
    }

    private func snapshotRow(_ s: VirtSnapshot) -> some View {
        let when = Date(timeIntervalSince1970: TimeInterval(s.time)).formatted(date: .numeric, time: .shortened)
        let mark = s.type.map { " · " + L("virt.point.type." + $0) } ?? (s.memory ? " · " + L("virt.snap.withMemory") : "")
        return SwipeRow(id: s.id, tile: 0) {
            HStack(alignment: .top, spacing: 10) {
                Icon("camera", 17).foregroundStyle(Theme.fg2).frame(width: 30, height: 30).background(RoundedRectangle(cornerRadius: 10, style: .continuous).fill(Theme.chip))
                RecordLines(title: s.name, sub: when + mark, third: s.description)
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 8).padding(.vertical, 8)
            .contentShape(Rectangle())
        }
        // SwipeRow pads a tile as a record of the Console; here the tree gives the place
        .padding(.leading, -12).padding(.trailing, -12)
    }

    private func nowCard(_ name: String) -> some View {
        HStack(alignment: .top, spacing: 10) {
            Icon("monitor", 17).foregroundStyle(Theme.accentT).frame(width: 30, height: 30).background(RoundedRectangle(cornerRadius: 10, style: .continuous).fill(Theme.accentSoft))
            VStack(alignment: .leading, spacing: 1) {
                Text("virt.now").font(.ub(16, .medium)).foregroundStyle(Theme.accentT)
                Text(L("virt.now.after", name)).font(.ub(12.5)).foregroundStyle(Theme.mute)
            }
            Spacer(minLength: 0)
        }
        .padding(8)
        .background(RoundedRectangle(cornerRadius: Theme.rRow, style: .continuous).fill(Theme.accentSoft))
        .overlay(RoundedRectangle(cornerRadius: Theme.rRow, style: .continuous).strokeBorder(Theme.accent.opacity(0.55), style: StrokeStyle(lineWidth: 1, dash: [4, 3])))
        .padding(.bottom, 4)
    }

    private func snapshotPanel(_ m: VirtMachine) -> some View {
        let s = info?.snapshots.first { $0.id == picked.ids.first }
        let usable = s != nil && !locked(m)
        return ActionPanel(main: usable ? [
            PanelAction(icon: "enter", title: L("virt.rollback")) { _ in
                picked.end()
                if let s { roll = RollbackForm(snapshot: s, start: state(m) == "running") }
            },
            PanelAction(icon: "trash", title: L("virt.delete"), destructive: true) { _ in
                picked.end()
                guard let s else { return }
                pop.ask(L(hyperV ? "virt.point.delete.title" : "virt.snap.delete.title", s.name), message: L(hyperV ? "virt.point.delete.text" : "virt.snap.delete.text"), button: L("virt.delete")) {
                    perform(L("virt.snap.done.delete", s.name)) { try await model.virtDeleteSnapshot(serverID: card.id, machine: m, snapshot: s.id) }
                }
            },
        ] : [])
    }

    // MARK: the forms

    private func formSheet(_ m: VirtMachine) -> some View {
        let binding = Binding(get: { form ?? SnapshotForm() }, set: { form = $0 })
        return SheetFrame(title: L(hyperV ? "virt.point.new" : "virt.snap.new"), subtitle: m.name, closable: false) {
            VStack(alignment: .leading, spacing: 0) {
                AdminField(title: L("virt.snap.name"), text: binding.name, mono: true)
                InlineError(text: form?.error ?? failure)
                if !hyperV { AdminField(title: L("virt.description"), text: binding.description, prompt: L("virt.snap.optional")) }
                if VirtRules.canKeepMemory(hyperV: hyperV, container: m.isContainer, state: state(m)) {
                    SwitchLine(title: L("virt.snap.keepMemory"), isOn: binding.wrappedValue.memory) { form?.memory.toggle() }
                }
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { form = nil; failure = nil }
            ShortButton(title: L("virt.snap.create"), primary: true, busy: working, enabled: !locked(m)) {
                guard let f = form else { return }
                if let key = VirtRules.nameError(hyperV: hyperV, snapshots: info?.snapshots ?? [], name: f.name) {
                    form?.error = L(key)
                    return
                }
                perform(L("virt.snap.done.create", f.name)) { try await model.virtSnapshot(serverID: card.id, machine: m, name: f.name, description: hyperV ? "" : f.description, memory: f.memory) }
            }
        }
    }

    private func rollbackSheet(_ m: VirtMachine, _ r: RollbackForm) -> some View {
        let when = Date(timeIntervalSince1970: TimeInterval(r.snapshot.time)).formatted(date: .numeric, time: .shortened)
        return SheetFrame(title: L("virt.rollback.title"), subtitle: L("virt.rollback.sub", m.name, r.snapshot.name), closable: false) {
            VStack(alignment: .leading, spacing: 0) {
                NoteBlock(tone: .warn, icon: "alert", text: L(r.snapshot.memory ? "virt.rollback.textMemory" : "virt.rollback.text", when))
                InlineError(text: failure)
                SwitchLine(title: L(hyperV ? "virt.point.rollback.first" : "virt.snap.rollback.first"), isOn: r.first) { roll?.first.toggle() }
                if !r.snapshot.memory { SwitchLine(title: L("virt.rollback.start"), isOn: r.start) { roll?.start.toggle() } }
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { roll = nil; failure = nil }
            ShortButton(title: L("virt.rollback"), primary: true, danger: true, busy: working, enabled: !locked(m)) {
                perform(L("virt.snap.done.rollback", r.snapshot.name)) {
                    try await model.virtRollback(serverID: card.id, machine: m, snapshot: r.snapshot.id, first: r.first, start: !r.snapshot.memory && r.start)
                }
            }
        }
    }
}

/// A card of the snapshot tree with the line that joins it to its parent: down the side and across to the sign of the card.
private struct TreeRow<Content: View>: View {
    let depth: Int
    let last: Bool
    @ViewBuilder let content: () -> Content

    var body: some View {
        content()
            .background(alignment: .topLeading) {
                if depth > 0 {
                    GeometryReader { g in
                        Path { p in
                            p.move(to: CGPoint(x: -10, y: 0))
                            p.addLine(to: CGPoint(x: -10, y: last ? 23 : g.size.height))
                            p.move(to: CGPoint(x: -10, y: 23))
                            p.addLine(to: CGPoint(x: 2, y: 23))
                        }
                        .stroke(Theme.fg.opacity(0.24), lineWidth: 1.5)
                    }
                }
            }
    }
}
