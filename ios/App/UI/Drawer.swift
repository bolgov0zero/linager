import LinagerKit
import SwiftUI

/// The main block and the menu under it. The menu is at the right: the main block slides aside to the left (70% of the width) and uncovers it, its
/// corners round, a shadow falls on the menu. A drag from anywhere to the left opens it and a drag to the right (or a tap on the block that is left)
/// closes it. A drag to the right while it is closed goes back (`back`): the page goes off to the right and shows where it came from, which lies
/// under it (`BackPage`, `BackUnder`). A menu that has one under it (the sections of a server) takes one more drag to the left, which shows the
/// one under. A menu with a rail (the sections of a server, the pages of the Settings) opens at once as its icons alone; the whole of it takes a
/// long pull that gets tighter (`MenuPull`).
struct DrawerDeeper {
    /// How far the layer has been dragged, 0...1 of the width of the menu.
    var move: (CGFloat) -> Void
    /// The finger is lifted: true when the layer goes away.
    var end: (Bool) -> Void
}

/// How much of the menu is uncovered, for what in it follows the finger.
struct DrawerReveal: Equatable {
    var shift: CGFloat = 0
    var full: CGFloat = 1
    var rail: CGFloat = 0
    /// The finger is on the glass: what follows it does not wait.
    var dragging = false
    /// 0 for the icons alone (or nothing), 1 for the whole menu.
    var whole: CGFloat { max(0, min(1, (shift - rail) / max(1, full - rail))) }
}

extension EnvironmentValues {
    @Entry var drawerReveal = DrawerReveal()
    /// How far the page is dragged to the right on the way back, and that as a part of the width (0...1).
    @Entry var backAway: CGFloat = 0
    @Entry var backPart: CGFloat = 0
    @Entry var backSpan: CGFloat = 0
}

/// A page that the swipe to the right sends away.
struct BackPage: ViewModifier {
    @Environment(\.backAway) private var away

    func body(content: Content) -> some View {
        content
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .top)
            .background(Theme.bg.shadow(.drop(color: away > 0 ? Theme.shadow : .clear, radius: 18, x: -8)))
            .offset(x: away)
    }
}

/// The screen a page lies on: it stays as it was left, comes a little from the left while the page goes away, and takes no touch while covered.
struct BackUnder: ViewModifier {
    let covered: Bool
    @Environment(\.backAway) private var away
    @Environment(\.backPart) private var part
    @Environment(\.backSpan) private var span
    @Environment(Selection.self) private var selection
    /// What the covered screen has for a pick of records: none, so that the pick of the page does not bring up its panel.
    @State private var idle = Selection()

    func body(content: Content) -> some View {
        let moving = covered && away > 0
        content
            // what is under does not go away with the page over it (while nothing covers it, its own pages hear of the swipe)
            .environment(\.backAway, covered ? 0 : away)
            .environment(covered ? idle : selection)
            .offset(x: moving ? -0.3 * span * (1 - part) : 0)
            .overlay { Color.black.opacity(moving ? 0.22 * (1 - part) : 0).allowsHitTesting(false) }
            .allowsHitTesting(!covered)
            .accessibilityHidden(covered)
    }
}

struct Drawer<Menu: View, Main: View>: View {
    @Binding var open: Bool
    /// The open menu shows its icons alone (only a menu with a rail).
    @Binding var compact: Bool
    /// A drag may open and close it (off in the select mode and while a page is open over it).
    var swipe = true
    /// The width of the icons of a menu that may be open as its icons alone; nil: the menu is whole or closed.
    var rail: CGFloat?
    /// What one more drag to the left moves while the menu is open (a layer of the menu over another one); nil: nothing.
    var deeper: DrawerDeeper?
    /// What a drag to the right does while the menu is closed, once the page has gone; it must not animate. nil: there is nowhere to go back to.
    var back: (() -> Void)?
    /// The drag from the icons or from the closed menu has come to the whole of a menu with a rail.
    var onWhole: () -> Void = {}
    @ViewBuilder let menu: () -> Menu
    @ViewBuilder let main: () -> Main

