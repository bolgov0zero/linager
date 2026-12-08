import LinagerKit
import SwiftUI

/// The page of the updates of the server and of the agents (Settings → Updates). Administrators only.
struct UpdatesPage: View {
    @Bindable var updates: UpdatesModel
    @Environment(AppModel.self) private var model
    @Environment(Toaster.self) private var toaster
    @Environment(Selection.self) private var selection

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let info = updates.info {
                UpdateServerCard(updates: updates, info: info)
                if let error = updates.error {
                    FormNote(text: error).padding(.horizontal, 20).padding(.top, 12)
                }
                tabs(info)
                switch updates.tab {
                case .agents: UpdateAgentsList(updates: updates, info: info)
                case .cache: UpdateCacheList(updates: updates, info: info)
                case .history: UpdateHistoryList(updates: updates, info: info)
                }
            } else if updates.loading {
                ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 80)
            } else {
                EmptyNote(icon: "alert", title: "upd.error.title", text: updates.error.map { LocalizedStringKey($0) } ?? "upd.error.text",
                          action: ("common.retry", { Task { await updates.load() } }))
                    .frame(maxWidth: .infinity).padding(.top, 60)
            }
        }
        .task {
            updates.attach(model)
            await updates.load()
        }
        .onDisappear {
            selection.end()
            updates.stopAsking()
        }
        .sheet(item: $updates.sheet) { sheet in
            UpdatesSheetHost(updates: updates, sheet: sheet)
                .presentationDetents(sheet == .serverRun ? [.large] : [.medium, .large])
                .presentationDragIndicator(.visible)
                .presentationCornerRadius(32)
                .interactiveDismissDisabled(sheet == .serverRun && updates.run.isRunning)
        }
    }

    private func tabs(_ info: UpdatesInfo) -> some View {
        HStack(spacing: 6) {
            ForEach(UpdatesTab.allCases, id: \.self) { t in
                let on = updates.tab == t
                let n = t == .agents ? info.agents.count : t == .cache ? info.cache.count : info.history.count
                Button { withAnimation(Theme.quick) { updates.tab = t; selection.end() } } label: {
                    HStack(spacing: 5) {
                        Text(t.title)
                        Text("\(n)").opacity(0.7).monospacedDigit()
                    }
                    .font(.ub(13.5)).foregroundStyle(on ? Theme.accentT : Theme.chipFg).lineLimit(1)
                    .padding(.horizontal, 12).padding(.vertical, 7)
                    .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
                }
                .buttonStyle(.plain)
                .accessibilityAddTraits(on ? .isSelected : [])
            }
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 20).padding(.top, 16)
    }
}

// MARK: the card of the server

struct UpdateServerCard: View {
    let updates: UpdatesModel
    let info: UpdatesInfo
    @Environment(Toaster.self) private var toaster

    private var run: ServerUpdateRun { info.server.run }

