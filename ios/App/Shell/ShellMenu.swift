import LinagerKit
import SwiftUI

/// The menu under the main block. What it holds follows the screen: on the console and on the servers the tree of the folders (the favorites
/// of the console: how many of each kind there are), under it the way of connecting or the filter; in the Settings their pages; on a page of a
/// server the sections of the server in groups. At the bottom: the part of the application, and the theme and the language. The menus of the
/// Settings and of a server may be open as their icons alone.
struct ShellMenu: View {
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(\.shellInsets) private var insets
    @Environment(\.drawerReveal) private var reveal

    var body: some View {
        // The menu of the application lies still at the bottom; on a page of a server its sections lie over it and slide away to
        // the left, under the main block.
        let card = shell.pageID.flatMap { id in model.cards.first { $0.id == id } }
        GeometryReader { geo in
            ZStack(alignment: .topLeading) {
                Group {
                    if shell.section == .settings {
                        // its left edge is the edge of the main block: the icons travel with it
                        SettingsMenu(underPage: card != nil)
                            .padding(.horizontal, 8)
                            .padding(.top, insets.top + 10)
                            .padding(.bottom, insets.bottom + 10)
                            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
                            .offset(x: card == nil ? reveal.full - reveal.shift : 0)
                    } else {
                        panel {
                            if shell.section == .console && mode == .favorites { FavoritesCount() } else { tree }
                            top
                            SectionPicker(underPage: card != nil)
                            ToolsRow()
                        }
                    }
                }
                .allowsHitTesting(card == nil)
                .accessibilityHidden(card != nil)
                if let card {
                    // its left edge is the edge of the main block (the icons travel with it); one more swipe sends it on to the left
                    ServerMenu(card: card)
                        .padding(.horizontal, 8)
                        .padding(.top, insets.top + 10)
                        .padding(.bottom, insets.bottom + 10)
                        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
                        .background(Theme.menu)
                        .offset(x: reveal.full - reveal.shift - shell.serverSlide * geo.size.width)
                        .transition(.opacity)
                }
            }
            // the menu fades as one picture while the drawer opens: the layer under must not show through the one over it
            .compositingGroup()
        }
    }

