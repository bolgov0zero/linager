import SwiftUI
import UIKit
import class SwiftTerm.TerminalView
import struct SwiftTerm.EscapeSequences

/// What a key of the bar does.
enum KeyAction {
    case ctrl
    case bytes([UInt8])
    case text(String)
    case up, down, left, right, home, end
}

/// The keys the keyboard of the phone does not have, above it. The state of Ctrl lives in the terminal itself (`controlModifier`): the next
/// letter that is typed goes out as Ctrl+letter, and the terminal tells when it has used the modifier.
@MainActor
@Observable
final class KeyBarModel {
    @ObservationIgnored private weak var terminal: TerminalView?
    @ObservationIgnored nonisolated(unsafe) private var observer: NSObjectProtocol?
    @ObservationIgnored private let haptic = UIImpactFeedbackGenerator(style: .light)
    private(set) var ctrl = false

    init(terminal: TerminalView) {
        self.terminal = terminal
        // the name of SwiftTerm's notification "controlModifierReset": posted when it used or dropped the modifier
        observer = NotificationCenter.default.addObserver(forName: Notification.Name("SwiftTerm.TerminalView.controlModifierReset"), object: terminal, queue: .main) { [weak self] _ in
            MainActor.assumeIsolated { self?.ctrl = false }
        }
    }

    deinit {
        if let observer { NotificationCenter.default.removeObserver(observer) }
    }

    func perform(_ action: KeyAction) {
        guard let t = terminal else { return }
        haptic.impactOccurred()
        switch action {
        case .ctrl:
            ctrl.toggle()
            t.controlModifier = ctrl
        case .bytes(let b): t.send(b)
        case .text(let s): t.send(txt: s)
        case .up: t.sendKeyUp()
        case .down: t.sendKeyDown()
        case .left: t.sendKeyLeft()
        case .right: t.sendKeyRight()
        case .home: t.sendKeyHome()
        case .end: t.sendKeyEnd()
        }
    }

    func hideKeyboard() { _ = terminal?.resignFirstResponder() }
}

/// One key: just its sign; a soft pill shows under it while it is pressed, and the accent fills it while Ctrl is on. A tap presses it; the arrows
/// go on repeating while held (the system's repeat of a button, which leaves the scrolling of the bar alone).
struct KeyCap: View {
    enum Face {
        case word(String)
        case mono(String)
        case icon(String)
    }

    let face: Face
    var active = false
    var repeats = false
    let label: LocalizedStringKey
    let action: () -> Void

    @State private var pressed = false

    var body: some View {
        Button(action: action) {
            face_
                .frame(minWidth: 36, minHeight: 38)
                .padding(.horizontal, { if case .word = face { 6 } else { 0 } }())
                .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(active ? Theme.accent : (pressed ? Theme.chip : Color.clear)))
                .foregroundStyle(active ? Theme.onAccent : Theme.fg)
                .contentShape(Rectangle())
        }
        .buttonStyle(PressReporting(pressed: $pressed))
        // the system repeats a button that is held; no gesture of ours, so that the bar can still be scrolled from a key
        .buttonRepeatBehavior(repeats ? .enabled : .disabled)
        .accessibilityLabel(label)
        .accessibilityAddTraits(active ? .isSelected : [])
    }

    @ViewBuilder private var face_: some View {
        switch face {
        case .word(let s): Text(s).font(.ub(14, .medium))
        case .mono(let s): Text(s).font(.ubMono(17, .bold))
        case .icon(let s): Icon(s, 17)
        }
    }
}

/// Tells the cap that a finger is on it (a plain `Button` shows nothing of its own here).
struct PressReporting: ButtonStyle {
    @Binding var pressed: Bool

    func makeBody(configuration: Configuration) -> some View {
        configuration.label.onChange(of: configuration.isPressed) { _, new in pressed = new }
    }
}

struct TerminalKeyBar: View {
    let model: KeyBarModel

