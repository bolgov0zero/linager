import LinagerKit
import SwiftUI

/// The button of the minimized connections at the lower right corner of the main block, and the list that comes out of it: a round button
/// for each connection with the name of the server beside it. A tap brings the connection back, a swipe to the left closes it.
struct ConnectionDock: View {
    /// Records are being picked or a bar waits at the bottom: the dock steps aside.
    let hidden: Bool
    @Environment(ShellModel.self) private var shell
    @Environment(\.shellInsets) private var insets

    private var connections: Connections { shell.connections }
    private static let rowHeight: CGFloat = 52
    private static let spacing: CGFloat = 10
    /// The room above the list for the bounce of its top row.
    private static let headroom: CGFloat = 28

    var body: some View {
        let items = connections.minimized
        let shown = !items.isEmpty && !hidden
        let open = connections.dockOpen && shown
        GeometryReader { geo in
            ZStack(alignment: .bottomTrailing) {
                Color.black.opacity(open ? 0.46 : 0)
                    .contentShape(Rectangle())
                    .onTapGesture { toggle(false) }
                    .allowsHitTesting(open)
                    .accessibilityHidden(true)
                if shown {
                    list(items, open: open, room: geo.size.height - insets.top - insets.bottom - 100)
                        .padding(.bottom, insets.bottom + 20 + 56 - 12)
                    button(count: items.count, lost: items.contains { $0.isLost }, open: open)
                        .padding(.trailing, 20)
                        .padding(.bottom, insets.bottom + 20)
                        .transition(.scale(scale: 0.2).combined(with: .opacity))
                }
            }
            .frame(width: geo.size.width, height: geo.size.height, alignment: .bottomTrailing)
        }
        .animation(.easeOut(duration: 0.25), value: open)
        .animation(.spring(response: 0.36, dampingFraction: 0.62), value: shown)
        .onChange(of: hidden) { _, now in if now { connections.dockOpen = false } }
    }

    private func toggle(_ on: Bool) { connections.dockOpen = on }

    // MARK: the list

    private func list(_ items: [LiveConnection], open: Bool, room: CGFloat) -> some View {
        let full = CGFloat(items.count) * (Self.rowHeight + Self.spacing) + Self.headroom + 24
        return ScrollView {
            VStack(alignment: .trailing, spacing: Self.spacing) {
                ForEach(Array(items.enumerated()), id: \.element.id) { n, c in
                    // 0 is the row nearest to the button
                    let i = items.count - 1 - n
                    DockRow(connection: c, open: open, restore: { connections.restore(c) }, drop: {
                        withAnimation(.snappy(duration: 0.32)) { connections.drop(c) }
                    })
                    .scaleEffect(open ? 1 : 0.55, anchor: .trailing)
                    .offset(y: open ? 0 : min(CGFloat(i + 1) * 40, 120))
                    .opacity(open ? 1 : 0)
                    .animation(.spring(response: 0.4, dampingFraction: 0.66).delay(open ? Double(i) * 0.028 : 0), value: open)
                    .transition(.identity)
                }
            }
            .frame(maxWidth: .infinity, alignment: .trailing)
            .padding(.top, Self.headroom)
            .padding(.bottom, 24)
            .padding(.trailing, 22)
            .padding(.leading, 20)
            // a tap beside the rows closes the list
            .contentShape(Rectangle())
            .onTapGesture { toggle(false) }
        }
        .scrollIndicators(.hidden)
        .scrollBounceBehavior(.basedOnSize)
        .defaultScrollAnchor(.bottom)
        .frame(height: min(full, max(0, room)))
        .allowsHitTesting(open)
        .accessibilityHidden(!open)
    }

    // MARK: the button

    private func button(count: Int, lost: Bool, open: Bool) -> some View {
        Button { toggle(!open) } label: {
            ZStack {
                Icon("layers", 25).opacity(open ? 0 : 1).rotationEffect(.degrees(open ? 90 : 0)).scaleEffect(open ? 0.6 : 1)
                Icon("down", 26).opacity(open ? 1 : 0).rotationEffect(.degrees(open ? 0 : -90)).scaleEffect(open ? 1 : 0.6)
            }
            .foregroundStyle(Theme.onAccent)
            .frame(width: 56, height: 56)
            .background(Circle().fill(Theme.accent))
            .shadow(color: Theme.shadow, radius: 14, y: 8)
            .overlay(alignment: .topTrailing) {
                if !open {
                    Text("\(count)")
                        .font(.ub(12, .bold, relativeTo: .caption2)).monospacedDigit()
                        .foregroundStyle(Theme.fg)
                        .padding(.horizontal, 5)
                        .frame(minWidth: 21, minHeight: 21)
                        .background(Capsule().fill(Theme.pop))
                        .overlay(Capsule().strokeBorder(Theme.line, lineWidth: 1))
                        .offset(x: 3, y: -3)
                        .contentTransition(.numericText())
                }
            }
            .overlay(alignment: .topLeading) {
                if lost { Circle().fill(Theme.crit).frame(width: 11, height: 11).overlay(Circle().stroke(Theme.bg, lineWidth: 2)).offset(x: 1, y: 1) }
            }
            .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .animation(.spring(response: 0.3, dampingFraction: 0.8), value: open)
        .accessibilityLabel(Text("dock.title"))
        .accessibilityValue(Text(verbatim: "\(count)"))
    }
}

/// One connection of the list.
private struct DockRow: View {
    let connection: LiveConnection
    let open: Bool
    let restore: () -> Void
    let drop: () -> Void

