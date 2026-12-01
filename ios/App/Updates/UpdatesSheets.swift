import LinagerKit
import SwiftUI

/// What the sheets over the page of the updates show: the notes of the release, the questions before an update, the progress of the update of
/// the server, one agent, one entry of the history.
struct UpdatesSheetHost: View {
    @Bindable var updates: UpdatesModel
    let sheet: UpdatesSheet

    var body: some View {
        switch sheet {
        case .notes: NotesSheet(updates: updates)
        case .confirmServer: ConfirmServerSheet(updates: updates)
        case .serverRun: ServerRunSheet(updates: updates)
        case .rollout(let ids): RolloutSheet(updates: updates, ids: ids)
        case .agent(let id): AgentSheet(updates: updates, id: id)
        case .history(let id): HistorySheet(updates: updates, id: id)
        }
    }
}

// MARK: the notes

private struct NotesSheet: View {
    let updates: UpdatesModel
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let s = updates.info?.server
        SheetFrame(title: L("upd.notes.title"), subtitle: (s?.notesVersion ?? s?.available).map(\.versionLabel)) {
            VStack(alignment: .leading, spacing: 10) {
                if let lines = s?.notes, !lines.isEmpty {
                    ForEach(Array(lines.enumerated()), id: \.offset) { _, line in
                        HStack(alignment: .top, spacing: 12) {
                            Circle().fill(Theme.accent).frame(width: 6, height: 6).padding(.top, 8)
                            Text(line).font(.ub(14.5)).foregroundStyle(Theme.fg).fixedSize(horizontal: false, vertical: true)
                            Spacer(minLength: 0)
                        }
                    }
                } else {
                    Text("upd.notes.empty").font(.ub(14.5)).foregroundStyle(Theme.mute)
                }
            }
            .padding(.horizontal, 20)
        } footer: {
            ShortButton(title: L("common.close")) { dismiss() }
        }
    }
}

// MARK: the update of the server

private struct ConfirmServerSheet: View {
    let updates: UpdatesModel
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let s = updates.info?.server
        SheetFrame(title: L("upd.confirm.title"), subtitle: s.map { "\($0.current.versionLabel) → \(($0.available ?? "").versionLabel)" }) {
            VStack(alignment: .leading, spacing: 14) {
                Point(icon: "disk", text: L("upd.confirm.backup"))
                Point(icon: "rotate", text: L("upd.confirm.restart"))
                Point(icon: "shield", text: L("upd.confirm.rollback"))
                Point(icon: "file", text: L("upd.confirm.audit"))
                if let n = s?.migrations.pending, n > 0 { Point(icon: "layers", text: L("upd.migrations.pending", n)) }
            }
            .padding(.horizontal, 20)
            if let e = updates.error { FormNote(text: e).padding(.horizontal, 20).padding(.top, 12) }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("upd.confirm.do"), primary: true, busy: updates.working, enabled: s?.canUpdate == true) {
                Task { _ = await updates.updateServer() }
            }
        }
    }
}

/// The steps of the update of the server as they go; the server restarts on the way and the phone waits for it to come back.
private struct ServerRunSheet: View {
    let updates: UpdatesModel
    @Environment(\.dismiss) private var dismiss

    private static let order = ["verify", "backup", "stop", "replace", "migrate", "start"]

    var body: some View {
        let run = updates.info?.server.run ?? ServerUpdateRun()
        let running = run.isRunning || (updates.reconnecting && !run.hasOutcome)
        SheetFrame(title: title(run, running), subtitle: run.to.isEmpty ? nil : "\(run.from.versionLabel) → \(run.to.versionLabel)", closable: !running) {
            VStack(alignment: .leading, spacing: 0) {
                ForEach(steps(run), id: \.id) { st in
                    HStack(spacing: 12) {
                        StepMark(state: st.state)
                        Text(UpdateText.serverStep(st.id)).font(.ub(15)).foregroundStyle(st.state == "pending" ? Theme.mute : Theme.fg)
                        Spacer(minLength: 8)
                        if st.state == "done", st.finishedMs > st.startedMs, st.startedMs > 0 {
                            Text(String(format: "%.1f s", Double(st.finishedMs - st.startedMs) / 1000)).font(.ubMono(12.5)).foregroundStyle(Theme.mute)
                        }
                    }
                    .frame(minHeight: 46)
                }
                if updates.reconnecting && running {
                    UpdateNote(tone: .info, icon: "info", text: L("upd.run.reconnecting")).padding(.top, 12)
                }
                switch run.state {
                case "done": UpdateNote(tone: .ok, icon: "check", text: L("upd.outcome.done", run.to.versionLabel)).padding(.top, 12)
                case "rolled_back": UpdateNote(tone: .bad, icon: "alert", text: L("upd.outcome.rolledBack", run.to.versionLabel, run.from.versionLabel)).padding(.top, 12)
                case "failed": UpdateNote(tone: .bad, icon: "alert", text: L("upd.outcome.failed", run.to.versionLabel) + (run.error.isEmpty ? "" : " " + run.error)).padding(.top, 12)
                default: EmptyView()
                }
            }
            .padding(.horizontal, 20)
        } footer: {
            if !running { ShortButton(title: L("common.close"), primary: true) { dismiss() } }
        }
    }

