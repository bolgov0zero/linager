import LinagerKit
import SwiftUI

/// The menu of a page of a server: who it is, the sections in their groups (the ones of the desktop application), the way back to the list, the theme and the language.
struct ServerMenu: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell

    private var available: [ServerSection] { shell.page?.available(card, session: model.session) ?? [.overview, .metrics] }

    private let groups: [(LocalizedStringKey, [ServerSection])] = [
        ("srv.group.general", [.overview, .metrics]),
        ("srv.group.system", [.services, .processes, .logs, .updates]),
        ("srv.group.fs", [.files, .disk]),
        ("srv.group.net", [.network, .manage, .firewall, .security, .users]),
        ("srv.group.apps", [.docker, .virt]),
    ]

    @Environment(\.drawerReveal) private var reveal

    /// How whole the menu is: 0 for the icons alone. Everything but the icons and the dot comes with it.
    private var whole: CGFloat { reveal.whole }

    var body: some View {
        let shown = groups.map { g in (title: g.0, items: g.1.filter { available.contains($0) }) }.filter { !$0.items.isEmpty }
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 0) {
                LevelDot(level: levelOf(card)).frame(width: RailRow.column)
                RailLate(line: 0) {
                    HStack(spacing: 9) {
                        Text(card.name).font(.ub(19, .bold)).foregroundStyle(Theme.fg).lineLimit(1)
                        CardMarks(card: card)
                        Text(shortOs(card.os)).font(.ub(13)).foregroundStyle(Theme.mute).lineLimit(1)
                    }
                }
                Spacer(minLength: 0)
            }
            .padding(.top, 4)

            Button { shell.leaveServerMenu() } label: {
                HStack(spacing: 14) {
                    Icon("left", 20).foregroundStyle(Theme.accentT)
                    RailLate(line: 1) { Text("srv.backToList").font(.ub(16.5)).foregroundStyle(Theme.fg).lineLimit(1) }
                    Spacer(minLength: 0)
                }
                .padding(.horizontal, 13).frame(height: 46).contentShape(Rectangle())
            }
            .buttonStyle(SoftPress(radius: 15))
            .accessibilityLabel(Text("srv.backToList"))
            ScrollView {
                VStack(alignment: .leading, spacing: 8) {
                    ForEach(shown.indices, id: \.self) { i in
                        let first = 2 + shown[..<i].reduce(0) { $0 + $1.items.count + 1 }
                        VStack(alignment: .leading, spacing: 1) {
                            RailGroup(title: shown[i].title, line: first)
                            ForEach(Array(shown[i].items.enumerated()), id: \.element) { n, s in
                                RailRow(icon: s.icon, title: s.title, line: first + 1 + n, on: shell.pageSection == s, badge: badge(s)) {
                                    shell.change { shell.pageSection = s }
                                }
                            }
                        }
                    }
                }
            }
            .scrollIndicators(.hidden)
            .frame(maxHeight: .infinity, alignment: .top)

            // two buttons side by side: they have no place in the rail
            ToolsRow()
                .padding(.horizontal, 8)
                .opacity(whole)
                .allowsHitTesting(whole > 0.9)
        }
    }

    /// The number on a row: the packages to update (red when some are for security) and the images of Docker to update.
    private func badge(_ s: ServerSection) -> Chip? {
        let sample = shell.page?.detail?.sample
        switch s {
        case .updates:
            let n = sample?.updates ?? card.sample?.updates ?? 0
            return n > 0 ? Chip(.updates, n: n, tone: (sample?.securityUpdates ?? 0) > 0 ? .crit : .info) : nil
        case .docker:
            let n = sample?.imageUpdates ?? card.sample?.imageUpdates ?? 0
            return n > 0 ? Chip(.images, n: n, tone: .warn) : nil
        default:
            return nil
        }
    }
}

// MARK: the pieces of a menu with a rail

