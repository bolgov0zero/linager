import SwiftUI

/// Where a popover grows from: the corner it is anchored to.
enum PopAnchor {
    case topTrailing, topCenter, bottomTrailing, center

    var unit: UnitPoint {
        switch self {
        case .topTrailing: .topTrailing
        case .topCenter: .top
        case .bottomTrailing: .bottomTrailing
        case .center: .center
        }
    }
}

/// The one popover of a screen. Every menu of the application is this: a big rounded sheet of a calm colour, blue icons, big text, no lines,
/// and the screen behind it dims. It grows from its corner with a spring and goes back the same way.
@MainActor
@Observable
final class PopCenter {
    struct Presented: Identifiable {
        let id = UUID()
        let anchor: PopAnchor
        let width: CGFloat
        let bottomInset: CGFloat
        let content: AnyView
    }

    private(set) var current: Presented?

    var isOpen: Bool { current != nil }

    /// `width`: 258 for a menu of short lines; wider for lines with a second line of text.
    func show<V: View>(_ anchor: PopAnchor = .topTrailing, width: CGFloat = 258, bottomInset: CGFloat = 0, @ViewBuilder _ content: () -> V) {
        let view = AnyView(content())
        withAnimation(Theme.snap) { current = Presented(anchor: anchor, width: width, bottomInset: bottomInset, content: view) }
    }

    func hide() {
        guard current != nil else { return }
        withAnimation(Theme.snap) { current = nil }
    }

    /// A word to the person with one way out.
    func inform(_ title: String, message: String? = nil, button: String, action: @escaping () -> Void = {}) {
        show(.center, width: 300) {
            VStack(alignment: .leading, spacing: 6) {
                Text(title).font(.ub(18, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg)
                if let message { Text(message).font(.ub(14)).foregroundStyle(Theme.mute) }
            }
            .padding(.horizontal, 14).padding(.top, 8).padding(.bottom, 10)
            .frame(maxWidth: .infinity, alignment: .leading)
            PopRow(icon: "check", title: button, action: action)
        }
    }

    /// A question with two ways out: the popover of the application in place of the system dialog.
    func ask(_ title: String, message: String? = nil, button: String, destructive: Bool = true, action: @escaping () -> Void) {
        show(.center, width: 300) {
            VStack(alignment: .leading, spacing: 6) {
                Text(title).font(.ub(18, .bold, relativeTo: .headline)).foregroundStyle(Theme.fg)
                if let message { Text(message).font(.ub(14)).foregroundStyle(Theme.mute) }
            }
            .padding(.horizontal, 14).padding(.top, 8).padding(.bottom, 10)
            .frame(maxWidth: .infinity, alignment: .leading)
            PopRow(icon: destructive ? "alert" : "check", title: button, destructive: destructive, action: action)
            PopRow(icon: "x", title: L("common.cancel")) {}
        }
    }
}

/// The layer of a host: the dim and the popover over everything the host holds.
struct PopLayer: View {
    @Environment(PopCenter.self) private var center

    var body: some View {
        GeometryReader { geo in
            ZStack {
                if let c = center.current {
                    Color.black.opacity(0.5)
                        .ignoresSafeArea()
                        .contentShape(Rectangle())
                        .onTapGesture { center.hide() }
                        .transition(.opacity)
                        .accessibilityHidden(true)

                    let insets = ShellInsets.window
                    VStack(spacing: 0) { c.content }
                        .padding(.vertical, 10)
                        .padding(.horizontal, 8)
                        .frame(width: min(c.width, geo.size.width - 24))
                        .background(RoundedRectangle(cornerRadius: Theme.rPop, style: .continuous).fill(Theme.pop))
                        .overlay(RoundedRectangle(cornerRadius: Theme.rPop, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
                        .shadow(color: Theme.shadow, radius: 26, x: 0, y: 14)
                        .padding(.top, insets.top + 6)
                        .padding(.bottom, c.bottomInset)
                        .padding(.horizontal, 12)
                        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: alignment(c.anchor))
                        .transition(.scale(scale: 0.9, anchor: c.anchor.unit).combined(with: .opacity))
                        .accessibilityAddTraits(.isModal)
                }
            }
        }
        .ignoresSafeArea()
        .allowsHitTesting(center.isOpen)
    }

    private func alignment(_ a: PopAnchor) -> Alignment {
        switch a {
        case .topTrailing: .topTrailing
        case .topCenter: .top
        case .bottomTrailing: .bottomTrailing
        case .center: .center
        }
    }
}

private struct PopHost: ViewModifier {
    @State private var center = PopCenter()

    func body(content: Content) -> some View {
        content
            .environment(center)
            .overlay { PopLayer().environment(center) }
    }
}

extension View {
    /// Makes the view a host of popovers: its children show them through `@Environment(PopCenter.self)`.
    func popHost() -> some View { modifier(PopHost()) }
}

/// A line of a menu: an icon, a title, a second line, a check at the end.
struct PopRow: View {
    @Environment(PopCenter.self) private var center
    let icon: String
    let title: String
    var subtitle: String?
    var checked: Bool?
    var badge: String?
    var destructive = false
    var enabled = true
    let action: () -> Void

    var body: some View {
        Button {
            center.hide()
            action()
        } label: {
            PopRowLabel(icon: icon, title: title, subtitle: subtitle, checked: checked, badge: badge, destructive: destructive, enabled: enabled)
        }
        .buttonStyle(SoftPress(radius: 16))
        .disabled(!enabled)
        .accessibilityAddTraits(checked == true ? .isSelected : [])
    }
}

/// The look of a line of a menu, for the places that make their own button (a row that also swipes).
struct PopRowLabel: View {
    let icon: String
    let title: String
    var subtitle: String?
    var checked: Bool?
    /// A word at the end of the line ("sign-in needed").
    var badge: String?
    var destructive = false
    var enabled = true

    var body: some View {
        HStack(spacing: 14) {
            Icon(icon, 22).foregroundStyle(!enabled ? Theme.mute : (destructive ? Theme.critT : Theme.accentT))
            VStack(alignment: .leading, spacing: 0) {
                Text(title).font(.ub(17)).foregroundStyle(enabled ? Theme.fg : Theme.mute).lineLimit(1)
                if let subtitle {
                    Text(subtitle).font(.ubMono(12.5, relativeTo: .caption)).foregroundStyle(Theme.mute).lineLimit(1).truncationMode(.tail)
                }
            }
            Spacer(minLength: 8)
            if let badge { TextBadge(text: badge, tone: .warn) }
            if checked == true { Icon("check", 20).foregroundStyle(Theme.accentT) }
        }
        .padding(.horizontal, 14)
        .frame(minHeight: 48)
        .contentShape(Rectangle())
    }
}

/// The space between two groups of a menu (there is no line).
struct PopGap: View {
    var body: some View { Color.clear.frame(height: 8) }
}

/// Scrolling content in a menu that is as tall as the content, up to a limit (then it scrolls). The height of the content is measured, so the
/// menu does not stretch to the limit the way a bare ScrollView does.
struct FitScroll<Content: View>: View {
    var maxHeight: CGFloat = 460
    @ViewBuilder let content: () -> Content
    @State private var height: CGFloat = 0

    var body: some View {
        ScrollView {
            content()
                .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { height = $0 }
        }
        .scrollIndicators(.hidden)
        .scrollBounceBehavior(.basedOnSize)
        .frame(height: height > 0 ? min(height, maxHeight) : 60)
    }
}