    var body: some View {
        let s = info.server
        VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 12) {
                Icon("server", 22).foregroundStyle(Theme.accentT)
                    .frame(width: 42, height: 42)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.accentSoft))
                VStack(alignment: .leading, spacing: 1) {
                    Text("upd.server").font(.ub(16.5, .bold)).foregroundStyle(Theme.fg)
                    Text(s.current.versionLabel + " · " + L(info.channel == "beta" ? "upd.channel.beta" : "upd.channel.stable")).font(.ubMono(12.5)).foregroundStyle(Theme.mute)
                }
                Spacer(minLength: 8)
                state
            }
            VStack(alignment: .leading, spacing: 6) {
                line("clock", s.checkedAt > 0 ? L("upd.checked", Fmt.ago(Date(timeIntervalSince1970: Double(s.checkedAt))) + " " + L("upd.ago")) : L("upd.neverChecked"))
                line("shield", L("upd.signature"))
                line("layers", s.migrations.pending > 0 ? L("upd.migrations.pending", s.migrations.pending) : L("upd.migrations.ok"))
            }
            .padding(.top, 14)
            if !s.checkError.isEmpty { FormNote(text: s.checkError, tone: .warn).padding(.top, 10) }
            outcome.padding(.top, 12)
            HStack(spacing: 8) {
                if s.hasNewer && !run.isRunning {
                    ActionCapsule(title: L("upd.update.to", (s.available ?? "").versionLabel), icon: "update", primary: true, enabled: s.canUpdate && !updates.working) {
                        updates.sheet = .confirmServer
                    }
                } else {
                    ActionCapsule(title: updates.checking ? L("upd.checking") : L("upd.check"), icon: "rotate", primary: false, busy: updates.checking, enabled: !run.isRunning) {
                        Task {
                            await updates.check()
                            toaster.show(updates.info?.server.hasNewer == true ? L("upd.found", (updates.info?.server.available ?? "").versionLabel) : L("upd.latest"))
                        }
                    }
                }
                if s.hasNewer && !run.isRunning {
                    IconCapsule(icon: "rotate", label: "upd.check", busy: updates.checking) {
                        Task { await updates.check() }
                    }
                }
                IconCapsule(icon: "file", label: "upd.notes") { updates.sheet = .notes }
            }
            .padding(.top, 14)
            if run.isRunning {
                Button { updates.sheet = .serverRun } label: {
                    HStack(spacing: 8) {
                        ProgressView().controlSize(.small).tint(Theme.accentT)
                        Text("upd.run.open").font(.ub(14, .medium)).foregroundStyle(Theme.accentT)
                        Spacer()
                        Icon("right", 14).foregroundStyle(Theme.accentT)
                    }
                    .padding(.horizontal, 14).frame(height: 42)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.accentSoft))
                }
                .buttonStyle(.plain)
                .padding(.top, 10)
            }
        }
        .padding(16)
        .background(RoundedRectangle(cornerRadius: 24, style: .continuous).fill(Theme.fg.opacity(0.04)))
        .overlay(RoundedRectangle(cornerRadius: 24, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .padding(.horizontal, 16).padding(.top, 8)
    }

    @ViewBuilder private var state: some View {
        if run.isRunning { TextBadge(text: L("upd.state.running"), tone: .info) }
        else if info.server.hasNewer { TextBadge(text: "↑ " + (info.server.available ?? "").versionLabel, tone: .info) }
        else { TextBadge(text: L("upd.state.current"), tone: .ok) }
    }

    private func line(_ icon: String, _ text: String) -> some View {
        HStack(spacing: 8) {
            Icon(icon, 15).foregroundStyle(Theme.mute)
            Text(text).font(.ub(13)).foregroundStyle(Theme.fg2).lineLimit(2)
        }
    }

    /// How the last run ended, for an hour after.
    @ViewBuilder private var outcome: some View {
        if let r = updates.recentOutcome {
            switch r.state {
            case "done": UpdateNote(tone: .ok, icon: "check", text: L("upd.outcome.done", r.to.versionLabel))
            case "rolled_back": UpdateNote(tone: .bad, icon: "alert", text: L("upd.outcome.rolledBack", r.to.versionLabel, r.from.versionLabel))
            default: UpdateNote(tone: .bad, icon: "alert", text: L("upd.outcome.failed", r.to.versionLabel) + (r.error.isEmpty ? "" : " " + r.error))
            }
        }
    }
}

/// A band of a word with an icon on a colour: a good end, a bad one, a hint.
struct UpdateNote: View {
    let tone: TextBadge.Tone
    let icon: String
    let text: String

    var body: some View {
        let (fg, bg): (Color, Color) = {
            switch tone {
            case .ok: (Theme.okT, Theme.okS)
            case .warn: (Theme.warnT, Theme.warnS)
            case .bad: (Theme.critT, Theme.critS)
            case .info: (Theme.accentT, Theme.accentSoft)
            case .mute: (Theme.fg2, Theme.chip)
            }
        }()
        HStack(alignment: .top, spacing: 10) {
            Icon(icon, 18).padding(.top, 1)
            Text(text).font(.ub(13.5)).fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
        }
        .foregroundStyle(fg)
        .padding(.horizontal, 13).padding(.vertical, 11)
        .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(bg))
    }
}

