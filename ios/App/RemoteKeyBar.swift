import LinagerKit
import SwiftUI
import UIKit

/// The extra keyboard for the remote screens (the Assistant and the remote desktop): the same bar and the same full set as the terminal's
/// (ExtraKeyboard.swift, the blocks of the account), and what a key sends is the keys of Windows. Ctrl, Alt, Shift and Win are sticky (they hold
/// for the next key); the combinations (`^C`, `M-b`) go as Ctrl+letter and Alt+letter, which is what they mean on the computer; "Copy" and "Paste"
/// are Ctrl+C and Ctrl+V there.
@MainActor
final class RemoteKeyHost: ExtraKeyHost {
    private let remote: RemoteModel
    private let onHide: () -> Void
    private let haptic = UIImpactFeedbackGenerator(style: .light)

    init(remote: RemoteModel, onHide: @escaping () -> Void) {
        self.remote = remote
        self.onHide = onHide
        KeyboardMetrics.observe()
    }

    var barBlocks: [KeyboardBlock] { remote.extraBar }
    var fullOpen: Bool { remote.fullKeys }

    func isActive(_ id: String) -> Bool {
        switch id {
        case "ctrl": remote.modifiers.contains(.ctrl)
        case "alt": remote.modifiers.contains(.alt)
        case "shift": remote.modifiers.contains(.shift)
        case "win": remote.modifiers.contains(.win)
        default: false
        }
    }

    func isAvailable(_ id: String) -> Bool { true }

    func toggleFull() {
        haptic.impactOccurred()
        remote.fullKeys.toggle()
    }

    func hideKeyboard() {
        remote.fullKeys = false
        onHide()
    }

    func press(_ id: String) {
        haptic.impactOccurred()
        switch id {
        case "ctrl": remote.toggle(.ctrl)
        case "alt": remote.toggle(.alt)
        case "shift": remote.toggle(.shift)
        case "win": remote.toggle(.win)
        case "esc": remote.press(ScanCodes.esc)
        case "tab": remote.press(ScanCodes.tab)
        case "stab": remote.shortcut(ScanCodes.tab, with: [.shift], label: "Shift+Tab")
        case "enter": remote.press(ScanCodes.enter)
        case "bksp": remote.press(ScanCodes.backspace)
        case "left": remote.press(ScanCodes.left)
        case "right": remote.press(ScanCodes.right)
        case "up": remote.press(ScanCodes.up)
        case "down": remote.press(ScanCodes.down)
        case "home": remote.press(ScanCodes.home)
        case "end": remote.press(ScanCodes.end)
        case "pgup": remote.press(ScanCodes.pageUp)
        case "pgdn": remote.press(ScanCodes.pageDown)
        case "ins": remote.press(ScanCodes.insert)
        case "del": remote.press(ScanCodes.delete)
        case "copy": letter("c", with: .ctrl, label: "Ctrl+C")
        case "paste": letter("v", with: .ctrl, label: "Ctrl+V")
        case "ab": letter("b", with: .alt, label: "Alt+B")
        case "af": letter("f", with: .alt, label: "Alt+F")
        default:
            if id.count == 2, id.hasPrefix("c"), let ch = id.last, "adeklorwxbczu".contains(ch) {
                letter(String(ch), with: .ctrl, label: "Ctrl+" + String(ch).uppercased())
            } else if id.hasPrefix("f"), let n = Int(id.dropFirst()), let k = ScanCodes.function(n) {
                remote.press(k)
            } else {
                remote.typeText(id)
            }
        }
    }

    /// A key of a letter with a modifier, whatever else is held.
    private func letter(_ l: String, with m: AssistModifiers, label: String) {
        guard let c = l.first, let k = ScanCodes.stroke(for: c) else { return }
        remote.shortcut(k, with: m, label: label)
    }
}
