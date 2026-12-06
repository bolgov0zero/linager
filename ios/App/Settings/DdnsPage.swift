import LinagerKit
import SwiftUI

/// "DDNS" of the Settings: the phone tells DuckDNS the address it has now, so that a name of the list of the server points to it. The state is the card
/// (the address and what it is), the last updates, and the account of DuckDNS; the bar below updates by hand.
struct DdnsPage: View {
    @Environment(ShellModel.self) private var shell
    @Environment(Toaster.self) private var toaster
    private let ddns = DdnsModel.shared
    @State private var name = ""
    @State private var token = ""
    @State private var reveal = false
    @State private var backgroundShown = false
    @FocusState private var focus: Field?

    private enum Field { case name, token }

    var body: some View {
        let state = ddns.state
        VStack(alignment: .leading, spacing: 0) {
            ToggleRow(title: "ddns.enable", isOn: Binding(get: { ddns.state.enabled }, set: { ddns.setEnabled($0) }))
                .padding(.top, 6)
            if state.enabled {
                card(state)
                if let text = failureText(state) { UpdateNote(tone: .bad, icon: "alert", text: text).padding(.horizontal, 20).padding(.top, 10) }
                history(state)
                account
                if shell.connections.background.state.needsLook { background }
            } else {
                HStack(spacing: 10) {
                    Icon("globe", 18)
                    Text("ddns.off").font(.ub(14))
                }
                .foregroundStyle(Theme.mute)
                .padding(.horizontal, 20).padding(.top, 14)
            }
        }
        .padding(.bottom, state.enabled ? 110 : 0)
        .onAppear {
            name = ddns.state.name
            token = ddns.token
        }
        .onChange(of: name) { _, v in ddns.setName(v) }
        .onChange(of: token) { _, v in ddns.setToken(v) }
        .onChange(of: focus) { _, now in
            if now == nil {
                name = ddns.state.name // what was kept: lowercase, without the suffix
                ddns.commit()
            }
        }
        .sheet(isPresented: $backgroundShown) { BackgroundWorkSheet(work: shell.connections.background) }
    }

    // MARK: the card

