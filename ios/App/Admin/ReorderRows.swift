import LinagerKit
import SwiftUI

/// Rows of one height that are put in another order by dragging the handle at the right of a row: the row follows the finger, the others step
/// aside, a tick says each time it passes one, and when it is let go it settles in its place.
struct ReorderRows<Item: Identifiable, Row: View>: View where Item.ID: Hashable {
    let items: [Item]
    var rowHeight: CGFloat = 58
    /// A row was moved from the first place to the second.
    let onMove: (Int, Int) -> Void
    @ViewBuilder let row: (Item) -> Row

    @State private var dragging: Item.ID?
    @State private var offset: CGFloat = 0
    @State private var lastTarget: Int?
    @State private var settling: Item.ID?
    @State private var settleOffset: CGFloat = 0

    var body: some View {
        let from = dragging.flatMap { id in items.firstIndex { $0.id == id } }
        let to = from.map { Reorder.target(from: $0, offset: Double(offset), height: Double(rowHeight), count: items.count) }
        VStack(spacing: 0) {
            ForEach(Array(items.enumerated()), id: \.element.id) { i, item in
                let mine = dragging == item.id
                row(item)
                    .frame(height: rowHeight)
                    .overlay(alignment: .trailing) { handle(item, index: i) }
                    .background(mine ? Theme.sel : .clear, in: RoundedRectangle(cornerRadius: 14, style: .continuous))
                    .shadow(color: mine ? Theme.shadow.opacity(0.35) : .clear, radius: 10, y: 4)
                    .offset(y: mine ? offset : settling == item.id ? settleOffset : shift(i, from, to))
                    .zIndex(mine || settling == item.id ? 1 : 0)
                    .animation(mine ? nil : Theme.quick, value: shift(i, from, to))
            }
        }
        .padding(.horizontal, 8)
    }

    private func shift(_ i: Int, _ from: Int?, _ to: Int?) -> CGFloat {
        guard let from, let to else { return 0 }
        if from < to, i > from, i <= to { return -rowHeight }
        if from > to, i >= to, i < from { return rowHeight }
        return 0
    }

    private func handle(_ item: Item, index: Int) -> some View {
        Icon("grip", 20).foregroundStyle(Theme.mute)
            .frame(width: 56, height: rowHeight)
            .contentShape(Rectangle())
            .highPriorityGesture(
                DragGesture(minimumDistance: 0, coordinateSpace: .global)
                    .onChanged { v in
                        if dragging == nil {
                            dragging = item.id
                            lastTarget = index
                            Haptics.threshold()
                        }
                        guard dragging == item.id else { return }
                        // the row stays inside the list
                        let lo = -CGFloat(index) * rowHeight, hi = CGFloat(items.count - 1 - index) * rowHeight
                        offset = min(max(v.translation.height, lo), hi)
                        let t = Reorder.target(from: index, offset: Double(offset), height: Double(rowHeight), count: items.count)
                        if t != lastTarget {
                            lastTarget = t
                            Haptics.choose()
                        }
                    }
                    .onEnded { _ in
                        guard dragging == item.id else { return }
                        let t = Reorder.target(from: index, offset: Double(offset), height: Double(rowHeight), count: items.count)
                        var tx = Transaction()
                        tx.disablesAnimations = true
                        withTransaction(tx) {
                            settling = item.id
                            settleOffset = offset - CGFloat(t - index) * rowHeight
                            dragging = nil
                            offset = 0
                            if t != index { onMove(index, t) }
                        }
                        withAnimation(Theme.snap) { settleOffset = 0 }
                        Haptics.settle()
                        Task { @MainActor in
                            try? await Task.sleep(for: .milliseconds(320))
                            if settling == item.id { settling = nil }
                        }
                    }
            )
            .accessibilityLabel(Text("admin.reorder.handle"))
    }
}
