import LinagerKit
import SwiftUI

/// The menu under the main block. What it holds follows the screen: on the console the way of connecting, on the servers the filter, in both the
/// tree of the folders; on a page of a server the sections of the server in groups. At the bottom: the part of the application, and the theme
/// and the language.
struct ShellMenu: View {
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(\.shellInsets) private var insets

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            if let id = shell.pageID, let card = model.cards.first(where: { $0.id == id }) {
                ServerMenu(card: card)
            } else if shell.section == .settings {
                settingsHead
                Spacer(minLength: 0)
                SectionPicker()
                ToolsRow()
            } else {
                top
                tree
                SectionPicker()
                ToolsRow()
            }
        }
        .padding(.horizontal, 16)
        .padding(.top, insets.top + 10)
        .padding(.bottom, insets.bottom + 10)
        .frame(maxHeight: .infinity, alignment: .top)
    }

    // MARK: top

    private var mode: ConsoleMode {
        let allowed = Records.modes(model)
        return allowed.contains(shell.mode) ? shell.mode : (allowed.first { $0 != .favorites } ?? .favorites)
    }

    @ViewBuilder private var top: some View {
        if shell.section == .console {
            VStack(alignment: .leading, spacing: 6) {
                HStack(spacing: 6) {
                    Caption("menu.mode")
                    Text("· " + mode.titleText).font(.ub(11)).tracking(1).textCase(.uppercase).foregroundStyle(Theme.mute)
                }
                .padding(.horizontal, 2)
                HStack(spacing: 4) {
                    ForEach(Records.modes(model), id: \.self) { m in
                        Button {
                            shell.change { shell.mode = m }
                        } label: {
                            Icon(m.icon, 22)
                                .foregroundStyle(m == mode ? Theme.accentT : Theme.fg2)
                                .frame(maxWidth: .infinity).frame(height: 46)
                                .background(RoundedRectangle(cornerRadius: Theme.rSeg, style: .continuous).fill(m == mode ? Theme.accentSoft : .clear))
                                .contentShape(Rectangle())
                        }
                        .buttonStyle(SoftPress(radius: Theme.rSeg))
                        .accessibilityLabel(Text(m.title))
                        .accessibilityAddTraits(m == mode ? .isSelected : [])
                    }
                }
            }
        } else {
            VStack(alignment: .leading, spacing: 6) {
                Caption("menu.show").padding(.horizontal, 2)
                let t = summarize(model.cards)
                HStack(spacing: 4) {
                    filterCell(.all, "menu.all", t.total, bad: false)
                    filterCell(.problems, "menu.problems", t.problems, bad: t.problems > 0)
                    filterCell(.offline, "menu.offline", t.offline, bad: t.offline > 0)
                }
            }
        }
    }

    private func filterCell(_ f: DashboardFilter, _ title: LocalizedStringKey, _ n: Int, bad: Bool) -> some View {
        let on = shell.filter == f
        return Button {
            shell.change { shell.filter = f }
        } label: {
            VStack(spacing: 2) {
                Text("\(n)").font(.ub(18, .medium)).monospacedDigit().foregroundStyle(f != .all && bad ? Theme.critT : (on ? Theme.accentT : Theme.fg2))
                Text(title).font(.ub(11)).foregroundStyle(on ? Theme.accentT : Theme.fg2).lineLimit(1).minimumScaleFactor(0.8)
            }
            .frame(maxWidth: .infinity).padding(.vertical, 8)
            .background(RoundedRectangle(cornerRadius: Theme.rSeg, style: .continuous).fill(on ? Theme.accentSoft : .clear))
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress(radius: Theme.rSeg))
        .accessibilityAddTraits(on ? .isSelected : [])
    }

    // MARK: the tree of folders

    private var records: [ListRecord] {
        shell.section == .console ? Records.console(model, mode: mode, query: "") : Records.servers(model, filter: shell.filter, query: "")
    }

    private var tree: some View {
        let all = records
        let roots = model.folders.filter { f in f.parentId == nil || !model.folders.contains { $0.id == f.parentId } }
        return VStack(alignment: .leading, spacing: 6) {
            Caption("menu.folders").padding(.horizontal, 2)
            ScrollView {
                VStack(spacing: 2) {
                    node(id: nil, name: L("menu.all"), icon: "layers", depth: 0, count: all.count, hasKids: false)
                    ForEach(roots) { branch($0, depth: 0, all) }
                }
            }
            .scrollIndicators(.hidden)
        }
        .frame(maxHeight: .infinity, alignment: .top)
    }

    private func kids(of f: Folder) -> [Folder] { model.folders.filter { $0.parentId == f.id && $0.id != f.id } }

    private func branch(_ f: Folder, depth: Int, _ all: [ListRecord]) -> AnyView {
        let k = kids(of: f)
        let count = FolderRows.count(items: all, folderOf: \.folder, folders: model.folders, in: f.id)
        return AnyView(
            VStack(spacing: 2) {
                node(id: f.id, name: f.name, icon: "folder", depth: depth, count: count, hasKids: !k.isEmpty)
                if !k.isEmpty && shell.expanded.contains(f.id) && depth < 8 {
                    ForEach(k) { branch($0, depth: depth + 1, all) }
                }
            }
        )
    }

    private func node(id: Int64?, name: String, icon: String, depth: Int, count: Int, hasKids: Bool) -> some View {
        let on = shell.folder == id
        return HStack(spacing: 8) {
            if hasKids, let id {
                Button {
                    withAnimation(Theme.quick) {
                        if shell.expanded.contains(id) { shell.expanded.remove(id) } else { shell.expanded.insert(id) }
                    }
                } label: {
                    Icon("right", 14).foregroundStyle(Theme.mute)
                        .rotationEffect(.degrees(shell.expanded.contains(id) ? 90 : 0))
                        .frame(width: 22, height: 34).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(Text(shell.expanded.contains(id) ? "dash.expanded" : "dash.collapsed"))
            } else {
                Color.clear.frame(width: 22, height: 34)
            }
            Icon(icon, 17).foregroundStyle(on ? Theme.accentT : Theme.fg2)
            Text(name).font(.ub(15, on ? .medium : .regular)).foregroundStyle(on ? Theme.accentT : Theme.fg).lineLimit(1)
            Spacer(minLength: 6)
            Text("\(count)").font(.ub(12.5)).foregroundStyle(Theme.mute).monospacedDigit()
        }
        .padding(.leading, 4 + CGFloat(depth) * 18)
        .padding(.trailing, 10)
        .frame(height: 38)
        .background(RoundedRectangle(cornerRadius: 13, style: .continuous).fill(on ? Theme.accentSoft : .clear))
        .contentShape(Rectangle())
        .onTapGesture {
            shell.change { shell.folder = id }
        }
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(on ? .isSelected : [])
    }

    // MARK: the head of the settings

    private var settingsHead: some View {
        HStack(spacing: 10) {
            Text("Linager").font(.ub(19, .bold)).foregroundStyle(Theme.fg)
            TextBadge(text: model.offline ? L("st.off") : L("settings.connected"), tone: model.offline ? .warn : .ok)
        }
        .padding(.horizontal, 4)
        .padding(.top, 4)
    }
}

