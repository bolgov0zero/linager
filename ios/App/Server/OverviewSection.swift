import LinagerKit
import SwiftUI

/// A block of a page: the small caption, and what is in it.
struct PageBlock<Content: View>: View {
    let caption: Caption
    let content: () -> Content

    init(_ title: LocalizedStringKey, @ViewBuilder content: @escaping () -> Content) {
        caption = Caption(title)
        self.content = content
    }

    init(verbatim title: String, @ViewBuilder content: @escaping () -> Content) {
        caption = Caption(verbatim: title)
        self.content = content
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            caption.padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 6)
            content()
        }
    }
}

/// The overview: the ways to connect, the load, the facts of the system, what needs a look, the web resources of the server, its tags and its note.
struct OverviewSection: View {
    let card: ServerCard
    let page: ServerPageModel?
    let actions: ServerActions

    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @State private var shared: Date?

    private var detail: ServerDetail? { page?.detail }
    private var sample: SampleDetail? { detail?.sample }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                if !card.online { banner }
                tiles
                if card.online, let s = sample {
                    PageBlock("srv.load") { load(s) }
                } else if card.online, detail == nil {
                    if let f = page?.failure {
                        Text(f.text()).font(.ub(14)).foregroundStyle(Theme.critT).padding(20)
                    } else {
                        ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 40)
                    }
                }
                PageBlock("srv.system") { system }
                let all = chips(for: card, agent: model.agentFlags[card.id])
                PageBlock("srv.attention") {
                    if all.isEmpty {
                        stateRow(chip: nil, text: L("srv.allGood"))
                    } else {
                        ForEach(all) { stateRow(chip: $0, text: $0.words) }
                    }
                }
                webResources
                if !card.tags.isEmpty {
                    PageBlock("srv.tags") {
                        HStack(spacing: 6) {
                            ForEach(card.tags) { t in
                                HStack(spacing: 6) {
                                    TagMark(tag: t)
                                    Text(t.name).font(.ub(13.5)).foregroundStyle(Theme.fg2)
                                }
                            }
                        }
                        .padding(.horizontal, 20).padding(.vertical, 8)
                    }
                }
                if let note = detail?.note, !note.isEmpty {
                    PageBlock("srv.note") { MarkdownView(text: note).padding(.horizontal, 20) }
                }
            }
            .padding(.bottom, 110)
        }
        .scrollIndicators(.hidden)
        .refreshable { await page?.load(model, chart: true, force: true) }
    }

    // MARK: pieces

    private var banner: some View {
        HStack(spacing: 10) {
            Icon("alert", 18).foregroundStyle(Theme.critT)
            Text(card.lastSeenAt.map { L("srv.offlineSince", Fmt.ago($0)) } ?? L("srv.offline")).font(.ub(14)).foregroundStyle(Theme.critT)
            Spacer(minLength: 0)
        }
        .padding(14)
        .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.critS))
        .padding(.horizontal, 20).padding(.top, 10)
    }

    private var tiles: some View {
        let items: [(String, String, Bool, Bool, (() -> Void)?)] = [
            ("terminal", L("kind.terminal"), true, false, actions.terminal),
            ("monitor", L("kind.rdp"), false, false, actions.rdp),
            ("buoy", L("kind.assistant"), false, false, actions.assistant),
            ("power", L("srv.reboot.tile"), false, true, actions.reboot),
        ].filter { $0.4 != nil }
        return LazyVGrid(columns: Array(repeating: GridItem(.flexible(), spacing: 6), count: 4), spacing: 6) {
            ForEach(items.indices, id: \.self) { i in
                let t = items[i]
                Button { t.4?() } label: {
                    VStack(spacing: 3) {
                        Icon(t.0, 19)
                        Text(t.1).font(.ub(11.5)).lineLimit(1)
                    }
                    .foregroundStyle(t.2 ? Theme.accentT : (t.3 ? Theme.critT : Theme.fg2))
                    .frame(maxWidth: .infinity).frame(height: 54)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(t.2 ? Theme.accentSoft : Theme.chip))
                    .contentShape(Rectangle())
                }
                .buttonStyle(SoftPress(radius: 14))
                .disabled(!card.online)
                .opacity(card.online ? 1 : 0.45)
            }
        }
        .padding(.horizontal, 20).padding(.top, 14)
    }

    private func load(_ s: SampleDetail) -> some View {
        VStack(spacing: 0) {
            meterRow("m.cpu", "\(Int(s.cpu.rounded()))%", s.cpu)
            meterRow("m.ram", s.memTotal > 0 ? "\(Int(s.memPct.rounded()))% · \(Fmt.bytes(s.memUsed)) / \(Fmt.bytes(s.memTotal))" : "\(Int(s.memPct.rounded()))%", s.memPct)
            if s.disks.isEmpty {
                meterRow("m.disk", "\(Int(s.diskPct.rounded()))%", s.diskPct)
            } else {
                // every file system of the server, as the section of the disks has them
                ForEach(s.disks, id: \.mount) { d in
                    meterRow("m.disk", "\(Int(d.pct.rounded()))% · \(d.mount)", d.pct)
                }
            }
            HStack {
                Text("m.net").font(.ub(13)).foregroundStyle(Theme.mute)
                Spacer()
                Text("↓ \(Fmt.rate(s.rxBps))   ↑ \(Fmt.rate(s.txBps))").font(.ub(15, .medium)).foregroundStyle(Theme.fg).monospacedDigit()
            }
            .padding(.horizontal, 20).padding(.vertical, 9)
            if let pts = page?.recent, pts.count > 1 {
                // the last hour in a card with a tooltip, as the charts of the metrics
                MetricChart(title: "srv.net", unit: .rate,
                            series: [(pts.map { ($0.ts, $0.rxAvg) }, Theme.accent), (pts.map { ($0.ts, $0.txAvg) }, Theme.warn)],
                            stats: nil, period: .hour,
                            legend: [(LocalizedStringKey("srv.net.rx"), Theme.accent), (LocalizedStringKey("srv.net.tx"), Theme.warn)], shared: $shared)
            }
        }
    }

    private func meterRow(_ title: LocalizedStringKey, _ value: String, _ v: Double) -> some View {
        VStack(spacing: 7) {
            HStack {
                Text(title).font(.ub(13)).foregroundStyle(Theme.mute)
                Spacer()
                Text(value).font(.ub(15, .medium)).foregroundStyle(Theme.fg).monospacedDigit().lineLimit(1).minimumScaleFactor(0.7)
            }
            MeterBar(value: v, height: 4)
        }
        .padding(.horizontal, 20).padding(.vertical, 9)
    }

    @ViewBuilder private var system: some View {
        if let sys = detail?.system {
            FactRow("srv.os", shortOs(sys.os.isEmpty ? card.os : sys.os))
            if !sys.kernel.isEmpty { FactRow("srv.kernel", sys.kernel) }
            if !sys.arch.isEmpty { FactRow("srv.arch", sys.arch) }
            if !sys.cpuModel.isEmpty { FactRow("srv.cpu", sys.cpuModel) }
        } else {
            FactRow("srv.os", shortOs(card.os))
        }
        FactRow("srv.address", card.address, mono: true)
        if let s = sample, card.online { FactRow("srv.uptime", Fmt.duration(TimeInterval(s.uptime))) }
        if let v = detail?.agentVersion, !v.isEmpty { FactRow("srv.agent", v) }
        if let k = detail?.kex, !k.isEmpty, card.online {
            FactRow("srv.link", KeyExchange.isHybrid(k) ? L("kex.hybrid") : L("kex.classic", KeyExchange.name(k)), tint: KeyExchange.isHybrid(k) ? nil : Theme.warnT)
        }
        if let f = model.folders.first(where: { $0.id == card.folderId }) { FactRow("srv.folder", f.name) }
        if let s = sample, card.online {
            if s.load.count >= 3 { FactRow(s.hostLoad ? "srv.loadAvgHost" : "srv.loadAvg", String(format: "%.2f · %.2f · %.2f", s.load[0], s.load[1], s.load[2])) }
            if s.procs > 0 { FactRow("srv.procs", "\(s.procs)") }
            if s.swapTotal > 0 { FactRow("srv.swap", "\(Fmt.bytes(s.swapUsed)) / \(Fmt.bytes(s.swapTotal))") }
        }
    }

    private func stateRow(chip: Chip?, text: String) -> some View {
        HStack(spacing: 12) {
            Group {
                if let chip { StateChip(chip: chip) } else { TextBadge(text: L("srv.ok"), tone: .ok) }
            }
            .frame(width: 60, alignment: .leading)
            Text(text).font(.ub(14.5)).foregroundStyle(Theme.fg)
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 20).padding(.vertical, 9)
    }

    @ViewBuilder private var webResources: some View {
        let list = model.webResources.filter { $0.serverId == card.id }
        if !list.isEmpty {
            PageBlock("srv.web") {
                ForEach(list) { w in
                    WebRecordRow(resource: w, inset: 12) {
                        guard w.proxyOn else { return }
                        shell.connections.open(.web(w))
                    }
                    .padding(.horizontal, 8)
                }
            }
        }
    }
}