    private func card(_ s: DdnsState) -> some View {
        let tone: Color = s.status == .ok ? Theme.okT : s.status == .failed ? Theme.critT : Theme.mute
        let dot: Color = s.status == .ok ? Theme.ok : s.status == .failed ? Theme.crit : Theme.off
        return VStack(alignment: .leading, spacing: 0) {
            HStack(spacing: 10) {
                Circle().fill(dot).frame(width: 10, height: 10)
                    .background(Circle().fill(dot.opacity(0.18)).frame(width: 18, height: 18))
                    .frame(width: 18)
                Text(L(s.status == .ok ? "ddns.state.ok" : s.status == .failed ? "ddns.state.failed" : "ddns.state.idle"))
                    .font(.ub(14, .medium)).foregroundStyle(tone)
            }
            Text(s.status == .idle || s.lastIP.isEmpty ? "—" : s.lastIP)
                .font(.ubMono(34)).foregroundStyle(Theme.fg)
                .lineLimit(1).minimumScaleFactor(0.5)
                .padding(.top, 16).padding(.bottom, 4)
            HStack(spacing: 7) {
                Icon("globe", 15)
                Text(ddns.address.isEmpty ? "—" : ddns.address).font(.ubMono(14)).lineLimit(1).minimumScaleFactor(0.8)
                if !ddns.address.isEmpty {
                    Button {
                        UIPasteboard.general.string = ddns.address
                        toaster.show(L("common.copied"))
                    } label: {
                        Icon("copy", 15).foregroundStyle(Theme.mute).frame(width: 30, height: 30).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(L("common.copy"))
                }
            }
            .foregroundStyle(Theme.fg2)
        }
        .padding(.horizontal, 18).padding(.top, 18).padding(.bottom, 14)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(RoundedRectangle(cornerRadius: 26, style: .continuous).fill(Theme.chip))
        .padding(.horizontal, 20).padding(.top, 8)
        .accessibilityElement(children: .combine)
    }

    private func failureText(_ s: DdnsState) -> String? {
        guard s.status == .failed, let why = s.failure else { return nil }
        return L(why == .rejected ? "ddns.err.rejected" : "ddns.err.offline")
    }

    // MARK: the history

    @ViewBuilder private func history(_ s: DdnsState) -> some View {
        if s.status != .idle, !s.history.isEmpty {
            Caption("ddns.history").padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 4)
            VStack(spacing: 0) {
                ForEach(Array(s.history.enumerated()), id: \.element.id) { n, e in
                    if n > 0 { Rectangle().fill(Theme.line).frame(height: 1) }
                    HStack(spacing: 12) {
                        Text(e.time.formatted(date: .omitted, time: .shortened)).font(.ub(13)).foregroundStyle(Theme.mute).frame(width: 62, alignment: .leading)
                        Text(e.ip).font(.ubMono(14)).foregroundStyle(Theme.fg).lineLimit(1).minimumScaleFactor(0.7)
                        Spacer(minLength: 6)
                        Text(L("ddns.src.\(e.source.rawValue)")).font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1)
                        Circle().fill(e.changed ? Theme.accent : .clear).frame(width: 8, height: 8)
                            .accessibilityLabel(e.changed ? Text("ddns.newIP") : Text(verbatim: ""))
                    }
                    .padding(.vertical, 9)
                }
            }
            .padding(.horizontal, 20)
        }
    }

    // MARK: the account

    private var account: some View {
        VStack(alignment: .leading, spacing: 0) {
            Caption("ddns.account").padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 6)
            box("ddns.name", bad: ddns.state.status == .failed) {
                HStack(spacing: 6) {
                    TextField("", text: $name, prompt: Text("ddns.name.prompt").foregroundStyle(Theme.mute))
                        .font(.ub(15)).keyboardType(.URL).focused($focus, equals: .name).submitLabel(.next)
                        .onSubmit { focus = .token }
                    Text(verbatim: ".duckdns.org").font(.ubMono(14)).foregroundStyle(Theme.mute).padding(.trailing, 14)
                }
                .padding(.leading, 14)
            }
            if !name.isEmpty, !DdnsName.isValid(DdnsName.normalize(name)) {
                InlineError(text: L("ddns.err.name")).padding(.top, -6)
            }
            box("ddns.token", bad: ddns.state.status == .failed) {
                HStack(spacing: 4) {
                    Group {
                        if reveal {
                            TextField("", text: $token, prompt: Text(verbatim: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx").foregroundStyle(Theme.mute))
                        } else {
                            SecureField("", text: $token, prompt: Text(verbatim: "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx").foregroundStyle(Theme.mute))
                        }
                    }
                    .font(.ubMono(14.5)).focused($focus, equals: .token).submitLabel(.done)
                    .onSubmit { focus = nil }
                    Button { reveal.toggle() } label: {
                        Icon(reveal ? "eyeoff" : "eye", 19).foregroundStyle(Theme.fg2).frame(width: 38, height: 38).contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityLabel(L("ddns.token.show"))
                }
                .padding(.leading, 14).padding(.trailing, 4)
            }
        }
        .foregroundStyle(Theme.fg)
        .tint(Theme.accent)
        .textInputAutocapitalization(.never)
        .autocorrectionDisabled()
    }

    private func box<C: View>(_ title: LocalizedStringKey, bad: Bool, @ViewBuilder _ content: () -> C) -> some View {
        VStack(alignment: .leading, spacing: 5) {
            Text(title).font(.ub(12)).foregroundStyle(Theme.mute).padding(.horizontal, 2)
            content()
                .frame(minHeight: 46)
                .background(RoundedRectangle(cornerRadius: 15, style: .continuous).fill(Theme.chip))
                .overlay(RoundedRectangle(cornerRadius: 15, style: .continuous).strokeBorder(bad ? Theme.crit.opacity(0.6) : Theme.line, lineWidth: 1))
        }
        .padding(.horizontal, 20).padding(.bottom, 12)
    }

    // MARK: the background

    private var background: some View {
        VStack(alignment: .leading, spacing: 0) {
            Caption("ddns.background").padding(.horizontal, 20).padding(.top, 16).padding(.bottom, 2)
            let state = shell.connections.background.state
            LinkRow(title: "bg.title", value: L(state == .off ? "bg.row.off" : state == .notSet ? "bg.row.notSet" : "bg.row.denied"),
                    tint: state == .off ? nil : Theme.warnT) { backgroundShown = true }
        }
    }
}

/// How long ago, in the words of a line of the bar: "just now", "5 min ago".
func ddnsAgo(_ date: Date, now: Date) -> String {
    let s = max(0, Int(now.timeIntervalSince(date)))
    if s < 10 { return L("ddns.ago.now") }
    if s < 60 { return L("ddns.ago.s", s) }
    if s < 3600 { return L("ddns.ago.m", s / 60) }
    if s < 86_400 { return L("ddns.ago.h", s / 3600) }
    return L("ddns.ago.d", s / 86_400)
}

/// The bar over the page: how long ago the address was sent, and the button that sends it now.
struct DdnsBar: View {
    private let ddns = DdnsModel.shared

    var body: some View {
        TimelineView(.periodic(from: .now, by: 15)) { ctx in
            let s = ddns.state
            HStack(spacing: 4) {
                VStack(alignment: .leading, spacing: 1) {
                    Text(title(s, ctx.date)).font(.ub(15, .medium)).foregroundStyle(Theme.fg)
                    Text(subtitle(s)).font(.ub(12)).foregroundStyle(Theme.mute)
                }
                .padding(.leading, 14).padding(.trailing, 10)
                Button { Task { await ddns.run(.manual) } } label: {
                    ZStack {
                        Circle().fill(Theme.accent)
                        if ddns.busy { ProgressView().tint(Theme.onAccent) } else { Icon("rotate", 21).foregroundStyle(Theme.onAccent) }
                    }
                    .frame(width: 46, height: 46)
                    .opacity(ddns.configured ? 1 : 0.4)
                }
                .buttonStyle(.plain)
                .disabled(!ddns.configured || ddns.busy)
                .accessibilityLabel(L("ddns.refresh"))
            }
            .padding(6)
            .background(Capsule(style: .continuous).fill(Theme.pop))
            .overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
            .shadow(color: Theme.shadow.opacity(0.25), radius: 14, y: 6)
            .padding(.bottom, 18)
        }
        .frame(maxWidth: .infinity)
        // the dock of the minimized connections makes way for it
        .preference(key: BottomBarKey.self, value: true)
    }

    private func title(_ s: DdnsState, _ now: Date) -> String {
        if ddns.busy { return L("ddns.busy") }
        guard s.status != .idle, let t = s.lastTime else { return L("ddns.state.idle") }
        return ddnsAgo(t, now: now)
    }

    private func subtitle(_ s: DdnsState) -> String {
        switch s.status {
        case .ok: L("ddns.updated", s.lastTime?.formatted(date: .omitted, time: .shortened) ?? "")
        case .failed: L("ddns.notDone")
        case .idle: L("ddns.fill")
        }
    }
}
