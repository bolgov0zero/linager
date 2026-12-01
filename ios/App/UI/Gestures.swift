import SwiftUI
import UIKit

/// A pan that goes sideways only: it begins when the finger moves mostly along the x axis, and in the directions that are allowed. The vertical
/// scroll of a list is left alone, and it runs beside the scroll of a list and cancels the taps under the finger.
struct HPan: UIGestureRecognizerRepresentable {
    enum Direction { case left, right, both }

    var direction: Direction
    var enabled = true
    /// Once the swipe has begun, the lists under the finger scroll no more (the drawer: a swipe that opens the menu must not move the main block up or down).
    var exclusive = false
    /// The distance from the start (points).
    var onChange: (CGFloat) -> Void
    /// The distance and the velocity at the end (points, points per second).
    var onEnd: (CGFloat, CGFloat) -> Void

    func makeCoordinator(converter: CoordinateSpaceConverter) -> Coordinator { Coordinator() }

    func makeUIGestureRecognizer(context: Context) -> UIPanGestureRecognizer {
        let g = UIPanGestureRecognizer()
        g.maximumNumberOfTouches = 1
        g.delegate = context.coordinator
        return g
    }

    func updateUIGestureRecognizer(_ r: UIPanGestureRecognizer, context: Context) {
        context.coordinator.direction = direction
        context.coordinator.enabled = enabled
        context.coordinator.exclusive = exclusive
    }

    func handleUIGestureRecognizerAction(_ r: UIPanGestureRecognizer, context: Context) {
        let t = r.translation(in: r.view).x
        switch r.state {
        case .began:
            Haptics.prepare()
            if exclusive { context.coordinator.stopScrolls(under: r) }
        case .changed: onChange(t)
        case .ended: onEnd(t, r.velocity(in: r.view).x)
        case .cancelled, .failed: onEnd(t, 0)
        default: break
        }
    }

    final class Coordinator: NSObject, UIGestureRecognizerDelegate {
        var direction: Direction = .both
        var enabled = true
        var exclusive = false

        /// Ends the scroll of every list under the finger (and of the ones the swipe sits in): a recognizer that is turned off and on again is
        /// cancelled, and it does not take the touch that is down now back, so the list stays where it is until the finger is lifted.
        func stopScrolls(under p: UIPanGestureRecognizer) {
            guard let root = p.view, let hit = root.hitTest(p.location(in: root), with: nil) else { return }
            var v: UIView? = hit
            while let cur = v {
                if let s = cur as? UIScrollView {
                    s.panGestureRecognizer.isEnabled = false
                    s.panGestureRecognizer.isEnabled = true
                }
                v = cur.superview
            }
        }

        func gestureRecognizerShouldBegin(_ g: UIGestureRecognizer) -> Bool {
            guard enabled, let p = g as? UIPanGestureRecognizer else { return false }
            let v = p.velocity(in: p.view)
            let t = p.translation(in: p.view)
            // the first move decides: mostly sideways, and the way that is allowed
            let dx = abs(v.x) > 1 ? v.x : t.x
            let dy = abs(v.y) > 1 ? v.y : t.y
            guard abs(dx) > abs(dy) * 1.2 else { return false }
            // a finger on something that scrolls sideways (the path of the files, a row of chips) scrolls it, and moves nothing else
            if let view = p.view, let hit = view.hitTest(p.location(in: view), with: nil) {
                var v: UIView? = hit
                while let cur = v, cur !== view {
                    if let s = cur as? UIScrollView, s.contentSize.width > s.bounds.width + 1 { return false }
                    v = cur.superview
                }
            }
            switch direction {
            case .left: return dx < 0
            case .right: return dx > 0
            case .both: return true
            }
        }

        /// Only the scroll of a list may go on beside it. Everything else (the tap of a button, a long press, another sideways pan) is cancelled
        /// when this pan begins: the record under a swiping finger must not be opened, and the main block must not answer while the menu is dragged.
        func gestureRecognizer(_ g: UIGestureRecognizer, shouldRecognizeSimultaneouslyWith other: UIGestureRecognizer) -> Bool {
            other is UIPanGestureRecognizer && other.view is UIScrollView
        }
    }
}

/// The insets of the screen, which the main block of the shell draws under (it fills the whole screen to round its corners).
struct ShellInsets: Equatable {
    var top: CGFloat = 0
    var bottom: CGFloat = 0
    var leading: CGFloat = 0
    var trailing: CGFloat = 0

    @MainActor static var window: ShellInsets {
        let scene = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }.first
        let i = scene?.keyWindow?.safeAreaInsets ?? .zero
        return ShellInsets(top: i.top, bottom: i.bottom, leading: i.left, trailing: i.right)
    }
}

private struct ShellInsetsKey: EnvironmentKey { static let defaultValue = ShellInsets() }

extension EnvironmentValues {
    var shellInsets: ShellInsets {
        get { self[ShellInsetsKey.self] }
        set { self[ShellInsetsKey.self] = newValue }
    }
}
