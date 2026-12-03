import SwiftUI

/// The main block and the menu under it. The menu does not slide in: the main block slides aside (82% of the width) and uncovers it, its corners
/// round, a shadow falls on the menu, and the menu itself moves a little the other way. A drag from anywhere to the right opens it and a drag to
/// the left (or a tap on the block that is left) closes it; at the end of a drag the spring goes on from the speed of the finger. A menu that
/// has one above it (the sections of a server) takes one more drag to the right, which shows the one above.
struct DrawerDeeper {
    /// How far the layer has been dragged, 0...1 of the width of the menu.
    var move: (CGFloat) -> Void
    /// The finger is lifted: true when the layer goes away.
    var end: (Bool) -> Void
}

struct Drawer<Menu: View, Main: View>: View {
    @Binding var open: Bool
    /// A drag may open and close it (off in the select mode and while a page is open over it).
    var swipe = true
    /// What one more drag to the right moves while the menu is open (a layer of the menu over another one); nil: nothing.
    var deeper: DrawerDeeper?
    @ViewBuilder let menu: () -> Menu
    @ViewBuilder let main: () -> Main

    @State private var drag: CGFloat = 0
    /// Where the menu would end if the finger were lifted now (past the middle: open); a change of it is the tick of the swipe.
    @State private var heads: Bool?
    /// The same for the layer of the menu.
    @State private var leaves: Bool?
    @State private var insets = ShellInsets()

    private let reach: CGFloat = 0.82

    var body: some View {
        GeometryReader { geo in
            let w = geo.size.width, h = geo.size.height
            let shift = w * reach
            let p = progress(shift)
            ZStack(alignment: .topLeading) {
                Theme.menu

                menu()
                    .frame(width: shift, height: h, alignment: .topLeading)
                    .offset(x: (1 - p) * -34)
                    .opacity(0.25 + 0.75 * p)
                    .allowsHitTesting(p > 0.6)
                    .accessibilityHidden(!open)

                main()
                    .frame(width: w, height: h, alignment: .top)
                    .background(Theme.bg)
                    .clipShape(RoundedRectangle(cornerRadius: 30 * p, style: .continuous))
                    .shadow(color: Theme.shadow.opacity(Double(p)), radius: 22, x: 14, y: 0)
                    .allowsHitTesting(p == 0)
                    // the layer that closes the menu moves with the block (it covers the block, not the menu)
                    .overlay(alignment: .topLeading) {
                        if p > 0 {
                            Color.clear
                                .contentShape(Rectangle())
                                .onTapGesture { withAnimation(Theme.drawer) { open = false } }
                                .accessibilityLabel(Text("menu.close"))
                                .accessibilityAddTraits(.isButton)
                        }
                    }
                    .offset(x: shift * p)
            }
            .frame(width: w, height: h)
            .gesture(HPan(direction: open ? (deeper == nil ? .left : .both) : .right, enabled: swipe, exclusive: true) { t in
                if open, let deeper {
                    let away = max(0, min(1, t / shift))
                    deeper.move(away)
                    let will = away > 0.5
                    if let before = leaves, before != will { Haptics.threshold() }
                    leaves = will
                }
                drag = open ? min(0, max(-shift, t)) : max(0, min(shift, t))
                let will = ((open ? shift : 0) + drag) / shift > 0.5
                if let before = heads, before != will { Haptics.threshold() }
                heads = will
            } onEnd: { t, v in
                // the open menu is dragged on to the right: its upper layer goes or comes back, the block stays where it is
                leaves = nil
                if open, let deeper {
                    if t > 0 {
                        heads = nil
                        withAnimation(Theme.drawer) { drag = 0 }
                        let commit = (t + v * 0.14) / shift > 0.5
                        deeper.end(commit)
                        if commit { Haptics.settle() }
                        return
                    }
                    deeper.move(0)
                }
                let now = max(0, min(1, ((open ? shift : 0) + (open ? min(0, max(-shift, t)) : max(0, min(shift, t)))) / shift))
                let projected = now + (v / shift) * 0.14
                let was = open
                heads = nil
                withAnimation(Theme.drawer) {
                    open = projected > 0.5
                    drag = 0
                }
                if open != was { Haptics.settle() }
            })
        }
        .ignoresSafeArea()
        .environment(\.shellInsets, insets)
        .onAppear { insets = ShellInsets.window }
    }

    private func progress(_ shift: CGFloat) -> CGFloat {
        max(0, min(1, ((open ? shift : 0) + drag) / shift))
    }
}
