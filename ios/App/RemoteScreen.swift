import LinagerKit
import SwiftUI

/// The screen of a computer in the Assistant: the picture in landscape, the panel of buttons at the top that folds into a button that can be
/// moved, the keyboard.
struct RemoteScreen: View {
    let connection: LiveConnection
    let card: ServerCard
    /// The remote desktop (RDP) instead of the Assistant: how to sign in to the computer. The screen is the same.
    var rdp: RdpParams?
    /// The Windows session the Assistant looks at.
    var session = "console"

    var body: some View {
        if let remote = connection.remote {
            RemoteScreenBody(connection: connection, remote: remote, card: card, rdp: rdp, session: session).popHost()
        }
    }
}

private struct RemoteScreenBody: View {
    /// What stays while the screen is minimized: the connection, the picture, how the panel stood.
    let connection: LiveConnection
    let remote: RemoteModel
    let card: ServerCard
    var rdp: RdpParams?
    var session = "console"
    @Environment(PopCenter.self) private var pop
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @Environment(\.minimizeConnection) private var minimize
    @Environment(VaultModel.self) private var vault
    @Environment(LockModel.self) private var lock
    @AppStorage("remote.zoom") private var zoom: RemoteZoom = .fit
    @AppStorage("remote.touch") private var touch: RemoteTouchMode = .direct
    @AppStorage("remote.stats") private var showStats = true
    @AppStorage("remote.debug") private var debugInput = false
    private var folded: Bool {
        get { connection.folded }
        nonmutating set { connection.folded = newValue }
    }
    private var autoFolded: Bool {
        get { connection.autoFolded }
        nonmutating set { connection.autoFolded = newValue }
    }
    private var keyboardWanted: Bool {
        get { connection.keyboardWanted }
        nonmutating set { connection.keyboardWanted = newValue }
    }
    private var fab: CGPoint? {
        get { connection.fab }
        nonmutating set { connection.fab = newValue }
    }
    private var selectMode: Bool {
        get { connection.selectMode }
        nonmutating set { connection.selectMode = newValue }
    }
    @State private var dragStart: CGPoint?
    @State private var showTyping = false
    /// A file of the phone to send to the computer: the system picker, then the sheet with the folders.
    @State private var importing = false
    @State private var dropFiles: DropFiles?
    /// The panel and the button it folds into share the shape: the capsule gathers into the circle and opens from it.
    @Namespace private var fold
    private let foldAnimation = Animation.spring(response: 0.46, dampingFraction: 0.84)
    /// The phone has turned to landscape. The connection starts and the picture shows only then, so the turn is not a jerk of a live picture.
    @State private var turned = false
    @State private var openMenu: PanelMenu?
    /// The question before the keyboard and the mouse of the computer are blocked.
    @State private var askLock = false
    @State private var capsule: CGRect = .zero
    @State private var buttonFrames: [PanelMenu: CGRect] = [:]
    @State private var menuHeight: CGFloat = 0
    /// The menu is drawn open (it grows from its button when this turns on and shrinks back when it turns off).
    @State private var menuOn = false

