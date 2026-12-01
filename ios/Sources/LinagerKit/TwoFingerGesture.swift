import Foundation

/// Tells a scroll of two fingers from a pinch.
///
/// The fingers of a person never go exactly in parallel, so the distance between them always changes a little and a recognizer of a pinch
/// begins at once, at the first point of a scroll. This decides by the whole gesture: it watches the centre of the two fingers and the distance
/// between them from the moment they touch, and when either has moved far enough (`threshold`, in points) it chooses once. The distance changed
/// more than the centre moved: a zoom. Otherwise: a scroll. The choice stays until the fingers are lifted (a scroll that came together a little
/// at the end stays a scroll).
public struct TwoFingerArbiter: Equatable, Sendable {
    public enum Mode: Equatable, Sendable { case undecided, scroll, zoom }

    /// How far the centre or the distance has to move (points) before the gesture is told.
    public static let threshold = 8.0

    public private(set) var mode: Mode = .undecided
    private struct Start: Equatable, Sendable { var distance: Double, x: Double, y: Double }
    private var start: Start?

    public init() {}

    /// Takes the state of the two fingers (the distance between them and their centre) and returns the mode so far.
    @discardableResult
    public mutating func update(distance: Double, x: Double, y: Double) -> Mode {
        guard mode == .undecided else { return mode }
        guard let s = start else {
            start = Start(distance: distance, x: x, y: y)
            return mode
        }
        let travel = hypot(x - s.x, y - s.y)
        let change = abs(distance - s.distance)
        guard max(travel, change) >= Self.threshold else { return mode }
        mode = change >= travel ? .zoom : .scroll
        return mode
    }

    /// A new pair of fingers: the choice is made again.
    public mutating func reset() { self = TwoFingerArbiter() }
}
