import LinagerKit
import class SwiftTerm.TerminalView
import protocol SwiftTerm.TerminalViewDelegate
import SwiftUI

/// The screen of a terminal over the shell: a head with the server, the account and the snippets, the emulator, and what to do when it is closed.
struct TerminalScreen: View {
    let connection: LiveConnection
    let card: ServerCard

    var body: some View {
        if let term = connection.terminal { TerminalContent(connection: connection, card: card, term: term).popHost() }
    }
}

private struct TerminalContent: View {
    let connection: LiveConnection
    let card: ServerCard
    /// It lives with the connection: a minimized terminal keeps its shell and what was printed.
    let term: TerminalModel
    @Environment(AppModel.self) private var model
    @Environment(PopCenter.self) private var pop
    @Environment(\.dismiss) private var dismiss
    @Environment(\.minimizeConnection) private var minimize
    @Environment(\.colorScheme) private var scheme
    @State private var importing = false
    @State private var pending: TermDropRequest?
    @State private var dropMark = ""

    var body: some View {
        VStack(spacing: 0) {
            head
            ZStack(alignment: .bottom) {
                TerminalRepresentable(connection: connection, model: term, dark: scheme == .dark, keyboard: model.keyboard.resolved())
                if let size = term.hud {
                    Text(L("term.size", Int(size)))
                        .font(.ub(17, .medium))
                        .foregroundStyle(Theme.fg)
                        .padding(.horizontal, 20).padding(.vertical, 10)
                        .background(Capsule(style: .continuous).fill(Theme.pop))
                        .overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
                        .frame(maxHeight: .infinity)
                        .allowsHitTesting(false)
                        .transition(.opacity)
                }
                if case .closed(let reason) = term.state { ClosedBar(reason: reason) { term.reconnect() } }
            }
        }
        .background(Theme.term.ignoresSafeArea())
        .keyboardCornerFill(barHeight: KeyBarInputView.height)
        .fileImporter(isPresented: $importing, allowedContentTypes: [.item], allowsMultipleSelection: true) { result in
            if case .success(let urls) = result, !urls.isEmpty { pending = TermDropRequest(urls: urls, mark: dropMark) }
        }
        .sheet(item: $pending) { TermDropSheet(card: card, request: $0) }
        .animation(.easeOut(duration: 0.2), value: term.hud)
        .task {
            let id = card.id
            term.configure(TerminalBackend(
                open: { cols, rows, user in try await model.openTerminal(serverID: id, cols: cols, rows: rows, user: user) },
                users: { await model.terminalUsers(serverID: id) },
                snippets: { try await model.snippets() },
                ran: { await model.snippetRan(id: $0.id, serverID: id) }), user: connection.requested)
        }
        // a failure that came while the terminal was minimized is told when it comes back
        .onChange(of: failure, initial: true) { _, text in
            guard let text else { return }
            pop.inform(L("term.failed.title"), message: text, button: L("common.ok")) { dismiss() }
        }
    }

    // MARK: the head

