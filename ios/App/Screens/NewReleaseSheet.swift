import LinagerKit
import SwiftUI

/// A newer release: its version and its description. Nothing is downloaded here.
struct NewReleaseSheet: View {
    let release: AppRelease
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        SheetFrame(title: L("appupd.title"), subtitle: L("appupd.subtitle", release.version.versionLabel, AppInfo.version.versionLabel)) {
            Group {
                if release.notes.isEmpty {
                    Text("upd.notes.empty").foregroundStyle(Theme.mute)
                } else {
                    MarkdownView(text: release.notes).foregroundStyle(Theme.fg)
                }
            }
            .font(.ub(14.5))
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 20)
        } footer: {
            ShortButton(title: L("common.close")) { dismiss() }
        }
        .presentationDetents([.medium, .large])
        .presentationCornerRadius(30)
    }
}