    var body: some View {
        HStack(spacing: 0) {
            ScrollView(.horizontal, showsIndicators: false) {
                HStack(spacing: 2) {
                    key(.word("esc"), "key.esc", .bytes([0x1b]))
                    KeyCap(face: .word("ctrl"), active: model.ctrl, label: "key.ctrl") { model.perform(.ctrl) }
                    key(.word("tab"), "key.tab", .bytes([0x09]))
                    divider
                    key(.icon("left"), "key.left", .left, repeats: true)
                    key(.icon("down"), "key.down", .down, repeats: true)
                    key(.icon("up"), "key.up", .up, repeats: true)
                    key(.icon("right"), "key.right", .right, repeats: true)
                    divider
                    ForEach(Array("~|/-\\`[]{}<>&*=+%$#@!^_:;\"'".enumerated()), id: \.offset) { _, c in
                        KeyCap(face: .mono(String(c)), label: LocalizedStringKey(String(c))) { model.perform(.text(String(c))) }
                    }
                    divider
                    key(.word("home"), "key.home", .home)
                    key(.word("end"), "key.end", .end)
                    key(.word("pgup"), "key.pgup", .bytes(EscapeSequences.cmdPageUp))
                    key(.word("pgdn"), "key.pgdn", .bytes(EscapeSequences.cmdPageDown))
                    key(.word("del"), "key.del", .bytes(EscapeSequences.cmdDelKey))
                    divider
                    ForEach(0..<10, id: \.self) { i in
                        KeyCap(face: .word("F\(i + 1)"), label: LocalizedStringKey("F\(i + 1)")) { model.perform(.bytes(EscapeSequences.cmdF[i])) }
                    }
                }
                .padding(.horizontal, 6)
            }
            Rectangle().fill(Theme.line).frame(width: 1, height: 22)
            Button { model.hideKeyboard() } label: {
                Icon("down", 20).foregroundStyle(Theme.fg2).frame(width: 46, height: 40).contentShape(Rectangle())
            }
            .buttonStyle(.plain)
            .accessibilityLabel(Text("key.hide"))
        }
        .frame(height: KeyBarInputView.height)
        .background(Theme.bg)
        .overlay(alignment: .top) { Rectangle().fill(Theme.line).frame(height: 1) }
    }

    /// A thin line between the groups of keys.
    private var divider: some View {
        Rectangle().fill(Theme.line).frame(width: 1, height: 20).padding(.horizontal, 4)
    }

    private func key(_ face: KeyCap.Face, _ label: LocalizedStringKey, _ action: KeyAction, repeats: Bool = false) -> some View {
        KeyCap(face: face, repeats: repeats, label: label) { model.perform(action) }
    }
}

/// The bar as the accessory of the keyboard: a flat bar that stands right on the keyboard, with the SwiftUI bar inside.
final class KeyBarInputView: UIInputView {
    static let height: CGFloat = 46

    private let model: KeyBarModel
    private let host: UIHostingController<TerminalKeyBar>

    @MainActor init(terminal: TerminalView) {
        model = KeyBarModel(terminal: terminal)
        host = UIHostingController(rootView: TerminalKeyBar(model: model))
        super.init(frame: CGRect(x: 0, y: 0, width: 0, height: Self.height), inputViewStyle: .default)
        allowsSelfSizing = true
        // the bar stands right on the keyboard: the home indicator below is not its own room
        host.safeAreaRegions = []
        host.view.backgroundColor = .clear
        host.view.translatesAutoresizingMaskIntoConstraints = false
        addSubview(host.view)
        NSLayoutConstraint.activate([
            host.view.leadingAnchor.constraint(equalTo: leadingAnchor),
            host.view.trailingAnchor.constraint(equalTo: trailingAnchor),
            host.view.topAnchor.constraint(equalTo: topAnchor),
            host.view.bottomAnchor.constraint(equalTo: bottomAnchor),
        ])
    }

    required init?(coder: NSCoder) { fatalError("init(coder:) is not used") }

    override var intrinsicContentSize: CGSize { CGSize(width: UIView.noIntrinsicMetric, height: Self.height) }
}
