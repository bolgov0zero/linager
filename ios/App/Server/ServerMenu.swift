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
        ("srv.group.apps", [.docker]),
    ]

    @Environment(\.drawerReveal) private var reveal

    /// How whole the menu is: 0 for the icons alone. Everything but the icons and the dot comes with it.
    private var whole: CGFloat { reveal.whole }
    /// The width of the column of the icons inside the paddings of the menu.
    private static let column: CGFloat = 46

    /// When the finger lets go, the lines follow one after another.
    private func follow(_ line: Int) -> Animation? {
        reveal.dragging ? nil : .spring(response: 0.42, dampingFraction: 0.72).delay(Double(line) * 0.014)
    }

    /// What is not an icon: it fades in and slides to its place.
    private func late<Content: View>(_ line: Int, @ViewBuilder _ content: () -> Content) -> some View {
        content()
            .opacity(whole)
            .offset(x: (1 - whole) * 22)
            .animation(follow(line), value: whole)
    }

    var body: some View {
        let shown = groups.map { g in (title: g.0, items: g.1.filter { available.contains($0) }) }.filter { !$0.items.isEmpty }
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 0) {
                LevelDot(level: levelOf(card)).frame(width: Self.column)
                late(0) {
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
                    late(1) { Text("srv.backToList").font(.ub(16.5)).foregroundStyle(Theme.fg).lineLimit(1) }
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
                            // the name of a group; in the rail a short line stands for it
                            ZStack(alignment: .leading) {
                                late(first) { Caption(shown[i].title).lineLimit(1) }.padding(.horizontal, 10)
                                Capsule().fill(Theme.line).frame(width: 24, height: 1.5).padding(.leading, 11)
                                    .opacity(1 - whole).animation(follow(first), value: whole)
                                    .accessibilityHidden(true)
                            }
                            .padding(.top, 6).padding(.bottom, 4)
                            ForEach(Array(shown[i].items.enumerated()), id: \.element) { n, s in row(s, line: first + 1 + n) }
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

    private func row(_ s: ServerSection, line: Int) -> some View {
        let on = shell.pageSection == s
        return Button {
            shell.change { shell.pageSection = s }
        } label: {
            HStack(spacing: 14) {
                Icon(s.icon, 20).foregroundStyle(Theme.accentT)
                    .keyframeAnimator(initialValue: CGFloat(1), trigger: on ? shell.menuBloom : 0) { icon, scale in
                        icon.scaleEffect(scale)
                    } keyframes: { _ in
                        SpringKeyframe(1.28, duration: 0.18)
                        SpringKeyframe(1, duration: 0.28)
                    }
                late(line) { Text(s.title).font(.ub(16.5, on ? .medium : .regular)).foregroundStyle(on ? Theme.accentT : Theme.fg).lineLimit(1) }
                Spacer(minLength: 8)
                if let n = badge(s) { late(line) { StateChip(chip: n) } }
            }
            .padding(.horizontal, 13).frame(height: 46)
            // the mark of the section: a square around the icon in the rail, the whole line in the whole menu
            .background(alignment: .leading) {
                GeometryReader { geo in
                    RoundedRectangle(cornerRadius: 15, style: .continuous).fill(on ? Theme.accentSoft : .clear)
                        .frame(width: 44 + max(0, geo.size.width - 44) * whole)
                        .offset(x: 1 - whole)
                        .animation(follow(line), value: whole)
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress(radius: 15))
        .accessibilityLabel(Text(s.title))
        .accessibilityAddTraits(on ? .isSelected : [])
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
