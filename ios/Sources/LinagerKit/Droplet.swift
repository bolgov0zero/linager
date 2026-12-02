import CoreGraphics
import Foundation

/// The shape of the swipe that closes a minimized connection (docs/design/ios/minimize.html): the button goes with the finger and a drop
/// with a cross stays behind. A neck of liquid holds them and gets thinner; when it tears, letting go closes the connection.
///
/// Everything is along one horizontal axis; `pull` is how far the button has gone from its place (points, never negative).
public enum Droplet {
    public static let buttonRadius: CGFloat = 26
    public static let dropRadius: CGFloat = 22
    /// The pull at which the neck tears, and the lower one at which a torn neck joins again (so that it does not flicker).
    public static let tear: CGFloat = 82
    public static let rejoin: CGFloat = 74
    /// Past this the button follows the finger slowly.
    public static let reach: CGFloat = 98

    /// The pull for a drag of `dx` points (a drag to the left is negative).
    public static func pull(drag dx: CGFloat) -> CGFloat {
        let raw = max(0, -dx)
        return raw < reach ? raw : reach + (raw - reach) * 0.25
    }

    public static func isTorn(pull: CGFloat, was: Bool) -> Bool {
        pull > (was ? rejoin : tear)
    }

    /// The drop grows out of the button.
    public static func radius(pull: CGFloat) -> CGFloat {
        dropRadius * min(1, pow(max(0, pull) / 52, 0.8))
    }

    /// How red the drop is: it starts in the colour of the button and is fully red when the neck tears.
    public static func heat(pull: CGFloat, torn: Bool) -> Double {
        if torn { return 1 }
        return pow(Double(max(0, min(1, (pull - 14) / (tear - 14)))), 1.35)
    }

    /// How thick the neck is, 0...1: thinner the longer it is.
    public static func thickness(pull: CGFloat) -> CGFloat {
        let from = (buttonRadius + dropRadius) * 0.55
        let stretch = max(0, min(1, (pull - from) / (tear - from)))
        return 0.78 - 0.5 * stretch
    }

    /// The outline of the liquid between two circles on one axis: two curves, from the first circle to the second and back.
    public struct Neck: Equatable, Sendable {
        public var start: CGPoint
        public var control1: CGPoint
        public var control2: CGPoint
        public var end: CGPoint
    }

    /// The upper side of the neck between the button at `x1` and the drop at `x2` (the lower side is its mirror image). Heights are from
    /// the axis. Nil when there is no neck: no drop yet, or one circle is inside the other.
    public static func neck(x1: CGFloat, r1: CGFloat, x2: CGFloat, r2: CGFloat, thickness v: CGFloat) -> Neck? {
        let d = abs(x2 - x1)
        guard r2 >= 2, d > abs(r1 - r2) + 0.5 else { return nil }
        let overlap = d < r1 + r2
        func clamp(_ c: CGFloat) -> CGFloat { max(-1, min(1, c)) }
        let u1 = overlap ? acos(clamp((r1 * r1 + d * d - r2 * r2) / (2 * r1 * d))) : 0
        let u2 = overlap ? acos(clamp((r2 * r2 + d * d - r1 * r1) / (2 * r2 * d))) : 0
        let spread = acos(clamp((r1 - r2) / d))
        let a1 = u1 + (spread - u1) * v
        let a2 = CGFloat.pi - u2 - (CGFloat.pi - u2 - spread) * v
        func on(_ cx: CGFloat, _ r: CGFloat, _ a: CGFloat) -> CGPoint { CGPoint(x: cx + r * cos(a), y: r * sin(a)) }
        func move(_ p: CGPoint, _ a: CGFloat, _ l: CGFloat) -> CGPoint { CGPoint(x: p.x + l * cos(a), y: p.y + l * sin(a)) }
        let start = on(x1, r1, a1), end = on(x2, r2, a2)
        let k = min(v * 2.4, hypot(start.x - end.x, start.y - end.y) / (r1 + r2)) * min(1, d * 2 / (r1 + r2))
        return Neck(start: start, control1: move(start, a1 - .pi / 2, r1 * k), control2: move(end, a2 + .pi / 2, r2 * k), end: end)
    }
}