/// The two lines of the network over the last hour: what comes in is the accent, what goes out is amber.
struct NetworkSpark: View {
    let points: [HistoryPoint]

    var body: some View {
        Canvas { ctx, size in
            guard points.count > 1 else { return }
            let top = max(1024, (points.map { max($0.rxAvg, $0.txAvg) }.max() ?? 0) * 1.15)
            func path(_ f: (HistoryPoint) -> Double, close: Bool) -> Path {
                var p = Path()
                for (i, pt) in points.enumerated() {
                    let x = size.width * CGFloat(i) / CGFloat(points.count - 1)
                    let y = size.height - 4 - CGFloat(f(pt) / top) * (size.height - 8)
                    if i == 0 { p.move(to: CGPoint(x: x, y: y)) } else { p.addLine(to: CGPoint(x: x, y: y)) }
                }
                if close {
                    p.addLine(to: CGPoint(x: size.width, y: size.height))
                    p.addLine(to: CGPoint(x: 0, y: size.height))
                    p.closeSubpath()
                }
                return p
            }
            ctx.fill(path({ $0.rxAvg }, close: true), with: .color(Theme.accent.opacity(0.12)))
            ctx.stroke(path({ $0.rxAvg }, close: false), with: .color(Theme.accent), style: StrokeStyle(lineWidth: 1.8, lineCap: .round, lineJoin: .round))
            ctx.stroke(path({ $0.txAvg }, close: false), with: .color(Theme.warn), style: StrokeStyle(lineWidth: 1.8, lineCap: .round, lineJoin: .round))
        }
        .accessibilityHidden(true)
    }
}
