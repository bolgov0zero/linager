import LinagerKit
import SwiftUI

// The pages of a server that read a stream of text: the journal, and the jobs of the updates (Linux and Windows).

// MARK: the journal

/// The text of a stream in a scrolling box; it follows the end until the person scrolls up.
struct LogBox: View {
    let log: LogModel
    @Binding var follow: Bool

    var body: some View {
        ScrollViewReader { proxy in
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 0) {
                    ForEach(log.rows) { row in
                        Text(row.text.isEmpty ? " " : row.text)
                            .font(.ubMono(12, relativeTo: .caption))
                            .foregroundStyle(Theme.fg2)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .textSelection(.enabled)
                    }
                    Color.clear.frame(height: 1).id("end")
                }
                .padding(.horizontal, 14).padding(.vertical, 10)
            }
            .scrollIndicators(.hidden)
            .onScrollPhaseChange { _, new in if new == .interacting { follow = false } }
            .onChange(of: log.lines.count) { if follow { proxy.scrollTo("end", anchor: .bottom) } }
            .onChange(of: follow) { _, on in if on { proxy.scrollTo("end", anchor: .bottom) } }
            .defaultScrollAnchor(.bottom)
        }
    }
}

struct LogsSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @State private var log = LogModel()
    @State private var field = ""
    @State private var unit = ""
    @AppStorage("srv.log.priority") private var priority = 6
    @State private var kernel = false
    @State private var follow = true

    private struct Key: Equatable { let unit: String; let priority: Int; let kernel: Bool }
    private static let levels: [(Int, LocalizedStringKey)] = [(7, "srv.log.p7"), (6, "srv.log.p6"), (4, "srv.log.p4"), (3, "srv.log.p3")]

    var body: some View {
        VStack(spacing: 10) {
            HStack(spacing: 10) {
                Icon("search", 18).foregroundStyle(Theme.mute)
                TextField("", text: $field, prompt: Text("srv.log.unit").foregroundStyle(Theme.mute))
                    .font(.ub(16)).foregroundStyle(Theme.fg).tint(Theme.accent)
                    .textInputAutocapitalization(.never).autocorrectionDisabled().submitLabel(.search)
                    .onSubmit { unit = field.trimmingCharacters(in: .whitespaces) }
                if !field.isEmpty {
                    Button { field = ""; unit = "" } label: { Icon("x", 16).foregroundStyle(Theme.mute) }.buttonStyle(.plain).accessibilityLabel(Text("common.clear"))
                }
            }
            .padding(.horizontal, 14).frame(height: 44)
            .background(Capsule(style: .continuous).fill(Theme.chip))
            .padding(.horizontal, 20)
            HStack(spacing: 8) {
                ToolChips(options: Self.levels, selection: $priority)
            }
            HStack(spacing: 8) {
                toggle("cpu", "srv.log.kernel", on: kernel) { kernel.toggle() }
                toggle("down", "srv.log.follow", on: follow) { follow = true }
                Spacer(minLength: 0)
                Text(statusText).font(.ub(12.5)).foregroundStyle(Theme.mute)
            }
            .padding(.horizontal, 20)
            LogBox(log: log, follow: $follow)
                .background(RoundedRectangle(cornerRadius: 20, style: .continuous).fill(Theme.term))
                .clipShape(RoundedRectangle(cornerRadius: 20, style: .continuous))
                .overlay { overlay }
                .padding(.horizontal, 12)
                .padding(.bottom, 12)
        }
        .padding(.top, 8)
        .task(id: Key(unit: unit, priority: priority, kernel: kernel)) { await stream() }
    }

    private func toggle(_ icon: String, _ title: LocalizedStringKey, on: Bool, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack(spacing: 6) {
                Icon(icon, 16)
                Text(title).font(.ub(13.5))
            }
            .foregroundStyle(on ? Theme.accentT : Theme.chipFg)
            .padding(.horizontal, 12).padding(.vertical, 7)
            .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
    }

    @ViewBuilder private var overlay: some View {
        switch log.phase {
        case .failed(let e): EmptyNote(icon: "alert", title: "srv.files.failed", text: nil).overlay(alignment: .bottom) { Text(e.text()).font(.ub(13)).foregroundStyle(Theme.mute).padding().offset(y: 70) }
        case .connecting: ProgressView().tint(Theme.mute)
        default: EmptyView()
        }
    }

    private var statusText: String {
        switch log.phase {
        case .connecting: L("srv.log.connecting")
        case .open: "journalctl"
        case .closed: L("srv.log.closed")
        case .failed: ""
        }
    }

    private func stream() async {
        log.reset()
        follow = true
        do {
            let connection = try await model.openStream(serverID: card.id, stream: .logs(unit: unit, priority: priority, kernel: kernel, lines: 200))
            await withTaskCancellationHandler {
                log.opened()
                var decoder = Utf8Stream()
                for await event in connection.events {
                    switch event {
                    case .output(let data): log.feed(decoder.append(data))
                    case .closed(let reason, _): log.finished(reason)
                    }
                }
                if log.phase == .open { log.finished() }
            } onCancel: {
                connection.close()
            }
        } catch let e as LinagerError {
            log.failed(e)
        } catch {
            log.failed(.unreachable(error.localizedDescription))
        }
    }
}