    @State private var pull: CGFloat = 0
    @State private var swiping = false
    @State private var torn = false
    /// What is left of the two ends of a torn neck (they draw back).
    @State private var tail: CGFloat = 0
    @State private var squash = CGSize(width: 1, height: 1)
    @State private var bursting = false

    var body: some View {
        HStack(spacing: 10) {
            name
            circle
        }
        .contentShape(Rectangle())
        .onTapGesture { if !swiping && !bursting { restore() } }
        .offset(x: -pull - (bursting ? 34 : 0))
        .scaleEffect(bursting ? 0.8 : 1)
        .opacity(bursting ? 0 : 1)
        // the drop stays where the button was
        .background(alignment: .trailing) {
            if swiping {
                DropletShape(pull: pull, tail: tail, squash: squash, torn: torn)
                    .frame(width: DropletShape.width, height: DropletShape.height)
                    .offset(x: DropletShape.margin)
                    .scaleEffect(bursting ? 0.1 : 1, anchor: DropletShape.dropAnchor)
                    .opacity(bursting ? 0 : 1)
                    .allowsHitTesting(false)
            }
        }
        .frame(height: 52)
        .gesture(HPan(direction: .left, enabled: open && !bursting, exclusive: true) { t in
            swiping = true
            move(to: Droplet.pull(drag: t))
        } onEnd: { _, velocity in
            end(velocity: velocity)
        })
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(Text(verbatim: connection.typeName + ", " + connection.title + (connection.note.map { ", " + $0 } ?? "")))
        .accessibilityAddTraits(.isButton)
        .accessibilityAction { restore() }
        .accessibilityAction(named: Text("dock.close")) { drop() }
    }

    private var name: some View {
        VStack(alignment: .trailing, spacing: 0) {
            Text(connection.title).font(.ub(15, .medium)).foregroundStyle(Theme.fg).lineLimit(1)
            if let note = connection.note {
                Text(note).font(.ub(11.5, .regular, relativeTo: .caption2)).foregroundStyle(connection.isLost ? Theme.critT : Theme.mute).lineLimit(1)
            }
        }
        .padding(.horizontal, 14).padding(.vertical, 5)
        .frame(minHeight: 36)
        .background(Capsule(style: .continuous).fill(Theme.pop))
        .overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .shadow(color: .black.opacity(0.22), radius: 8, y: 5)
        .frame(maxWidth: 240, alignment: .trailing)
    }

    private var circle: some View {
        Icon(connection.icon, 23)
            .foregroundStyle(Theme.accentT)
            .frame(width: 52, height: 52)
            .background(Circle().fill(Theme.pop))
            // while it is swiped the button and the liquid are one body: no line and no shadow between them
            .overlay(Circle().strokeBorder(swiping ? Color.clear : Theme.line, lineWidth: 1))
            .shadow(color: .black.opacity(swiping ? 0 : 0.28), radius: 10, y: 6)
            .overlay(alignment: .topTrailing) {
                if connection.isLost { Circle().fill(Theme.crit).frame(width: 11, height: 11).overlay(Circle().stroke(Theme.pop, lineWidth: 2)).offset(x: -1, y: 1) }
            }
    }

    // MARK: the swipe

    private func move(to value: CGFloat) {
        pull = value
        let now = Droplet.isTorn(pull: value, was: torn)
        guard now != torn else { return }
        torn = now
        if now { tearOff() }
    }

    /// The drop quivers when it comes off and the ends of the neck draw back.
    private func tearOff() {
        Haptics.threshold()
        tail = 1
        withAnimation(.easeOut(duration: 0.23)) { tail = 0 }
        Task {
            for step in [CGSize(width: 1.34, height: 0.76), CGSize(width: 0.86, height: 1.14), CGSize(width: 1.07, height: 0.94), CGSize(width: 1, height: 1)] {
                withAnimation(.easeOut(duration: 0.095)) { squash = step }
                try? await Task.sleep(for: .milliseconds(95))
            }
        }
    }

