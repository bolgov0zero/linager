import Foundation
import Testing
@testable import LinagerKit

@Suite("Two fingers: scroll or zoom")
struct TwoFingerGestureTests {
    /// Moves two fingers along a path: the pair of the centre and the distance at each step.
    private func run(_ steps: [(d: Double, x: Double, y: Double)]) -> [TwoFingerArbiter.Mode] {
        var a = TwoFingerArbiter()
        return steps.map { a.update(distance: $0.d, x: $0.x, y: $0.y) }
    }

    @Test("the first sample only remembers where the fingers are")
    func firstSample() {
        #expect(run([(100, 200, 200)]) == [.undecided])
    }

    @Test("a small move decides nothing")
    func smallMove() {
        #expect(run([(100, 200, 200), (101, 203, 203), (100, 204, 202)]).last == .undecided)
    }

    @Test("fingers that go in parallel, a little apart, are a scroll")
    func parallelWithJitter() {
        // the centre goes down by 30 points, the distance wanders by 3: never a zoom
        let steps = stride(from: 0.0, through: 30.0, by: 3.0).enumerated().map { (i, y) in (d: 100.0 + (i % 2 == 0 ? 3 : -3), x: 200.0, y: 200.0 + y) }
        let modes = run(steps)
        #expect(modes.last == .scroll)
        #expect(!modes.contains(.zoom))
    }

    @Test("fingers that go apart round a still centre are a zoom")
    func spread() {
        let steps = stride(from: 0.0, through: 40.0, by: 4.0).map { (d: 80.0 + $0, x: 200.0, y: 200.0) }
        #expect(run(steps).last == .zoom)
    }

    @Test("a pinch in, with the centre drifting a little, is a zoom")
    func pinchWithDrift() {
        let steps = stride(from: 0.0, through: 30.0, by: 3.0).map { (d: 160.0 - $0, x: 200.0 + $0 / 4, y: 200.0) }
        #expect(run(steps).last == .zoom)
    }

    @Test("a pinch where one finger stays still is a zoom (the centre moves half the change)")
    func oneFingerMoves() {
        let steps = stride(from: 0.0, through: 30.0, by: 3.0).map { (d: 100.0 + $0, x: 200.0 + $0 / 2, y: 200.0) }
        #expect(run(steps).last == .zoom)
    }

    @Test("the choice stays until the fingers are lifted")
    func staysChosen() {
        var a = TwoFingerArbiter()
        a.update(distance: 100, x: 200, y: 200)
        a.update(distance: 101, x: 200, y: 220)
        #expect(a.mode == .scroll)
        // the fingers now come together a lot: still a scroll
        a.update(distance: 40, x: 200, y: 222)
        #expect(a.mode == .scroll)
        a.reset()
        #expect(a.mode == .undecided)
    }

    @Test("a scroll sideways is a scroll too")
    func sideways() {
        #expect(run([(100, 100, 200), (102, 112, 201), (100, 125, 200)]).last == .scroll)
    }
}