    private func title(_ run: ServerUpdateRun, _ running: Bool) -> String {
        if running { return L("upd.run.title") }
        switch run.state {
        case "done": return L("upd.run.done")
        case "failed", "rolled_back": return L("upd.run.failed")
        default: return L("upd.run.title")
        }
    }

    /// The steps the server told, or the usual six waiting while it has not told them yet.
    private func steps(_ run: ServerUpdateRun) -> [UpdateStepInfo] {
        run.steps.isEmpty ? Self.order.map { UpdateStepInfo(id: $0, state: "pending") } : run.steps
    }
}

/// The round mark of a step: waiting, going, done, failed.
private struct StepMark: View {
    let state: String

    var body: some View {
        ZStack {
            switch state {
            case "done":
                Circle().fill(Theme.okS)
                Icon("check", 14).foregroundStyle(Theme.okT)
            case "failed":
                Circle().fill(Theme.critS)
                Icon("x", 14).foregroundStyle(Theme.critT)
            case "running":
                ProgressView().controlSize(.small).tint(Theme.accentT)
            default:
                Circle().strokeBorder(Theme.fg.opacity(0.16), lineWidth: 2)
            }
        }
        .frame(width: 26, height: 26)
    }
}

// MARK: the agents

private struct RolloutSheet: View {
    @Bindable var updates: UpdatesModel
    let ids: [String]
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let n = ids.count
        SheetFrame(title: L("upd.rollout.title", n), subtitle: updates.info.map { "→ " + $0.agentsTarget.versionLabel }) {
            VStack(alignment: .leading, spacing: 0) {
                // the order and the stop are for several agents; one agent is just updated
                if n > 1 {
                    Caption("upd.rollout.order").padding(.horizontal, 20).padding(.top, 8).padding(.bottom, 6)
                    VStack(spacing: 6) {
                        ForEach(UpdateRolloutMode.allCases, id: \.self) { m in option(m) }
                    }
                    .padding(.horizontal, 16)
                    ToggleRow(title: "upd.rollout.stop", isOn: $updates.stopOnError).padding(.top, 8)
                }
                Text("upd.rollout.hint").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20)
                if let e = updates.error { FormNote(text: e).padding(.horizontal, 20).padding(.top, 10) }
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("upd.rollout.do", n), primary: true, busy: updates.working, enabled: n > 0) {
                Task { if await updates.updateAgents(ids) { dismiss() } }
            }
        }
    }

    private func option(_ m: UpdateRolloutMode) -> some View {
        let on = updates.mode == m
        let key = m.rawValue
        return Button {
            if !on { Haptics.choose() }
            withAnimation(Theme.quick) { updates.mode = m }
        } label: {
            HStack(spacing: 10) {
                VStack(alignment: .leading, spacing: 1) {
                    Text(L("upd.mode.\(key)")).font(.ub(14.5, .medium))
                    Text(L("upd.mode.\(key).hint")).font(.ub(12)).opacity(0.75)
                }
                Spacer(minLength: 8)
                if on { Icon("check", 18) }
            }
            .foregroundStyle(on ? Theme.accentT : Theme.chipFg)
            .padding(.horizontal, 14).padding(.vertical, 10)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(on ? Theme.accentSoft : Theme.chip))
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}

