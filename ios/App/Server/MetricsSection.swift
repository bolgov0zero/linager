import Charts
import LinagerKit
import SwiftUI

/// The history of the metrics of a server: the period, the charts of the processor, the memory, the network and the disk, what happened.
struct MetricsSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @AppStorage("srv.period") private var period: HistoryPeriod = .day
    @State private var history: History?
    @State private var failure: LinagerError?
    /// The moment a person touched: shared by the charts while the tooltips are in sync.
    @State private var shared: Date?

    var body: some View {
        SectionScroll(ready: history != nil, failure: failure, retry: load) {
            ToolChips(options: HistoryPeriod.allCases.map { ($0, title($0)) }, selection: $period).padding(.top, 8)
            if let h = history {
                if h.points.count < 2 {
                    EmptyNote(icon: "chart", title: "srv.metrics.none")
                } else {
                    MetricChart(title: "m.cpu", unit: .percent, series: [(h.points.map { ($0.ts, $0.cpuAvg) }, Theme.accent)], stats: h.stats["cpu"], period: period, shared: $shared)
                    MetricChart(title: "m.ram", unit: .percent, series: [(h.points.map { ($0.ts, $0.memAvg) }, Theme.ok)], stats: h.stats["mem"], period: period, shared: $shared)
                    MetricChart(title: "srv.net", unit: .rate, series: [(h.points.map { ($0.ts, $0.rxAvg) }, Theme.accent), (h.points.map { ($0.ts, $0.txAvg) }, Theme.warn)],
                                stats: h.stats["rx"], period: period, legend: [(LocalizedStringKey("srv.net.rx"), Theme.accent), (LocalizedStringKey("srv.net.tx"), Theme.warn)], shared: $shared)
                    MetricChart(title: "m.disk", unit: .percent, series: [(h.points.map { ($0.ts, $0.diskAvg) }, Theme.warn)], stats: h.stats["disk"], period: period, shared: $shared)
                }
                if !h.events.isEmpty { events(h.events) }
            }
        }
        // the charts follow the page: a new load every 30 seconds (as in the desktop application), at once when the period changes
        .task(id: period) {
            while !Task.isCancelled {
                await load()
                try? await Task.sleep(for: .seconds(30))
            }
        }
    }

    private func title(_ p: HistoryPeriod) -> LocalizedStringKey {
        switch p {
        case .hour: "srv.p.1h"
        case .day: "srv.p.24h"
        case .week: "srv.p.7d"
        case .month: "srv.p.30d"
        }
    }

    private func load() async {
        do {
            history = try await model.history(serverID: card.id, period: period)
            failure = nil
        } catch let e as LinagerError {
            if history == nil { failure = e }
        } catch {
            if history == nil { failure = .unreachable(error.localizedDescription) }
        }
    }

    private func events(_ list: [HistoryEvent]) -> some View {
        PageBlock("srv.events") {
            ForEach(Array(list.suffix(12).reversed())) { e in
                HStack(spacing: 12) {
                    Icon(icon(e.kind), 20).foregroundStyle(tint(e.kind)).frame(width: 24)
                    VStack(alignment: .leading, spacing: 0) {
                        Text(eventText(e)).font(.ub(15)).foregroundStyle(Theme.fg).lineLimit(2)
                        Text(Date(timeIntervalSince1970: TimeInterval(e.ts)).formatted(date: .abbreviated, time: .shortened)).font(.ub(12.5)).foregroundStyle(Theme.mute)
                    }
                    Spacer(minLength: 0)
                }
                .padding(.horizontal, 20).padding(.vertical, 8)
            }
        }
    }

    /// What happened, in the language of the phone (the server writes the events in English).
    private func eventText(_ e: HistoryEvent) -> String {
        switch e.kind {
        case "online": return L("srv.ev.online")
        case "offline": return L("srv.ev.offline")
        case "reboot": return L("srv.ev.reboot")
        case "service_failed":
            if let n = Int(e.message.filter(\.isNumber)) { return L("srv.ev.failed", n) }
            return L("srv.ev.failedAny")
        default: return e.message.isEmpty ? e.kind : e.message
        }
    }

    private func icon(_ kind: String) -> String {
        switch kind {
        case "reboot": "power"
        case "service_failed": "alert"
        case "offline": "alert"
        default: "check"
        }
    }

    private func tint(_ kind: String) -> Color {
        switch kind {
        case "reboot": Theme.warnT
        case "service_failed": Theme.critT
        case "offline": Theme.mute
        default: Theme.okT
        }
    }
}

