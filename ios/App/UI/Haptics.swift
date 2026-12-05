import UIKit

/// The touch feedback of the application: one set of generators, kept warm, so that the first tick of a swipe does not come late (a generator that
/// was just made answers after a delay). The system turns all of it off when the person has turned the vibration off.
@MainActor
enum Haptics {
    private static let selection = UISelectionFeedbackGenerator()
    private static let light = UIImpactFeedbackGenerator(style: .light)
    private static let soft = UIImpactFeedbackGenerator(style: .soft)
    private static let rigid = UIImpactFeedbackGenerator(style: .rigid)
    private static let heavy = UIImpactFeedbackGenerator(style: .heavy)

    /// A swipe or a touch is about to begin: the motor is woken.
    static func prepare() {
        selection.prepare()
        light.prepare()
        soft.prepare()
        rigid.prepare()
        heavy.prepare()
    }

    /// One click of the pull of a menu towards its whole: the stronger, the nearer.
    static func tension(_ strength: Double) {
        rigid.impactOccurred(intensity: strength)
        rigid.prepare()
    }

    /// The pull has won: the menu gives in.
    static func breakthrough() {
        heavy.impactOccurred(intensity: 1)
        heavy.prepare()
    }

    /// A switch has changed: the mode, the section, the filter, the theme, the language, a choice among chips.
    static func choose() {
        selection.selectionChanged()
        selection.prepare()
    }

    /// A swipe has crossed the point after which the finger may be lifted (and again when it goes back over it).
    static func threshold() {
        light.impactOccurred(intensity: 0.7)
        light.prepare()
    }

    /// A swipe has done its work: the menu settled open or shut, the action of a record was started.
    static func settle() {
        soft.impactOccurred(intensity: 0.9)
        soft.prepare()
    }
}