// MARK: shared pieces of the updates

/// The line over the packages of a job: what it is doing now and how far it is, then how it ended.
struct UpdateRunHeader: View {
    let run: UpdateRun
    let dismiss: () -> Void

    var body: some View {
        Group {
            switch run.phase {
            case .running:
                VStack(alignment: .leading, spacing: 8) {
                    HStack(spacing: 10) {
                        ProgressView().tint(Theme.mute).controlSize(.small)
                        Text(stageText).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
                        Spacer()
                        if run.run.total > 0 { Text(L("srv.upd.count", run.run.doneCount, run.run.total)).font(.ub(14)).monospacedDigit().foregroundStyle(Theme.mute) }
                    }
                    if let o = run.run.overall { MeterBar(value: o * 100, height: 4).tint(Theme.accent) }
                }
            case .finished:
                HStack(spacing: 10) {
                    Icon("check", 20).foregroundStyle(Theme.okT)
                    Text(run.run.total > 0 ? L("srv.upd.updated", run.run.doneCount) : L("srv.upd.checkedNow")).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
                    Spacer()
                    dismissButton
                }
            case .failed(let message):
                VStack(alignment: .leading, spacing: 8) {
                    HStack(spacing: 10) {
                        Icon("x", 20).foregroundStyle(Theme.critT)
                        Text(run.run.doneCount > 0 ? L("srv.upd.partly", run.run.doneCount, run.run.total) : L("srv.upd.failed")).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
                        Spacer()
                        dismissButton
                    }
                    Text(message).font(.ub(12.5)).foregroundStyle(Theme.mute).textSelection(.enabled)
                }
            }
        }
        .padding(14)
        .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.chip))
        .padding(.horizontal, 20)
    }

    private var dismissButton: some View {
        Button(action: dismiss) {
            Icon("check", 18).foregroundStyle(Theme.accentT).frame(width: 48, height: 34).background(Capsule(style: .continuous).fill(Theme.accentSoft))
        }
        .buttonStyle(.plain)
        .accessibilityLabel(Text("srv.upd.dismiss"))
    }

    private var stageText: String {
        let r = run.run
        switch r.stage {
        case "download": return r.pct >= 0 ? L("srv.upd.stage.download", r.pct) : L("srv.upd.stage.downloadNoPct")
        case "install": return r.pct >= 0 ? L("srv.upd.stage.install", r.pct) : L("srv.upd.stage.installNoPct")
        default: return run.title
        }
    }
}

/// The mark at the right of a package of a job: waiting, working, done, failed.
struct StateMark: View {
    let state: PackageState

