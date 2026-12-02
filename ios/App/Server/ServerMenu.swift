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

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 9) {
                LevelDot(level: levelOf(card))
                Text(card.name).font(.ub(19, .bold)).foregroundStyle(Theme.fg).lineLimit(1)
                CardMarks(card: card)
                Text(shortOs(card.os)).font(.ub(13)).foregroundStyle(Theme.mute).lineLimit(1)
            }
            .padding(.horizontal, 4).padding(.top, 4)

            Button { shell.closePage(keepMenu: true) } label: {
                HStack(spacing: 14) {
                    Icon("left", 20).foregroundStyle(Theme.accentT)
                    Text("srv.backToList").font(.ub(16.5)).foregroundStyle(Theme.fg)
                    Spacer()
                }
                .padding(.horizontal, 12).frame(height: 46).contentShape(Rectangle())
            }
            .buttonStyle(SoftPress(radius: 15))
            ScrollView {
                VStack(alignment: .leading, spacing: 8) {
                    ForEach(groups.indices, id: \.self) { i in
                        let items = groups[i].1.filter { available.contains($0) }
                        if !items.isEmpty {
                            VStack(alignment: .leading, spacing: 1) {
                                Caption(groups[i].0).padding(.horizontal, 2).padding(.top, 6).padding(.bottom, 4)
                                ForEach(items, id: \.self) { row($0) }
                            }
                        }
                    }
                }
            }
            .scrollIndicators(.hidden)
            .frame(maxHeight: .infinity, alignment: .top)

            ToolsRow()
        }
    }

    private func row(_ s: ServerSection) -> some View {
        let on = shell.pageSection == s
        return Button {
            shell.change { shell.pageSection = s }
        } label: {
            HStack(spacing: 14) {
                Icon(s.icon, 20).foregroundStyle(Theme.accentT)
                Text(s.title).font(.ub(16.5, on ? .medium : .regular)).foregroundStyle(on ? Theme.accentT : Theme.fg)
                Spacer(minLength: 8)
                if let n = badge(s) { StateChip(chip: n) }
            }
            .padding(.horizontal, 12).frame(height: 46)
            .background(RoundedRectangle(cornerRadius: 15, style: .continuous).fill(on ? Theme.accentSoft : .clear))
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress(radius: 15))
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
