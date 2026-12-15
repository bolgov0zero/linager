import LinagerKit
import SwiftUI

/// The part of the application that is open once a person is signed in: the main block and the menu under it, and everything that opens over them
/// (the connections: the terminal, the remote screen, a web resource; and the dock of the minimized ones).
struct Shell: View {
    @Environment(AppModel.self) private var model
    @State private var shell = ShellModel()
    @State private var selection = Selection()
    @State private var toaster = Toaster()

    var body: some View {
        @Bindable var shell = shell
        @Bindable var connections = shell.connections
        // on the page of a server and in the Settings the menu has a rail of icons; on the page of a server one more swipe slides its sections
        // away and uncovers the menu of the application that lies under them
        Drawer(open: $shell.menuOpen, compact: $shell.menuCompact, swipe: !selection.on && !connections.dockOpen,
               rail: shell.hasRail ? ShellModel.menuRail : nil,
               deeper: shell.pageID == nil ? nil : DrawerDeeper(move: { shell.serverSlide = $0 }, end: { shell.leaveServerMenu($0) }),
               back: shell.back == nil ? nil : { shell.backNow() }, onWhole: { shell.menuBloom += 1 }) {
            ShellMenu()
        } main: {
            // the dock of the minimized connections lies on the main block (the menu slides it aside with everything else)
            ShellMain().overlayPreferenceValue(BottomBarKey.self) { bar in
                ConnectionDock(hidden: bar || selection.on)
            }
        }
        .popHost()
        .overlay { ToastLayer().environment(toaster) }
        .background(Theme.menu.ignoresSafeArea())
        .fullScreenCover(item: $connections.active) { c in ConnectionCover(connection: c, arriving: connections.arriving) }
        .sheet(item: $shell.rdpLogin, onDismiss: {
            // the cover comes after the form is gone (two presentations at once do not work)
            if let p = shell.rdpPending { shell.rdpPending = nil; shell.connections.open(.rdp(p.card, p.params)) }
        }) { card in
            RdpLoginSheet(card: card) { params in
                shell.rdpPending = ShellModel.RdpTarget(card: card, params: params)
                shell.rdpLogin = nil
            }
        }
        .sheet(item: $shell.pendingName, onDismiss: { shell.pendingRun = nil }) { req in
            NameConfirmSheet(request: req) {
                let run = shell.pendingRun
                Task { await run?() }
            }
        }
        .task { model.startLive() }
        // a server was opened, added, forgotten: the person is told when the main screen is there
        .onChange(of: model.notice, initial: true) { _, notice in
            guard let notice else { return }
            toaster.show(notice.words)
            model.notice = nil
        }
        // the section of the menu and the selection are for one place: leaving it ends them
        .onChange(of: shell.section) { selection.end() }
        .onChange(of: shell.mode) { selection.end() }
        .onChange(of: shell.filter) { selection.end() }
        .onChange(of: shell.folder) { selection.end() }
        .onChange(of: shell.pageID) { selection.end() }
        .onChange(of: shell.pageSection) { selection.end() }
        .onChange(of: shell.settingsPage) { selection.end() }
        .onChange(of: shell.menuOpen) { _, open in if open { shell.connections.dockOpen = false } }
        // last, so that what is presented over the shell (the terminal, the web, the sheets) gets the same environment as the shell itself
        .environment(shell)
        .environment(selection)
        .environment(toaster)
        .environment(\.shellInsets, ShellInsets.window)
    }
}

/// What is on the main block: a page of a server, or one of the three parts.
struct ShellMain: View {
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(Selection.self) private var selection

    var body: some View {
        let card = shell.pageID.flatMap { id in model.cards.first { $0.id == id } }
        ZStack {
            // the screen of the section stays under the page of a server: the way back shows it, as it was left
            ZStack {
                switch shell.section {
                case .console: ConsoleScreen().transition(.opacity)
                case .servers: ServersScreen().transition(.opacity)
                case .settings: SettingsScreen().transition(.opacity)
                }
            }
            .modifier(BackUnder(covered: card != nil))
            if let card {
                ServerPageView(card: card)
                    .modifier(BackPage())
                    .id(card.id)
                    .transition(.opacity)
            }
        }
        .animation(Theme.quick, value: shell.pageID)
        .animation(Theme.quick, value: shell.section)
        // VoiceOver goes back by its own gesture: there is no button for it
        .accessibilityAction(.escape) { shell.back?() }
        // a tap anywhere outside the panel of actions ends the select mode (the menu of the panel is over this view and takes its own taps)
        .contentShape(Rectangle())
        .simultaneousGesture(SpatialTapGesture(coordinateSpace: .global).onEnded { selection.tapped(at: $0.location) })
        // a part or a page that the account does not have (a remembered one, a changed access) is left at once
        .onChange(of: ShellSection.allowed(model), initial: true) { _, allowed in
            if !allowed.contains(shell.section) { shell.section = allowed[0] }
            if shell.pageID != nil && !model.hasDevices { shell.closePage() }
        }
        // the server of the open page went from the dashboard: back to the list
        .onChange(of: model.cards.map(\.id)) { _, ids in
            if let id = shell.pageID, !ids.contains(id) { shell.closePage() }
        }
    }
}