    var body: some View {
        Group {
            switch state {
            case .queued: Icon("clock", 20).foregroundStyle(Theme.mute)
            case .running: ProgressView().tint(Theme.mute)
            case .done: Icon("check", 20).foregroundStyle(Theme.okT)
            case .error: Icon("x", 20).foregroundStyle(Theme.critT)
            case .skipped: Icon("minus", 20).foregroundStyle(Theme.mute)
            }
        }
        .frame(width: 28, height: 28)
        .transition(.scale.combined(with: .opacity))
        .accessibilityLabel(Text(stateText(state)))
    }
}

func stateText(_ s: PackageState) -> String {
    switch s {
    case .queued: L("srv.upd.state.queued")
    case .running: L("srv.upd.state.running")
    case .done: L("srv.upd.state.done")
    case .error: L("srv.upd.state.error")
    case .skipped: L("srv.upd.state.skipped")
    }
}

/// A small button of the head of an updates page.
/// A button of the head of a page of updates: small, three in a row that share the width (no scroll).
private struct HeadButton: View {
    let icon: String
    let title: LocalizedStringKey
    var enabled = true
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 5) {
                Icon(icon, 16)
                Text(title).font(.ub(12.5, .medium)).lineLimit(1).minimumScaleFactor(0.75)
            }
            .foregroundStyle(Theme.accentT)
            .frame(maxWidth: .infinity).frame(height: 34)
            .background(Capsule(style: .continuous).fill(Theme.accentSoft))
            .contentShape(Capsule())
        }
        .buttonStyle(SoftPress(radius: 17))
        .disabled(!enabled)
        .opacity(enabled ? 1 : 0.4)
    }
}

// MARK: updates (apt)