    private func end(velocity: CGFloat) {
        guard torn || (velocity < -600 && pull > 28) else {
            withAnimation(.spring(response: 0.3, dampingFraction: 0.78)) {
                pull = 0
            } completion: {
                if pull == 0 {
                    swiping = false
                    torn = false
                }
            }
            return
        }
        Task {
            if !torn {
                withAnimation(.easeOut(duration: 0.13)) { pull = Droplet.tear + 8 }
                try? await Task.sleep(for: .milliseconds(130))
                torn = true
                tearOff()
            }
            withAnimation(.easeIn(duration: 0.26)) { bursting = true }
            try? await Task.sleep(for: .milliseconds(260))
            drop()
        }
    }
}

/// The liquid of the swipe: the neck and the drop with its cross, in one fill that goes from the colour of the button to red.
/// Not bound to the main actor: SwiftUI moves `animatableData` wherever it draws.
private nonisolated struct DropletShape: View, Animatable {
    static let width: CGFloat = 176
    static let height: CGFloat = 76
    /// How far the drawing reaches past the right edge of the row.
    static let margin: CGFloat = 12
    /// Where the drop is in the drawing (the centre of the button at rest).
    private static let center = CGPoint(x: width - margin - 26, y: height / 2)
    static let dropAnchor = UnitPoint(x: center.x / width, y: 0.5)

    var pull: CGFloat
    var tail: CGFloat
    var squash: CGSize
    var torn: Bool

    var animatableData: AnimatablePair<AnimatablePair<CGFloat, CGFloat>, AnimatablePair<CGFloat, CGFloat>> {
        get { AnimatablePair(AnimatablePair(pull, tail), AnimatablePair(squash.width, squash.height)) }
        set {
            pull = newValue.first.first
            tail = newValue.first.second
            squash = CGSize(width: newValue.second.first, height: newValue.second.second)
        }
    }

    @MainActor var body: some View {
        Canvas { context, _ in
            let gx = Self.center.x, gy = Self.center.y
            let bx = gx - pull
            let big = Droplet.buttonRadius
            let r = Droplet.radius(pull: pull)
            let heat = Droplet.heat(pull: pull, torn: torn)

            // the colour of the button as far as the button reaches, red further on: eased at both ends, so no line shows
            let from = bx + big
            let to = max(from + 24, gx - 4)
            let gathered = max(from + 20, gx - r)
            let end = to + (gathered - to) * (torn ? 1 - tail : 0)
            let stops = (0...4).map { i -> Gradient.Stop in
                let t = Double(i) / 4
                return Gradient.Stop(color: Theme.pop.mix(with: Theme.crit, by: heat * t * t * (3 - 2 * t)), location: t)
            }
            let fill = GraphicsContext.Shading.linearGradient(Gradient(stops: stops), startPoint: CGPoint(x: from, y: gy), endPoint: CGPoint(x: end, y: gy))

            if !torn {
                if let n = Droplet.neck(x1: bx, r1: big, x2: gx, r2: r, thickness: Droplet.thickness(pull: pull)) {
                    context.fill(path(n, y: gy), with: fill)
                }
            } else if tail > 0, r >= 2 {
                context.fill(stub(x: bx, radius: big, direction: 1, length: 15 * tail, y: gy), with: fill)
                context.fill(stub(x: gx, radius: r, direction: -1, length: 11 * tail, y: gy), with: fill)
            }
            let drop = CGRect(x: gx - r * squash.width, y: gy - r * squash.height, width: 2 * r * squash.width, height: 2 * r * squash.height)
            context.fill(Path(ellipseIn: drop), with: fill)

            let arm = 6 * r / Droplet.dropRadius
            var cross = Path()
            cross.move(to: CGPoint(x: gx - arm, y: gy - arm))
            cross.addLine(to: CGPoint(x: gx + arm, y: gy + arm))
            cross.move(to: CGPoint(x: gx + arm, y: gy - arm))
            cross.addLine(to: CGPoint(x: gx - arm, y: gy + arm))
            context.stroke(cross, with: .color(.white.opacity(heat)), style: StrokeStyle(lineWidth: 2.2, lineCap: .round))
        }
    }

    private func path(_ n: Droplet.Neck, y: CGFloat) -> Path {
        func at(_ p: CGPoint, _ side: CGFloat) -> CGPoint { CGPoint(x: p.x, y: y + side * p.y) }
        var path = Path()
        path.move(to: at(n.start, 1))
        path.addCurve(to: at(n.end, 1), control1: at(n.control1, 1), control2: at(n.control2, 1))
        path.addLine(to: at(n.end, -1))
        path.addCurve(to: at(n.start, -1), control1: at(n.control2, -1), control2: at(n.control1, -1))
        path.closeSubpath()
        return path
    }

    /// An end of a torn neck.
    private func stub(x: CGFloat, radius: CGFloat, direction: CGFloat, length: CGFloat, y: CGFloat) -> Path {
        let a = 0.5 * sqrt(max(0, tail))
        let edge = x + direction * radius * cos(a), h = radius * sin(a)
        let tip = CGPoint(x: x + direction * (radius + length), y: y)
        let control = CGPoint(x: x + direction * radius, y: y)
        var path = Path()
        path.move(to: CGPoint(x: edge, y: y - h))
        path.addQuadCurve(to: tip, control: control)
        path.addQuadCurve(to: CGPoint(x: edge, y: y + h), control: control)
        path.closeSubpath()
        return path
    }
}
