import LinagerKit
import SwiftUI
import UIKit
import class SwiftTerm.TerminalView
import struct SwiftTerm.EscapeSequences

// The extra keyboard: the bar over the keyboard (three blocks of four keys that scroll sideways, and two buttons that stand still) and the full
// set of the keys that takes the place of the keyboard. The terminal and the remote screens (the Assistant, RDP) have the same bar and the same
// set; what a key sends is the business of each (a host, `ExtraKeyHost`). The blocks are the ones of the account (LinagerKit/Keyboard.swift, the
// page of the Settings "Keyboard"). The bar, the full set and the corners of the system keyboard are of one colour (`Theme.keyboard`), so there is
// no seam where they meet.

// MARK: how a key looks and is named

extension KeyboardCatalog {
    /// The name of a key for VoiceOver.
    static func accessibilityLabel(_ id: String) -> LocalizedStringKey {
        switch id {
        case "esc", "tab", "ctrl", "alt", "win", "home", "end", "pgup", "pgdn", "ins", "del", "left", "right", "up", "down",
             "enter", "bksp", "copy", "paste", "shift", "stab", "ab", "af":
            return LocalizedStringKey("key." + id) // a literal with \(id) would look up "key.%@"
        case "cc", "cd", "cz", "cl", "ca", "ce", "cu", "cr", "cw", "ck", "cb", "cx", "co":
            return LocalizedStringKey("Ctrl+" + id.dropFirst().uppercased())
        default:
            return LocalizedStringKey(id.count == 1 ? id : id.uppercased())
        }
    }

    /// Keys that go on repeating while they are held.
    static let repeating: Set<String> = ["left", "right", "up", "down", "bksp", "del"]
}

/// The glyph of a key. `compact` is the small one of the lists.
struct KeyGlyph: View {
    let id: String
    var compact = false

    var body: some View {
        switch KeyboardCatalog.face(id) {
        case .word(let s): Text(verbatim: s).font(.ub(compact ? 11.5 : 14, .medium)).lineLimit(1).minimumScaleFactor(0.7)
        case .mono(let s): Text(verbatim: s).font(.ubMono(compact ? 13 : 17, .bold))
        case .icon(let n): Icon(n, compact ? 14 : 18)
        case nil: Text(verbatim: "?").font(.ub(14, .medium))
        }
    }
}

/// Tells the key that a finger is on it (a plain `Button` shows nothing of its own here).
struct PressReporting: ButtonStyle {
    @Binding var pressed: Bool

    func makeBody(configuration: Configuration) -> some View {
        configuration.label.onChange(of: configuration.isPressed) { _, new in pressed = new }
    }
}

/// One key of the bar or of the full set. A key the screen cannot send (Win in a terminal) is dimmed and does nothing.
struct ExtraKeyButton: View {
    let id: String
    var active = false
    var available = true
    var height: CGFloat = 38
    var radius: CGFloat = 10
    var field = false
    let action: () -> Void
    @State private var pressed = false

    var body: some View {
        Button(action: action) {
            KeyGlyph(id: id)
                .frame(maxWidth: .infinity).frame(height: height)
                .foregroundStyle(active ? Theme.onAccent : Theme.fg)
                .background(RoundedRectangle(cornerRadius: radius, style: .continuous).fill(active ? Theme.accent : (pressed ? Theme.keyPress : (field ? Theme.keyBlock : .clear))))
                .contentShape(Rectangle())
        }
        .buttonStyle(PressReporting(pressed: $pressed))
        .buttonRepeatBehavior(KeyboardCatalog.repeating.contains(id) ? .enabled : .disabled)
        .disabled(!available)
        .opacity(available ? 1 : 0.35)
        .accessibilityLabel(KeyboardCatalog.accessibilityLabel(id))
        .accessibilityAddTraits(active ? .isSelected : [])
    }
}

// MARK: the host of the bar

/// What a screen gives the extra keyboard: the blocks to show, which keys are held, what a key sends, and the two buttons.
@MainActor
protocol ExtraKeyHost: AnyObject {
    /// The three blocks of the bar.
    var barBlocks: [KeyboardBlock] { get }
    /// The full set is open (it is in the place of the keyboard of the system).
    var fullOpen: Bool { get }
    /// A held key (Ctrl, Alt, Shift, Win) that is on.
    func isActive(_ id: String) -> Bool
    /// False for a key this screen cannot send.
    func isAvailable(_ id: String) -> Bool
    func press(_ id: String)
    func toggleFull()
    func hideKeyboard()
}