struct UpdatesSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var list: AptList?
    @State private var failure: LinagerError?
    @State private var current: UpdateRun?
    @State private var task: Task<Void, Never>?

    struct Job {
        let title: String
        let stream: ServerStream
        /// Changes the system: asked about first.
        let confirm: Bool
    }

    private var busy: Bool { (current?.running ?? false) || (list?.busy ?? false) }

    var body: some View {
        SectionScroll(ready: list != nil, failure: failure, retry: load) {
            if let list {
                header(list)
                if let run = current, !run.run.order.isEmpty {
                    PageBlock(verbatim: L("srv.upd.thisRun", run.run.total)) {
                        ForEach(run.run.order, id: \.self) { name in jobRow(name, run: run.run, from: list) }
                    }
                }
                let rest = list.packages.filter { p in !(current?.run.order.contains(p.name) ?? false) }
                if rest.isEmpty && (current?.run.order.isEmpty ?? true) {
                    HStack(spacing: 10) {
                        Icon("check", 20).foregroundStyle(Theme.okT)
                        Text("srv.upd.uptodate").font(.ub(15)).foregroundStyle(Theme.fg)
                    }
                    .padding(.horizontal, 20).padding(.top, 20)
                } else if !rest.isEmpty {
                    Caption(verbatim: L("srv.upd.packages", rest.filter { !$0.ignored }.count)).padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 4)
                    ForEach(rest) { p in
                        SwipeRow(id: p.name, swipes: card.online && !busy, multi: true) {
                            ManageRecord(lead: { EmptyView() }, title: p.name, sub: "\(p.current) → \(p.candidate)") {
                                HStack(spacing: 6) {
                                    if p.security { TextBadge(text: L("srv.upd.securityBadge"), tone: .warn) }
                                    if p.reboot { Icon("power", 16).foregroundStyle(Theme.mute) }
                                    if p.ignored { Text("srv.upd.ignored").font(.ub(12.5)).foregroundStyle(Theme.mute) }
                                }
                            }
                            .opacity(p.ignored ? 0.55 : 1)
                        }
                    }
                }
            }
        }
        .refreshing(every: 10) { await load() }
        .onDisappear { task?.cancel() } // the job goes on at the agent; the page picks it up again when it is opened
        .overlay(alignment: .bottom) { if selection.on { panel() } }
    }

    // MARK: pieces

    @ViewBuilder private func header(_ list: AptList) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            if let run = current {
                UpdateRunHeader(run: run) { current = nil }.padding(.horizontal, -20)
            } else {
                HStack {
                    Text(list.lastCheck > 0 ? L("srv.upd.checked", Fmt.shortDate(Date(timeIntervalSince1970: TimeInterval(list.lastCheck)))) : L("srv.upd.neverChecked"))
                        .font(.ub(14)).foregroundStyle(Theme.mute)
                    Spacer()
                    if list.busy { ProgressView().tint(Theme.mute).controlSize(.small) }
                }
            }
            if list.securityCount > 0 && current == nil {
                HStack(spacing: 8) { Icon("shield", 18); Text(L("srv.upd.security", list.securityCount)).font(.ub(14)) }.foregroundStyle(Theme.warnT)
            }
            if list.rebootRequired {
                HStack(spacing: 8) { Icon("power", 18); Text("srv.upd.rebootNeeded").font(.ub(14)) }.foregroundStyle(Theme.warnT)
            }
            HStack(spacing: 6) {
                HeadButton(icon: "rotate", title: "srv.upd.check.s", enabled: card.online && !busy) { start(Job(title: L("srv.upd.checking"), stream: .apt(.update), confirm: false)) }
                HeadButton(icon: "update", title: "srv.upd.installAll.s", enabled: card.online && !busy && !list.counted.isEmpty) { start(Job(title: L("srv.upd.installing"), stream: .apt(.upgrade), confirm: true)) }
                HeadButton(icon: "shield", title: "srv.upd.installSecurity.s", enabled: card.online && !busy && list.securityCount > 0) { start(Job(title: L("srv.upd.installing"), stream: .apt(.security), confirm: true)) }
            }
        }
        .padding(.horizontal, 20).padding(.top, 12)
    }

    /// A package of the job: its versions and its own state, as the App Store shows an app that is being updated.
    private func jobRow(_ name: String, run: AptRun, from list: AptList) -> some View {
        let p = list.packages.first { $0.name == name } ?? run.info[name] ?? AptPackage(name: name)
        let state = run.state(name)
        return HStack(spacing: 12) {
            VStack(alignment: .leading, spacing: 2) {
                HStack(spacing: 6) {
                    Text(p.name).font(.ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                    if p.security { Icon("shield", 14).foregroundStyle(Theme.warnT) }
                }
                if state == .error, let m = run.messages[name] {
                    Text(m).font(.ub(12.5)).foregroundStyle(Theme.critT).lineLimit(2)
                } else if !p.candidate.isEmpty {
                    Text("\(p.current) → \(p.candidate)").font(.ubMono(12.5)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle)
                } else {
                    Text(stateText(state)).font(.ub(12.5)).foregroundStyle(Theme.mute)
                }
            }
            Spacer(minLength: 0)
            StateMark(state: state)
        }
        .padding(.horizontal, 20).padding(.vertical, 8)
        .animation(.default, value: state)
    }

    private func panel() -> some View {
        let all = list?.packages ?? []
        let install = PanelAction(icon: "update", title: L("srv.upd.install")) { ids in
            let names = all.filter { ids.contains($0.name) }.map(\.name)
            guard !names.isEmpty else { return }
            selection.end()
            start(Job(title: L("srv.upd.installOne", names.count == 1 ? names[0] : "\(names.count)"), stream: .apt(.packages(names)), confirm: true))
        }
        let copy = PanelAction(icon: "copy", title: L("ctx.copyName")) { ids in
            UIPasteboard.general.string = all.filter { ids.contains($0.name) }.map(\.name).joined(separator: "\n")
            selection.end()
            toaster.show(L("common.copied"))
        }
        return ActionPanel(main: [install], more: [copy])
    }

    // MARK: running

    private func start(_ j: Job) {
        guard !busy else { return }
        if j.confirm {
            pop.ask(j.title, message: L("srv.upd.confirmText"), button: L("srv.upd.install")) { run(j) }
        } else {
            run(j)
        }
    }

    /// Opens the stream of the job and reads it; the packages of the page change as the events come.
    private func run(_ j: Job) {
        let r = UpdateRun(title: j.title)
        current = r
        task?.cancel()
        task = Task {
            do {
                let connection = try await model.openStream(serverID: card.id, stream: j.stream)
                await withTaskCancellationHandler { await r.consume(connection) } onCancel: { connection.close() }
            } catch let e as LinagerError {
                r.fail(e)
            } catch {
                r.fail(.unreachable(error.localizedDescription))
            }
            if !Task.isCancelled { await load() }
            // a check that found nothing to tell goes away by itself; an installation stays until the person says "Done"
            if r.phase == .finished && r.run.total == 0 && !Task.isCancelled {
                try? await Task.sleep(for: .seconds(2))
                if current === r { current = nil }
            }
        }
    }

    private func load() async {
        do {
            let fresh = try await model.apt(serverID: card.id)
            list = fresh
            failure = nil
            // a job of the agent that was started before this page was opened (or by the desktop application): the stream of "check" does not
            // start anything when no job runs, and attaches to the running one with its events from the start
            if fresh.busy && current == nil && task == nil { run(Job(title: L("srv.upd.working"), stream: .apt(.update), confirm: false)) }
        } catch let e as LinagerError {
            if list == nil { failure = e }
        } catch {
            if list == nil { failure = .unreachable(error.localizedDescription) }
        }
    }
}