/// How the lines follow one after another when the finger lets go.
private func follow(_ line: Int, dragging: Bool) -> Animation? {
    dragging ? nil : .spring(response: 0.42, dampingFraction: 0.72).delay(Double(line) * 0.014)
}

/// What is not an icon: it fades in and slides to its place.
struct RailLate<Content: View>: View {
    let line: Int
    @ViewBuilder let content: () -> Content
    @Environment(\.drawerReveal) private var reveal

    var body: some View {
        content()
            .opacity(reveal.whole)
            .offset(x: (1 - reveal.whole) * 22)
            .animation(follow(line, dragging: reveal.dragging), value: reveal.whole)
    }
}

/// The name of a group; in the rail a short line stands for it.
struct RailGroup: View {
    let title: LocalizedStringKey
    let line: Int
    @Environment(\.drawerReveal) private var reveal

    var body: some View {
        ZStack(alignment: .leading) {
            RailLate(line: line) { Caption(title).lineLimit(1) }.padding(.horizontal, 10)
            Capsule().fill(Theme.line).frame(width: 24, height: 1.5).padding(.leading, 11)
                .opacity(1 - reveal.whole).animation(follow(line, dragging: reveal.dragging), value: reveal.whole)
                .accessibilityHidden(true)
        }
        .padding(.top, 6).padding(.bottom, 4)
    }
}

/// One line: the icon stays in the rail, the rest comes with the whole menu.
struct RailRow: View {
    /// The width of the column of the icons inside the paddings of the menu.
    static let column: CGFloat = 46

    let icon: String
    let title: LocalizedStringKey
    let line: Int
    let on: Bool
    var badge: Chip?
    /// Something waits on this page.
    var dot = false
    let action: () -> Void

    @Environment(\.drawerReveal) private var reveal
    @Environment(ShellModel.self) private var shell

    /// The colour of the dot in the rail: the one of the number the row has.
    private var railDot: Color {
        switch badge?.tone {
        case .crit: Theme.crit
        case .warn: Theme.warn
        default: Theme.accent
        }
    }

    var body: some View {
        let whole = reveal.whole
        Button(action: action) {
            HStack(spacing: 14) {
                Icon(icon, 20).foregroundStyle(Theme.accentT)
                    .overlay(alignment: .topTrailing) {
                        // in the rail the dot stands at the icon: for a row that waits, and for a row with a number (the number itself comes with the whole menu)
                        if dot || badge != nil { Circle().fill(railDot).frame(width: 7, height: 7).offset(x: 4, y: -3).opacity(1 - whole) }
                    }
                    .keyframeAnimator(initialValue: CGFloat(1), trigger: on ? shell.menuBloom : 0) { icon, scale in
                        icon.scaleEffect(scale)
                    } keyframes: { _ in
                        SpringKeyframe(1.28, duration: 0.18)
                        SpringKeyframe(1, duration: 0.28)
                    }
                RailLate(line: line) { Text(title).font(.ub(16.5, on ? .medium : .regular)).foregroundStyle(on ? Theme.accentT : Theme.fg).lineLimit(1) }
                Spacer(minLength: 8)
                if let badge { RailLate(line: line) { StateChip(chip: badge) } }
                if dot { RailLate(line: line) { Circle().fill(Theme.accent).frame(width: 8, height: 8) } }
            }
            .padding(.horizontal, 13).frame(height: 46)
            // the mark of the line: a square around the icon in the rail, the whole line in the whole menu
            .background(alignment: .leading) {
                GeometryReader { geo in
                    RoundedRectangle(cornerRadius: 15, style: .continuous).fill(on ? Theme.accentSoft : .clear)
                        .frame(width: 44 + max(0, geo.size.width - 44) * whole)
                        .offset(x: 1 - whole)
                        .animation(follow(line, dragging: reveal.dragging), value: whole)
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress(radius: 15))
        .accessibilityLabel(Text(title))
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}