    private var head: some View {
        HStack(spacing: 4) {
            IconButton(icon: "x", label: "common.close") { dismiss() }
            IconButton(icon: "minus", label: "common.minimize") { minimize() }
            VStack(alignment: .leading, spacing: 0) {
                HStack(spacing: 8) {
                    LevelDot(level: levelOf(card))
                    Text(card.name).font(.ub(16, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
                }
                Text(term.user.isEmpty ? card.address : card.address + " · " + term.user)
                    .font(.ubMono(12, relativeTo: .caption)).foregroundStyle(Theme.mute).lineLimit(1)
            }
            .padding(.leading, 4)
            Spacer(minLength: 8)
            if !term.users.isEmpty { IconButton(icon: "user", label: "term.user") { userMenu() } }
            IconButton(icon: "upload", label: "term.drop.send") {
                guard let mark = term.dropMark else { return }
                dropMark = mark
                importing = true
            }
            .disabled(term.state != .open).opacity(term.state == .open ? 1 : 0.4)
            IconButton(icon: "code", label: "term.snippets") { snippets() }.disabled(term.state != .open).opacity(term.state == .open ? 1 : 0.4)
        }
        .padding(.horizontal, 6)
        .padding(.vertical, 6)
        .background(Theme.bg)
    }

    /// The account the shell runs as: choosing another closes this shell and opens a new one.
    private func userMenu() {
        pop.show(.topTrailing) {
            PopRow(icon: "user", title: L("term.user.default"), checked: term.user.isEmpty) { term.switchUser("") }
            ForEach(term.users, id: \.self) { u in
                PopRow(icon: "user", title: u, checked: term.user == u) { term.switchUser(u) }
            }
        }
    }

    private func snippets() {
        pop.show(.topTrailing, width: 350) { SnippetsPop(term: term) }
    }

    /// Why the terminal could not be opened (nil while it works or after it was closed in the ordinary way).
    private var failure: String? {
        switch term.state {
        case .failed(let e): e.text()
        case .tooMany: L("term.tooMany", card.name)
        default: nil
        }
    }
}

/// The snippets of the server in a popover: a tap types the command and runs it, a swipe only types it (to be changed before it runs).
private struct SnippetsPop: View {
    let term: TerminalModel
    @Environment(PopCenter.self) private var pop
    @State private var phase: Phase = .loading
    /// The snippets are not records of the lists: their swipe has a select mode of its own that nobody sees.
    @State private var picks = Selection()

    private enum Phase { case loading, loaded([Snippet]), failed }

    var body: some View {
        Group {
            switch phase {
            case .loading:
                ProgressView().tint(Theme.mute).frame(maxWidth: .infinity, minHeight: 90)
            case .failed:
                VStack(spacing: 8) {
                    Text("term.snippets.failed").font(.ub(15)).foregroundStyle(Theme.mute)
                    Button("common.retry") { Task { await load() } }.font(.ub(15, .medium)).foregroundStyle(Theme.accentT).buttonStyle(.plain)
                }
                .frame(maxWidth: .infinity, minHeight: 90)
            case .loaded(let list) where list.isEmpty:
                VStack(spacing: 4) {
                    Text("term.snippets.none").font(.ub(16, .medium)).foregroundStyle(Theme.fg)
                    Text("term.snippets.noneHint").font(.ub(13)).foregroundStyle(Theme.mute).multilineTextAlignment(.center)
                }
                .padding(14).frame(maxWidth: .infinity)
            case .loaded(let list):
                // the menu is as tall as its snippets; with very many of them it scrolls
                FitScroll(maxHeight: 420) { snippetList(list) }
            }
        }
        .environment(picks)
        .task { await load() }
    }

    private func snippetList(_ list: [Snippet]) -> some View {
        VStack(spacing: 0) {
            ForEach(list) { s in
                SwipeRow(id: "snip\(s.id)", icon: "paste", action: { term.run(s, paste: true); pop.hide() }) {
                    Button { term.run(s, paste: false); pop.hide() } label: {
                        PopRowLabel(icon: "code", title: s.name, subtitle: s.command)
                    }
                    .buttonStyle(.plain)
                }
            }
            Text("term.snippets.hint").font(.ub(12.5)).foregroundStyle(Theme.mute).padding(.horizontal, 14).padding(.vertical, 8).frame(maxWidth: .infinity, alignment: .leading)
        }
    }

    private func load() async {
        phase = .loading
        do { phase = .loaded(try await term.loadSnippets()) } catch { phase = .failed }
    }
}

private struct ClosedBar: View {
    let reason: String
    let reconnect: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text("term.closed").font(.ub(17, .bold)).foregroundStyle(Theme.fg)
            Text(reason == "exit" ? L("term.closed.exit") : reason).font(.ub(13.5)).foregroundStyle(Theme.mute)
            PrimaryButton(title: "term.reconnect", action: reconnect).padding(.top, 8)
        }
        .padding(16)
        .background(RoundedRectangle(cornerRadius: 24, style: .continuous).fill(Theme.pop))
        .overlay(RoundedRectangle(cornerRadius: 24, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .shadow(color: Theme.shadow, radius: 18, y: 10)
        .padding(12)
        .transition(.move(edge: .bottom).combined(with: .opacity))
    }
}

/// The emulator (SwiftTerm) in SwiftUI. The font follows the pinch, the colours follow the theme of the application.
struct TerminalRepresentable: UIViewRepresentable {
    /// Keeps the emulator while the terminal is minimized.
    let connection: LiveConnection
    let model: TerminalModel
    let dark: Bool
    /// The two blocks of the bar over the keyboard.
    let keyboard: KeyboardSet

    static func background(dark: Bool) -> UIColor { dark ? UIColor(rgb: 0x141619) : UIColor(rgb: 0xF2F1EC) }
    static func foreground(dark: Bool) -> UIColor { dark ? UIColor(rgb: 0xECEBE8) : UIColor(rgb: 0x24231F) }

    func makeCoordinator() -> Coordinator { connection.terminalCoordinator ?? Coordinator(model: model) }

    func makeUIView(context: Context) -> TerminalView {
        if let v = connection.terminalView {
            v.removeFromSuperview()
            context.coordinator.focused = true
            // it comes back from the dock: the keyboard with it, once it is on the screen
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.45) { [weak v] in
                if let v, v.window != nil { _ = v.becomeFirstResponder() }
            }
            return v
        }
        let v = TerminalView(frame: .zero)
        connection.terminalView = v
        connection.terminalCoordinator = context.coordinator
        v.terminalDelegate = context.coordinator
        // the terminal starts at the top of its own frame (below the head); the system adds no inset of its own
        v.contentInsetAdjustmentBehavior = .never
        v.font = UIFont.ubMono(model.fontSize)
        v.nativeBackgroundColor = Self.background(dark: dark)
        v.nativeForegroundColor = Self.foreground(dark: dark)
        // our own key bar instead of the stock one of the emulator: the look of the rest of the application
        let keys = KeyBarModel(terminal: v)
        keys.apply(keyboard)
        v.inputAccessoryView = KeyBarInputView(host: keys)
        context.coordinator.keys = keys
        // the keyboard is of the theme of the application, as the bar over it is
        v.keyboardAppearance = dark ? .dark : .light
        context.coordinator.terminal = v
        model.attach { [weak v] bytes in v?.feed(byteArray: bytes[...]) }

        let pinch = UIPinchGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.pinch(_:)))
        v.addGestureRecognizer(pinch)
        let reset = UITapGestureRecognizer(target: context.coordinator, action: #selector(Coordinator.resetSize(_:)))
        reset.numberOfTouchesRequired = 2
        reset.numberOfTapsRequired = 2
        v.addGestureRecognizer(reset)
        return v
    }

