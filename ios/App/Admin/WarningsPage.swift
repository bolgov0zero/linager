import LinagerKit
import SwiftUI

/// The warnings: which problems of a device put it among the "Problem" ones. One setting of the server for every client.
@MainActor
@Observable
final class WarningsModel {
    private(set) var saved: Set<WarnKind> = []
    var chosen: Set<WarnKind> = []
    private(set) var loaded = false
    private(set) var working = false
    var error: String?
    private weak var app: AppModel?

    var dirty: Bool { loaded && saved != chosen }

    func attach(_ model: AppModel) { app = model }

    func load() async {
        guard let app else { return }
        do {
            // a choice that is being made is not thrown away by coming back to the page
            let kinds = try await app.warnings()
            if !dirty { chosen = kinds }
            saved = kinds
            loaded = true
            error = nil
        } catch {
            self.error = adminErrorText(error)
        }
    }

    func revert() { chosen = saved }

    func save() async -> Bool {
        guard let app else { return false }
        working = true
        defer { working = false }
        do {
            saved = try await app.setWarnings(chosen)
            chosen = saved
            await app.refresh()
            return true
        } catch {
            self.error = adminErrorText(error)
            return false
        }
    }

    /// The devices that would be "problem" ones with this choice.
    var hit: [ServerCard] {
        guard let app else { return [] }
        return app.cards.filter { !WarnKind.trouble(of: $0, agent: app.agentFlags[$0.id]).isDisjoint(with: chosen) }
    }

    var total: Int { app?.cards.count ?? 0 }
}

struct WarningsPage: View {
    @Bindable var model: WarningsModel
    @Environment(AppModel.self) private var app

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            PageNote(text: L("warn.lead"))
            HStack(spacing: 6) {
                Icon("layers", 14)
                Text("warn.scope").font(.ub(12.5))
            }
            .foregroundStyle(Theme.accentT)
            .padding(.horizontal, 12).padding(.vertical, 7)
            .background(Capsule().fill(Theme.accentSoft))
            .padding(.horizontal, 20).padding(.top, 12)
            if let e = model.error { FormNote(text: e).padding(.horizontal, 20).padding(.top, 10) }
            if !model.loaded {
                if model.error == nil { ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 60) }
            } else {
                summary
                HStack(spacing: 6) {
                    CountChip(title: L("warn.all"), on: model.chosen.count == WarnKind.allCases.count) { model.chosen = Set(WarnKind.allCases) }
                    CountChip(title: L("warn.none"), on: model.chosen.isEmpty) { model.chosen = [] }
                }
                .padding(.horizontal, 20).padding(.top, 14)
                ForEach(WarnKind.Group.allCases, id: \.self) { group in
                    Caption(verbatim: NSLocalizedString("warn.group.\(group.rawValue)", comment: "")).padding(.horizontal, 20).padding(.top, 20).padding(.bottom, 6)
                    ForEach(WarnKind.allCases.filter { $0.group == group }, id: \.self) { kind in
                        WarnRow(kind: kind, on: model.chosen.contains(kind)) {
                            if model.chosen.remove(kind) == nil { model.chosen.insert(kind) }
                        }
                        .disabled(model.working)
                    }
                }
            }
        }
        .padding(.bottom, model.dirty ? 80 : 0)
        .task {
            model.attach(app)
            await model.load()
        }
    }

    /// How many devices would be "problem" ones, and which.
    private var summary: some View {
        let hit = model.hit
        return VStack(alignment: .leading, spacing: 6) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text("\(hit.count)").font(.ub(30, .bold, relativeTo: .title)).foregroundStyle(hit.isEmpty ? Theme.okT : Theme.warnT).monospacedDigit()
                Text(L("warn.of", model.total)).font(.ub(14)).foregroundStyle(Theme.mute)
            }
            Text(hit.isEmpty ? L("warn.nobody") : hit.prefix(8).map(\.name).joined(separator: ", ") + (hit.count > 8 ? ", …" : ""))
                .font(.ub(12.5)).foregroundStyle(Theme.fg2).fixedSize(horizontal: false, vertical: true)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .padding(14)
        .background(RoundedRectangle(cornerRadius: 18, style: .continuous).fill(Theme.chip.opacity(0.5)))
        .padding(.horizontal, 16).padding(.top, 14)
    }
}