/// The part of the application: the console, the servers, the settings.
struct SectionPicker: View {
    @Environment(ShellModel.self) private var shell

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Caption("menu.section").padding(.horizontal, 2)
            HStack(spacing: 4) {
                ForEach(ShellSection.allCases, id: \.self) { s in
                    let on = shell.pageID == nil && shell.section == s
                    Button { shell.go(s) } label: {
                        VStack(spacing: 5) {
                            Icon(s.icon, 20)
                            Text(s.title).font(.ub(11)).lineLimit(1).minimumScaleFactor(0.8)
                        }
                        .foregroundStyle(on ? Theme.accentT : Theme.fg2)
                        .frame(maxWidth: .infinity).padding(.vertical, 9)
                        .background(RoundedRectangle(cornerRadius: Theme.rSeg, style: .continuous).fill(on ? Theme.accentSoft : .clear))
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(SoftPress(radius: Theme.rSeg))
                    .accessibilityAddTraits(on ? .isSelected : [])
                }
            }
        }
    }
}

/// Two buttons at the bottom of the menu: the theme and the language.
struct ToolsRow: View {
    @Environment(\.colorScheme) private var scheme
    @AppStorage("app.theme") private var theme: AppTheme = .system
    @AppStorage("app.language") private var language: AppLanguage = .system

    var body: some View {
        HStack(spacing: 6) {
            tool(icon: scheme == .dark ? "moon" : "sun", title: scheme == .dark ? L("theme.dark") : L("theme.light")) {
                withAnimation(.easeInOut(duration: 0.25)) { theme = scheme == .dark ? .light : .dark }
            }
            tool(icon: "lang", title: language.code.uppercased()) {
                language = language.next
            }
        }
        .padding(.top, 12)
    }

    private func tool(icon: String, title: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack(spacing: 8) {
                Icon(icon, 18)
                Text(title).font(.ub(13))
            }
            .foregroundStyle(Theme.fg2)
            .frame(maxWidth: .infinity).frame(height: 44)
            .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.chip))
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress(radius: 16))
    }
}