    private enum Kind { case open, close, deeper, back }

    @State private var kind: Kind?
    /// How far the block is aside while the finger holds it; nil: where its state puts it.
    @State private var held: CGFloat?
    /// How far the page is dragged to the right on the way back.
    @State private var away: CGFloat = 0
    /// The stop the block would take if the finger were lifted now (0 closed, 1 the icons, 2 the whole); a change of it is the tick of the swipe.
    @State private var stop: Int?
    @State private var insets = ShellInsets()
    /// The page is on its way out.
    @State private var leaving = false
    /// The pull of a menu with a rail: the clicks, and whether it has given in.
    @State private var pull = MenuPull()
    /// Where the block stood when the pull began, and whether it has jumped to the icons.
    @State private var from: CGFloat = 0
    @State private var snapped = false

    private let reach: CGFloat = 0.70
    /// How far the page goes to the right before it counts as back.
    private let backAt: CGFloat = 100
    /// A drag this long opens the icons of a menu with a rail.
    private let snap: CGFloat = 14
    /// How much of the way of the finger the block makes while the pull is tight.
    private let give: CGFloat = 0.5

    var body: some View {
        GeometryReader { geo in
            let w = geo.size.width, h = geo.size.height
            let full = w * reach
            let shift = held ?? rest(full)
            let p = max(0, min(1, shift / full))
            let round = min(1, shift / (rail ?? full))
            ZStack(alignment: .topLeading) {
                Theme.menu

                menu()
                    .frame(width: full, height: h, alignment: .topLeading)
                    .environment(\.drawerReveal, DrawerReveal(shift: shift, full: full, rail: rail ?? 0, dragging: held != nil && !pull.isWhole))
                    // a menu with a rail travels with the edge of the block by itself; the other one comes a little to meet the finger
                    .offset(x: w - full + (rail == nil ? (1 - p) * 34 : 0))
                    .opacity(rail == nil ? 0.25 + 0.75 * p : 1)
                    .allowsHitTesting(open)
                    .accessibilityHidden(!open)

                main()
                    .environment(\.backAway, away)
                    .environment(\.backPart, w > 0 ? min(1, away / w) : 0)
                    .environment(\.backSpan, w)
                    .frame(width: w, height: h, alignment: .top)
                    .background(Theme.bg)
                    .clipShape(RoundedRectangle(cornerRadius: 30 * round, style: .continuous))
                    .shadow(color: Theme.shadow.opacity(Double(round)), radius: 22, x: 14, y: 0)
                    .allowsHitTesting(shift == 0)
                    // the layer that closes the menu moves with the block (it covers the block, not the menu)
                    .overlay(alignment: .topLeading) {
                        if shift > 0 {
                            Color.clear
                                .contentShape(Rectangle())
                                .onTapGesture { withAnimation(Theme.drawer) { open = false } }
                                .accessibilityLabel(Text("menu.close"))
                                .accessibilityAddTraits(.isButton)
                        }
                    }
                    .offset(x: -shift)
            }
            .frame(width: w, height: h)
            .gesture(HPan(direction: direction, enabled: swipe && !leaving, exclusive: true, yieldsToRows: true) { t in
                change(t, full: full)
            } onEnd: { t, v in
                end(t, v, full: full, width: w)
            })
        }
        .ignoresSafeArea()
        .environment(\.shellInsets, insets)
        .onAppear { insets = ShellInsets.window }
    }

    private func rest(_ full: CGFloat) -> CGFloat {
        guard open else { return 0 }
        if compact, let rail { return rail }
        return full
    }

    private var direction: HPan.Direction {
        if !open { return back == nil ? .left : .both }
        if compact, rail != nil { return .both }
        return deeper == nil ? .right : .both
    }

    private func tick(_ now: Int) {
        if let before = stop, before != now { Haptics.threshold() }
        stop = now
    }

