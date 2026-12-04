import SwiftUI
import UIKit

/// The record that is picked. The select mode begins with a swipe of a record to the left; the panel of actions at the bottom works on it, and a tap
/// anywhere outside the panel (and the menu it opens) ends the mode. There is one record picked, not several.
@MainActor
@Observable
final class Selection {
    private(set) var on = false
    private(set) var ids: [String] = []
    /// Where the panel of actions stands (the whole screen's coordinates): a tap in it is not a tap outside.
    var panelFrame: CGRect = .zero

    func contains(_ id: String) -> Bool { ids.contains(id) }

    /// `multi`: the list lets several records be picked (a tap picks and unpicks, and the check in the head ends the mode); otherwise one record is
    /// picked and a tap outside the panel ends the mode.
    private(set) var multi = false

    func begin(_ id: String, multi: Bool = false) {
        withAnimation(Theme.snap) {
            on = true
            self.multi = multi
            ids = [id]
        }
    }

    func toggle(_ id: String) {
        UIImpactFeedbackGenerator(style: .light).impactOccurred(intensity: 0.6)
        withAnimation(.easeOut(duration: 0.2)) {
            if let i = ids.firstIndex(of: id) { ids.remove(at: i) } else { ids.append(id) }
        }
    }

    func end() {
        guard on else { return }
        withAnimation(Theme.snap) {
            on = false
            ids = []
        }
        multi = false
        panelFrame = .zero
    }

    /// A tap on the screen: ends the mode unless it fell on the panel.
    func tapped(at point: CGPoint) {
        guard on, !multi, !panelFrame.insetBy(dx: -4, dy: -4).contains(point) else { return }
        end()
    }
}

/// A record of a list that can be swiped to the left: it moves aside like a pill on a coloured underlay with one icon, and when it is let go
/// beyond the middle of the way the action of the record runs (the select mode of the list, a paste of a snippet). The record that is picked
/// has the colour of the underlay; the other records do not answer to a touch while the mode lasts.
struct SwipeRow<Content: View>: View {
    let id: String
    var icon = "cog"
    /// A record that cannot be picked does not swipe.
    var swipes = true
    /// Several records of the list may be picked.
    var multi = false
    /// The records of the Console and of the Servers stand on tiles: how deep the folder of the record is. nil: a plain record of a list.
    var tile: Int?
    /// What a swipe does; the select mode by default.
    var action: (() -> Void)?
    @ViewBuilder let content: () -> Content

    @Environment(Selection.self) private var selection
    @State private var dx: CGFloat = 0
    @State private var dragging = false
    @State private var crossed = false

    private let reach: CGFloat = 56
    private var shape: RoundedRectangle { RoundedRectangle(cornerRadius: Theme.rRow, style: .continuous) }

    var body: some View {
        let picked = selection.on && selection.contains(id)
        ZStack(alignment: .trailing) {
            content()
                // a swipe in progress (and the moment after it) is not a tap on the record
                .allowsHitTesting(!selection.on && !dragging)
                .overlay {
                    // in a list of several picks a tap picks and unpicks the record
                    if selection.on && selection.multi { Color.clear.contentShape(Rectangle()).onTapGesture { selection.toggle(id) } }
                }
                // the tile, the highlight of a swipe and of a picked record are one shape: the highlight is the tile in another colour
                .background(shape.fill(picked || dragging ? Theme.sel : (tile == nil ? Color.clear : Theme.tile)))
                .offset(x: dx)
        }
        // the underlay is a background: it takes the size of the record and never makes the record taller than it is
        .background(alignment: .trailing) {
            shape.fill(Theme.accent)
                .overlay(alignment: .trailing) { Icon(icon, 22).foregroundStyle(Theme.onAccent).padding(.trailing, 18) }
                .opacity(dragging ? 1 : 0)
        }
        .clipShape(shape)
        // a tile moves in with its folder, so everything the record draws moves with it
        .padding(.leading, tile.map { 12 + CGFloat($0) * 16 } ?? 8)
        .padding(.trailing, tile == nil ? 8 : 12)
        .padding(.bottom, 4)
        .gesture(HPan(direction: .left, enabled: swipes && !selection.on, row: true) { t in
            dragging = true
            let x = min(0, t)
            dx = x > -reach ? x : -reach + (x + reach) * 0.25
            if !crossed, t <= -reach * 0.7 {
                crossed = true
                Haptics.threshold()
            } else if crossed, t > -reach * 0.7 {
                crossed = false
            }
        } onEnd: { t, v in
            let fire = t <= -reach * 0.7 || v < -520
            crossed = false
            if fire { Haptics.settle() }
            withAnimation(Theme.drawer) { dx = 0 }
            Task { @MainActor in
                try? await Task.sleep(for: .milliseconds(fire ? 230 : 320))
                if fire { (action ?? { selection.begin(id, multi: multi) })() }
                try? await Task.sleep(for: .milliseconds(120))
                dragging = false
            }
        })
        .animation(.easeOut(duration: 0.2), value: picked)
        .accessibilityElement(children: .contain)
        .accessibilityAddTraits(picked ? .isSelected : [])
    }
}

/// An action of the panel at the bottom: it works on the records that are picked.
struct PanelAction: Identifiable {
    let id = UUID()
    var icon: String
    var title: String
    var destructive = false
    /// The action is for one record: it waits while there are several picked.
    var single = false
    var run: ([String]) -> Void
}

/// The capsule at the bottom of the select mode: the actions as icons (their words are read by VoiceOver), then "..." with the rest in a menu with words.
struct ActionPanel: View {
    var main: [PanelAction]
    var icons: [PanelAction] = []
    var more: [PanelAction] = []

    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(\.shellInsets) private var insets

    var body: some View {
        let none = selection.ids.isEmpty
        HStack(spacing: 2) {
            ForEach(main + icons) { a in button(a, off: none || (a.single && selection.ids.count != 1)) }
            if !more.isEmpty {
                Button {
                    pop.show(.bottomTrailing, bottomInset: insets.bottom + 90) {
                        ForEach(more) { a in
                            PopRow(icon: a.icon, title: a.title, destructive: a.destructive, enabled: !(a.single && selection.ids.count != 1)) { a.run(selection.ids) }
                        }
                    }
                } label: {
                    Icon("more", 22).foregroundStyle(Theme.fg).frame(width: 44, height: 44).contentShape(Capsule())
                }
                .buttonStyle(SoftPress(radius: 22))
                .disabled(none)
                .opacity(none ? 0.4 : 1)
                .accessibilityLabel(Text("common.more"))
            }
        }
        .padding(6)
        .background(Capsule(style: .continuous).fill(Theme.pop))
        .overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .shadow(color: Theme.shadow, radius: 18, x: 0, y: 10)
        .onGeometryChange(for: CGRect.self) { $0.frame(in: .global) } action: { selection.panelFrame = $0 }
        .frame(maxWidth: .infinity)
        .padding(.bottom, insets.bottom + 18)
        .transition(.move(edge: .bottom).combined(with: .opacity))
    }

    private func button(_ a: PanelAction, off: Bool) -> some View {
        Button {
            let ids = selection.ids
            guard !ids.isEmpty else { return }
            a.run(ids)
        } label: {
            Icon(a.icon, 22).foregroundStyle(a.destructive ? Theme.critT : Theme.accentT)
                .padding(.horizontal, 11)
                .frame(minWidth: 44, minHeight: 44)
                .contentShape(Capsule())
        }
        .buttonStyle(SoftPress(radius: 22))
        .disabled(off)
        .opacity(off ? 0.4 : 1)
        .accessibilityLabel(Text(a.title))
    }
}