// MARK: header

/// The head of a screen: the icon and the name of the screen with a note of the state, and at the right what the screen offers (the search; "Done"
/// while records are picked) and the button of the menu. There is no button of the way back: a swipe to the right goes back.
struct ScreenHeader<Title: View, Trailing: View>: View {
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(Selection.self) private var selection
    @Environment(\.shellInsets) private var insets

    let icon: String?
    let title: Title
    let trailing: Trailing
    /// The name of the open server stands over the title when the phone has several servers (a page of a device does not name it).
    let showsServer: Bool

    init(icon: String?, showsServer: Bool = true, @ViewBuilder title: () -> Title, @ViewBuilder trailing: () -> Trailing) {
        self.icon = icon
        self.showsServer = showsServer
        self.title = title()
        self.trailing = trailing()
    }

    private var eyebrow: Bool { showsServer && model.servers.count > 1 }

    /// A computer of Quick Support is connected: its mark takes the corner of the button of the menu, where the dot of the problems
    /// stands otherwise.
    private var quickSupportMarked: Bool { !model.quickSupport.isEmpty }

    /// A list that shows the computers of Quick Support is on the screen (the Assistant or the favourites).
    private var quickSupportOnScreen: Bool {
        shell.section == .console && shell.pageID == nil && (shell.mode == .assistant || shell.mode == .favorites)
    }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if eyebrow {
                ServerEyebrow().padding(.leading, 20).padding(.top, insets.top + 6)
            }
            row
        }
    }

    private var row: some View {
        HStack(spacing: 6) {
            if let icon {
                Icon(icon, 26).foregroundStyle(Theme.accent)
            }
            title.layoutPriority(1)
            Spacer(minLength: 4)
            if selection.on && selection.multi {
                // the end of the pick: a check
                Button { selection.end() } label: {
                    Icon("check", 22).foregroundStyle(Theme.onAccent)
                        .frame(width: 52, height: 44)
                        .background(Capsule(style: .continuous).fill(Theme.accent))
                        .contentShape(Capsule())
                }
                .buttonStyle(SoftPress(radius: 22))
                .padding(.trailing, 4)
                .accessibilityLabel(Text("common.done"))
                .transition(.scale(scale: 0.9).combined(with: .opacity))
            } else {
                trailing
            }
            Button { shell.openMenu() } label: {
                Icon("menu", 22)
                    .foregroundStyle(Theme.fg2)
                    .frame(width: 44, height: 44)
                    .modifier(QSPulse(on: quickSupportMarked && !quickSupportOnScreen && model.quickSupportUnseen, radius: 22))
                    .overlay(alignment: .topTrailing) {
                        if quickSupportMarked {
                            QSMark().padding(.top, 4).padding(.trailing, 2)
                        } else if summarize(model.cards).problems > 0 {
                            Circle().fill(Theme.crit).frame(width: 8, height: 8).overlay(Circle().stroke(Theme.bg, lineWidth: 2)).padding(.top, 9).padding(.trailing, 9)
                        }
                    }
                    .contentShape(Circle())
            }
            .buttonStyle(SoftPress(radius: 22))
            .accessibilityLabel(Text("menu.open"))
        }
        .animation(Theme.snap, value: selection.on)
        .padding(.leading, 18)
        .padding(.trailing, 8)
        .padding(.top, eyebrow ? 2 : insets.top + 6)
        .padding(.bottom, 4)
    }
}

/// The name of a screen in the big face with a note after it.
struct ScreenTitle: View {
    let text: String
    var note: String = ""

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            Text(text).font(.ub(30, .bold, relativeTo: .largeTitle)).tracking(-0.6).foregroundStyle(Theme.fg).lineLimit(1).minimumScaleFactor(0.7)
            if !note.isEmpty {
                Text(note).font(.ub(14, .regular, relativeTo: .subheadline)).foregroundStyle(Theme.mute).lineLimit(1)
            }
        }
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isHeader)
    }
}

/// The search of a list: a pill under the head.
struct SearchBar: View {
    @Binding var text: String
    let prompt: LocalizedStringKey
    var close: () -> Void
    @FocusState private var focused: Bool