enum MetricUnit { case percent, rate }

/// One chart: a title, the value now, a line with a light area, the average and the most of the period.
struct MetricChart: View {
    let title: LocalizedStringKey
    let unit: MetricUnit
    let series: [(points: [(Int64, Double)], color: Color)]
    let stats: MetricStats?
    let period: HistoryPeriod
    var legend: [(LocalizedStringKey, Color)] = []
    @Binding var shared: Date?

    private var last: Double { series.first?.points.last?.1 ?? 0 }

    private func text(_ v: Double) -> String {
        switch unit {
        case .percent: "\(Int(v.rounded()))%"
        case .rate: Fmt.rate(v)
        }
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                Text(title).font(.ub(13)).foregroundStyle(Theme.mute)
                ForEach(Array(legend.enumerated()), id: \.offset) { _, l in
                    HStack(spacing: 4) { Circle().fill(l.1).frame(width: 7, height: 7); Text(l.0).font(.ub(12)).foregroundStyle(Theme.mute) }
                }
                Spacer()
                if let s = stats {
                    Text(L("srv.stats", text(s.avg), text(s.max))).font(.ub(12)).foregroundStyle(Theme.mute).monospacedDigit()
                }
            }
            Text(text(last)).font(.ub(24, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg).monospacedDigit()
            Chart {
                if let when = shared, let nearest = nearestTime(to: when) {
                    RuleMark(x: .value("t", nearest))
                        .foregroundStyle(Theme.mute.opacity(0.7))
                        .lineStyle(StrokeStyle(lineWidth: 1, dash: [3, 3]))
                        .annotation(position: .top, spacing: 4, overflowResolution: .init(x: .fit(to: .chart), y: .disabled)) { tooltip(at: nearest) }
                }
                ForEach(Array(series.enumerated()), id: \.offset) { i, s in
                    ForEach(s.points, id: \.0) { p in
                        if i == 0 {
                            AreaMark(x: .value("t", Date(timeIntervalSince1970: TimeInterval(p.0))), y: .value("v", p.1), series: .value("s", i))
                                .foregroundStyle(s.color.opacity(0.12)).interpolationMethod(.monotone)
                        }
                        LineMark(x: .value("t", Date(timeIntervalSince1970: TimeInterval(p.0))), y: .value("v", p.1), series: .value("l", i))
                            .foregroundStyle(s.color).interpolationMethod(.monotone)
                            .lineStyle(StrokeStyle(lineWidth: 1.8, lineCap: .round, lineJoin: .round))
                    }
                }
            }
            .chartXSelection(value: $shared)
            .chartYScale(domain: 0...yTop, range: .plotDimension(padding: 2))
            // the ends of the line (and its width) stay inside the frame of the plot
            .chartXScale(domain: xDomain, range: .plotDimension(padding: 3))
            // the grid is drawn inside the plot (below), not by the axes: the lines of an axis run on past the frame to its labels
            .chartXAxis {
                AxisMarks(values: xTicks) { _ in
                    AxisValueLabel(format: period == .hour || period == .day ? .dateTime.hour().minute() : .dateTime.day().month(.abbreviated))
                        .foregroundStyle(Theme.mute).font(.ub(10.5))
                }
            }
            .chartYAxis {
                AxisMarks(position: .trailing, values: [0, yTop / 2, yTop]) { v in
                    AxisValueLabel { if let d = v.as(Double.self) { Text(unit == .percent ? "\(Int(d))%" : Fmt.rate(d)).font(.ub(10.5)).foregroundStyle(Theme.mute) } }
                }
            }
            // the plot has a frame of its own, and the grid lies in it, under the lines of the chart
            .chartPlotStyle {
                $0.background { PlotGrid(columns: Self.tickFractions, rows: [0.5]) }
                    .overlay(RoundedRectangle(cornerRadius: 10, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
            }
            .frame(height: 130)
        }
        // the chart is a card: the sheet colour of the menus, a thin line round it
        .padding(14)
        .background(RoundedRectangle(cornerRadius: 22, style: .continuous).fill(Theme.pop))
        .overlay(RoundedRectangle(cornerRadius: 22, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .padding(.horizontal, 14).padding(.top, 12)
    }

    /// The time of the point nearest to a moment (the first series gives the times).
    private func nearestTime(to date: Date) -> Date? {
        let t = Int64(date.timeIntervalSince1970)
        guard let ts = series.first?.points.map(\.0), let best = ts.min(by: { abs($0 - t) < abs($1 - t) }) else { return nil }
        return Date(timeIntervalSince1970: TimeInterval(best))
    }

    /// The time and the value of every line at that point: a small popover of the look of the menus (the same sheet colour, the rounded corner,
    /// the soft shadow), with the name of a line when there are several.
    private func tooltip(at date: Date) -> some View {
        let t = Int64(date.timeIntervalSince1970)
        let names = legend.map { $0.0 }
        return VStack(alignment: .leading, spacing: 4) {
            Text(date.formatted(date: period == .hour || period == .day ? .omitted : .abbreviated, time: .shortened))
                .font(.ub(11.5)).foregroundStyle(Theme.mute)
            ForEach(Array(series.enumerated()), id: \.offset) { i, s in
                if let p = s.points.min(by: { abs($0.0 - t) < abs($1.0 - t) }) {
                    HStack(spacing: 6) {
                        Circle().fill(s.color).frame(width: 8, height: 8)
                        if i < names.count { Text(names[i]).font(.ub(12.5)).foregroundStyle(Theme.fg2) }
                        Text(text(p.1)).font(.ub(14, .medium)).foregroundStyle(Theme.fg).monospacedDigit()
                    }
                }
            }
        }
        .padding(.horizontal, 12).padding(.vertical, 8)
        .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.pop))
        .overlay(RoundedRectangle(cornerRadius: 16, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .shadow(color: Theme.shadow, radius: 12, y: 6)
    }

    /// Where the labels of the time stand, as a part of the width of the plot.
    private static let tickFractions: [Double] = [1.0 / 6, 0.5, 5.0 / 6]

    private var xDomain: ClosedRange<Date> {
        let ts = series.first?.points.map(\.0) ?? []
        let lo = ts.min() ?? 0, hi = max(ts.max() ?? 1, lo + 1)
        return Date(timeIntervalSince1970: TimeInterval(lo))...Date(timeIntervalSince1970: TimeInterval(hi))
    }

    private var xTicks: [Date] {
        let d = xDomain
        let span = d.upperBound.timeIntervalSince(d.lowerBound)
        return Self.tickFractions.map { d.lowerBound.addingTimeInterval(span * $0) }
    }

    private var yTop: Double { unit == .percent ? 100 : yMax }

    private var yMax: Double {
        let m = series.flatMap { $0.points.map(\.1) }.max() ?? 0
        return max(1024, m * 1.15)
    }
}

/// The grid of a chart: thin lines at the given parts of the width and of the height, drawn inside the plot only.
struct PlotGrid: View {
    let columns: [Double]
    let rows: [Double]

    var body: some View {
        Canvas { ctx, size in
            var path = Path()
            for c in columns {
                path.move(to: CGPoint(x: size.width * c, y: 0))
                path.addLine(to: CGPoint(x: size.width * c, y: size.height))
            }
            for r in rows {
                path.move(to: CGPoint(x: 0, y: size.height * (1 - r)))
                path.addLine(to: CGPoint(x: size.width, y: size.height * (1 - r)))
            }
            ctx.stroke(path, with: .color(Theme.line), lineWidth: 0.5)
        }
        .clipShape(RoundedRectangle(cornerRadius: 10, style: .continuous))
        .accessibilityHidden(true)
    }
}
