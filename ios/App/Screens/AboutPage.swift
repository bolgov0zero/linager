import SwiftUI
import UIKit

/// "About": the logo typed pixel by pixel, the name and the version, the links and the licences, and the signature at the foot.
struct AboutPage: View {
    @Environment(Toaster.self) private var toaster
    @Environment(\.openURL) private var openURL
    @State private var licenses = false

    private static let source = "https://github.com/bolgov0zero/linager"

    var body: some View {
        VStack(spacing: 0) {
            hero
            tile
            Spacer(minLength: 30)
            foot
        }
        .padding(.horizontal, 20)
        .frame(maxWidth: .infinity)
        .containerRelativeFrame(.vertical, alignment: .top) { height, _ in max(580, height - 40) }
        .sheet(isPresented: $licenses) { LicensesSheet() }
    }

    private var hero: some View {
        VStack(spacing: 0) {
            PixelLogo()
            Text(verbatim: "Linager").font(.ub(34, .bold, relativeTo: .largeTitle)).tracking(-0.7).foregroundStyle(Theme.fg).padding(.top, 18)
            Text("about.tagline").font(.ub(15)).foregroundStyle(Theme.fg2).multilineTextAlignment(.center).padding(.top, 6)
            Button {
                UIPasteboard.general.string = info("CFBundleShortVersionString") + " (" + info("CFBundleVersion") + ")"
                toaster.show(L("common.copied"))
            } label: {
                HStack(spacing: 8) {
                    Text(L("about.versionChip", info("CFBundleShortVersionString"), info("CFBundleVersion"))).font(.ubMono(13, relativeTo: .footnote))
                    Icon("copy", 15).foregroundStyle(Theme.mute)
                }
                .foregroundStyle(Theme.chipFg)
                .padding(.leading, 14).padding(.trailing, 12).frame(height: 32)
                .background(Capsule(style: .continuous).fill(Theme.chip))
                .contentShape(Capsule())
            }
            .buttonStyle(.plain)
            .accessibilityHint(Text("about.copyVersion"))
            .padding(.top, 14)
        }
        .padding(.top, 34).padding(.bottom, 26)
        .background(alignment: .top) {
            RadialGradient(colors: [Theme.accent.opacity(0.22), Theme.accent.opacity(0)], center: .center, startRadius: 0, endRadius: 170)
                .frame(width: 340, height: 340)
                .offset(y: -80)
                .allowsHitTesting(false)
        }
    }

    private var tile: some View {
        VStack(spacing: 0) {
            row("code", "about.source", "GitHub") { open(Self.source) }
            Rectangle().fill(Theme.line).frame(height: 1)
            row("sparkles", "about.news", info("CFBundleShortVersionString")) { open(Self.source + "/releases") }
            Rectangle().fill(Theme.line).frame(height: 1)
            row("shieldok", "about.licenses", "Apache 2.0") { licenses = true }
        }
        .background(Theme.tile)
        .clipShape(RoundedRectangle(cornerRadius: 20, style: .continuous))
    }

    private func row(_ icon: String, _ title: LocalizedStringKey, _ value: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack(spacing: 14) {
                Icon(icon, 20).foregroundStyle(Theme.accentT)
                Text(title).font(.ub(15.5)).foregroundStyle(Theme.fg)
                Spacer(minLength: 8)
                Text(verbatim: value).font(.ub(13.5)).foregroundStyle(Theme.mute)
                Icon("right", 16).foregroundStyle(Theme.mute)
            }
            .padding(.horizontal, 16)
            .frame(minHeight: 54)
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress())
    }

    private var foot: some View {
        VStack(spacing: 3) {
            Text(verbatim: "w/ ❤️ by bolgov0zero").font(.ub(14, .medium)).foregroundStyle(Theme.fg2).padding(.bottom, 3)
            Text(verbatim: "Copyright © 2026 bolgov0zero")
            Text("about.font")
        }
        .font(.ub(12, .regular, relativeTo: .caption))
        .foregroundStyle(Theme.mute)
        .multilineTextAlignment(.center)
        .padding(.horizontal, 16)
        .padding(.bottom, 8)
    }

    private func open(_ address: String) {
        if let url = URL(string: address) { openURL(url) }
    }

    private func info(_ key: String) -> String { Bundle.main.infoDictionary?[key] as? String ?? "?" }
}

