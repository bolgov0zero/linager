import LinagerKit
import SwiftUI

// The pages of management of a server: services, processes, Docker and the disk. A record swipes to the left into the select mode and the panel at the
// bottom acts on the records that are picked; what is dangerous is asked about first.

/// The line under the head of a list whose records swipe.
struct SwipeHint: View {
    var body: some View {
        HStack(spacing: 6) {
            Icon("left", 14)
            Text("ui.swipeHint")
        }
        .font(.ub(12.5, .regular, relativeTo: .caption))
        .foregroundStyle(Theme.mute)
        .padding(.horizontal, 20).padding(.top, 10).padding(.bottom, 2)
    }
}

/// A dot for the state of a record.
struct StateDot: View {
    let color: Color
    var body: some View { Circle().fill(color).frame(width: 9, height: 9).accessibilityHidden(true) }
}

/// What a failed call says, in the words of the person.
@MainActor
func failText(_ error: Error) -> String { (error as? LinagerError)?.text() ?? error.localizedDescription }

// MARK: services

struct ServicesSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var units: [ServiceUnit]?
    @State private var failure: LinagerError?
    @State private var query = ""
    @State private var filter: ServiceList.Filter = .all
    @State private var busy = false

    private var windows: Bool { isWindows(card.os) }
    private static let filters: [(ServiceList.Filter, LocalizedStringKey)] = [(.all, "srv.svc.f.all"), (.running, "srv.svc.f.running"), (.failed, "srv.svc.f.failed"), (.stopped, "srv.svc.f.stopped")]

    var body: some View {
        let rows = ServiceList.arranged(units ?? [], query: query, only: filter)
        SectionScroll(ready: units != nil, failure: failure, retry: load) {
            VStack(alignment: .leading, spacing: 10) {
                ToolChips(options: Self.filters, selection: $filter).padding(.top, 8)
                InlineSearch(text: $query, prompt: "srv.svc.search")
            }
            if !selection.on { SwipeHint() }
            if rows.isEmpty {
                EmptyNote(icon: "search", title: "ui.noResults")
            } else {
                ForEach(rows) { u in
                    SwipeRow(id: u.id) {
                        ManageRecord(lead: { StateDot(color: color(u)) }, title: u.shortName, sub: u.description, third: u.enabled == "enabled" ? L("srv.svc.autostart") : nil) {
                            TextBadge(text: stateTitle(u), tone: u.isFailed ? .bad : (u.isRunning ? .ok : .mute))
                        }
                    }
                }
                Text(L("srv.svc.count", rows.count, (units ?? []).filter(\.isFailed).count)).font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.top, 10)
            }
        }
        .refreshing { await load() }
        .overlay(alignment: .bottom) { if selection.on { panel(units ?? []) } }
    }

    private func color(_ u: ServiceUnit) -> Color { u.isFailed ? Theme.crit : (u.isRunning ? Theme.ok : Theme.off) }

    private func stateTitle(_ u: ServiceUnit) -> String {
        if u.isFailed { return L("srv.svc.failed") }
        if u.isRunning { return L("srv.svc.running") }
        return u.active == "activating" ? L("srv.svc.starting") : L("srv.svc.stopped")
    }

    private func actionTitle(_ a: ServiceAction) -> String {
        switch a {
        case .start: L("srv.svc.act.start")
        case .stop: L("srv.svc.act.stop")
        case .restart: L("srv.svc.act.restart")
        case .enable: L("srv.svc.act.enable")
        case .disable: L("srv.svc.act.disable")
        }
    }

    // MARK: the panel

    private func panel(_ all: [ServiceUnit]) -> some View {
        func act(_ icon: String, _ a: ServiceAction, destructive: Bool = false) -> PanelAction {
            PanelAction(icon: icon, title: actionTitle(a), destructive: destructive) { ids in request(all.filter { ids.contains($0.id) }, a) }
        }
        let copy = PanelAction(icon: "copy", title: L("ctx.copyName")) { ids in
            UIPasteboard.general.string = all.filter { ids.contains($0.id) }.map(\.name).joined(separator: "\n")
            selection.end()
            toaster.show(L("common.copied"))
        }
        return ActionPanel(main: [act("rotate", .restart), act("square", .stop, destructive: true)], icons: [act("play", .start)],
                           more: [act("zap", .enable), act("power", .disable, destructive: true), copy])
    }

    /// Stopping and turning off are asked about; the rest goes at once (and a dangerous one is asked about when the server says so).
    private func request(_ list: [ServiceUnit], _ a: ServiceAction) {
        guard !list.isEmpty else { return }
        selection.end()
        if a == .stop || a == .disable {
            pop.ask(L("srv.svc.confirm", actionTitle(a), list.map(\.shortName).joined(separator: ", ")), button: actionTitle(a)) { Task { await run(list, a, confirm: false) } }
        } else {
            Task { await run(list, a, confirm: false) }
        }
    }

    private func run(_ list: [ServiceUnit], _ a: ServiceAction, confirm: Bool) async {
        var done: [String] = []
        for u in list {
            do {
                try await model.serviceAction(serverID: card.id, unit: u.name, action: a, confirm: confirm)
                done.append(u.shortName)
            } catch LinagerError.confirmRequired {
                pop.ask(L("srv.svc.confirm", actionTitle(a), u.shortName), message: L("srv.svc.dangerous"), button: actionTitle(a)) { Task { await run([u], a, confirm: true) } }
            } catch {
                toaster.show(failText(error))
            }
        }
        if !done.isEmpty { toaster.show(L("srv.svc.done", actionTitle(a), done.joined(separator: ", "))) }
        await load()
    }

    private func load() async {
        do {
            units = try await model.services(serverID: card.id)
            failure = nil
        } catch let e as LinagerError {
            if units == nil { failure = e }
        } catch {
            if units == nil { failure = .unreachable(error.localizedDescription) }
        }
    }
}