    var body: some View {
        HStack(spacing: 10) {
            Icon("search", 18).foregroundStyle(Theme.mute)
            TextField("", text: $text, prompt: Text(prompt).foregroundStyle(Theme.mute))
                .font(.ub(16))
                .foregroundStyle(Theme.fg)
                .tint(Theme.accent)
                .focused($focused)
                .submitLabel(.search)
                .autocorrectionDisabled()
                .textInputAutocapitalization(.never)
            if !text.isEmpty {
                Button { text = "" } label: { Icon("x", 16).foregroundStyle(Theme.mute) }.buttonStyle(.plain).accessibilityLabel(Text("common.clear"))
            }
            Button("common.cancel") { close() }
                .font(.ub(15))
                .foregroundStyle(Theme.accentT)
                .buttonStyle(.plain)
        }
        .padding(.horizontal, 14)
        .frame(height: 44)
        .background(Capsule(style: .continuous).fill(Theme.chip))
        .padding(.horizontal, 14)
        .padding(.bottom, 6)
        .onAppear { focused = true }
        .transition(.move(edge: .top).combined(with: .opacity))
    }
}

/// The search button of a head.
struct SearchButton: View {
    @Environment(ShellModel.self) private var shell

    var body: some View {
        IconButton(icon: "search", label: "ui.search", on: shell.searching) {
            withAnimation(Theme.snap) {
                shell.searching.toggle()
                if !shell.searching { shell.query = "" }
            }
        }
    }
}

// MARK: lists

/// The head of a folder in a list: its name, how many records it holds, a chevron. A tap folds it.
struct GroupHead: View {
    let name: String
    let count: Int
    let depth: Int
    let open: Bool
    let toggle: () -> Void

    var body: some View {
        Button(action: toggle) {
            HStack(spacing: 8) {
                if depth > 0 { Icon("folder", 14).foregroundStyle(Theme.mute) }
                Text(name)
                    .font(.ub(depth == 0 ? 17 : 14.5, depth == 0 ? .bold : .medium, relativeTo: .headline))
                    .foregroundStyle(depth == 0 ? Theme.fg : Theme.fg2)
                    .lineLimit(1)
                Text("\(count)").font(.ub(13, .regular, relativeTo: .footnote)).foregroundStyle(Theme.mute).monospacedDigit()
                Spacer(minLength: 8)
                Icon("down", 16).foregroundStyle(Theme.mute).rotationEffect(.degrees(open ? 0 : -90))
            }
            .padding(.leading, 20 + CGFloat(depth) * 16)
            .padding(.trailing, 20)
            .padding(.top, depth == 0 ? 20 : 12)
            .padding(.bottom, 6)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(Text(verbatim: name + ", \(count)"))
        .accessibilityValue(Text(LocalizedStringKey(open ? "dash.expanded" : "dash.collapsed")))
        .accessibilityAddTraits(.isHeader)
    }
}

/// A scrolling list with the pull to refresh.
struct RecordScroll<Content: View>: View {
    @Environment(AppModel.self) private var model
    var bottom: CGFloat = 40
    @ViewBuilder let content: () -> Content

    var body: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 0) {
                content()
            }
            .padding(.bottom, bottom)
        }
        .scrollIndicators(.hidden)
        .scrollDismissesKeyboard(.immediately)
        .refreshable { await model.refresh() }
    }
}

/// What a screen says when it has nothing to list.
struct EmptyNote: View {
    let icon: String
    let title: LocalizedStringKey
    var text: LocalizedStringKey?
    var action: (LocalizedStringKey, () -> Void)?

    var body: some View {
        VStack(spacing: 10) {
            Icon(icon, 40).foregroundStyle(Theme.mute)
            Text(title).font(.ub(18, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg).multilineTextAlignment(.center)
            if let text { Text(text).font(.ub(14)).foregroundStyle(Theme.mute).multilineTextAlignment(.center) }
            if let action {
                Button(action: action.1) {
                    Text(action.0).font(.ub(15, .medium)).foregroundStyle(Theme.accentT).padding(.horizontal, 18).frame(height: 44).background(Capsule().fill(Theme.chip))
                }
                .buttonStyle(.plain)
                .padding(.top, 6)
            }
        }
        .frame(maxWidth: .infinity)
        .padding(.horizontal, 30)
        .padding(.top, 70)
    }
}

/// "No connection to the server": what is shown comes from the last answer.
struct OfflineNote: View {
    let since: Date?

    var body: some View {
        HStack(spacing: 10) {
            Icon("alert", 18).foregroundStyle(Theme.warnT)
            Text(since.map { L("dash.offline.since", Fmt.time($0)) } ?? L("dash.offline.retry"))
                .font(.ub(13.5)).foregroundStyle(Theme.warnT)
            Spacer(minLength: 0)
        }
        .padding(.horizontal, 14).padding(.vertical, 10)
        .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.warnS))
        .padding(.horizontal, 14).padding(.top, 6)
    }
}