/// A button of the card: a capsule with an icon and a word.
struct ActionCapsule: View {
    let title: String
    let icon: String
    var primary = false
    var busy = false
    var enabled = true
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 8) {
                if busy { ProgressView().controlSize(.small).tint(primary ? Theme.onAccent : Theme.fg) } else { Icon(icon, 20) }
                Text(title).font(.ub(15.5, .medium)).lineLimit(1)
            }
            .foregroundStyle(primary ? Theme.onAccent : Theme.fg)
            .frame(maxWidth: .infinity).frame(height: 46)
            .background(Capsule(style: .continuous).fill(primary ? Theme.accent : Theme.chip))
            .opacity(enabled ? 1 : 0.45)
        }
        .buttonStyle(.plain)
        .disabled(!enabled || busy)
    }
}

/// A round button of the card with an icon only.
struct IconCapsule: View {
    let icon: String
    let label: LocalizedStringKey
    var busy = false
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            Group { if busy { ProgressView().controlSize(.small).tint(Theme.fg2) } else { Icon(icon, 20) } }
                .foregroundStyle(Theme.fg2)
                .frame(width: 46, height: 46)
                .background(Circle().fill(Theme.chip))
        }
        .buttonStyle(.plain)
        .disabled(busy)
        .accessibilityLabel(Text(label))
    }
}

// MARK: the agents

struct UpdateAgentsList: View {
    let updates: UpdatesModel
    let info: UpdatesInfo
    @Environment(Selection.self) private var selection