// MARK: processes

struct ProcessesSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var list: ProcessList?
    @State private var failure: LinagerError?
    @AppStorage("srv.proc.sort") private var sortRaw = ProcessSort.cpu.rawValue

    private var windows: Bool { isWindows(card.os) }
    private var sort: ProcessSort { ProcessSort(rawValue: sortRaw) ?? .cpu }
    private static let sorts: [(ProcessSort, LocalizedStringKey)] = [(.cpu, "srv.proc.cpu"), (.mem, "srv.proc.mem"), (.name, "srv.proc.name")]

    var body: some View {
        SectionScroll(ready: list != nil, failure: failure, retry: load) {
            ToolChips(options: Self.sorts, selection: Binding(get: { sort }, set: { sortRaw = $0.rawValue })).padding(.top, 8)
            if !selection.on { SwipeHint() }
            if let list {
                ForEach(list.processes) { p in
                    SwipeRow(id: String(p.pid)) {
                        ManageRecord(lead: { EmptyView() }, title: p.program.isEmpty ? "?" : p.program,
                                     sub: "PID \(p.pid) · \(p.user) · " + L("srv.proc.mem2", Int(p.memPct.rounded()), sizeText(p.rss)),
                                     third: p.cmd != p.program ? p.cmd : nil) {
                            Text(String(format: "%.1f%%", p.cpu)).font(.ub(14.5, .medium)).monospacedDigit().foregroundStyle(meter(p.cpu) == .ok ? Theme.fg2 : meter(p.cpu).tint)
                        }
                    }
                }
                Text(L("srv.proc.count", list.processes.count, list.total)).font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.top, 10)
            }
        }
        .refreshing { await load() }
        .onChange(of: sortRaw) { Task { await load() } }
        .overlay(alignment: .bottom) { if selection.on { panel() } }
    }

    private func panel() -> some View {
        let all = list?.processes ?? []
        func picked(_ ids: [String]) -> [ProcessItem] { all.filter { ids.contains(String($0.pid)) } }
        let term = PanelAction(icon: "x", title: L("srv.proc.term")) { ids in ask(picked(ids), "TERM") }
        let kill = PanelAction(icon: "zap", title: L(windows ? "srv.proc.winKill" : "srv.proc.kill"), destructive: true) { ids in ask(picked(ids), "KILL") }
        let copy = PanelAction(icon: "copy", title: L("srv.proc.copy")) { ids in
            UIPasteboard.general.string = picked(ids).map(\.cmd).joined(separator: "\n")
            selection.end()
            toaster.show(L("common.copied"))
        }
        return ActionPanel(main: [term, kill], more: [copy])
    }

    private func ask(_ items: [ProcessItem], _ signal: String) {
        guard !items.isEmpty else { return }
        selection.end()
        let names = items.map { "\($0.program) (\($0.pid))" }.joined(separator: ", ")
        let title = L(signal == "KILL" ? "srv.proc.confirmKill" : "srv.proc.confirmTerm", names, items.count)
        let message = L(signal == "KILL" ? (windows ? "srv.proc.winKillText" : "srv.proc.killText") : (windows ? "srv.proc.winTermText" : "srv.proc.termText"))
        pop.ask(title, message: message, button: L(signal == "KILL" ? (windows ? "srv.proc.winKill" : "srv.proc.kill") : "srv.proc.term")) { Task { await send(items, signal) } }
    }

    private func send(_ items: [ProcessItem], _ signal: String) async {
        for p in items {
            do {
                try await model.killProcess(serverID: card.id, pid: p.pid, signal: signal)
                toaster.show(L("srv.proc.done", p.program))
            } catch {
                toaster.show(failText(error))
            }
        }
        await load()
    }

    private func load() async {
        do {
            list = try await model.processes(serverID: card.id, sort: sort)
            failure = nil
        } catch let e as LinagerError {
            if list == nil { failure = e }
        } catch {
            if list == nil { failure = .unreachable(error.localizedDescription) }
        }
    }
}

