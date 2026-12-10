import LinagerKit
import SwiftUI

/// A server of the console: the dot, the name, the system, and the address (or the way it opens, in the favorites).
struct ConsoleServerRow: View {
    let card: ServerCard
    var kind: ConnectKind?
    /// The space at the sides: 14 on the tile of a list.
    var inset: CGFloat = 14
    let open: () -> Void

    var body: some View {
        let level = levelOf(card)
        Button(action: open) {
            HStack(spacing: 10) {
                LevelDot(level: level)
                Text(card.name)
                    .font(.ub(16, .medium))
                    .foregroundStyle(level == .off ? Theme.mute : Theme.fg)
                    .lineLimit(1)
                CardMarks(card: card)
                Spacer(minLength: 8)
                Text(card.online ? card.address : L("st.off"))
                    .font(.ub(13, .regular, relativeTo: .footnote))
                    .foregroundStyle(Theme.mute)
                    .monospacedDigit()
                    .lineLimit(1)
                // in the favorites the records are of different ways to connect: the way is at the right edge
                if let kind { Icon(kind.icon, 18).foregroundStyle(Theme.mute).padding(.leading, 4) }
            }
            .padding(.horizontal, inset)
            .frame(minHeight: 46)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(Text(verbatim: card.name + ", " + level.title))
    }
}

/// A computer of Quick Support: the dot (amber while an operator is on it), the name of the computer, the shield of an administrator, the tags.
struct QuickSupportRow: View {
    let computer: QSComputer
    /// The space at the sides: 14 on the tile of a list.
    var inset: CGFloat = 14
    /// In the favorites the way to connect (the Assistant) is at the right edge.
    var wayIcon = false
    let open: () -> Void
    @AppStorage(TagMark.key) private var tagsShown = true