    var body: some View {
        let c = updates.counts
        VStack(alignment: .leading, spacing: 0) {
            if info.rolloutRunning || !info.agentsBusy.isEmpty { runBar }
            else if !info.agentsToUpdate.isEmpty && !info.server.hasNewer {
                UpdateNote(tone: .info, icon: "info", text: L("upd.behind", info.agentsTarget.versionLabel, info.agentsToUpdate.count))
                    .padding(.horizontal, 16).padding(.top, 12)
            }
            HStack {
                Caption("upd.agents")
                Spacer()
                Button { updates.sheet = .rollout(info.agentsToUpdate.map(\.id)) } label: {
                    Text(L("upd.updateAll", info.agentsToUpdate.count)).font(.ub(13, .medium)).foregroundStyle(info.agentsToUpdate.isEmpty || info.rolloutRunning ? Theme.mute : Theme.accentT)
                }
                .buttonStyle(.plain)
                .disabled(info.agentsToUpdate.isEmpty || info.rolloutRunning)
            }
            .padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 4)
            HStack(spacing: 6) {
                chip(.all, "upd.filter.all", c.all)
                chip(.need, "upd.filter.need", c.need)
                chip(.problems, "upd.filter.problems", c.problems)
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 20).padding(.bottom, 8)
            if updates.agents.isEmpty {
                Text("upd.agents.empty").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 40)
            }
            ForEach(updates.agents) { a in
                SwipeRow(id: a.id, swipes: a.canUpdate, multi: true) { UpdateAgentRow(agent: a, target: info.agentsTarget) { updates.sheet = .agent(a.id) } }
            }
            optionsBlock
        }
        .padding(.bottom, selection.on ? 110 : 0)
    }

    private func chip(_ f: UpdateFilter, _ title: LocalizedStringKey, _ n: Int) -> some View {
        let on = updates.filter == f
        return Button { withAnimation(Theme.quick) { updates.filter = f } } label: {
            HStack(spacing: 5) { Text(title); Text("\(n)").opacity(0.7).monospacedDigit() }
                .font(.ub(13.5)).foregroundStyle(on ? Theme.accentT : Theme.chipFg).lineLimit(1)
                .padding(.horizontal, 12).padding(.vertical, 7)
                .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
    }

    /// The rollout that is going on: how many of the agents it had are done.
    private var runBar: some View {
        let busy = info.agentsBusy.count
        // the bar fills as the agents of the rollout come to the version of the server
        let done = info.agents.filter { $0.status == "current" && $0.version == info.agentsTarget }.count
        let all = done + busy
        return VStack(alignment: .leading, spacing: 8) {
            HStack(spacing: 10) {
                ProgressView().controlSize(.small).tint(Theme.accentT)
                Text(L("upd.rollout.running", busy)).font(.ub(14, .medium)).foregroundStyle(Theme.accentT)
                Spacer()
                if all > 0 { Text("\(done)/\(all)").font(.ub(13, .medium)).foregroundStyle(Theme.accentT).monospacedDigit() }
            }
            if all > 0 {
                ProgressView(value: Double(done), total: Double(all)).tint(Theme.accent)
                    .animation(Theme.quick, value: done)
            }
        }
        .padding(.horizontal, 14).padding(.vertical, 13)
        .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.accentSoft))
        .padding(.horizontal, 16).padding(.top, 12)
    }

    /// The channel and the order of the rollout.
    private var optionsBlock: some View {
        VStack(alignment: .leading, spacing: 0) {
            Caption("upd.params").padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 6)
            HStack(spacing: 10) {
                Text("upd.channel").font(.ub(15.5)).foregroundStyle(Theme.fg).lineLimit(1)
                Spacer(minLength: 8)
                HStack(spacing: 6) {
                    ForEach(["stable", "beta"], id: \.self) { ch in
                        let on = info.channel == ch
                        Button { Task { await updates.setChannel(ch) } } label: {
                            Text(L(ch == "beta" ? "upd.channel.beta.cap" : "upd.channel.stable.cap")).font(.ub(13.5)).foregroundStyle(on ? Theme.accentT : Theme.chipFg).lineLimit(1)
                                .padding(.horizontal, 12).padding(.vertical, 7)
                                .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
            .padding(.horizontal, 20).padding(.vertical, 9)
            Text("upd.channel.hint").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.bottom, 4)
        }
    }
}

struct UpdateAgentRow: View {
    let agent: UpdateAgent
    let target: String
    let open: () -> Void

    var body: some View {
        Button(action: open) {
            HStack(spacing: 12) {
                dot
                VStack(alignment: .leading, spacing: 1) {
                    HStack(spacing: 6) {
                        Text(agent.name).font(.ub(15, .medium)).foregroundStyle(agent.online ? Theme.fg : Theme.mute).lineLimit(1)
                        UpdateOSMark(windows: agent.isWindows, mac: agent.isMac)
                    }
                    Text(subtitle).font(.ub(12.5)).foregroundStyle(agent.status == "failed" ? Theme.critT : Theme.mute).lineLimit(1)
                }
                Spacer(minLength: 8)
                trailing
            }
            .padding(.horizontal, 12).padding(.vertical, 7)
            .frame(minHeight: 50)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    private var dot: some View {
        let c: Color = !agent.online ? Theme.off : agent.status == "failed" ? Theme.crit : agent.isBusy ? Theme.warn : Theme.ok
        return Circle().fill(c).frame(width: 8, height: 8).frame(width: 14)
    }

    private var subtitle: String {
        switch agent.status {
        case "current": return L("upd.row.current", agent.version.versionLabel)
        case "available" where !agent.online: return L("upd.row.offline", agent.version.versionLabel)
        case "available" where agent.manual: return L("upd.row.manual", agent.version.versionLabel)
        case "available": return "\(agent.version.versionLabel) → \((agent.target ?? target).versionLabel)"
        case "failed": return agent.message.isEmpty ? L("upd.row.failed") : agent.message
        case "queued": return "\(agent.version.versionLabel) → \((agent.target ?? target).versionLabel)"
        case "rollback": return L("upd.row.rollback")
        case "unsupported": return L("upd.row.unsupported", agent.version.versionLabel)
        default: return agent.message.isEmpty ? UpdateText.agentStep(agent.stepID) : agent.message
        }
    }

    @ViewBuilder private var trailing: some View {
        switch agent.status {
        case "current": TextBadge(text: agent.version.versionLabel, tone: .ok)
        case "available" where !agent.online: TextBadge(text: L("upd.badge.offline"))
        case "available" where agent.manual: TextBadge(text: L("upd.badge.manual"), tone: .warn)
        case "available": TextBadge(text: "↑ " + (agent.target ?? target).versionLabel, tone: .info)
        case "failed": TextBadge(text: L("upd.badge.failed"), tone: .bad)
        case "queued":
            HStack(spacing: 6) {
                ProgressView().controlSize(.mini).tint(Theme.mute)
                TextBadge(text: L("upd.badge.queued"))
            }
        case "rollback": TextBadge(text: L("upd.badge.rollback"), tone: .warn)
        case "unsupported": TextBadge(text: L("upd.badge.unsupported"))
        default:
            if agent.progress > 0 {
                VStack(alignment: .trailing, spacing: 4) {
                    Text("\(Int((agent.progress * 100).rounded()))%").font(.ub(12.5, .medium)).foregroundStyle(Theme.accentT).monospacedDigit()
                    ProgressView(value: agent.progress).tint(Theme.accent).frame(width: 64)
                }
            } else {
                // the server tells no steps yet: a turning mark shows that it is going on
                ProgressView().controlSize(.small).tint(Theme.accentT).frame(width: 64)
            }
        }
    }
}

/// "L" or "W" as on the other lists.
struct UpdateOSMark: View {
    let windows: Bool
    var mac = false

    var body: some View {
        let c = windows ? Theme.accentT : mac ? Theme.fg : Theme.okT
        let base = windows ? Theme.accent : mac ? Theme.fg : Theme.ok
        Text(windows ? "W" : mac ? "M" : "L")
            .font(.ubMono(11, .bold, relativeTo: .caption2))
            .foregroundStyle(c)
            .frame(minWidth: 18, minHeight: 18)
            .background(RoundedRectangle(cornerRadius: 4, style: .continuous).fill(base.opacity(0.12)))
            .overlay(RoundedRectangle(cornerRadius: 4, style: .continuous).strokeBorder(base.opacity(0.4), lineWidth: 1))
            .fixedSize()
    }
}

/// The panel of the select mode of the agents (the Settings put it at the bottom of the screen).
struct UpdatesPanel: View {
    let updates: UpdatesModel
    @Environment(Selection.self) private var selection
    @Environment(Toaster.self) private var toaster

    var body: some View {
        let update = PanelAction(icon: "update", title: L("upd.panel.update")) { ids in
            let ok = ids.compactMap { updates.agent($0) }.filter(\.canUpdate).map(\.id)
            selection.end()
            if ok.isEmpty { toaster.show(L("upd.panel.none")); return }
            updates.sheet = .rollout(ok)
        }
        let details = PanelAction(icon: "info", title: L("upd.panel.details"), single: true) { ids in
            selection.end()
            if let id = ids.first { updates.sheet = .agent(id) }
        }
        let copy = PanelAction(icon: "copy", title: L("ctx.copyName")) { ids in
            UIPasteboard.general.string = ids.compactMap { updates.agent($0)?.name }.joined(separator: "\n")
            selection.end()
            toaster.show(L("common.copied"))
        }
        ActionPanel(main: [update], icons: [], more: [details, copy])
    }
}

// MARK: the cache and the history

struct UpdateCacheList: View {
    let updates: UpdatesModel
    let info: UpdatesInfo
    @Environment(PopCenter.self) private var pop

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Caption("upd.cache.title").padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 4)
            Text("upd.cache.hint").font(.ub(13)).foregroundStyle(Theme.fg2).padding(.horizontal, 20).padding(.bottom, 8)
            if info.cache.isEmpty {
                Text("upd.cache.empty").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 30)
            }
            ForEach(info.cache) { c in
                HStack(spacing: 12) {
                    Icon("download", 18).foregroundStyle(Theme.fg2).frame(width: 34, height: 34).background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(Theme.chip))
                    VStack(alignment: .leading, spacing: 1) {
                        HStack(spacing: 6) {
                            Text(c.version.versionLabel).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
                            if c.version == info.server.current { TextBadge(text: L("upd.cache.current"), tone: .ok) }
                        }
                        Text(Fmt.bytes(c.size) + (c.downloadedAt > 0 ? " · " + Date(timeIntervalSince1970: Double(c.downloadedAt)).formatted(date: .abbreviated, time: .shortened) : ""))
                            .font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1)
                    }
                    Spacer(minLength: 8)
                    TextBadge(text: L(c.verified ? "upd.cache.verified" : "upd.cache.unverified"), tone: c.verified ? .ok : .warn)
                }
                .padding(.horizontal, 20).padding(.vertical, 7).frame(minHeight: 54)
            }
            VStack(spacing: 8) {
                if let v = info.server.available, !info.cache.contains(where: { $0.version == v && $0.downloaded }) {
                    ActionCapsule(title: L("upd.cache.prefetch", v.versionLabel), icon: "download", primary: false, busy: updates.working) { Task { await updates.prefetch() } }
                }
                if info.cachePrunable > 0 {
                    ActionCapsule(title: L("upd.cache.prune", info.cachePrunable), icon: "trash", primary: false, busy: updates.working) {
                        pop.ask(L("upd.cache.prune.title"), message: L("upd.cache.prune.text"), button: L("upd.cache.prune.do")) { Task { await updates.prune() } }
                    }
                }
            }
            .padding(.horizontal, 20).padding(.top, 14)
        }
    }
}