    private func panel<Content: View>(@ViewBuilder _ content: () -> Content) -> some View {
        VStack(alignment: .leading, spacing: 12) { content() }
            .padding(.horizontal, 16)
            .padding(.top, insets.top + 10)
            .padding(.bottom, insets.bottom + 10)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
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
                            if m != mode { Haptics.choose() }
                            shell.change { shell.mode = m }
                        } label: {
                            Icon(m.icon, 22)
                                .foregroundStyle(m == mode ? Theme.accentT : Theme.fg2)
                                .frame(maxWidth: .infinity).frame(height: 46)
                                .background(RoundedRectangle(cornerRadius: Theme.rSeg, style: .continuous).fill(m == mode ? Theme.accentSoft : .clear))
                                .modifier(QSPulse(on: m == .assistant && m != mode && model.quickSupportUnseen, radius: Theme.rSeg))
                                .overlay(alignment: .topTrailing) {
                                    if m == .assistant && !model.quickSupport.isEmpty { QSMark().padding(3) }
                                }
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
            if !on { Haptics.choose() }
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
        let roots = model.folders.filter { f in (f.parentId == nil || !model.folders.contains { $0.id == f.parentId }) && shows(f, all) }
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

    /// Someone who does not manage the folders sees only the ones with something in this list: an operator may know a folder for a
    /// web resource alone, which says nothing among the devices.
    private func shows(_ f: Folder, _ all: [ListRecord]) -> Bool {
        (model.session?.role ?? "admin") == "admin" || FolderRows.count(items: all, folderOf: \.folder, folders: model.folders, in: f.id) > 0
    }

    private func branch(_ f: Folder, depth: Int, _ all: [ListRecord]) -> AnyView {
        let k = kids(of: f).filter { shows($0, all) }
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
}

/// How many of each kind the favorites of the console hold, in the place of the tree of the folders (the list keeps the folders itself).
struct FavoritesCount: View {
    @Environment(AppModel.self) private var model

    private struct Line: Identifiable {
        let id: ConsoleMode
        let count: Int
    }

    var body: some View {
        let records = Records.console(model, mode: .favorites, query: "")
        // the computers of Quick Support stand in the favorites too, while they are connected
        let quick = model.quickSupport.count
        let lines = Records.modes(model).filter { $0 != .favorites }.map { m in
            Line(id: m, count: m == .web ? records.filter { $0.web != nil }.count
                : records.filter { $0.kind == m.kind }.count + (m == .assistant ? quick : 0))
        }
        let total = records.count + quick
        let online = records.filter { $0.card?.online ?? $0.web?.online ?? false }.count + quick
        let most = max(1, lines.map(\.count).max() ?? 1)
        return ScrollView {
            VStack(alignment: .leading, spacing: 0) {
                Caption("menu.favorites").padding(.horizontal, 2)
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text("\(total)").font(.ub(34, .bold)).foregroundStyle(Theme.fg).monospacedDigit()
                    Text("menu.favorites.records").font(.ub(13)).foregroundStyle(Theme.mute)
                }
                .padding(.horizontal, 4).padding(.top, 6).padding(.bottom, 8)
                .accessibilityElement(children: .combine)
                ForEach(lines) { line in
                    HStack(spacing: 10) {
                        Icon(line.id.icon, 18).foregroundStyle(Theme.accentT)
                        VStack(spacing: 5) {
                            HStack {
                                Text(line.id.title).font(.ub(15)).foregroundStyle(Theme.fg)
                                Spacer(minLength: 8)
                                Text("\(line.count)").font(.ub(13)).foregroundStyle(Theme.mute).monospacedDigit()
                            }
                            GeometryReader { geo in
                                Capsule().fill(Theme.chip)
                                    .overlay(alignment: .leading) { Capsule().fill(Theme.accent).frame(width: geo.size.width * CGFloat(line.count) / CGFloat(most)) }
                            }
                            .frame(height: 4)
                        }
                    }
                    .padding(.horizontal, 4).padding(.vertical, 8)
                    .accessibilityElement(children: .combine)
                }
                HStack(spacing: 6) {
                    cell(online, "menu.favorites.online", Theme.okT)
                    cell(total - online, "menu.favorites.offline", total > online ? Theme.critT : Theme.fg)
                }
                .padding(.top, 10)
            }
        }
        .scrollIndicators(.hidden)
        .frame(maxHeight: .infinity, alignment: .top)
    }

    private func cell(_ n: Int, _ title: LocalizedStringKey, _ tint: Color) -> some View {
        VStack(spacing: 2) {
            Text("\(n)").font(.ub(17, .medium)).foregroundStyle(tint).monospacedDigit()
            Text(title).font(.ub(11)).foregroundStyle(Theme.fg2)
        }
        .frame(maxWidth: .infinity).padding(.vertical, 9)
        .background(RoundedRectangle(cornerRadius: Theme.rSeg, style: .continuous).fill(Theme.chip))
        .accessibilityElement(children: .combine)
    }
}

/// The menu of the Settings: the application, and for an administrator the server (its updates, with a dot when something waits). Open by a
/// short swipe it shows its icons alone, as the menu of a server.
struct SettingsMenu: View {
    /// A page of a server lies over the Settings: this menu is under the sections of the server.
    var underPage = false
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(\.drawerReveal) private var reveal

    private struct Entry: Identifiable {
        let page: SettingsPage?
        let icon: String
        let title: LocalizedStringKey
        var dot = false
        var id: String { icon }
    }