    var body: some View {
        Button(action: open) {
            HStack(spacing: 10) {
                LevelDot(level: computer.busy.isEmpty ? .ok : .warn)
                Text(computer.name).font(.ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                if isAndroid(computer.os) { SystemMark(windows: false, android: true) }
                HStack(spacing: 4) {
                    ForEach(computer.tags.prefix(tagsShown ? 3 : 0)) { TagMark(tag: $0) }
                    if tagsShown && computer.tags.count > 3 {
                        Text("+\(computer.tags.count - 3)").font(.ub(11, .medium, relativeTo: .caption2)).foregroundStyle(Theme.mute)
                    }
                }
                .fixedSize()
                Spacer(minLength: 8)
                Text(computer.busy.isEmpty ? computer.shortUser : computer.busy)
                    .font(.ub(13, .regular, relativeTo: .footnote)).foregroundStyle(Theme.mute).lineLimit(1)
                if wayIcon { Icon(ConnectKind.assistant.icon, 18).foregroundStyle(Theme.mute).padding(.leading, 4) }
            }
            .padding(.horizontal, inset)
            .frame(minHeight: 46)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
    }
}

/// A web resource: the dot, a tile with the icon it was given, the name, the time of the answer; under the name the address
/// and the server, except in the console.
struct WebRecordRow: View {
    let resource: WebResource
    /// The space at the sides: 14 on the tile of a list.
    var inset: CGFloat = 14
    /// In the favorites the way to connect (a globe) is at the right edge.
    var wayIcon = false
    /// The console shows the name alone.
    var nameOnly = false
    let open: () -> Void

    var body: some View {
        Button(action: open) {
            HStack(spacing: 10) {
                // the dot stands first, as in the rows of the other ways to connect; a resource not checked yet keeps its place
                if let level = resource.level {
                    LevelDot(level: level)
                } else {
                    Color.clear.frame(width: 14, height: 14).accessibilityHidden(true)
                }
                WebIcon(name: resource.icon, size: 18)
                    .foregroundStyle(Theme.fg2)
                    .frame(width: 30, height: 30)
                    .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(Theme.chip))
                VStack(alignment: .leading, spacing: 1) {
                    Text(resource.name).font(.ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                    if !nameOnly {
                        Text(resource.address + (resource.serverName.isEmpty ? "" : " · " + resource.serverName))
                            .font(.ub(12.5, .regular, relativeTo: .caption)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.middle)
                    }
                }
                Spacer(minLength: 8)
                answer
                if wayIcon { Icon("globe", 18).foregroundStyle(Theme.mute).padding(.leading, 4) }
            }
            .padding(.horizontal, inset)
            .padding(.vertical, 8)
            .frame(minHeight: nameOnly ? 46 : 52)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    @ViewBuilder private var answer: some View {
        switch resource.state {
        case "ok":
            if let ms = resource.ms { Text(L("web.ms", ms)).font(.ub(12.5, .regular, relativeTo: .caption)).foregroundStyle(Theme.mute).monospacedDigit() }
        case "warn":
            TextBadge(text: resource.ms.map { L("web.ms", $0) } ?? L("st.warn"), tone: .warn)
        case "crit", "off":
            TextBadge(text: L("web.unreachable"), tone: .bad)
        default:
            EmptyView()
        }
    }
}

/// A server of the servers screen: the name with the badges of its system and state, and under it the load: the processor, the memory, the network.
struct ServerCardRow: View {
    let card: ServerCard
    /// The space at the sides: 14 on the tile of a list.
    var inset: CGFloat = 14
    let open: () -> Void

    var body: some View {
        let level = levelOf(card)
        Button(action: open) {
            VStack(alignment: .leading, spacing: 9) {
                HStack(spacing: 7) {
                    LevelDot(level: level)
                    Text(card.name).font(.ub(16, .medium)).foregroundStyle(level == .off ? Theme.mute : Theme.fg).lineLimit(1)
                    CardMarks(card: card)
                    Spacer(minLength: 6)
                    StateChips(chips: chips(for: card), max: 3)
                }
                if !card.online || card.sample == nil {
                    Text(card.online ? L("srv.noData") : offlineText)
                        .font(.ub(12.5, .regular, relativeTo: .caption)).foregroundStyle(Theme.mute)
                        .padding(.leading, 15)
                } else if let s = card.sample {
                    HStack(alignment: .top, spacing: 14) {
                        meter("m.cpu", s.cpu).frame(maxWidth: .infinity)
                        meter("m.ram", s.memPct).frame(maxWidth: .infinity)
                        network(s).frame(maxWidth: .infinity)
                    }
                    .padding(.leading, 15)
                }
            }
            .padding(.horizontal, inset)
            .padding(.vertical, 14)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityLabel(Text(verbatim: card.name + ", " + level.title))
    }

    private var offlineText: String {
        card.lastSeenAt.map { L("srv.offlineSince", Fmt.ago($0)) } ?? L("srv.offline")
    }

    private func meter(_ title: LocalizedStringKey, _ v: Double) -> some View {
        VStack(spacing: 6) {
            HStack(alignment: .firstTextBaseline) {
                Text(title).font(.ub(11.5, .regular, relativeTo: .caption2)).foregroundStyle(Theme.mute)
                Spacer(minLength: 2)
                Text("\(Int(v.rounded()))%").font(.ub(12.5, .medium, relativeTo: .caption)).foregroundStyle(Theme.fg2).monospacedDigit()
            }
            MeterBar(value: v, track: Theme.fg.opacity(0.08)) // the track of the page is lost on a tile
        }
    }

    private func network(_ s: Sample) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            HStack(alignment: .firstTextBaseline) {
                Text("m.net").font(.ub(11.5, .regular, relativeTo: .caption2)).foregroundStyle(Theme.mute)
                Spacer(minLength: 2)
                Text(Fmt.rate(s.rxBps + s.txBps)).font(.ub(12.5, .medium, relativeTo: .caption)).foregroundStyle(Theme.fg2).monospacedDigit().lineLimit(1).minimumScaleFactor(0.7)
            }
            Text("↓ \(Fmt.mb(s.rxBps))  ↑ \(Fmt.mb(s.txBps))")
                .font(.ub(11, .regular, relativeTo: .caption2)).foregroundStyle(Theme.mute).monospacedDigit().lineLimit(1)
        }
    }
}

extension Fmt {
    /// Megabytes per second with a digit after the point, for the two arrows of the network.
    static func mb(_ bytesPerSecond: Double) -> String {
        let v = max(0, bytesPerSecond) / 1_048_576
        return v >= 10 ? String(format: "%.0f", v) : String(format: "%.1f", v)
    }
}