// MARK: the bar

/// The bar: the blocks scroll sideways inside their own room, the two buttons at the right stand still. On a phone held upright two blocks are
/// seen and the third is scrolled to (the blocks stop at their edges); where the room is wide enough (the phone held sideways) all three are seen.
struct ExtraKeyBar<Host: ExtraKeyHost>: View {
    let host: Host
    private let gap: CGFloat = 5
    private let button: CGFloat = 36
    /// The narrowest block that still has four keys of a thumb's width.
    private let narrowest: CGFloat = 128

    var body: some View {
        GeometryReader { g in
            // in landscape the keyboard keeps its letters between the notch (and the home bar) and the side keys (the globe, the microphone): the
            // bar stands over the letters only, not under the Dynamic Island
            let side: CGFloat = g.size.width > 600 ? g.size.width * 0.13 : 6
            let room = max(0, g.size.width - 2 * side - 2 * button - 2 * gap)
            let all = room >= CGFloat(KeyboardCatalog.barSlots) * narrowest + CGFloat(KeyboardCatalog.barSlots - 1) * gap
            let block = all ? (room - 2 * gap) / 3 : (room - gap) / 2
            HStack(spacing: gap) {
                ScrollView(.horizontal, showsIndicators: false) {
                    HStack(spacing: gap) {
                        ForEach(host.barBlocks) { b in blockView(b).frame(width: block) }
                    }
                    .scrollTargetLayout()
                }
                .scrollTargetBehavior(.viewAligned)
                .scrollDisabled(all)
                .frame(width: room)
                roundButton(icon: host.fullOpen ? "kbd" : "grid", on: host.fullOpen, label: host.fullOpen ? "kbd.all.hide" : "kbd.all.show") { host.toggleFull() }
                roundButton(icon: "down", on: false, label: "key.hide") { host.hideKeyboard() }
            }
            .padding(.horizontal, side)
            .frame(maxHeight: .infinity)
            // the colour of the keyboard over the whole width, also where the keys stand in from the sides
            .background(Theme.keyboard)
        }
        .frame(height: KeyBarInputView.height)
        .overlay(alignment: .top) { Rectangle().fill(Theme.line).frame(height: 1) }
    }

    private func blockView(_ block: KeyboardBlock) -> some View {
        HStack(spacing: 0) {
            ForEach(Array(block.keys.enumerated()), id: \.offset) { _, id in
                ExtraKeyButton(id: id, active: host.isActive(id), available: host.isAvailable(id)) { host.press(id) }
            }
        }
        .padding(.horizontal, 2)
        .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(Theme.keyBlock))
        .accessibilityElement(children: .contain)
        .accessibilityLabel(Text(verbatim: BlockNames.title(block)))
    }

    private func roundButton(icon: String, on: Bool, label: LocalizedStringKey, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            Icon(icon, 20)
                .foregroundStyle(on ? Theme.onAccent : Theme.fg2)
                .frame(width: button, height: 38)
                .background(RoundedRectangle(cornerRadius: 12, style: .continuous).fill(on ? Theme.accent : Theme.keyBlock))
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(label)
    }
}

/// The names of the blocks in the language of the person: the presets are named by the application, the rest by the person.
enum BlockNames {
    static func title(_ block: KeyboardBlock) -> String {
        KeyboardCatalog.isPreset(block.id) ? L("kbd.preset." + block.id) : block.name
    }
}

/// The bar as the accessory of a keyboard: it stands right on the keyboard, with the SwiftUI bar inside.
final class KeyBarInputView: UIInputView {
    static let height: CGFloat = 46

    private let host: UIViewController

