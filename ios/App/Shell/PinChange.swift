import LinagerKit
import SwiftUI

/// A fingerprint of a certificate in groups of letters, as the desktop application shows it.
struct FingerprintView: View {
    let fingerprint: String

    var body: some View {
        Text(fingerprint)
            .font(.ubMono(13))
            .foregroundStyle(Theme.fg2)
            .textSelection(.enabled)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(14)
            .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.chip))
    }
}

/// The server shows another certificate than the pinned one. The person compares the two fingerprints and either closes this (nothing
/// changes) or pins the new one, which is only right when the certificate of the server was renewed on purpose.
struct PinChangeSheet: View {
    @Environment(AppModel.self) private var model
    @Environment(\.dismiss) private var dismiss
    @Environment(PopCenter.self) private var pop

    var body: some View {
        VStack(alignment: .leading, spacing: 14) {
            HStack {
                Text("pin.title").font(.ub(22, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg)
                Spacer()
                IconButton(icon: "x", label: "common.close") { dismiss() }
            }
            if let p = model.pinProblem {
                Caption("pin.pinned")
                FingerprintView(fingerprint: p.pinned)
                if let seen = p.seen {
                    Caption("pin.offered").padding(.top, 6)
                    FingerprintView(fingerprint: seen)
                }
                Text("pin.acceptHint").font(.ub(13)).foregroundStyle(Theme.mute)
                Button {
                    pop.ask(L("pin.accept.title"), message: L("pin.accept.text"), button: L("pin.accept")) { model.acceptNewCertificate(); dismiss() }
                } label: {
                    Text("pin.accept").font(.ub(17, .medium)).foregroundStyle(p.seen == nil ? Theme.mute : Theme.onAccent)
                        .frame(maxWidth: .infinity).frame(height: 50)
                        .background(Capsule(style: .continuous).fill(p.seen == nil ? Theme.chip : Theme.crit))
                }
                .buttonStyle(.plain)
                .disabled(p.seen == nil)
            }
            Spacer(minLength: 0)
        }
        .padding(20)
        .background(Theme.bg.ignoresSafeArea())
        .presentationCornerRadius(30)
        .popHost()
    }
}