    var body: some View {
        // under the sections of a server it is whole, whatever stands over it
        let whole: CGFloat = underPage ? 1 : reveal.whole
        let app = [Entry(page: nil, icon: "sliders", title: "menu.settings.main"), Entry(page: .profile, icon: "user", title: "prof.title"), Entry(page: .servers, icon: "server", title: "srv.title"), Entry(page: .keyboard, icon: "kbd", title: "kbd.title"), Entry(page: .assistant, icon: "buoy", title: "kind.assistant"), Entry(page: .ddns, icon: "globe", title: "ddns.title")]
        let server = model.session?.role == "admin" ? [
            Entry(page: .users, icon: "users", title: "users.title"),
            Entry(page: .snippets, icon: "code", title: "snip.title"),
            Entry(page: .access, icon: "shieldok", title: "acc.title", dot: shell.access.dirty),
            Entry(page: .devices, icon: "phone", title: "dev.title", dot: shell.devices.waiting > 0),
            Entry(page: .warnings, icon: "alert", title: "warn.title", dot: shell.warnings.dirty),
            Entry(page: .health, icon: "servercog", title: "health.title", dot: shell.health.needsLook),
            Entry(page: .updates, icon: "update", title: "upd.title", dot: shell.updates.needsLook),
            Entry(page: .journal, icon: "log", title: "audit.title"),
        ] : []
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 0) {
                Circle().fill(model.offline ? Theme.warn : Theme.ok).frame(width: 9, height: 9).frame(width: RailRow.column).accessibilityHidden(true)
                RailLate(line: 0) {
                    HStack(spacing: 10) {
                        Text("Linager").font(.ub(19, .bold)).foregroundStyle(Theme.fg)
                        TextBadge(text: model.offline ? L("st.off") : L("settings.connected"), tone: model.offline ? .warn : .ok)
                    }
                }
                Spacer(minLength: 0)
            }
            .padding(.top, 4)

            ScrollView {
                VStack(alignment: .leading, spacing: 1) {
                    RailGroup(title: "menu.settings.app", line: 1)
                    rows(app, from: 2)
                    if !server.isEmpty {
                        RailGroup(title: "menu.settings.server", line: 2 + app.count)
                        rows(server, from: 3 + app.count)
                    }
                }
            }
            .scrollIndicators(.hidden)
            .frame(maxHeight: .infinity, alignment: .top)

            // they have no place in the rail
            VStack(spacing: 12) {
                SectionPicker(underPage: underPage)
                ToolsRow()
            }
            .padding(.horizontal, 8)
            .opacity(whole)
            .allowsHitTesting(whole > 0.9)
        }
        .environment(\.drawerReveal, underPage ? DrawerReveal(shift: reveal.full, full: reveal.full, rail: reveal.rail) : reveal)
    }

    private func rows(_ entries: [Entry], from line: Int) -> some View {
        ForEach(Array(entries.enumerated()), id: \.element.id) { n, e in
            let on = isOn(e.page)
            RailRow(icon: e.icon, title: e.title, line: line + n, on: on, dot: e.dot) {
                if !on { Haptics.choose() }
                shell.change { shell.settingsPage = e.page }
            }
        }
    }

    /// The pages the list leads to (the keys, the page about the application) belong to "Main".
    private func isOn(_ page: SettingsPage?) -> Bool {
        guard let page else { return shell.settingsPage.map { !(SettingsPage.server + [.profile, .servers, .keyboard, .assistant, .ddns]).contains($0) } ?? true }
        return shell.settingsPage == page
    }
}

/// The part of the application: the console, the servers, the settings.
struct SectionPicker: View {
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    /// The picker lies under the sections of a server: it shows what it will show when they have slid away.
    var underPage = false

    var body: some View {
        VStack(alignment: .leading, spacing: 6) {
            Caption("menu.section").padding(.horizontal, 2)
            HStack(spacing: 4) {
                ForEach(ShellSection.allowed(model), id: \.self) { s in
                    let on = (shell.pageID == nil || underPage) && shell.section == s
                    // the console is not on the screen: its button says that a computer of Quick Support is connected
                    let marked = s == .console && !on && !model.quickSupport.isEmpty
                    Button {
                        if !on { Haptics.choose() }
                        shell.go(s)
                    } label: {
                        VStack(spacing: 5) {
                            Icon(s.icon, 20)
                            Text(s.title).font(.ub(11)).lineLimit(1).minimumScaleFactor(0.8)
                        }
                        .foregroundStyle(on ? Theme.accentT : Theme.fg2)
                        .frame(maxWidth: .infinity).padding(.vertical, 9)
                        .background(RoundedRectangle(cornerRadius: Theme.rSeg, style: .continuous).fill(on ? Theme.accentSoft : .clear))
                        .modifier(QSPulse(on: marked && model.quickSupportUnseen, radius: Theme.rSeg))
                        .overlay(alignment: .topTrailing) { if marked { QSMark().padding(3) } }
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
                Haptics.choose()
                withAnimation(.easeInOut(duration: 0.25)) { theme = scheme == .dark ? .light : .dark }
            }
            tool(icon: "lang", title: language.code.uppercased()) {
                Haptics.choose()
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