struct UpdateHistoryList: View {
    let updates: UpdatesModel
    let info: UpdatesInfo

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            Caption("upd.history.title").padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 4)
            if info.history.isEmpty {
                Text("upd.history.empty").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 30)
            }
            ForEach(info.history) { h in
                Button { updates.sheet = .history(h.id) } label: {
                    HStack(spacing: 12) {
                        Icon(h.kind == "server" ? "server" : "sparkles", 18).foregroundStyle(Theme.fg2).frame(width: 34, height: 34).background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(Theme.chip))
                        VStack(alignment: .leading, spacing: 1) {
                            Text(UpdateText.historyTitle(h)).font(.ub(15, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                            Text(Date(timeIntervalSince1970: Double(h.ts)).formatted(date: .abbreviated, time: .shortened)).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1)
                        }
                        Spacer(minLength: 8)
                        TextBadge(text: UpdateText.historyStatus(h.status), tone: h.status == "success" ? .ok : h.status == "rolled_back" ? .bad : .warn)
                    }
                    .padding(.horizontal, 20).padding(.vertical, 7).frame(minHeight: 56)
                    .contentShape(Rectangle())
                }
                .buttonStyle(SoftPress())
            }
        }
    }
}

/// The words of the steps, the states and the history.
enum UpdateText {
    static func serverStep(_ id: String) -> String {
        switch id {
        case "verify": L("upd.step.verify")
        case "backup": L("upd.step.backup")
        case "stop": L("upd.step.stop")
        case "replace": L("upd.step.replace")
        case "migrate": L("upd.step.migrate")
        case "start": L("upd.step.start")
        default: id
        }
    }

    static func agentStep(_ id: String?) -> String {
        switch id {
        case "download": L("upd.astep.download")
        case "verify": L("upd.astep.verify")
        case "backup": L("upd.astep.backup")
        case "replace": L("upd.astep.replace")
        case "restart": L("upd.astep.restart")
        case "offline": L("upd.astep.offline")
        case "reconnect": L("upd.astep.reconnect")
        case "confirm": L("upd.astep.confirm")
        default: L("upd.astep.wait")
        }
    }

    static func historyTitle(_ h: UpdateHistoryItem) -> String {
        let from = h.from.isEmpty ? "" : h.from.versionLabel + " → "
        return (h.kind == "server" ? L("upd.history.server") : L("upd.history.agents")) + " " + from + h.to.versionLabel
    }

    static func historyStatus(_ s: String) -> String {
        switch s {
        case "success": L("upd.history.success")
        case "rolled_back": L("upd.history.rolledBack")
        default: L("upd.history.failed")
        }
    }
}
