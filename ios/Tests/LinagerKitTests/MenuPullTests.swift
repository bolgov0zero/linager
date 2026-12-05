import Testing
@testable import LinagerKit

@Suite("Menu pull")
struct MenuPullTests {
    @Test func ticksComeCloserAndStrongerAndNinetyPercentOpens() {
        var pull = MenuPull()
        #expect(pull.move(to: 0.69) == [])
        #expect(pull.move(to: 0.71) == [.tick(0.35)])
        #expect(pull.move(to: 0.82) == [.tick(0.45), .tick(0.55)])
        #expect(pull.move(to: 0.895) == [.tick(0.68), .tick(0.80), .tick(0.90)])
        #expect(!pull.isWhole)
        #expect(pull.move(to: 0.90) == [.open])
        #expect(pull.isWhole)
        let gaps = zip(MenuPull.ticks.dropFirst(), MenuPull.ticks).map { $0.at - $1.at }
        #expect(gaps == gaps.sorted(by: >), "the ticks come closer")
    }

    @Test func aTremblingFingerDoesNotRattleAndAWholeMenuHoldsUntilFarBack() {
        var pull = MenuPull()
        #expect(pull.move(to: 0.701).count == 1)
        #expect(pull.move(to: 0.695) == [])
        #expect(pull.move(to: 0.701) == [], "within the slack the tick is not repeated")
        #expect(pull.move(to: 0.5) == [])
        #expect(pull.move(to: 0.701).count == 1, "armed again")
        #expect(pull.move(to: 1.2) == [.open])
        #expect(pull.move(to: 0.7) == [])
        #expect(pull.move(to: 0.55) == [.close])
        #expect(!pull.isWhole)
    }
}
