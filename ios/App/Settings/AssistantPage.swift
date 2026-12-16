import LinagerKit
import SwiftUI

/// "Assistant" of the Settings: how the screen of a computer is carried to the clients and at what quality. The settings belong to the account:
/// one set for every computer and every client. A choice is saved at once.
struct AssistantPage: View {
    @Environment(AppModel.self) private var model
    @Environment(Toaster.self) private var toaster
    @State private var settings: AssistSettings?
    @State private var error: String?
    @State private var more = false
    /// The saves go one after another: the last choice wins.
    @State private var saving: Task<Void, Never>?

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let s = settings {
                content(s)
            } else if let error {
                InlineError(text: error).padding(.top, 20)
            } else {
                ProgressView().frame(maxWidth: .infinity).padding(40)
            }
        }
        .task { await load() }
    }

    private func load() async {
        do {
            settings = try await model.assistantSettings()
            error = nil
        } catch {
            // a server of an earlier version has no such page of settings
            self.error = L("assist.q.unavailable")
        }
    }

    private func save(_ next: AssistSettings) {
        guard next != settings else { return }
        Haptics.choose()
        withAnimation(Theme.quick) { settings = next }
        let before = saving
        saving = Task {
            await before?.value
            do {
                try await model.setAssistantSettings(next)
            } catch {
                toaster.show(L("remote.settings.failed"))
                await load()
            }
        }
    }

    private func change(_ edit: (inout AssistSettings) -> Void) {
        guard var s = settings else { return }
        edit(&s)
        save(s)
    }

    private func binding<V: Hashable>(_ get: @escaping (AssistSettings) -> V, _ set: @escaping (inout AssistSettings, V) -> Void, _ fallback: V) -> Binding<V> {
        Binding(get: { settings.map(get) ?? fallback }, set: { v in change { set(&$0, v) } })
    }

    @ViewBuilder private func content(_ s: AssistSettings) -> some View {
        caption("assist.q.method")
        SegBar(options: [("tiles", L("assist.q.tiles")), ("vp9", "VP9")], selection: binding({ $0.codec ?? "tiles" }, { $0.codec = $1 }, "tiles"))
            .padding(.horizontal, 16)
        if s.codec == "vp9" && !Vp9Decoder.supported {
            note("assist.q.noVp9App", tint: Theme.warnT)
        }
        caption("assist.q.quality")
        ForEach(AssistSettings.Preset.allCases, id: \.self) { p in tile(p, on: s.preset == p) }
        ToggleRow(title: "assist.q.cursor", isOn: binding({ $0.showCursor ?? false }, { $0.showCursor = $1 }, false))
        // a server of an earlier version says nothing of the effects
        if s.effects != nil {
            ToggleRow(title: "assist.q.effects", isOn: binding({ $0.effects == "off" }, { $0.effects = $1 ? "off" : "on" }, false))
        }
        row(icon: "sliders", title: "assist.q.more", value: s.preset == nil ? L("assist.q.own") : "", chevron: more ? "up" : "down") {
            withAnimation(Theme.quick) { more.toggle() }
        }
        if more { fine(s) }
        note("assist.q.scope")
    }

    @ViewBuilder private func fine(_ s: AssistSettings) -> some View {
        caption("assist.q.fps")
        SegBar(options: AssistSettings.fpsSteps.map { ($0, "\($0)") }, selection: binding({ $0.fps }, { $0.fps = $1 }, 15))
            .padding(.horizontal, 16)
        caption("assist.q.limit")
        // zero stands for "no limit"
        SegBar(options: AssistSettings.mbitSteps.map { ($0, $0.formatted()) } + [(0, "∞")],
               selection: binding({ $0.nolimit ? 0 : $0.mbit }, { s, v in
                   s.nolimit = v == 0
                   if v > 0 { s.mbit = v }
               }, 4))
            .padding(.horizontal, 16)
        if s.codec != "vp9" {
            caption("assist.q.colors")
            SegBar(options: AssistSettings.colorModes.map { ($0, L("assist.q.color.\($0)")) }, selection: binding({ $0.colors }, { $0.colors = $1 }, "24"))
                .padding(.horizontal, 16)
        }
        ToggleRow(title: "assist.q.auto", isOn: binding({ $0.auto }, { $0.auto = $1 }, true))
        row(icon: "reset", title: "assist.q.reset", value: "", chevron: nil) {
            var next = s.with(.normal)
            next.auto = true
            next.showCursor = false
            if next.effects != nil { next.effects = "on" }
            save(next)
        }
    }

    private func tile(_ p: AssistSettings.Preset, on: Bool) -> some View {
        Button {
            if let s = settings { save(s.with(p)) }
        } label: {
            HStack(spacing: 12) {
                Icon(p == .eco ? "leaf" : p == .normal ? "gauge" : "sparkles", 20).foregroundStyle(on ? Theme.accentT : Theme.fg2)
                VStack(alignment: .leading, spacing: 2) {
                    Text(L("assist.q.\(p.rawValue)")).font(.ub(15.5)).foregroundStyle(Theme.fg)
                    Text(L("assist.q.figure", p.mbit.formatted(), p.fps)).font(.ub(12.5)).foregroundStyle(Theme.mute)
                }
                Spacer(minLength: 8)
                Icon("check", 18).foregroundStyle(Theme.accentT).opacity(on ? 1 : 0)
            }
            .padding(.horizontal, 14).padding(.vertical, 13)
            .background(RoundedRectangle(cornerRadius: Theme.rSeg, style: .continuous).fill(on ? Theme.accentSoft : Theme.hover))
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress())
        .padding(.horizontal, 16).padding(.bottom, 8)
        .accessibilityAddTraits(on ? .isSelected : [])
    }

    private func row(icon: String, title: LocalizedStringKey, value: String, chevron: String?, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            HStack(spacing: 12) {
                Icon(icon, 18).foregroundStyle(Theme.fg2)
                Text(title).font(.ub(15.5)).foregroundStyle(Theme.fg)
                Spacer(minLength: 8)
                Text(value).font(.ub(14)).foregroundStyle(Theme.mute)
                if let chevron { Icon(chevron, 16).foregroundStyle(Theme.mute) }
            }
            .padding(.horizontal, 20).padding(.vertical, 13)
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress())
    }

    private func caption(_ key: LocalizedStringKey) -> some View {
        Caption(key).padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 8)
    }

    private func note(_ key: LocalizedStringKey, tint: Color = Theme.mute) -> some View {
        Text(key).font(.ub(12.5)).foregroundStyle(tint).padding(.horizontal, 20).padding(.top, 12)
    }
}