private struct WarnRow: View {
    let kind: WarnKind
    let on: Bool
    let action: () -> Void

    var body: some View {
        let (icon, fg, bg): (String, Color, Color) = switch kind {
        case .cpu: ("cpu", Theme.accentT, Theme.accentSoft)
        case .mem: ("gauge", Theme.accentT, Theme.accentSoft)
        case .disk: ("disk", Theme.accentT, Theme.accentSoft)
        case .svc: ("servercog", Theme.critT, Theme.critS)
        case .reboot: ("power", Theme.warnT, Theme.warnS)
        case .upd: ("download", Theme.warnT, Theme.warnS)
        case .img: ("container", Theme.warnT, Theme.warnS)
        case .agent: ("up", Theme.warnT, Theme.warnS)
        case .off: ("pulse", Theme.chipFg, Theme.chip)
        }
        Button {
            Haptics.choose()
            action()
        } label: {
            HStack(spacing: 12) {
                Icon(icon, 18).foregroundStyle(fg)
                    .frame(width: 34, height: 34)
                    .background(RoundedRectangle(cornerRadius: 11, style: .continuous).fill(bg))
                VStack(alignment: .leading, spacing: 1) {
                    Text(verbatim: NSLocalizedString("warn.k.\(kind.rawValue)", comment: "")).font(.ub(15)).foregroundStyle(Theme.fg)
                    Text(verbatim: NSLocalizedString("warn.k.\(kind.rawValue).hint", comment: "")).font(.ub(12.5)).foregroundStyle(Theme.mute)
                        .multilineTextAlignment(.leading).fixedSize(horizontal: false, vertical: true)
                }
                Spacer(minLength: 8)
                ZStack {
                    RoundedRectangle(cornerRadius: 8, style: .continuous).fill(on ? Theme.accent : .clear)
                    RoundedRectangle(cornerRadius: 8, style: .continuous).strokeBorder(on ? Theme.accent : Theme.fg.opacity(0.2), lineWidth: 2)
                    if on { Icon("check", 14).foregroundStyle(Theme.onAccent) }
                }
                .frame(width: 24, height: 24)
            }
            .frame(minHeight: 56)
            .padding(.horizontal, 20)
            .contentShape(Rectangle())
        }
        .buttonStyle(SoftPress())
        .accessibilityAddTraits(on ? .isSelected : [])
    }
}

/// The buttons of a choice that is not saved yet.
struct WarningsDirtyBar: View {
    let model: WarningsModel
    @Environment(Toaster.self) private var toaster

    var body: some View {
        HStack(spacing: 8) {
            Text("warn.dirty").font(.ub(13)).foregroundStyle(Theme.fg2).padding(.leading, 8).lineLimit(2)
            Spacer(minLength: 4)
            Button { model.revert() } label: {
                Text("common.cancel").font(.ub(14.5, .medium)).foregroundStyle(Theme.fg).padding(.horizontal, 16).frame(height: 40)
                    .background(Capsule().fill(Theme.chip))
            }
            .buttonStyle(.plain)
            Button { Task { if await model.save() { toaster.show(L("warn.saved")) } } } label: {
                Text("common.save").font(.ub(14.5, .medium)).foregroundStyle(Theme.onAccent).padding(.horizontal, 16).frame(height: 40)
                    .background(Capsule().fill(Theme.accent))
            }
            .buttonStyle(.plain)
            .disabled(model.working)
        }
        .padding(8)
        .background(Capsule(style: .continuous).fill(Theme.pop))
        .overlay(Capsule(style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .shadow(color: Theme.shadow.opacity(0.25), radius: 14, y: 6)
        .padding(.horizontal, 12).padding(.bottom, 14)
        // the dock of the minimized connections makes way for it
        .preference(key: BottomBarKey.self, value: true)
    }
}