private struct AgentSheet: View {
    let updates: UpdatesModel
    let id: String
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        if let a = updates.agent(id), let info = updates.info {
            SheetFrame(title: a.name, subtitle: a.address.isEmpty ? nil : a.address) {
                VStack(alignment: .leading, spacing: 0) {
                    FactRow("upd.agent.system", a.os.isEmpty ? "—" : a.os)
                    FactRow("upd.agent.version", a.version.versionLabel, mono: true).padding(.top, 8)
                    FactRow("upd.agent.target", (a.target ?? info.agentsTarget).versionLabel, mono: true).padding(.top, 8)
                    FactRow("upd.agent.state", state(a), tint: a.status == "failed" ? Theme.critT : nil).padding(.top, 8)
                    if !a.steps.isEmpty {
                        Caption("upd.agent.steps").padding(.horizontal, 20).padding(.top, 20).padding(.bottom, 4)
                        ForEach(a.steps) { st in
                            HStack(spacing: 12) {
                                StepMark(state: st.state)
                                VStack(alignment: .leading, spacing: 1) {
                                    Text(UpdateText.agentStep(st.id)).font(.ub(15)).foregroundStyle(st.state == "pending" ? Theme.mute : Theme.fg)
                                    if !st.detail.isEmpty { Text(st.detail).font(.ub(12.5)).foregroundStyle(st.state == "failed" ? Theme.critT : Theme.mute) }
                                }
                                Spacer(minLength: 0)
                            }
                            .padding(.horizontal, 20).frame(minHeight: 46)
                        }
                    }
                    if !a.message.isEmpty && a.status == "failed" {
                        UpdateNote(tone: .bad, icon: "alert", text: a.message).padding(.horizontal, 16).padding(.top, 14)
                    }
                    if a.rollbackAt > 0 {
                        UpdateNote(tone: .info, icon: "info", text: L("upd.agent.rollbackAt", Date(timeIntervalSince1970: Double(a.rollbackAt)).formatted(date: .omitted, time: .shortened)))
                            .padding(.horizontal, 16).padding(.top, 14)
                    }
                    if a.manual {
                        UpdateNote(tone: .warn, icon: "info", text: L("upd.agent.manual")).padding(.horizontal, 16).padding(.top, 14)
                    }
                    if !a.online && a.status == "available" {
                        UpdateNote(tone: .warn, icon: "info", text: L("upd.agent.offline")).padding(.horizontal, 16).padding(.top, 14)
                    }
                }
            } footer: {
                if a.canUpdate {
                    ShortButton(title: L("upd.panel.update"), primary: true) { updates.sheet = .rollout([a.id]) }
                } else {
                    ShortButton(title: L("common.close")) { dismiss() }
                }
            }
        } else {
            SheetFrame(title: "—") { Color.clear.frame(height: 1) } footer: { ShortButton(title: L("common.close")) { dismiss() } }
        }
    }

    private func state(_ a: UpdateAgent) -> String {
        switch a.status {
        case "current": L("upd.row.current", a.version.versionLabel)
        case "available": a.online ? L("upd.badge.new") : L("upd.badge.offline")
        case "failed": L("upd.badge.failed")
        case "queued": L("upd.badge.queued")
        case "rollback": L("upd.badge.rollback")
        case "unsupported": L("upd.badge.unsupported")
        default: UpdateText.agentStep(a.stepID)
        }
    }
}

// MARK: the history

private struct HistorySheet: View {
    let updates: UpdatesModel
    let id: Int64
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let h = updates.info?.history.first { $0.id == id }
        SheetFrame(title: h.map(UpdateText.historyTitle) ?? "—", subtitle: h.map { Date(timeIntervalSince1970: Double($0.ts)).formatted(date: .abbreviated, time: .shortened) }) {
            if let h {
                VStack(alignment: .leading, spacing: 10) {
                    HStack { TextBadge(text: UpdateText.historyStatus(h.status), tone: h.status == "success" ? .ok : h.status == "rolled_back" ? .bad : .warn) }
                    if !h.detail.isEmpty {
                        Text(h.detail).font(.ubMono(12.5)).foregroundStyle(Theme.fg2).textSelection(.enabled)
                            .padding(12).frame(maxWidth: .infinity, alignment: .leading)
                            .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.term))
                    }
                }
                .padding(.horizontal, 20)
            }
        } footer: {
            ShortButton(title: L("common.close")) { dismiss() }
        }
    }
}
