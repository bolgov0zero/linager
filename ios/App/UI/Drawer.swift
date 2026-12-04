import SwiftUI

/// The main block and the menu under it. The menu is at the right: the main block slides aside to the left (70% of the width) and uncovers it, its
/// corners round, a shadow falls on the menu. A drag from anywhere to the left opens it and a drag to the right (or a tap on the block that is left)
/// closes it. A drag to the right while it is closed goes back (`back`). A menu that has one under it (the sections of a server) takes one more drag
/// to the left, which shows the one under. A menu with a rail (the sections of a server) opens by a short drag as its icons alone and by a long one
/// as a whole; from the icons one more drag to the left opens the whole of it.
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
    /// What a drag to the right does while the menu is closed; nil: there is nowhere to go back to.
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

    private let reach: CGFloat = 0.70
    /// How far the page goes to the right before it counts as back.
    private let backAt: CGFloat = 100
    /// From the icons, a drag this long opens the whole menu.
    private let more: CGFloat = 34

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
                    .environment(\.drawerReveal, DrawerReveal(shift: shift, full: full, rail: rail ?? 0, dragging: held != nil))
                    // a menu with a rail travels with the edge of the block by itself; the other one comes a little to meet the finger
                    .offset(x: w - full + (rail == nil ? (1 - p) * 34 : 0))
                    .opacity(rail == nil ? 0.25 + 0.75 * p : 1)
                    .allowsHitTesting(open)
                    .accessibilityHidden(!open)

                main()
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
                    .offset(x: away - shift)
            }
            .frame(width: w, height: h)
            .gesture(HPan(direction: direction, enabled: swipe, exclusive: true, yieldsToRows: true) { t in
                change(t, full: full)
            } onEnd: { t, v in
                end(t, v, full: full)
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

    /// The stop for a block that is `s` aside, dragged from the closed menu or from the icons.
    private func level(_ s: CGFloat, _ t: CGFloat, full: CGFloat) -> Int {
        guard rail != nil else { return s > full / 2 ? 2 : 0 }
        if open && compact { return -t > more ? 2 : 1 }
        return s > full * 0.62 ? 2 : s > more ? 1 : 0
    }

    private func tick(_ now: Int) {
        if let before = stop, before != now {
            Haptics.threshold()
            if now == 2 && before < 2 && rail != nil { onWhole() }
        }
        stop = now
    }

    private func change(_ t: CGFloat, full: CGFloat) {
        if kind == nil {
            guard t != 0 else { return }
            if !open { kind = t < 0 ? .open : .back }
            else if t > 0 { kind = .close }
            else if compact, rail != nil { kind = .open }
            else { kind = .deeper }
            stop = kind == .open ? (open ? 1 : 0) : nil
        }
        let from = rest(full)
        switch kind {
        case .open:
            let s = max(0, min(full, from - t))
            held = s
            tick(level(s, t, full: full))
        case .close:
            held = max(0, min(from, from - t))
            tick(t > from / 2 ? 0 : 2)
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

    private func end(_ t: CGFloat, _ v: CGFloat, full: CGFloat) {
        let was = kind
        let from = rest(full)
        kind = nil
        stop = nil
        switch was {
        case .open:
            // the speed of the finger carries it on
            let s = max(0, min(full, from - t - v * 0.08))
            let next = level(s, t + v * 0.08, full: full)
            let before = open ? (compact ? 1 : 2) : 0
            withAnimation(Theme.drawer) {
                open = next > 0
                compact = next == 1
                held = nil
            }
            if next != before { Haptics.settle() }
        case .close:
            let gone = t + v * 0.14 > from / 2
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
            let commit = t + v * 0.14 > backAt
            withAnimation(Theme.drawer) {
                away = 0
                if commit { back?() }
            }
            if commit { Haptics.settle() }
        case nil:
            held = nil
        }
    }
}