    var body: some View {
        GeometryReader { geo in
            ZStack(alignment: .topLeading) {
                Color.black.ignoresSafeArea()
                // the view and its keys outlive this screen: they speak to the connection, not to the state of the screen
                RemoteSurface(connection: connection, model: remote, zoom: zoom, touch: touch, select: selectMode, keyboard: keyboardWanted, keyBar: { [remote, hide = Self.keyboardHider(connection)] in
                    UIKitAccessory.make(for: remote, onHide: hide)
                }, fullSet: { [remote, hide = Self.keyboardHider(connection)] in
                    FullSetInputView(host: RemoteKeyHost(remote: remote, onHide: hide))
                }, fullOpen: remote.fullKeys)
                .ignoresSafeArea()
                // the picture comes out of a soft blur and a little smaller; the black "connecting" cover fades at the same time
                .opacity(revealed ? 1 : 0)
                .scaleEffect(revealed ? 1 : 0.94)
                .blur(radius: revealed ? 0 : 14)

                overlays(geo)
                panel(geo)
                dropdown(geo)
                foldedButton(geo)
            }
            .coordinateSpace(name: "remote")
            .animation(.smooth(duration: 0.6), value: revealed)
            .onChange(of: geo.size.width > geo.size.height) { _, landscape in
                if landscape { markTurned(after: .milliseconds(450)) }
            }
        }
        .statusBarHidden(true)
        .persistentSystemOverlays(.hidden)
        .onAppear { Orientation.landscape() }
        .onDisappear { Orientation.portrait() }
        // if the phone does not report the turn (it is already in landscape, or it refuses), the connection starts anyway
        .task { markTurned(after: .seconds(1.5)) }
        .task(id: turned) {
            guard turned else { return }
            let id = card.id
            if let rdp {
                remote.configureRdp(RdpBackend(open: { try await model.openDesktop(serverID: id, params: rdp, engine: RustRdpEngine()) }, sound: rdp.sound))
                return
            }
            let resume = UUID().uuidString // the mark of this screen (see AssistantConnection.beats)
            remote.configure(AssistBackend(
                open: { [session] in try await model.openAssistant(serverID: id, session: session, resume: resume) },
                settings: { try await model.assistantSettings(serverID: id) },
                setSettings: { try await model.setAssistantSettings(serverID: id, $0) }))
        }
        .onChange(of: folded) { _, now in if now { openMenu = nil; menuOn = false } }
        .alert("remote.lock.ask.title", isPresented: $askLock) {
            Button("remote.lock.ask.ok") { remote.setLock(true) }
            Button("common.cancel", role: .cancel) {}
        } message: {
            Text("remote.lock.ask.text")
        }
        .onChange(of: remote.keyboardShown) { _, shown in
            keyboardWanted = shown
            if !shown { remote.fullKeys = false }
            // the keyboard takes half of the screen: the panel steps aside into its button, and comes back when the keyboard goes
            if shown, !folded {
                autoFolded = true
                withAnimation(foldAnimation) { folded = true }
            } else if !shown, autoFolded {
                autoFolded = false
                withAnimation(foldAnimation) { folded = false }
            }
        }
        .sheet(isPresented: $showTyping) { SignInTypingSheet(remote: remote) }
        .fileImporter(isPresented: $importing, allowedContentTypes: [.item], allowsMultipleSelection: true) { result in
            if case .success(let urls) = result, !urls.isEmpty { dropFiles = DropFiles(urls: urls) }
        }
        .sheet(item: $dropFiles) { AssistDropSheet(card: card, session: session, files: $0.urls) }
        .onAppear { remote.extraBar = model.keyboard.resolved().bar }
        .onChange(of: model.keyboard) { _, doc in remote.extraBar = doc.resolved().bar }
        .keyboardCornerFill(barHeight: KeyBarInputView.height)
    }

    /// The key button: with the vault open the list of the keys; with it locked and Face ID on, the face is asked for at once, with no sheet in
    /// between, and the list follows. If the face does not open it, the sheet with the passphrase is there.
    private func openKeys() {
        let show = {
            pop.show(.topCenter, width: 360) { SignInKeysPop(remote: remote, card: card) { showTyping = true } }
        }
        guard vault.state == .locked, vault.faceIDOn else { show(); return }
        Task {
            await vault.unlockWithFaceID(context: lock.authenticated)
            show()
        }
    }

    private var revealed: Bool { turned && remote.hasPicture }

    /// What the "hide the keyboard" key does. The view and its keys live with the connection, so they must not hold on to it.
    private static func keyboardHider(_ connection: LiveConnection) -> () -> Void {
        { [weak connection] in connection?.keyboardWanted = false }
    }

    private func markTurned(after delay: Duration) {
        guard !turned else { return }
        Task {
            try? await Task.sleep(for: delay)
            turned = true
        }
    }

    private var failureText: String? {
        switch remote.state {
        case .failed(let e): e.text()
        case .busy: L("remote.busy")
        default: nil
        }
    }

