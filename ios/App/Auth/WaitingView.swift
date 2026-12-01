import LinagerKit
import SwiftUI

/// The phone signed in, but an administrator has not approved it yet (Settings → Devices in the desktop application). The server lets it ask
/// who it is and sign out, nothing else: the model asks again every few seconds, and this screen goes on by itself when the answer changes.
struct WaitingView: View {
    @Environment(AppModel.self) private var model
    @State private var since = Date()

    var body: some View {
        VStack(spacing: 14) {
            Spacer()
            Icon("lock", 44).foregroundStyle(Theme.mute)
            Text("wait.title").font(.ub(24, .bold, relativeTo: .title)).foregroundStyle(Theme.fg).multilineTextAlignment(.center)
            Text(L("wait.text", model.endpoint?.display ?? "")).font(.ub(15)).foregroundStyle(Theme.fg2).multilineTextAlignment(.center)
            TimelineView(.periodic(from: since, by: 1)) { context in
                Text(clock(context.date)).font(.ubMono(24)).foregroundStyle(Theme.fg).monospacedDigit().accessibilityHidden(true)
            }
            Text("wait.hint").font(.ub(13)).foregroundStyle(Theme.mute).multilineTextAlignment(.center)
            if model.waitingOffline { FormNote(text: L("wait.offline"), tone: .warn) }
            Spacer()
            SecondaryButton(title: "wait.signOut") { Task { await model.signOut() } }
        }
        .padding(.horizontal, 28)
        .padding(.bottom, 30)
        .frame(maxWidth: 460)
        .frame(maxWidth: .infinity)
        .background(Theme.bg.ignoresSafeArea())
        .onAppear { since = Date() }
    }

    private func clock(_ now: Date) -> String {
        let s = max(0, Int(now.timeIntervalSince(since)))
        return String(format: "%d:%02d", s / 60, s % 60)
    }
}