    func updateUIView(_ v: TerminalView, context: Context) {
        v.nativeBackgroundColor = Self.background(dark: dark)
        v.nativeForegroundColor = Self.foreground(dark: dark)
        v.keyboardAppearance = dark ? .dark : .light
        context.coordinator.keys?.apply(keyboard)
        // the keyboard comes up as soon as the view is on the screen
        if v.window != nil, !context.coordinator.focused {
            context.coordinator.focused = true
            DispatchQueue.main.async { _ = v.becomeFirstResponder() }
        }
        let size = model.fontSize
        if abs(v.font.pointSize - size) > 0.01 { v.font = UIFont.ubMono(size) }
    }

    @MainActor
    final class Coordinator: NSObject, TerminalViewDelegate {
        let model: TerminalModel
        weak var terminal: TerminalView?
        /// The keys of the bar over the keyboard.
        var keys: KeyBarModel?
        var focused = false
        private var pinchStart: Double = TerminalModel.defaultSize

        init(model: TerminalModel) { self.model = model }

        @objc func pinch(_ g: UIPinchGestureRecognizer) {
            switch g.state {
            case .began: pinchStart = model.fontSize
            case .changed: model.setFontSize(pinchStart * Double(g.scale))
            default: break
            }
        }

        @objc func resetSize(_ g: UITapGestureRecognizer) { model.resetFontSize() }

        // MARK: TerminalViewDelegate

        func sizeChanged(source: TerminalView, newCols: Int, newRows: Int) { model.sizeChanged(cols: newCols, rows: newRows) }
        func send(source: TerminalView, data: ArraySlice<UInt8>) {
            // Alt or Shift held on the bar changes the letter the keyboard types
            if let changed = keys?.adjust(typed: data) { model.send(Data(changed)) } else { model.send(Data(data)) }
        }
        func clipboardCopy(source: TerminalView, content: Data) { UIPasteboard.general.string = String(decoding: content, as: UTF8.self) }
        func setTerminalTitle(source: TerminalView, title: String) {}
        func hostCurrentDirectoryUpdate(source: TerminalView, directory: String?) {}
        func scrolled(source: TerminalView, position: Double) {}
        /// A link in the output is not opened: what a server prints is not to be trusted with the phone.
        func requestOpenLink(source: TerminalView, link: String, params: [String: String]) {}
        func bell(source: TerminalView) {}
        func iTermContent(source: TerminalView, content: ArraySlice<UInt8>) {}
        func rangeChanged(source: TerminalView, startY: Int, endY: Int) {}
    }
}