    @MainActor init<Host: ExtraKeyHost>(host model: Host) {
        let hc = UIHostingController(rootView: ExtraKeyBar(host: model))
        // the bar stands right on the keyboard: the home indicator below is not its own room
        hc.safeAreaRegions = []
        host = hc
        super.init(frame: CGRect(x: 0, y: 0, width: 0, height: Self.height), inputViewStyle: .keyboard)
        allowsSelfSizing = true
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

// MARK: the height of the keyboard

/// The height of the keyboard of the system on this phone, as it was last seen (the full set is as tall, so the screen does not jump).
@MainActor
enum KeyboardMetrics {
    private static var landscape: Bool { UIScreen.main.bounds.width > UIScreen.main.bounds.height }
    private static var key: String { landscape ? "kbd.height.land" : "kbd.height.port" }
    private static var observer: NSObjectProtocol?

    static var height: CGFloat {
        let saved = UserDefaults.standard.double(forKey: key)
        return saved > 120 ? CGFloat(saved) : (landscape ? 200 : 291)
    }

    /// Starts to watch the keyboard (once): its frame includes the bar that stands on it.
    static func observe() {
        guard observer == nil else { return }
        observer = NotificationCenter.default.addObserver(forName: UIResponder.keyboardWillChangeFrameNotification, object: nil, queue: .main) { note in
            guard let end = note.userInfo?[UIResponder.keyboardFrameEndUserInfoKey] as? CGRect else { return }
            MainActor.assumeIsolated {
                guard end.minY < UIScreen.main.bounds.height - 1 else { return }
                // the full set is as tall as the height that was kept, so it keeps it
                record(end.height - KeyBarInputView.height)
            }
        }
    }

    private static func record(_ h: CGFloat) {
        guard h > 120, h < 500 else { return }
        UserDefaults.standard.set(Double(h.rounded()), forKey: key)
    }
}

// MARK: the full set

/// Every key the screen can send, by groups, in the place of the keyboard.
struct FullKeySet: View {
    let host: any ExtraKeyHost
    private let columns = Array(repeating: GridItem(.flexible(), spacing: 5), count: 8)

    var body: some View {
        ZStack(alignment: .bottom) {
            ScrollView {
                VStack(alignment: .leading, spacing: 0) {
                    ForEach(KeyboardCatalog.categories) { cat in
                        let keys = cat.keys.filter { host.isAvailable($0) }
                        if !keys.isEmpty {
                            Caption(LocalizedStringKey("kbd.cat." + cat.id)).padding(.horizontal, 4).padding(.top, 12).padding(.bottom, 6)
                            LazyVGrid(columns: columns, spacing: 5) {
                                ForEach(keys, id: \.self) { id in
                                    ExtraKeyButton(id: id, active: host.isActive(id), height: 42, field: true) { host.press(id) }
                                }
                            }
                        }
                    }
                }
                .padding(.horizontal, 10).padding(.bottom, 52)
            }
            .scrollIndicators(.hidden)
            LinearGradient(colors: [Theme.keyboard.opacity(0), Theme.keyboard], startPoint: .top, endPoint: .bottom)
                .frame(height: 44).allowsHitTesting(false)
        }
        .background(Theme.keyboard)
    }
}

/// The full set as the view of the keyboard: as tall as the keyboard of the system.
final class FullSetInputView: UIInputView {
    private let host: UIHostingController<FullKeySet>
    private let fixedHeight: CGFloat

    @MainActor init(host model: any ExtraKeyHost) {
        KeyboardMetrics.observe()
        host = UIHostingController(rootView: FullKeySet(host: model))
        fixedHeight = KeyboardMetrics.height
        super.init(frame: CGRect(x: 0, y: 0, width: 0, height: fixedHeight), inputViewStyle: .keyboard)
        allowsSelfSizing = true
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

    override var intrinsicContentSize: CGSize { CGSize(width: UIView.noIntrinsicMetric, height: fixedHeight) }
}

// MARK: the terminal as a host

/// What the bar knows and does for a terminal: the three blocks, the keys that are held (Ctrl, Alt, Shift), whether the full set is open, and what every
/// key sends. The state of Ctrl lives in the terminal itself (`controlModifier`: the next letter goes out as Ctrl+letter, and the terminal tells when
/// it has used the modifier). Alt and Shift are held here: they change the next key, whether it is a key of the bar or one typed on the keyboard.
@MainActor
@Observable
final class KeyBarModel: ExtraKeyHost {
    @ObservationIgnored private weak var terminal: TerminalView?
    @ObservationIgnored nonisolated(unsafe) private var observer: NSObjectProtocol?
    @ObservationIgnored private let haptic = UIImpactFeedbackGenerator(style: .light)
    private(set) var ctrl = false
    private(set) var alt = false
    private(set) var shift = false
    private(set) var full = false
    private(set) var bar: [KeyboardBlock] = KeyboardDoc.empty.resolved().bar

    init(terminal: TerminalView) {
        self.terminal = terminal
        KeyboardMetrics.observe()
        // the name of SwiftTerm's notification "controlModifierReset": posted when it used or dropped the modifier
        observer = NotificationCenter.default.addObserver(forName: Notification.Name("SwiftTerm.TerminalView.controlModifierReset"), object: terminal, queue: .main) { [weak self] _ in
            MainActor.assumeIsolated { self?.ctrl = false }
        }
    }

    deinit {
        if let observer { NotificationCenter.default.removeObserver(observer) }
    }

    func apply(_ set: KeyboardSet) {
        if set.bar != bar { bar = set.bar }
    }

    // MARK: ExtraKeyHost

    var barBlocks: [KeyboardBlock] { bar }
    var fullOpen: Bool { full }

    func isActive(_ id: String) -> Bool {
        switch id {
        case "ctrl": ctrl
        case "alt": alt
        case "shift": shift
        default: false
        }
    }

    /// A terminal has no Win key.
    func isAvailable(_ id: String) -> Bool { id != "win" }

    func toggleFull() {
        guard let t = terminal else { return }
        haptic.impactOccurred()
        full.toggle()
        t.inputView = full ? FullSetInputView(host: self) : nil
        t.reloadInputViews()
    }

    /// Puts the keyboard of the system away (and the full set with it: the next time the keyboard comes it is the system's).
    func hideKeyboard() {
        guard let t = terminal else { return }
        if full {
            full = false
            t.inputView = nil
        }
        _ = t.resignFirstResponder()
    }

    // MARK: what a key sends

    func press(_ id: String) {
        guard let t = terminal else { return }
        haptic.impactOccurred()
        switch id {
        case "ctrl": ctrl.toggle(); t.controlModifier = ctrl; return
        case "alt": alt.toggle(); return
        case "shift": shift.toggle(); return
        case "paste": t.paste(nil); return
        case "copy": t.copy(nil); return
        case "win": return
        default: break
        }
        // the held keys are used up before anything is sent: what is sent comes back through the delegate, and must not be changed twice
        let withAlt = alt, withShift = shift, withCtrl = ctrl
        alt = false
        shift = false
        let m = 1 + (withShift ? 1 : 0) + (withAlt ? 2 : 0) + (withCtrl ? 4 : 0)
        let plain = m == 1
        func csi(_ n: String, _ final: String) { t.send(Array("\u{1b}[\(n);\(m)\(final)".utf8)) }
        switch id {
        case "esc": t.send([0x1b])
        case "tab": t.send(withShift ? [0x1b, 0x5b, 0x5a] : [0x09])
        case "stab": t.send([0x1b, 0x5b, 0x5a])
        case "enter": t.send([0x0d])
        case "bksp": t.send(withAlt ? [0x1b, 0x7f] : [0x7f])
        case "up": plain ? t.sendKeyUp() : csi("1", "A")
        case "down": plain ? t.sendKeyDown() : csi("1", "B")
        case "right": plain ? t.sendKeyRight() : csi("1", "C")
        case "left": plain ? t.sendKeyLeft() : csi("1", "D")
        case "home": plain ? t.sendKeyHome() : csi("1", "H")
        case "end": plain ? t.sendKeyEnd() : csi("1", "F")
        case "pgup": csi("5", "~")
        case "pgdn": csi("6", "~")
        case "ins": csi("2", "~")
        case "del": plain ? t.send(EscapeSequences.cmdDelKey) : csi("3", "~")
        case "ab": t.send([0x1b, 0x62])
        case "af": t.send([0x1b, 0x66])
        default:
            if let c = Self.control[id] {
                t.send(withAlt ? [0x1b, c] : [c])
            } else if id.hasPrefix("f"), let n = Int(id.dropFirst()), (1...12).contains(n) {
                t.send(EscapeSequences.cmdF[n - 1])
            } else {
                t.send(txt: withAlt ? "\u{1b}" + id : id)
            }
        }
        // a key that is not a letter does not go through the terminal's own Ctrl: it is let go here
        if withCtrl, Self.control[id] != nil || id.count > 1 { ctrl = false; t.controlModifier = false }
    }

    /// What the keyboard of the system types while Alt or Shift is held: the letter is a capital, or comes after Escape. nil: nothing to change.
    func adjust(typed data: ArraySlice<UInt8>) -> [UInt8]? {
        guard alt || shift else { return nil }
        var bytes = Array(data)
        if shift, bytes.count == 1, (0x61...0x7a).contains(bytes[0]) { bytes[0] -= 0x20 }
        if alt { bytes.insert(0x1b, at: 0) }
        alt = false
        shift = false
        return bytes
    }

    private static let control: [String: UInt8] = [
        "cc": 0x03, "cd": 0x04, "cz": 0x1a, "cl": 0x0c, "ca": 0x01, "ce": 0x05, "cu": 0x15, "cr": 0x12, "cw": 0x17, "ck": 0x0b, "cb": 0x02, "cx": 0x18, "co": 0x0f,
    ]
}