// MARK: Docker

struct DockerSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var info: DockerInfo?
    @State private var failure: LinagerError?

    var body: some View {
        SectionScroll(ready: info != nil, failure: failure, retry: load) {
            if let info {
                if !info.available {
                    EmptyNote(icon: "box", title: "srv.dock.none")
                } else {
                    if !selection.on { SwipeHint() }
                    Caption("srv.dock.containers").padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 6)
                    if info.containers.isEmpty { Text("srv.dock.noContainers").font(.ub(14.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 8) }
                    ForEach(info.containers) { c in
                        SwipeRow(id: c.id) {
                            ManageRecord(lead: { StateDot(color: c.isRunning ? Theme.ok : Theme.off) }, title: c.name, sub: c.image, third: detail(c)) {
                                if c.hasNewImage { TextBadge(text: L("srv.dock.newImage"), tone: .warn) }
                            }
                        }
                    }
                    if !info.images.isEmpty {
                        Caption("srv.dock.images").padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 6)
                        ForEach(info.images) { image in
                            HStack {
                                RecordLines(title: image.title, sub: image.used ? L("srv.dock.used") : L("srv.dock.unused"))
                                Spacer(minLength: 8)
                                Text(sizeText(image.size)).font(.ub(14)).foregroundStyle(Theme.mute).monospacedDigit()
                            }
                            .padding(.horizontal, 20).padding(.vertical, 8)
                        }
                    }
                }
            }
        }
        .refreshing { await load() }
        .overlay(alignment: .bottom) { if selection.on { panel() } }
    }

    private func detail(_ c: DockerContainer) -> String {
        var parts = [c.status]
        if c.isRunning {
            parts.append(String(format: "CPU %.1f%%", c.cpu))
            if c.memUsed > 0 { parts.append(Fmt.bytes(c.memUsed)) }
        }
        if !c.ports.isEmpty { parts.append(c.ports.prefix(2).joined(separator: ", ")) }
        return parts.filter { !$0.isEmpty }.joined(separator: " · ")
    }

    private func panel() -> some View {
        let all = info?.containers ?? []
        func picked(_ ids: [String]) -> [DockerContainer] { all.filter { ids.contains($0.id) } }
        func act(_ icon: String, _ title: String, _ a: DockerAction) -> PanelAction {
            PanelAction(icon: icon, title: title) { ids in
                let list = picked(ids)
                selection.end()
                Task { await run(list, a) }
            }
        }
        let remove = PanelAction(icon: "trash", title: L("srv.dock.remove"), destructive: true) { ids in
            let list = picked(ids)
            guard !list.isEmpty else { return }
            selection.end()
            pop.ask(L("srv.dock.confirmRemove", list.map(\.name).joined(separator: ", ")), message: L("srv.dock.removeText"), button: L("srv.dock.remove")) { Task { await run(list, .remove) } }
        }
        let copy = PanelAction(icon: "copy", title: L("ctx.copyName")) { ids in
            UIPasteboard.general.string = picked(ids).map(\.name).joined(separator: "\n")
            selection.end()
            toaster.show(L("common.copied"))
        }
        return ActionPanel(main: [act("rotate", L("srv.svc.act.restart"), .restart), act("square", L("srv.svc.act.stop"), .stop)],
                           icons: [act("play", L("srv.svc.act.start"), .start), remove], more: [copy])
    }

    private func run(_ list: [DockerContainer], _ a: DockerAction) async {
        for c in list {
            do {
                try await model.dockerAction(serverID: card.id, containerID: c.id, action: a)
                toaster.show(L("srv.dock.done", c.name))
            } catch {
                toaster.show(failText(error))
            }
        }
        await load()
    }

    private func load() async {
        do {
            info = try await model.docker(serverID: card.id)
            failure = nil
        } catch let e as LinagerError {
            if info == nil { failure = e }
        } catch {
            if info == nil { failure = .unreachable(error.localizedDescription) }
        }
    }
}