    // MARK: the overlays of the picture

    @ViewBuilder private func overlays(_ geo: GeometryProxy) -> some View {
        let i = geo.safeAreaInsets
        if !turned || remote.state == .connecting || (!remote.hasPicture && remote.state == .open) {
            VStack(spacing: 14) {
                ProgressView().controlSize(.large).tint(.white)
                Text(card.name).font(.headline).foregroundStyle(.white)
                Text(remote.asking ? "qs.waiting" : "remote.connecting").font(.subheadline).foregroundStyle(.white.opacity(0.6)).multilineTextAlignment(.center)
            }
            // coming back from the dock there is a picture already: only the black while the phone turns
            .opacity(remote.hasPicture ? 0 : 1)
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Color.black)
            .allowsHitTesting(false)
            .transition(.opacity)
        }
        if remote.reconnecting {
            Text("remote.reconnecting").font(.ub(13)).foregroundStyle(Theme.fg).padding(.horizontal, 12).padding(.vertical, 6)
                .background(Capsule(style: .continuous).fill(Theme.pop)).overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top).padding(.top, 62)
                .allowsHitTesting(false)
        }
        if remote.state == .waking {
            Text("remote.waking").font(.ub(13)).foregroundStyle(Theme.fg).padding(.horizontal, 12).padding(.vertical, 6)
                .background(Capsule(style: .continuous).fill(Theme.pop)).overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top).padding(.top, 62)
                .allowsHitTesting(false)
        }
        if showStats, remote.hello != nil, remote.state == .open, remote.hasPicture {
            Text(L("remote.stats", Int(remote.stats.fps.rounded()), String(format: "%.1f", Double(remote.stats.kbps) / 1000)))
                .font(.ubMono(12)).foregroundStyle(Theme.fg2).monospacedDigit()
                .padding(.horizontal, 10).padding(.vertical, 4)
                .background(Capsule(style: .continuous).fill(Theme.pop)).overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .bottomLeading)
                .padding(.leading, i.leading + 8).padding(.bottom, max(i.bottom, 8) + 4)
                .allowsHitTesting(false)
        }
        if debugInput {
            Text("↓\(remote.sentDowns) ↑\(remote.sentUps) m\(remote.sentMoves)  \(remote.leftHeld ? "HELD" : "free")  \(Int(remote.lastPoint.x)),\(Int(remote.lastPoint.y))")
                .font(.system(.caption2, design: .monospaced)).monospacedDigit()
                .padding(.horizontal, 10).padding(.vertical, 4)
                .background(Capsule(style: .continuous).fill(Theme.pop)).overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .bottomTrailing)
                .padding(.trailing, i.trailing + 8).padding(.bottom, max(i.bottom, 8) + 4)
                .allowsHitTesting(false)
        }
        if let notice = remote.notice {
            Text(notice).font(.ub(14.5, .medium)).foregroundStyle(Theme.fg).padding(.horizontal, 16).padding(.vertical, 8)
                .background(Capsule(style: .continuous).fill(Theme.pop)).overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .offset(y: 40)
                .allowsHitTesting(false)
                .transition(.opacity)
        }
        if case .closed(let reason) = remote.state {
            card(title: "remote.closed", text: reason) {
                SecondaryButton(title: "remote.close") { dismiss() }
                PrimaryButton(title: "remote.reconnect") { remote.reconnect() }
            }
        }
        if let text = failureText {
            card(title: "remote.failed.title", text: text) {
                PrimaryButton(title: "common.ok") { dismiss() }
            }
        }
    }

    /// A card in the middle of the picture: what happened and the ways out.
    private func card<Buttons: View>(title: LocalizedStringKey, text: String, @ViewBuilder _ buttons: () -> Buttons) -> some View {
        VStack(spacing: 8) {
            Text(title).font(.ub(18, .bold)).foregroundStyle(Theme.fg)
            Text(text).font(.ub(14)).foregroundStyle(Theme.mute).multilineTextAlignment(.center)
            HStack(spacing: 8) { buttons() }.padding(.top, 8)
        }
        .padding(20)
        .frame(width: 380)
        .background(RoundedRectangle(cornerRadius: Theme.rPop, style: .continuous).fill(Theme.pop))
        .overlay(RoundedRectangle(cornerRadius: Theme.rPop, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .shadow(color: .black.opacity(0.5), radius: 22, y: 12)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    // MARK: the panel

    @ViewBuilder private func panel(_ geo: GeometryProxy) -> some View {
        let i = geo.safeAreaInsets
        // one capsule: the close, the tools (they scroll when they do not fit), the fold
        HStack(spacing: 0) {
            Button { dismiss() } label: {
                Icon("x", 21).foregroundStyle(Theme.critT).frame(width: 44, height: 44).contentShape(Circle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(Text("remote.close"))
            Button { closeMenu(); minimize() } label: {
                Icon("minus", 21).foregroundStyle(Theme.fg2).frame(width: 44, height: 44).contentShape(Circle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(Text("common.minimize"))
            Rectangle().fill(Theme.line).frame(width: 1, height: 22).padding(.horizontal, 5)

            // as wide as the tools are; only when they do not fit they scroll under a fade
            ViewThatFits(in: .horizontal) {
                HStack(spacing: 0) { tools }
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: 0) { tools }
                }
                .mask(LinearGradient(stops: [.init(color: .black, location: 0), .init(color: .black, location: 0.93), .init(color: .clear, location: 1)], startPoint: .leading, endPoint: .trailing))
            }

            Rectangle().fill(Theme.line).frame(width: 1, height: 22).padding(.horizontal, 5)
            Button { withAnimation(foldAnimation) { folded = true; autoFolded = false } } label: {
                Icon("up", 21).foregroundStyle(Theme.fg2).frame(width: 44, height: 44).contentShape(Circle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(Text("remote.fold"))
        }
        // the buttons fade quickly while the shape goes into the button; they come back after the shape has opened
        .opacity(folded ? 0 : 1)
        .animation(folded ? .easeOut(duration: 0.12) : .easeOut(duration: 0.2).delay(0.16), value: folded)
        .padding(5)
        .background {
            if !folded {
                Capsule(style: .continuous).fill(Theme.pop)
                    .overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
                    .shadow(color: .black.opacity(0.45), radius: 14, y: 8)
                    .matchedGeometryEffect(id: "bar", in: fold)
            }
        }
        // where the menus open: right under the capsule
        .onGeometryChange(for: CGRect.self) { $0.frame(in: .named("remote")) } action: { capsule = $0 }
        .padding(.top, 8)
        .padding(.horizontal, max(i.leading, i.trailing) + 8)
        .frame(maxWidth: .infinity, alignment: .center)
        .allowsHitTesting(!folded)
    }

    @ViewBuilder private var tools: some View {
            barButton("keyboard", "remote.keyboard", active: keyboardWanted) { keyboardWanted.toggle() }
            menuButton(.keys, "command", "remote.keys")
            menuButton(.mouse, selectMode ? "text.cursor" : (touch == .direct ? "hand.point.up.left" : "rectangle.and.hand.point.up.left"), "remote.mouse")
            menuButton(.zoom, "arrow.up.left.and.arrow.down.right", "remote.zoom")
            // the clipboard and the monitors are the Assistant's; the remote desktop has none of them yet (the quality is in the Settings)
            if !remote.isRdp { menuButton(.clipboard, "doc.on.clipboard", "remote.clipboard") }
            // a file goes into the folders of the person at the computer; Quick Support only shows the screen (no files)
            if !remote.isRdp, !model.quickSupport.contains(where: { $0.id == card.id }) { barButton("square.and.arrow.up", "remote.sendfile", active: false) { importing = true } }
            if let h = remote.hello, h.monitors.count > 1 { menuButton(.monitor, "display.2", "remote.monitor") }
            // a remote desktop that came with its sound: the button plays it or mutes it
            if remote.isRdp, remote.rdpSound != .off { barButton(remote.rdpSound == .on ? "speaker.on" : "speaker.off", "remote.sound", active: remote.rdpSound == .on) { remote.toggleRdpSound() } }
            // the sound of the computer and the lock of its keyboard and mouse: the Assistant of a Windows computer (Quick Support has neither), both off at every connection
            if !remote.isRdp, !model.quickSupport.contains(where: { $0.id == card.id }), let h = remote.hello {
                if h.audio { barButton(remote.soundOn ? "speaker.on" : "speaker.off", "remote.sound", active: remote.soundOn) { remote.toggleSound() } }
                if h.lock {
                    barButton(remote.lockedBy != nil ? "padlock" : "padlock.open", "remote.lock", active: false, warn: remote.lockedBy != nil) {
                        if remote.lockedBy != nil { remote.setLock(false) } else { askLock = true }
                    }
                }
            }
            if remote.stats.isSignInDesktop {
                barButton("key", "remote.signin", active: false, badge: true) { openKeys() }
            }
    }

    /// The icon of the application for a name of a symbol that the menus were written with.
    static func icon(_ sf: String) -> String {
        switch sf {
        case "keyboard": "kbd"
        case "command": "command"
        case "hand.point.up.left": "hand"
        case "rectangle.and.hand.point.up.left", "cursorarrow": "cursor"
        case "text.cursor": "tcursor"
        case "arrow.up.left.and.arrow.down.right": "maximize"
        case "doc.on.clipboard": "clipboard"
        case "display.2", "display": "monitor"
        case "gauge.with.dots.needle.33percent", "gauge.with.dots.needle.50percent": "gauge"
        case "gauge.with.dots.needle.100percent": "zap"
        case "key": "key"
        case "lock.open": "lock"
        case "padlock": "lock"
        case "padlock.open": "lockopen"
        case "speaker.on": "volume"
        case "speaker.off": "volumex"
        case "square.grid.2x2": "grid"
        case "rectangle.on.rectangle", "doc.on.doc": "copy"
        case "waveform.path.ecg.rectangle", "chart.xyaxis.line": "pulse"
        case "escape": "x"
        case "ladybug": "alert"
        case "arrow.left.and.right": "swap"
        case "1.magnifyingglass": "search"
        case "arrow.up.doc": "arrowup"
        case "square.and.arrow.up": "upload"
        case "arrow.down.doc": "update"
        case "leaf": "leaf"
        case "slider.horizontal.3": "sliders"
        default: "check"
        }
    }

    private func barButton(_ symbol: String, _ label: LocalizedStringKey, active: Bool, warn: Bool = false, badge: Bool = false, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Icon(Self.icon(symbol), 22)
                .foregroundStyle(warn ? Theme.warnT : active ? Theme.accentT : Theme.fg2)
                .frame(width: 44, height: 44)
                .background(Circle().fill(warn ? Theme.warnS : active ? Theme.accentSoft : Color.clear))
                .overlay(alignment: .topTrailing) { if badge { Circle().fill(Theme.crit).frame(width: 8, height: 8).padding(.top, 9).padding(.trailing, 9) } }
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(Text(label))
    }

    // MARK: the menus of the panel
    //
    // A system Menu opens where the system puts it, over or beside its button. These open in one place: a glass sheet under the capsule,
    // exactly as wide as the capsule, between the close and the fold buttons. Every row has a symbol.

    private func menuButton(_ menu: PanelMenu, _ symbol: String, _ label: LocalizedStringKey) -> some View {
        let on = openMenu == menu
        return Button {
            if on {
                closeMenu()
            } else {
                menuHeight = 0
                openMenu = menu
            }
        } label: {
            Icon(Self.icon(symbol), 22)
                .foregroundStyle(on ? Theme.accentT : Theme.fg2)
                .frame(width: 44, height: 44)
                .background(Circle().fill(on ? Theme.accentSoft : Color.clear))
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .onGeometryChange(for: CGRect.self) { $0.frame(in: .named("remote")) } action: { buttonFrames[menu] = $0 }
        .accessibilityLabel(Text(label))
        .accessibilityAddTraits(on ? .isSelected : [])
    }

    private static let menuSpring = Animation.spring(response: 0.36, dampingFraction: 0.8)

    private func closeMenu() {
        withAnimation(Self.menuSpring) { menuOn = false } completion: { if !menuOn { openMenu = nil } }
    }

    @ViewBuilder private func dropdown(_ geo: GeometryProxy) -> some View {
        if let menu = openMenu, !folded, capsule.width > 0 {
            let room = max(140, geo.size.height - capsule.maxY - 12 - geo.safeAreaInsets.bottom)
            let rows = menuRows(menu)
            // the menu grows out of its button: it starts small at the button and opens down, as a system menu does
            let from = buttonFrames[menu].map { UnitPoint(x: min(1, max(0, ($0.midX - capsule.minX) / max(1, capsule.width))), y: 0) } ?? .top
            // the height of the rows (an estimate until they are measured), so the sheet has no empty room
            let estimate = CGFloat(rows.joined().count) * 42 + CGFloat(max(0, rows.count - 1)) * 9 + 16
            ZStack(alignment: .topLeading) {
                // a tap beside the menu closes it and does not reach the picture; the picture dims behind it
                Color.black.opacity(menuOn ? 0.5 : 0).contentShape(Rectangle()).onTapGesture { closeMenu() }.ignoresSafeArea()
                ScrollView {
                    menuList(rows)
                        .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { menuHeight = $0 }
                }
                .scrollBounceBehavior(.basedOnSize)
                .frame(width: min(capsule.width, 340), height: min(menuHeight > 0 ? menuHeight : estimate, room))
                .background(RoundedRectangle(cornerRadius: Theme.rPop, style: .continuous).fill(Theme.pop))
                .overlay(RoundedRectangle(cornerRadius: Theme.rPop, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
                .clipShape(RoundedRectangle(cornerRadius: Theme.rPop, style: .continuous))
                .shadow(color: .black.opacity(0.5), radius: 22, y: 12)
                // scaled about its own corner above the button, then moved into place (a scale after the move would pivot about the wrong point)
                .scaleEffect(menuOn ? 1 : 0.25, anchor: from)
                .opacity(menuOn ? 1 : 0)
                .offset(x: capsule.minX + (capsule.width - min(capsule.width, 340)) / 2, y: capsule.maxY + 8)
                .onAppear { withAnimation(Self.menuSpring) { menuOn = true } }
            }
        }
    }

    private func menuList(_ sections: [[PanelItem]]) -> some View {
        VStack(spacing: 0) {
            ForEach(Array(sections.enumerated()), id: \.offset) { si, items in
                if si > 0 { PopGap() }
                ForEach(Array(items.enumerated()), id: \.offset) { _, item in
                    Button {
                        closeMenu()
                        item.action()
                    } label: {
                        PopRowLabel(icon: Self.icon(item.symbol), title: item.titleText, checked: item.checked, enabled: !item.disabled)
                    }
                    .buttonStyle(SoftPress(radius: 16))
                    .disabled(item.disabled)
                    .accessibilityAddTraits(item.checked ? .isSelected : [])
                }
            }
        }
        .padding(.vertical, 8).padding(.horizontal, 8)
    }

    /// The rows of a menu, in groups (a line between the groups).
    private func menuRows(_ menu: PanelMenu) -> [[PanelItem]] {
        let linux = remote.hello?.isLinux == true
        switch menu {
        case .keys:
            // a Mac: Command is the key the others call Windows
            if remote.hello?.isMac == true {
                return [[
                    PanelItem("command", "remote.keys.cmd") { remote.shortcut(ScanCodes.win, with: [], label: "⌘") },
                    PanelItem("magnifyingglass", "remote.keys.spotlight") { remote.shortcut(ScanCodes.space, with: [.win], label: "⌘ Space") },
                    PanelItem("rectangle.on.rectangle", "remote.keys.alttab") { remote.shortcut(ScanCodes.tab, with: [.win], label: "⌘ Tab") },
                    PanelItem("escape", "remote.keys.esc") { remote.shortcut(ScanCodes.esc, with: [], label: "Esc") },
                ], [
                    PanelItem("doc.on.doc", "remote.keys.copy") { remote.shortcut(KeyStroke(sc: 0x2e), with: [.win], label: "⌘ C") },
                    PanelItem("doc.on.clipboard", "remote.keys.paste") { remote.shortcut(KeyStroke(sc: 0x2f), with: [.win], label: "⌘ V") },
                ]]
            }
            var first: [PanelItem] = []
            // Quick Support runs with the rights of the person: Windows takes no Ctrl+Alt+Del from it
            if !linux, !model.quickSupport.contains(where: { $0.id == card.id }) { first.append(PanelItem("lock.open", remote.isRdp ? "remote.keys.cadrdp" : "remote.keys.cad") { remote.ctrlAltDel() }) }
            first.append(PanelItem("square.grid.2x2", "remote.keys.win") { remote.shortcut(ScanCodes.win, with: [], label: "Win") })
            first.append(PanelItem("rectangle.on.rectangle", "remote.keys.alttab") { remote.shortcut(ScanCodes.tab, with: [.alt], label: "Alt+Tab") })
            if !linux { first.append(PanelItem("waveform.path.ecg.rectangle", "remote.keys.taskmgr") { remote.shortcut(ScanCodes.esc, with: [.ctrl, .shift], label: "Ctrl+Shift+Esc") }) }
            first.append(PanelItem("escape", "remote.keys.esc") { remote.shortcut(ScanCodes.esc, with: [], label: "Esc") })
            return [first, [
                PanelItem("doc.on.doc", "remote.keys.copy") { remote.shortcut(KeyStroke(sc: 0x2e), with: [.ctrl], label: "Ctrl+C") },
                PanelItem("doc.on.clipboard", "remote.keys.paste") { remote.shortcut(KeyStroke(sc: 0x2f), with: [.ctrl], label: "Ctrl+V") },
            ]]
        case .mouse:
            return [[
                PanelItem("hand.point.up.left", "remote.mouse.direct", checked: touch == .direct) { touch = .direct },
                PanelItem("rectangle.and.hand.point.up.left", "remote.mouse.pad", checked: touch == .pad) { touch = .pad },
            ], [
                PanelItem("text.cursor", "remote.mouse.select", checked: selectMode) {
                    selectMode.toggle()
                    remote.show(L(selectMode ? "remote.mouse.select.on" : "remote.mouse.select.off"))
                },
                PanelItem("ladybug", "remote.debug", checked: debugInput) { debugInput.toggle() },
            ]]
        case .zoom:
            return [[
                PanelItem("arrow.up.left.and.arrow.down.right", "remote.zoom.fit", checked: zoom == .fit) { zoom = .fit },
                PanelItem("arrow.left.and.right", "remote.zoom.width", checked: zoom == .width) { zoom = .width },
                PanelItem("1.magnifyingglass", "remote.zoom.actual", checked: zoom == .actual) { zoom = .actual },
            ], [
                PanelItem("chart.xyaxis.line", "remote.stats.show", checked: showStats) { showStats.toggle() },
            ]]
        case .clipboard:
            return [[
                PanelItem("arrow.up.doc", "remote.clip.send") { remote.sendClipboard() },
                PanelItem("arrow.down.doc", "remote.clip.get") { remote.fetchClipboard() },
            ]]
        case .monitor:
            guard let h = remote.hello else { return [] }
            var items = [PanelItem("display.2", "remote.monitor.all", checked: h.monitor == -1) { remote.selectMonitor(-1) }]
            for i in h.monitors.indices {
                items.append(PanelItem("display", L("remote.monitor.n", i + 1), checked: h.monitor == i) { remote.selectMonitor(i) })
            }
            return [items]
        }
    }

    // MARK: the button the panel folds into

    @ViewBuilder private func foldedButton(_ geo: GeometryProxy) -> some View {
        let i = geo.safeAreaInsets
        let size: CGFloat = 48
        let minX = i.leading + 6, maxX = geo.size.width - i.trailing - size - 6
        let home = CGPoint(x: maxX, y: 12)
        let pos = fab ?? home
        if folded {
            Icon("more", 22).foregroundStyle(Theme.fg)
                .frame(width: size, height: size)
                .transition(.opacity.animation(.easeOut(duration: 0.18).delay(0.14)))
                .background {
                    Circle().fill(Theme.pop)
                        .overlay(Circle().strokeBorder(Theme.line, lineWidth: 1))
                        .shadow(color: .black.opacity(0.45), radius: 12, y: 6)
                        .matchedGeometryEffect(id: "bar", in: fold)
                }
                .contentShape(Circle())
                .scaleEffect(dragStart == nil ? 1 : 1.08)
                .position(x: pos.x + size / 2, y: pos.y + size / 2)
                .gesture(
                    DragGesture(minimumDistance: 0)
                        .onChanged { v in
                            if dragStart == nil { dragStart = pos }
                            guard let s = dragStart else { return }
                            fab = CGPoint(x: max(minX, min(maxX, s.x + v.translation.width)), y: max(6, min(geo.size.height - size - 24, s.y + v.translation.height)))
                        }
                        .onEnded { v in
                            let moved = hypot(v.translation.width, v.translation.height) > 6
                            dragStart = nil
                            if moved, let f = fab {
                                // it sticks to the nearer side
                                withAnimation(.snappy) { fab = CGPoint(x: f.x + size / 2 < geo.size.width / 2 ? minX : maxX, y: f.y) }
                            } else {
                                withAnimation(foldAnimation) { folded = false; autoFolded = false }
                            }
                        }
                )
                .accessibilityLabel(Text("remote.panel"))
                .accessibilityAddTraits(.isButton)
        }
    }
}

/// The menus of the panel.
private enum PanelMenu: Hashable { case keys, mouse, zoom, clipboard, monitor }

/// A row of a menu of the panel.
private struct PanelItem {
    let symbol: String
    /// A key of the strings, or a text that is ready.
    let title: String
    var titleText: String { L(title) }
    var checked = false
    var disabled = false
    let action: () -> Void

    init(_ symbol: String, _ title: String, checked: Bool = false, disabled: Bool = false, action: @escaping () -> Void) {
        self.symbol = symbol
        self.title = title
        self.checked = checked
        self.disabled = disabled
        self.action = action
    }
}

/// The extra keyboard over the keyboard, made for a remote screen.
@MainActor
enum UIKitAccessory {
    static func make(for model: RemoteModel, onHide: @escaping () -> Void) -> UIView {
        KeyBarInputView(host: RemoteKeyHost(remote: model, onHide: onHide))
    }
}

/// A login or a password for the sign-in or UAC screen of the computer, typed as it is (not kept anywhere).
struct SignInTypingSheet: View {
    let remote: RemoteModel
    @Environment(\.dismiss) private var dismiss
    @State private var text = ""
    @State private var after = ""

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Text("remote.signin.title").font(.ub(22, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg)
                Spacer()
                IconButton(icon: "x", label: "common.cancel") { dismiss() }
            }
            InputField(title: "remote.signin.field", text: $text, secure: true, content: .password)
            ChoiceRow(title: "remote.signin.after", value: $after, options: [("", L("remote.signin.none")), ("tab", L("remote.signin.tab")), ("enter", L("remote.signin.enter"))]).padding(.horizontal, -20)
            Text("remote.signin.hint").font(.ub(12.5)).foregroundStyle(Theme.mute)
            PrimaryButton(title: "remote.signin.type", enabled: !text.isEmpty) {
                _ = remote.typeOnSignIn(text, after: after)
                text = ""
                dismiss()
            }
            Spacer(minLength: 0)
        }
        .padding(20)
        .background(Theme.bg.ignoresSafeArea())
        .presentationCornerRadius(30)
        .presentationSizing(.form)
    }
}