/// The logo of the application (web/public/icon.svg, a grid of 14), its pixels coming one after another as they are typed. A tap does it again.
private struct PixelLogo: View {
    @Environment(\.accessibilityReduceMotion) private var still
    @State private var typed = 0
    @State private var run = 0

    private static let side: CGFloat = 112
    private static let keys: [(CGFloat, CGFloat)] = [(2, 3), (4, 5), (6, 7), (4, 9)]

    var body: some View {
        let unit = Self.side / 14
        Canvas { context, _ in
            context.fill(Path(CGRect(x: 0, y: 0, width: Self.side, height: Self.side)), with: .color(Color(UIColor(rgb: 0x0F1218))))
            for (i, key) in Self.keys.enumerated() where i < typed {
                context.fill(Path(CGRect(x: key.0 * unit, y: key.1 * unit, width: 2 * unit, height: 2 * unit)), with: .color(Color(UIColor(rgb: 0xE6E9EF))))
            }
            // the cursor comes last
            if typed > Self.keys.count {
                context.fill(Path(CGRect(x: 8 * unit, y: 10 * unit, width: 4 * unit, height: 2 * unit)), with: .color(Color(UIColor(rgb: 0x7D9CFF))))
            }
        }
        .frame(width: Self.side, height: Self.side)
        .clipShape(RoundedRectangle(cornerRadius: 27, style: .continuous))
        .overlay(RoundedRectangle(cornerRadius: 27, style: .continuous).strokeBorder(.white.opacity(0.09), lineWidth: 1))
        .shadow(color: .black.opacity(0.35), radius: 18, y: 14)
        .onTapGesture { run += 1 }
        .task(id: run) {
            let all = Self.keys.count + 1
            if still { typed = all; return }
            typed = 0
            try? await Task.sleep(for: .milliseconds(200))
            while typed < all, !Task.isCancelled {
                typed += 1
                try? await Task.sleep(for: .milliseconds(110))
            }
        }
        .accessibilityHidden(true)
    }
}

/// What the application is made of, and under which licences.
private struct LicensesSheet: View {
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            HStack {
                Text("about.licenses").font(.ub(22, .bold, relativeTo: .title2)).foregroundStyle(Theme.fg)
                Spacer()
                IconButton(icon: "x", label: "common.close") { dismiss() }
            }
            .padding(.horizontal, 20).padding(.top, 18)
            ScrollView {
                VStack(spacing: 8) {
                    entry("Linager", "Apache 2.0", "© 2026 bolgov0zero")
                    entry(L("about.lic.font"), "UFL 1.0", "© Canonical Ltd.")
                    entry(L("about.lic.icons"), "ISC", "lucide.dev")
                    entry("SwiftTerm", "MIT", L("about.lic.terminal"))
                    entry("IronRDP", "MIT / Apache 2.0", L("about.lic.rdp"))
                }
                .padding(20)
            }
            .scrollBounceBehavior(.basedOnSize)
        }
        .background(Theme.bg.ignoresSafeArea())
        .presentationDetents([.medium, .large])
        .presentationCornerRadius(30)
    }

    private func entry(_ name: String, _ license: String, _ note: String) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            HStack(alignment: .firstTextBaseline) {
                Text(verbatim: name).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
                Spacer(minLength: 12)
                Text(verbatim: license).font(.ub(12.5)).foregroundStyle(Theme.accentT)
            }
            Text(verbatim: note).font(.ub(12.5)).foregroundStyle(Theme.mute)
        }
        .padding(.horizontal, 14).padding(.vertical, 12)
        .background(RoundedRectangle(cornerRadius: 16, style: .continuous).fill(Theme.chip))
        .accessibilityElement(children: .combine)
    }
}
