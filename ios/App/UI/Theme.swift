import SwiftUI
import UIKit

/// The look of the application: the palette (milk in the light theme, graphite in the dark one), the typeface (Ubuntu) and the shapes.
/// The numbers are the ones of the mockup (docs/design/ios/index.html); a change there is a change here.
enum Theme {
    // MARK: palette

    private static func dyn(_ light: UInt32, _ dark: UInt32, la: Double = 1, da: Double = 1) -> Color {
        Color(uiColor: UIColor { t in t.userInterfaceStyle == .dark ? UIColor(rgb: dark, alpha: da) : UIColor(rgb: light, alpha: la) })
    }

    /// The page of the main block, and everything that lies on it.
    static let bg = dyn(0xF9F8F5, 0x1E2024)
    /// The layer under the main block (the menu).
    static let menu = dyn(0xE8E6DF, 0x141517)
    static let fg = dyn(0x24231F, 0xECEBE8)
    static let fg2 = dyn(0x5B5951, 0xB2B2AF)
    static let mute = dyn(0x97948A, 0x7C7F86)
    static let line = dyn(0xE6E3DA, 0x2B2D32)
    static let chip = dyn(0xEEECE5, 0x2A2C31)
    static let chipFg = dyn(0x6A675E, 0xA3A5AB)
    static let hover = dyn(0x24231F, 0xFFFFFF, la: 0.06, da: 0.06)

    static let accent = dyn(0x2F6FED, 0x6F9CFF)
    /// The accent as the text and the icon of a badge (deeper on white).
    static let accentT = dyn(0x1D4FD8, 0x6FA8FF)
    static let accentSoft = dyn(0x2F6FED, 0x6F9CFF, la: 0.11, da: 0.16)
    static let onAccent = dyn(0xFFFFFF, 0x0E1730)

    static let ok = dyn(0x139A64, 0x34C98B)
    static let okT = dyn(0x0E7A4F, 0x5BD9A3)
    static let okS = dyn(0x139A64, 0x34C98B, la: 0.10, da: 0.12)
    static let warn = dyn(0xC9800A, 0xF0A93B)
    static let warnT = dyn(0x8F5600, 0xF4BC63)
    static let warnS = dyn(0xC9800A, 0xF0A93B, la: 0.12, da: 0.13)
    static let crit = dyn(0xD93F3D, 0xF2615F)
    static let critT = dyn(0xB42B29, 0xF78785)
    static let critS = dyn(0xD93F3D, 0xF2615F, la: 0.10, da: 0.13)

    /// The bar of a meter that is in order, and the track under every bar.
    static let bar = dyn(0xBAB6AA, 0x5C5F66)
    static let track = dyn(0xEAE7DE, 0x2A2C31)
    static let off = dyn(0xB3B9C4, 0x4D535E)
    static let term = dyn(0xF2F1EC, 0x141619)
    /// A popover, the panel of actions.
    static let pop = dyn(0xFFFFFF, 0x30343C)
    static let shadow = dyn(0x1E1C14, 0x000000, la: 0.26, da: 0.65)
    /// The tile a record of the Console and of the Servers stands on: a breath off the page (the `--soft` of the mockup). Opaque: while a record
    /// is swiped it covers the underlay.
    static let tile = dyn(0xEFEEEB, 0x282A2E)
    /// A record that is picked or that is swiped: the accent over the page.
    static let sel = Color(uiColor: UIColor { t in
        let dark = t.userInterfaceStyle == .dark
        return dark ? UIColor(rgb: 0x2D3C58) : UIColor(rgb: 0xE2E9F9)
    })

    // MARK: shapes

    /// The corner of a record that is picked, of a swipe, of a button of a panel.
    static let rRow: CGFloat = 14
    static let rPop: CGFloat = 30
    static let rSeg: CGFloat = 14

    // MARK: motion

    /// The menu and the main block: one spring for opening, closing and the rest of a drag.
    /// The colour of the system keyboard (the strip behind its rounded corners is of it).
    static let keyboard = Color(UIColor { $0.userInterfaceStyle == .dark ? UIColor(rgb: 0x2B2B2E) : UIColor(rgb: 0xD1D3D7) })
    /// A block of keys on the extra keyboard (a lighter field on the colour of the keyboard), and the key that is pressed.
    static let keyBlock = dyn(0xFFFFFF, 0xFFFFFF, la: 0.55, da: 0.10)
    static let keyPress = dyn(0xFFFFFF, 0x5A5A5E)
    static let drawer = Animation.spring(response: 0.42, dampingFraction: 0.86)
    static let snap = Animation.spring(response: 0.34, dampingFraction: 0.82)
    static let quick = Animation.easeOut(duration: 0.18)
}

extension UIColor {
    convenience init(rgb: UInt32, alpha: Double = 1) {
        self.init(red: CGFloat((rgb >> 16) & 0xFF) / 255, green: CGFloat((rgb >> 8) & 0xFF) / 255, blue: CGFloat(rgb & 0xFF) / 255, alpha: alpha)
    }
}

// MARK: typeface

extension Font {
    /// Ubuntu in the weights the application uses (regular, medium, bold); it follows the size of the text the person chose.
    static func ub(_ size: CGFloat, _ weight: Font.Weight = .regular, relativeTo style: Font.TextStyle = .body) -> Font {
        let name: String
        switch weight {
        case .bold, .semibold, .heavy, .black: name = "Ubuntu-Bold"
        case .medium: name = "Ubuntu-Medium"
        default: name = "Ubuntu-Regular"
        }
        return .custom(name, size: size, relativeTo: style)
    }

    static func ubMono(_ size: CGFloat, _ weight: Font.Weight = .regular, relativeTo style: Font.TextStyle = .body) -> Font {
        .custom(weight == .bold || weight == .semibold ? "UbuntuMono-Bold" : "UbuntuMono-Regular", size: size, relativeTo: style)
    }
}

extension UIFont {
    static func ubMono(_ size: CGFloat, bold: Bool = false) -> UIFont {
        UIFont(name: bold ? "UbuntuMono-Bold" : "UbuntuMono-Regular", size: size) ?? .monospacedSystemFont(ofSize: size, weight: bold ? .bold : .regular)
    }

    static func ub(_ size: CGFloat, medium: Bool = false) -> UIFont {
        UIFont(name: medium ? "Ubuntu-Medium" : "Ubuntu-Regular", size: size) ?? .systemFont(ofSize: size, weight: medium ? .medium : .regular)
    }
}