// MARK: disk

struct DiskSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var state: DiskState?
    @State private var failure: LinagerError?
    @State private var busy: String?

    var body: some View {
        SectionScroll(ready: state != nil, failure: failure, retry: load) {
            if let state {
                PageBlock("srv.disk.fs") {
                    ForEach(state.filesystems) { fs in
                        VStack(alignment: .leading, spacing: 8) {
                            HStack(alignment: .firstTextBaseline, spacing: 8) {
                                Text(fs.mount).font(.ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                                Text(fs.fs).font(.ub(12.5)).foregroundStyle(Theme.mute)
                                Spacer()
                                Text("\(Int(fs.pct.rounded()))%").font(.ub(16, .medium)).monospacedDigit().foregroundStyle(meter(fs.pct) == .ok ? Theme.fg : meter(fs.pct).tint)
                            }
                            MeterBar(value: fs.pct, height: 4)
                            HStack {
                                Text(L("srv.disk.usage", Fmt.bytes(fs.used), Fmt.bytes(fs.total)))
                                Spacer()
                                Text(L("srv.disk.free", Fmt.bytes(fs.avail)))
                            }
                            .font(.ub(12.5)).foregroundStyle(Theme.mute)
                            if fs.daysLeft > 0 {
                                HStack(spacing: 6) {
                                    Icon("chart", 14)
                                    Text(L("srv.disk.forecast", Int(fs.daysLeft.rounded()), Fmt.bytes(Int64(fs.perDay))))
                                }
                                .font(.ub(12.5)).foregroundStyle(fs.daysLeft < 14 ? Theme.warnT : Theme.mute)
                            }
                        }
                        .padding(.horizontal, 20).padding(.vertical, 10)
                    }
                }
                if !state.cleanup.isEmpty {
                    PageBlock("srv.disk.cleanup") {
                        ForEach(state.cleanup) { item in
                            HStack(spacing: 10) {
                                RecordLines(title: title(item.kind), sub: L("srv.disk.frees", Fmt.bytes(item.frees)))
                                Spacer(minLength: 8)
                                if busy == item.kind {
                                    ProgressView().tint(Theme.mute)
                                } else {
                                    Button {
                                        pop.ask(L("srv.disk.confirm", title(item.kind)), message: L("srv.disk.confirmText", Fmt.bytes(item.frees)), button: L("srv.disk.clean")) { Task { await clean(item) } }
                                    } label: {
                                        Text("srv.disk.clean").font(.ub(14, .medium)).foregroundStyle(Theme.accentT).padding(.horizontal, 14).frame(height: 36)
                                            .background(Capsule(style: .continuous).fill(Theme.accentSoft))
                                    }
                                    .buttonStyle(.plain)
                                    .disabled(item.frees <= 0 || busy != nil)
                                    .opacity(item.frees <= 0 ? 0.4 : 1)
                                }
                            }
                            .padding(.horizontal, 20).padding(.vertical, 6)
                        }
                        Text("srv.disk.cleanupText").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.top, 8)
                    }
                }
            }
        }
        .refreshing(every: 15) { await load() }
    }

    private func title(_ kind: String) -> String {
        switch kind {
        case "journal": L("srv.disk.k.journal")
        case "apt": L("srv.disk.k.apt")
        case "docker-images": L("srv.disk.k.dockerImages")
        case "docker-build": L("srv.disk.k.dockerBuild")
        case "kernels": L("srv.disk.k.kernels")
        case "win-temp": L("srv.disk.k.winTemp")
        case "win-update-cache": L("srv.disk.k.winUpdateCache")
        case "win-recycle": L("srv.disk.k.winRecycle")
        case "win-delivery": L("srv.disk.k.winDelivery")
        case "win-dumps": L("srv.disk.k.winDumps")
        case "win-old": L("srv.disk.k.winOld")
        default: kind
        }
    }

    private func clean(_ item: DiskCleanItem) async {
        busy = item.kind
        defer { busy = nil }
        do {
            let r = try await model.diskClean(serverID: card.id, kind: item.kind)
            toaster.show(L("srv.disk.freed", Fmt.bytes(r.freed)))
            await load()
        } catch {
            toaster.show(failText(error))
        }
    }

    private func load() async {
        do {
            state = try await model.disk(serverID: card.id)
            failure = nil
        } catch let e as LinagerError {
            if state == nil { failure = e }
        } catch {
            if state == nil { failure = .unreachable(error.localizedDescription) }
        }
    }
}