// MARK: Windows Update

struct WinUpdatesSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var list: WinUpdateList?
    @State private var failure: LinagerError?
    @State private var searching = false
    @State private var current: UpdateRun?
    @State private var task: Task<Void, Never>?

    private var busy: Bool { searching || (current?.running ?? false) }

    var body: some View {
        SectionScroll(ready: list != nil, failure: failure, retry: search) {
            if let list {
                header(list)
                if let run = current, !run.run.order.isEmpty {
                    PageBlock(verbatim: L("srv.upd.thisRun", run.run.total)) {
                        ForEach(run.run.order, id: \.self) { title in jobRow(title, run: run.run, from: list) }
                    }
                }
                let rest = list.updates.filter { u in !(current?.run.order.contains(u.title) ?? false) }
                if rest.isEmpty && (current?.run.order.isEmpty ?? true) {
                    HStack(spacing: 10) {
                        Icon("check", 20).foregroundStyle(Theme.okT)
                        Text("srv.upd.uptodate").font(.ub(15)).foregroundStyle(Theme.fg)
                    }
                    .padding(.horizontal, 20).padding(.top, 20)
                } else if !rest.isEmpty {
                    Caption(verbatim: L("srv.upd.packages", rest.count)).padding(.horizontal, 20).padding(.top, 14).padding(.bottom, 4)
                    ForEach(rest) { u in
                        SwipeRow(id: u.id, swipes: card.online && !busy, multi: true) {
                            ManageRecord(lead: { EmptyView() }, title: u.title,
                                         sub: [u.kb, sizeText(u.size), u.downloaded ? L("srv.win.downloaded") : ""].filter { !$0.isEmpty && $0 != "—" }.joined(separator: " · ")) {
                                HStack(spacing: 6) {
                                    if u.security { TextBadge(text: L("srv.upd.securityBadge"), tone: .warn) }
                                    if u.needReboot { Icon("power", 16).foregroundStyle(Theme.mute) }
                                }
                            }
                        }
                    }
                }
            } else if searching {
                HStack(spacing: 12) { ProgressView().tint(Theme.mute); Text("srv.win.searching").font(.ub(14)).foregroundStyle(Theme.mute) }.padding(20)
            }
        }
        .task { if list == nil { await search() } }
        .onDisappear { task?.cancel() }
        .overlay(alignment: .bottom) { if selection.on { panel() } }
    }

    @ViewBuilder private func header(_ list: WinUpdateList) -> some View {
        VStack(alignment: .leading, spacing: 12) {
            if let run = current {
                UpdateRunHeader(run: run) { current = nil }.padding(.horizontal, -20)
            } else {
                HStack {
                    Text(searching ? L("srv.win.searching") : L("srv.win.found", list.updates.count, list.securityCount)).font(.ub(14)).foregroundStyle(Theme.mute)
                    Spacer()
                    if searching { ProgressView().tint(Theme.mute).controlSize(.small) }
                }
            }
            if list.rebootPending {
                HStack(spacing: 8) { Icon("power", 18); Text("srv.upd.rebootNeeded").font(.ub(14)) }.foregroundStyle(Theme.warnT)
            }
            HStack(spacing: 6) {
                HeadButton(icon: "rotate", title: "srv.upd.check.s", enabled: card.online && !busy) { Task { await search() } }
                HeadButton(icon: "update", title: "srv.upd.installAll.s", enabled: card.online && !busy && !list.updates.isEmpty) { ask(L("srv.upd.installAll"), list.updates.map(\.id)) }
                HeadButton(icon: "shield", title: "srv.upd.installSecurity.s", enabled: card.online && !busy && list.securityCount > 0) { ask(L("srv.upd.installSecurity"), list.updates.filter(\.security).map(\.id)) }
            }
        }
        .padding(.horizontal, 20).padding(.top, 12)
    }

    private func jobRow(_ title: String, run: AptRun, from list: WinUpdateList) -> some View {
        let state = run.state(title)
        let u = list.updates.first { $0.title == title }
        return HStack(spacing: 12) {
            VStack(alignment: .leading, spacing: 2) {
                HStack(spacing: 6) {
                    Text(title).font(.ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(2)
                    if u?.security == true { Icon("shield", 14).foregroundStyle(Theme.warnT) }
                }
                if state == .error, let m = run.messages[title] {
                    Text(L("srv.win.result", m)).font(.ub(12.5)).foregroundStyle(Theme.critT).lineLimit(2)
                } else {
                    Text(state == .queued || state == .running ? stateText(state) : (u?.kb.isEmpty == false ? u?.kb ?? "" : stateText(state))).font(.ub(12.5)).foregroundStyle(Theme.mute)
                }
            }
            Spacer(minLength: 0)
            StateMark(state: state)
        }
        .padding(.horizontal, 20).padding(.vertical, 8)
        .animation(.default, value: state)
    }

    private func panel() -> some View {
        let all = list?.updates ?? []
        let install = PanelAction(icon: "update", title: L("srv.upd.install")) { ids in
            let items = all.filter { ids.contains($0.id) }
            guard !items.isEmpty else { return }
            selection.end()
            ask(L("srv.upd.installOne", items.count == 1 ? (items[0].kb.isEmpty ? items[0].title : items[0].kb) : "\(items.count)"), items.map(\.id))
        }
        let copy = PanelAction(icon: "copy", title: L("ctx.copyName")) { ids in
            UIPasteboard.general.string = all.filter { ids.contains($0.id) }.map(\.title).joined(separator: "\n")
            selection.end()
            toaster.show(L("common.copied"))
        }
        return ActionPanel(main: [install], more: [copy])
    }

    private func ask(_ title: String, _ ids: [String]) {
        guard !busy, !ids.isEmpty else { return }
        pop.ask(title, message: L("srv.win.confirmText", ids.count), button: L("srv.upd.install")) { install(ids) }
    }

    /// Opens the stream of the installation; the updates change their marks as the lines of the log come.
    private func install(_ ids: [String]) {
        let r = UpdateRun(title: L("srv.upd.installing"), windows: true)
        current = r
        task?.cancel()
        task = Task {
            do {
                // all of them is the empty list: the agent takes everything it found
                let all = ids.count == (list?.updates.count ?? -1)
                let connection = try await model.openStream(serverID: card.id, stream: .winUpdate(ids: all ? [] : ids))
                await withTaskCancellationHandler { await r.consume(connection) } onCancel: { connection.close() }
            } catch let e as LinagerError {
                r.fail(e)
            } catch {
                r.fail(.unreachable(error.localizedDescription))
            }
            if !Task.isCancelled { await search() }
        }
    }

    private func search() async {
        guard !searching else { return }
        searching = true
        defer { searching = false }
        do {
            list = try await model.winUpdates(serverID: card.id)
            failure = nil
        } catch let e as LinagerError {
            if list == nil { failure = e } else { toaster.show(e.text()) }
        } catch {
            if list == nil { failure = .unreachable(error.localizedDescription) } else { toaster.show(error.localizedDescription) }
        }
    }
}