    private func change(_ t: CGFloat, full: CGFloat) {
        if kind == nil {
            guard t != 0 else { return }
            if !open { kind = t < 0 ? .open : .back }
            else if t > 0 { kind = .close }
            else if compact, rail != nil { kind = .open }
            else { kind = .deeper }
            stop = nil
            pull = MenuPull()
            from = rest(full)
            snapped = from > 0
        }
        switch kind {
        case .open:
            if let rail { tighten(t, full: full, rail: rail) }
            else {
                let s = max(0, min(full, -t))
                held = s
                tick(s > full / 2 ? 2 : 0)
            }
        case .close:
            let start = rest(full)
            held = max(0, min(start, start - t))
            tick(t > start / 2 ? 0 : 2)
        case .deeper:
            let part = max(0, min(1, -t / full))
            deeper?.move(part)
            tick(part > 0.5 ? 1 : 0)
        case .back:
            away = max(0, t)
            tick(t > backAt ? 1 : 0)
        case nil:
            break
        }
    }

    /// A menu with a rail under the finger: the icons come at once, the rest has to be pulled out.
    private func tighten(_ t: CGFloat, full: CGFloat, rail: CGFloat) {
        let way = Double((from - t) / full)
        if !snapped {
            guard -t >= snap else {
                held = max(0, -t)
                return
            }
            snapped = true
            Haptics.threshold()
            withAnimation(Theme.snap) { held = rail }
        } else if from == 0, -t < snap / 2, !pull.isWhole {
            // back to where it began
            snapped = false
            held = max(0, -t)
            return
        }
        for event in pull.move(to: way) {
            switch event {
            case .tick(let strength): Haptics.tension(strength)
            case .open:
                Haptics.breakthrough()
                withAnimation(Theme.drawer) { held = full }
                onWhole()
            case .close:
                Haptics.threshold()
                withAnimation(Theme.drawer) { held = rail }
            }
        }
        guard !pull.isWhole else { return }
        let pulled = CGFloat(way) * full - rail
        if pulled > 0 { held = rail + pulled * give }
        // from the icons the finger may turn back and take the block shut
        else if from > 0, t > 0 { held = max(0, from - t) }
        else if (held ?? rail) > rail { held = rail }
    }

    private func end(_ t: CGFloat, _ v: CGFloat, full: CGFloat, width: CGFloat) {
        let was = kind
        let start = rest(full)
        kind = nil
        stop = nil
        switch was {
        case .open:
            let before = open ? (compact ? 1 : 2) : 0
            let next: Int
            if rail != nil {
                // no speed of the finger opens the whole menu: only the pull does
                if pull.isWhole { next = 2 }
                else if from > 0 { next = t > from / 2 ? 0 : 1 }
                else { next = -(t + v * 0.08) >= snap ? 1 : 0 }
            } else {
                // the speed of the finger carries it on
                next = -(t + v * 0.08) > full / 2 ? 2 : 0
            }
            let gave = pull.isWhole
            withAnimation(Theme.drawer) {
                open = next > 0
                compact = next == 1
                held = nil
            }
            pull = MenuPull()
            // the block that gave in has had its knock already
            if next != before && !gave { Haptics.settle() }
        case .close:
            let gone = t + v * 0.14 > start / 2
            withAnimation(Theme.drawer) {
                if gone { open = false }
                held = nil
            }
            if gone { Haptics.settle() }
        case .deeper:
            let commit = -(t + v * 0.14) / full > 0.5
            deeper?.end(commit)
            if commit { Haptics.settle() }
        case .back:
            if t + v * 0.14 > backAt {
                // all the way out, and only then the page is gone: what is under it is already what it leaves
                leaving = true
                Haptics.settle()
                withAnimation(Theme.drawer, completionCriteria: .logicallyComplete) {
                    away = width
                } completion: {
                    var still = Transaction()
                    still.disablesAnimations = true
                    withTransaction(still) {
                        back?()
                        away = 0
                        leaving = false
                    }
                }
            } else {
                withAnimation(Theme.drawer) { away = 0 }
            }
        case nil:
            held = nil
        }
    }
}
