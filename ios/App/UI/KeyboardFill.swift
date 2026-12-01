import SwiftUI
import UIKit

/// The system keyboard has rounded top corners, and under the bar of keys that stands on it they leave two small gaps where the screen behind shows
/// through. This fills the strip under the bar with the colour of the keyboard, behind the keyboard, so that the bar seems to reach under the corners.
private struct KeyboardCornerFill: ViewModifier {
    /// The height of the bar of keys (it is part of the frame the keyboard reports).
    let barHeight: CGFloat
    @State private var edge: CGFloat?

    func body(content: Content) -> some View {
        content
            .overlay {
                GeometryReader { g in
                    if let edge {
                        Theme.keyboard
                            .frame(width: g.size.width, height: 120)
                            .position(x: g.size.width / 2, y: edge + 60)
                            .transition(.opacity)
                    }
                }
                .ignoresSafeArea()
                .allowsHitTesting(false)
            }
            .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillChangeFrameNotification)) { note in
                guard let end = note.userInfo?[UIResponder.keyboardFrameEndUserInfoKey] as? CGRect else { return }
                let screen = UIScreen.main.bounds.height
                let duration = (note.userInfo?[UIResponder.keyboardAnimationDurationUserInfoKey] as? Double) ?? 0.25
                withAnimation(.easeOut(duration: duration)) {
                    edge = end.minY < screen - 1 ? end.minY + barHeight : nil
                }
            }
    }
}

extension View {
    /// Fills the gaps at the corners of the keyboard under its bar of keys (see `KeyboardCornerFill`).
    func keyboardCornerFill(barHeight: CGFloat = 46) -> some View { modifier(KeyboardCornerFill(barHeight: barHeight)) }
}
