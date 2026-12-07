import LinagerKit
import SwiftUI

// Settings, Server health (docs/design/server/ios.html): the machine the Linager server runs on. Tabs: the load, the database and the process, the
// limits. The charts are those of the metrics of a server, with the same tooltip. Administrators only.

@MainActor
@Observable
final class HealthModel {
    private(set) var health: ServerHealth?
    private(set) var error: String?
    private(set) var working = false
    var tab = "load"
    var period = "1h"
    private weak var app: AppModel?

    func attach(_ model: AppModel) { app = model }

    /// Something is wrong and the limits say it is to be shown: the dot of the menu.
    var needsLook: Bool { health.map { !$0.issues.isEmpty && $0.thresholds.problems } ?? false }

    func load(quiet: Bool = false) async {
        guard let app else { return }
        do {
            health = try await app.serverHealth(period: period)
            error = nil
        } catch {
            if !quiet { self.error = (error as? LinagerError)?.text() ?? error.localizedDescription }
        }
    }

    func save(_ t: HealthThresholds) async -> Bool {
        guard let app, !working else { return false }
        working = true
        defer { working = false }
        do {
            try await app.setHealthThresholds(t)
            await load()
            return true
        } catch {
            self.error = (error as? LinagerError)?.text() ?? error.localizedDescription
            return false
        }
    }
}

func healthIssueTitle(_ i: HealthIssue) -> String {
    switch i.key {
    case "disk": L("health.issue.disk", L("health.disk." + (i.subject ?? "database")), Int(i.value.rounded()))
    case "memory": L("health.issue.memory", Int(i.value.rounded()))
    case "cpu": L("health.issue.cpu", Int(i.value.rounded()))
    case "pool": L("health.issue.pool", (i.subject ?? "").replacingOccurrences(of: "linager-", with: ""), Int(i.value.rounded()))
    default: L("health.issue.paused")
    }
}

private func healthIssueDetail(_ i: HealthIssue) -> String {
    switch i.key {
    case "pool": L("health.issue.pool.limit", Int(i.limit.rounded()))
    case "metrics_paused": L("health.issue.paused.detail")
    default: L("health.issue.limit", Int(i.limit.rounded()))
    }
}

/// The choice of the tab stands over the page and does not move.
struct HealthTabs: View {
    @Bindable var model: HealthModel

    var body: some View {
        SegBar(options: [("load", L("health.tab.load")), ("db", L("health.tab.db")), ("limits", L("health.limits"))], selection: $model.tab)
            .padding(.horizontal, 16).padding(.top, 4).padding(.bottom, 4)
    }
}

