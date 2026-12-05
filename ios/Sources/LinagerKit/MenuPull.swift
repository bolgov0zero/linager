import Foundation

/// The pull from the icons of a menu to the whole of it. It takes force: the way is measured by the finger as a part of the width of the menu,
/// from 70 % on the ticks come closer and stronger, and at 90 % the menu gives in. A finger that lets go before that leaves the icons.
public struct MenuPull: Sendable {
    /// Where a tick is felt and how strong it is.
    public static let ticks: [(at: Double, strength: Double)] = [
        (0.70, 0.35), (0.755, 0.45), (0.80, 0.55), (0.84, 0.68), (0.87, 0.80), (0.89, 0.90),
    ]
    /// At this part of the way the menu opens whole.
    public static let whole = 0.90
    /// Once whole, the finger has to come back this far for the icons to return.
    public static let back = 0.60
    /// A tick is armed again only when the finger has gone this far back over it (a finger that trembles does not rattle).
    static let slack = 0.015

    public enum Event: Equatable, Sendable {
        case tick(Double)
        case open
        case close
    }

    private var passed = 0
    public private(set) var isWhole = false

    public init() {}

    /// What the finger at `way` (0...1 and beyond) makes happen.
    public mutating func move(to way: Double) -> [Event] {
        if isWhole {
            guard way < Self.back else { return [] }
            isWhole = false
            passed = 0
            return [.close]
        }
        if way >= Self.whole {
            isWhole = true
            return [.open]
        }
        var events: [Event] = []
        while passed < Self.ticks.count, way >= Self.ticks[passed].at {
            events.append(.tick(Self.ticks[passed].strength))
            passed += 1
        }
        while passed > 0, way < Self.ticks[passed - 1].at - Self.slack { passed -= 1 }
        return events
    }
}