struct ServerHealthPage: View {
    @Bindable var model: HealthModel
    @Environment(AppModel.self) private var app
    @State private var opened: String?
    @State private var shared: Date?
    @State private var draft: HealthThresholds?

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let h = model.health {
                if let e = model.error { InlineError(text: e).padding(.top, 8) }
                if !h.issues.isEmpty { issues(h.issues) }
                switch model.tab {
                case "db": database(h)
                case "limits": limits(h)
                default: load(h)
                }
            } else if let e = model.error {
                InlineError(text: e).padding(.top, 20)
            } else {
                ProgressView().frame(maxWidth: .infinity).padding(40)
            }
        }
        .task(id: model.period) {
            model.attach(app)
            while !Task.isCancelled {
                await model.load()
                try? await Task.sleep(for: .seconds(30))
            }
        }
    }

    /// One compact card; a tap on a line shows its small text.
    private func issues(_ list: [HealthIssue]) -> some View {
        let crit = list.contains { $0.level == "crit" }
        return VStack(spacing: 0) {
            ForEach(Array(list.enumerated()), id: \.element.id) { n, i in
                if n > 0 { Rectangle().fill(Theme.line).frame(height: 1) }
                Button {
                    withAnimation(Theme.quick) { opened = opened == i.id ? nil : i.id }
                } label: {
                    HStack(alignment: .top, spacing: 9) {
                        Icon(i.level == "crit" ? "alert" : "info", 16).padding(.top, 1)
                        VStack(alignment: .leading, spacing: 3) {
                            Text(healthIssueTitle(i)).font(.ub(13.5, .medium)).lineLimit(opened == i.id ? 3 : 1)
                            if opened == i.id { Text(healthIssueDetail(i)).font(.ub(12.5)) }
                        }
                        Spacer(minLength: 4)
                        Icon(opened == i.id ? "up" : "down", 16).opacity(0.7)
                    }
                    .foregroundStyle(i.level == "crit" ? Theme.critT : Theme.warnT)
                    .padding(.horizontal, 13).padding(.vertical, 9)
                    .frame(minHeight: 38)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
            }
        }
        .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(crit ? Theme.critS : Theme.warnS))
        .padding(.horizontal, 16).padding(.top, 8)
    }

    // MARK: the load

    @ViewBuilder private func load(_ h: ServerHealth) -> some View {
        let disk = h.databaseDisk
        LazyVGrid(columns: [GridItem(.flexible(), spacing: 8), GridItem(.flexible(), spacing: 8)], spacing: 8) {
            tile("cpu", L("health.cpu"), "\(Int(h.host.cpu.rounded()))%", L("health.cpu.sub", h.host.cores), h.host.cpu, level(h.host.cpu, h.thresholds.cpu, 101))
            tile("cpu", L("health.memory"), "\(Int(h.host.memPct.rounded()))%", L("health.of", Fmt.bytes(h.host.memUsed), Fmt.bytes(h.host.memTotal)), h.host.memPct, level(h.host.memPct, h.thresholds.memory, 95))
            tile("disk", L("health.disk.database"), disk.map { Fmt.bytes($0.free) } ?? "—", disk.map { L("health.disk.freePct", Int($0.freePercent.rounded())) } ?? "—",
                 disk.map { 100 - $0.freePercent } ?? 0, disk.map { diskLevel($0, h.thresholds) } ?? 0)
            tile("layers", L("health.database"), Fmt.bytes(h.database.size), growth(h.database.growDay), 0, 0)
        }
        .padding(.horizontal, 16).padding(.top, 12)
        SegBar(options: [("1h", L("health.period.1h")), ("24h", L("health.period.24h"))], selection: $model.period)
            .padding(.horizontal, 16).padding(.top, 14)
        let period: HistoryPeriod = model.period == "24h" ? .day : .hour
        if h.history.ts.count >= 2 {
            MetricChart(title: "health.cpu", unit: .percent, series: [(Array(zip(h.history.ts, h.history.cpu)), Theme.accent)], stats: stats(h.history.cpu), period: period, shared: $shared)
            MetricChart(title: "health.memory", unit: .percent, series: [(Array(zip(h.history.ts, h.history.mem)), Theme.ok)], stats: stats(h.history.mem), period: period, shared: $shared)
        } else {
            note("health.collecting")
        }
        if let disks = h.disks, !disks.isEmpty {
            BlockTitle(title: L("health.disks"))
            ForEach(disks) { d in
                VStack(alignment: .leading, spacing: 4) {
                    HStack(alignment: .firstTextBaseline) {
                        Text(L("health.disk." + d.key)).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
                        Spacer(minLength: 8)
                        Text(L("health.disk.left", Fmt.bytes(d.free))).font(.ub(13)).foregroundStyle(Theme.fg2).monospacedDigit()
                    }
                    Text(d.path).font(.ubMono(11.5)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle)
                    bar(100 - d.freePercent, diskLevel(d, h.thresholds))
                }
                .padding(.horizontal, 20).padding(.vertical, 9)
            }
        }
        note("health.history.note")
    }

    private func stats(_ values: [Double]) -> MetricStats {
        MetricStats(min: values.min() ?? 0, avg: values.isEmpty ? 0 : values.reduce(0, +) / Double(values.count), p95: 0, max: values.max() ?? 0)
    }

    /// 0 fine, 1 a warning, 2 critical.
    private func level(_ v: Double, _ warn: Int, _ crit: Int) -> Int { v >= Double(crit) ? 2 : v >= Double(warn) ? 1 : 0 }
    private func diskLevel(_ d: ServerHealth.Disk, _ t: HealthThresholds) -> Int { d.freePercent < 5 ? 2 : d.freePercent < Double(t.diskFree) ? 1 : 0 }
    private func growth(_ g: Int64?) -> String {
        guard let g else { return L("health.db.growUnknown") }
        return L("health.db.grow", (g >= 0 ? "+" : "−") + Fmt.bytes(abs(g)))
    }

    private func bar(_ percent: Double, _ level: Int) -> some View {
        GeometryReader { g in
            ZStack(alignment: .leading) {
                Capsule().fill(Theme.fg.opacity(0.09))
                Capsule().fill(level == 2 ? Theme.crit : level == 1 ? Theme.warn : Theme.accent).frame(width: g.size.width * min(1, max(0, percent / 100)))
            }
        }
        .frame(height: 4).padding(.top, 3)
    }

    private func tile(_ icon: String, _ title: String, _ value: String, _ sub: String, _ percent: Double, _ level: Int) -> some View {
        let tint = level == 2 ? Theme.critT : level == 1 ? Theme.warnT : Theme.fg
        return VStack(alignment: .leading, spacing: 2) {
            HStack(spacing: 7) {
                Icon(icon, 15)
                Text(title).font(.ub(11)).textCase(.uppercase).tracking(0.9).lineLimit(1)
            }
            .foregroundStyle(Theme.mute)
            Text(value).font(.ub(24, .bold)).foregroundStyle(tint).monospacedDigit().lineLimit(1).minimumScaleFactor(0.6)
            Text(sub).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1).minimumScaleFactor(0.8)
            bar(percent, level)
        }
        .padding(.horizontal, 14).padding(.vertical, 12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.fg.opacity(0.04)))
        .overlay(RoundedRectangle(cornerRadius: 22, style: .continuous).strokeBorder(level == 0 ? Theme.line : (level == 2 ? Theme.crit : Theme.warn).opacity(0.5), lineWidth: 1))
    }

    private func note(_ key: String) -> some View {
        Text(L(key)).font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 14)
    }

    // MARK: the database and the process

    @ViewBuilder private func database(_ h: ServerHealth) -> some View {
        let parts: [(String, Int64, Color)] = [("health.db.metrics", h.database.metrics, Theme.accent), ("health.db.audit", h.database.audit, Theme.accent.opacity(0.45)), ("health.db.other", h.database.other, Theme.off)]
        BlockTitle(title: "PostgreSQL " + h.database.version)
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            Text(Fmt.bytes(h.database.size)).font(.ub(36, .bold)).foregroundStyle(Theme.fg).monospacedDigit()
            Text(growth(h.database.growDay)).font(.ub(13)).foregroundStyle(Theme.mute)
        }
        .padding(.horizontal, 20)
        GeometryReader { g in
            HStack(spacing: 2) {
                ForEach(parts, id: \.0) { p in Rectangle().fill(p.2).frame(width: h.database.size > 0 ? g.size.width * Double(p.1) / Double(h.database.size) : 0) }
                Spacer(minLength: 0)
            }
        }
        .frame(height: 9).clipShape(Capsule()).padding(.horizontal, 20).padding(.top, 6)
        ForEach(parts, id: \.0) { p in
            HStack(spacing: 9) {
                RoundedRectangle(cornerRadius: 3).fill(p.2).frame(width: 9, height: 9)
                Text(L(p.0)).font(.ub(14.5)).foregroundStyle(Theme.fg)
                Spacer(minLength: 8)
                Text(Fmt.bytes(p.1)).font(.ub(14)).foregroundStyle(Theme.mute).monospacedDigit()
            }
            .padding(.horizontal, 20).padding(.vertical, 5)
        }
        BlockTitle(title: L("health.connections", h.database.connections, h.database.maxConnections))
        ForEach(h.pools) { p in
            HStack(spacing: 12) {
                RecordLines(title: p.name, sub: L("health.pool." + p.short), mono: true)
                Spacer(minLength: 8)
                VStack(alignment: .trailing, spacing: 4) {
                    Text(L("health.of", "\(p.used)", "\(p.max)")).font(.ub(13)).foregroundStyle(Theme.fg2).monospacedDigit()
                    if p.waitsDay > 0 { TextBadge(text: L("health.pool.waits", p.waitsDay), tone: p.waitsHour > h.thresholds.poolWaits ? .warn : .mute) }
                }
            }
            .padding(.horizontal, 20).padding(.vertical, 7)
        }
        BlockTitle(title: L("health.process"))
        SheetFact(title: L("health.proc.version"), value: h.process.version)
        SheetFact(title: L("health.proc.uptime"), value: Fmt.duration(TimeInterval(h.process.uptime)))
        SheetFact(title: L("health.proc.cpu"), value: String(format: "%.1f%%", h.process.cpu))
        SheetFact(title: L("health.proc.rss"), value: Fmt.bytes(h.process.rss))
        SheetFact(title: L("health.proc.goroutines"), value: "\(h.process.goroutines)")
        SheetFact(title: L("health.proc.files"), value: L("health.of", "\(h.process.files)", "\(h.process.filesMax)"))
        SheetFact(title: L("health.proc.agents"), value: L("health.of", "\(h.agents.online)", "\(h.agents.total)"))
        SheetFact(title: L("health.proc.windows"), value: "\(h.windows)")
        SheetFact(title: L("health.proc.longest"), value: L("health.seconds", String(format: "%.1f", h.database.longestQuery)))
        SheetFact(title: L("health.proc.writing"), value: L(h.database.writing ? "health.writing.on" : "health.writing.off"))
    }

    // MARK: the limits

    @ViewBuilder private func limits(_ h: ServerHealth) -> some View {
        let t = draft ?? h.thresholds
        let rows: [(String, WritableKeyPath<HealthThresholds, Int>, String)] = [
            ("disk_free", \.diskFree, "%"), ("memory", \.memory, "%"), ("cpu", \.cpu, "%"), ("cpu_minutes", \.cpuMinutes, L("health.unit.min")), ("pool_waits", \.poolWaits, L("health.unit.times")),
        ]
        ForEach(rows, id: \.0) { row in
            HStack(spacing: 14) {
                VStack(alignment: .leading, spacing: 1) {
                    Text(L("health.limit." + row.0)).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
                    Text(L("health.limit." + row.0 + ".hint")).font(.ub(12.5)).foregroundStyle(Theme.mute)
                }
                Spacer(minLength: 8)
                HStack(spacing: 4) {
                    TextField("", text: Binding(get: { String(t[keyPath: row.1]) }, set: { v in
                        var next = draft ?? h.thresholds
                        next[keyPath: row.1] = Int(v.filter(\.isNumber).prefix(4)) ?? 0
                        draft = next
                    }))
                    .keyboardType(.numberPad).multilineTextAlignment(.trailing).font(.ub(15)).frame(width: 42)
                    Text(row.2).font(.ub(12.5)).foregroundStyle(Theme.mute)
                }
                .padding(.horizontal, 12).frame(height: 36)
                .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.chip))
            }
            .padding(.horizontal, 20).padding(.vertical, 10)
        }
        SwitchLine(title: L("health.limit.problems"), isOn: h.thresholds.problems, enabled: !model.working) { flip(h) { $0.problems.toggle() } }
        SwitchLine(title: L("health.limit.audit"), isOn: h.thresholds.audit, enabled: !model.working) { flip(h) { $0.audit.toggle() } }
        if let draft, draft != h.thresholds {
            HStack(spacing: 10) {
                ShortButton(title: L("common.cancel")) { self.draft = nil }
                ShortButton(title: L("common.save"), primary: true, busy: model.working, enabled: draft.isValid) {
                    Task { if await model.save(draft) { self.draft = nil } }
                }
            }
            .padding(.horizontal, 16).padding(.top, 8)
        }
        note("health.limits.note")
    }

    private func flip(_ h: ServerHealth, _ change: (inout HealthThresholds) -> Void) {
        var next = h.thresholds
        change(&next)
        Task { _ = await model.save(next) }
    }
}
