import LinagerKit
import SwiftUI

/// What the sheet over the page of the devices shows.
enum DevicesSheet: Identifiable, Equatable {
    case device(Int64)
    case enable

    var id: String {
        switch self {
        case .device(let i): "device:\(i)"
        case .enable: "enable"
        }
    }
}

/// The devices that sign in to the server (the applications) and the confirmation of new ones.
@MainActor
@Observable
final class DevicesModel {
    private(set) var state: DevicesState?
    private(set) var loading = false
    private(set) var working = false
    var error: String?
    var sheet: DevicesSheet?
    private weak var app: AppModel?
    private var poll: Task<Void, Never>?

    func attach(_ model: AppModel) { app = model }

    /// Devices that wait for a decision (the dot of the menu).
    var waiting: Int { state?.waiting.count ?? 0 }
    func device(_ id: Int64) -> DeviceRow? { state?.devices.first { $0.id == id } }
    func device(_ id: String) -> DeviceRow? { Int64(id).flatMap(device) }

    func load(quiet: Bool = false) async {
        guard let app else { return }
        if !quiet { loading = true; error = nil }
        defer { loading = false }
        do { state = try await app.devices() } catch { if !quiet || state == nil { self.error = adminErrorText(error) } }
    }

    /// Asks again every ten seconds while the page is open: a new device may be waiting.
    func startAsking() {
        poll?.cancel()
        poll = Task { [weak self] in
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(10))
                guard let self, !Task.isCancelled else { return }
                await self.load(quiet: true)
            }
        }
    }

    func stopAsking() {
        poll?.cancel()
        poll = nil
    }

    @discardableResult
    private func run(_ change: (AppModel) async throws -> Void) async -> Bool {
        guard let app else { return false }
        working = true
        defer { working = false }
        do {
            try await change(app)
            error = nil
            await load(quiet: true)
            return true
        } catch {
            self.error = adminErrorText(error)
            await load(quiet: true)
            return false
        }
    }

    func approve(_ ids: [Int64]) async -> Bool { await run { app in for id in ids { try await app.deviceApprove(id: id) } } }
    func deny(_ ids: [Int64]) async -> Bool { await run { app in for id in ids { try await app.deviceDeny(id: id) } } }
    func remove(_ ids: [Int64]) async -> Bool { await run { app in for id in ids { try await app.deviceRemove(id: id) } } }
    func rename(_ id: Int64, _ label: String) async -> Bool { await run { try await $0.deviceLabel(id: id, label: label) } }

    func setGate(_ on: Bool, keepSessions: Bool = true) async -> Bool {
        guard let app else { return false }
        working = true
        defer { working = false }
        do {
            state = try await app.devicesGate(enabled: on, keepSessions: keepSessions)
            error = nil
            return true
        } catch {
            self.error = adminErrorText(error)
            return false
        }
    }
}

func platformName(_ p: String) -> String {
    switch p {
    case "ios": L("dev.platform.ios")
    case "android": L("dev.platform.android")
    case "windows": L("dev.platform.windows")
    case "macos": L("dev.platform.macos")
    case "linux": L("dev.platform.linux")
    default: L("dev.platform.other")
    }
}

/// "2 minutes ago", or "just now".
func seenText(_ iso: String) -> String {
    guard let d = parseISO(iso) else { return iso.isEmpty ? "—" : iso }
    if Date().timeIntervalSince(d) < 60 { return L("dev.now") }
    return RelativeDateTimeFormatter().localizedString(for: d, relativeTo: .now)
}

// MARK: page

struct DevicesPage: View {
    @Bindable var model: DevicesModel
    @Environment(AppModel.self) private var app
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            if let s = model.state {
                gate(s)
                if let e = model.error { FormNote(text: e).padding(.horizontal, 20).padding(.top, 10) }
                if !s.waiting.isEmpty {
                    sectionTitle(L("dev.waiting", s.waiting.count))
                    ForEach(s.waiting) { waitingRow($0) }
                }
                sectionTitle(L("dev.all", s.others.count))
                if s.others.isEmpty {
                    Text("dev.empty").font(.ub(14)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).padding(.top, 20)
                } else {
                    ForEach(s.others) { d in
                        SwipeRow(id: String(d.id), multi: true) {
                            Button { model.sheet = .device(d.id) } label: { DeviceListRow(device: d) }.buttonStyle(.plain)
                        }
                    }
                }
                PageNote(text: L("dev.hint")).padding(.top, 12)
                PageNote(text: L("dev.recovery")).padding(.top, 10)
                Text("linager server devices list\nlinager server devices approve <id>\nlinager server devices off")
                    .font(.ubMono(12)).foregroundStyle(Theme.fg2).textSelection(.enabled)
                    .padding(12).frame(maxWidth: .infinity, alignment: .leading)
                    .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.term))
                    .padding(.horizontal, 20).padding(.top, 8)
                Text("dev.foot").font(.ub(11.5)).foregroundStyle(Theme.mute).frame(maxWidth: .infinity).multilineTextAlignment(.center).padding(.top, 22)
            } else if model.loading {
                ProgressView().tint(Theme.mute).frame(maxWidth: .infinity).padding(.top, 80)
            } else {
                EmptyNote(icon: "alert", title: "dev.error.title", text: model.error.map { LocalizedStringKey($0) } ?? "dev.error.text",
                          action: ("common.retry", { Task { await model.load() } }))
                    .frame(maxWidth: .infinity).padding(.top, 60)
            }
        }
        .padding(.bottom, selection.on ? 110 : 0)
        .task {
            model.attach(app)
            await model.load()
            model.startAsking()
        }
        .onDisappear {
            selection.end()
            model.stopAsking()
        }
        .sheet(item: $model.sheet) { sheet in
            Group {
                switch sheet {
                case .device(let id): DeviceSheet(model: model, id: id, ask: ask)
                case .enable: EnableGateSheet(model: model)
                }
            }
            .presentationDetents(sheet == .enable ? [.medium] : [.large])
            .presentationDragIndicator(.visible)
            .presentationCornerRadius(32)
        }
    }

    private func sectionTitle(_ text: String) -> some View {
        Caption(verbatim: text).frame(maxWidth: .infinity, alignment: .leading).padding(.horizontal, 20).padding(.top, 22).padding(.bottom, 6)
    }

    private func gate(_ s: DevicesState) -> some View {
        HStack(spacing: 12) {
            Icon("phone", 22).foregroundStyle(Theme.accentT)
                .frame(width: 42, height: 42)
                .background(RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.accentSoft))
            VStack(alignment: .leading, spacing: 2) {
                Text("dev.gate").font(.ub(16, .bold)).foregroundStyle(Theme.fg)
                Text(L(s.enabled ? "dev.gate.on" : "dev.gate.off")).font(.ub(12.5)).foregroundStyle(Theme.mute).fixedSize(horizontal: false, vertical: true)
            }
            Spacer(minLength: 8)
            Button { toggleGate(s) } label: { PillSwitch(isOn: s.enabled) }
                .buttonStyle(.plain)
                .accessibilityLabel(Text("dev.gate"))
                .accessibilityValue(Text(s.enabled ? "common.on" : "common.off"))
        }
        .padding(16)
        .background(RoundedRectangle(cornerRadius: 24, style: .continuous).fill(Theme.fg.opacity(0.04)))
        .overlay(RoundedRectangle(cornerRadius: 24, style: .continuous).strokeBorder(Theme.line, lineWidth: 1))
        .padding(.horizontal, 16).padding(.top, 8)
    }

    private func toggleGate(_ s: DevicesState) {
        Haptics.choose()
        if s.enabled {
            pop.ask(L("dev.gate.offTitle"), message: L("dev.gate.offText"), button: L("dev.gate.turnOff")) {
                Task { if await model.setGate(false) { toaster.show(L("dev.toast.gateOff")) } else { toaster.show(model.error ?? "") } }
            }
        } else if !s.canEnable {
            model.error = L("dev.cannotEnable")
        } else {
            model.sheet = .enable
        }
    }

    private func waitingRow(_ d: DeviceRow) -> some View {
        VStack(spacing: 0) {
            Button { model.sheet = .device(d.id) } label: { DeviceListRow(device: d, waiting: true) }.buttonStyle(.plain)
            HStack(spacing: 8) {
                ShortButton(title: L("dev.approve"), icon: "check", primary: true) { decide(d, approve: true) }
                ShortButton(title: L("dev.deny"), icon: nil) { decide(d, approve: false) }
            }
            .padding(.bottom, 4)
        }
        .padding(.horizontal, 8).padding(.bottom, 6)
    }

    private func decide(_ d: DeviceRow, approve: Bool) {
        Task {
            let ok = approve ? await model.approve([d.id]) : await model.deny([d.id])
            toaster.show(ok ? L(approve ? "dev.toast.approved" : "dev.toast.denied", d.title(platformName: platformName(d.platform))) : (model.error ?? ""))
        }
    }

    private func ask(_ a: AdminAsk) {
        model.sheet = nil
        Task {
            try? await Task.sleep(for: .milliseconds(380))
            pop.ask(a.title, message: a.message, button: a.button, destructive: a.destructive, action: a.run)
        }
    }
}

struct DeviceListRow: View {
    let device: DeviceRow
    var waiting = false

    var body: some View {
        HStack(spacing: 12) {
            Avatar(icon: device.isMobile ? "phone" : "laptop", off: device.deviceStatus == .denied, square: true, tint: waiting ? Theme.warnT : nil)
            VStack(alignment: .leading, spacing: 1) {
                Text(device.title(platformName: platformName(device.platform))).font(.ub(15, .medium)).foregroundStyle(device.deviceStatus == .denied ? Theme.mute : Theme.fg).lineLimit(1)
                Text(([device.current ? L("dev.thisOne") : nil, device.user, device.osVersion, seenText(device.lastSeen)].compactMap { $0 }.filter { !$0.isEmpty }).joined(separator: " · "))
                    .font(.ub(12.5)).foregroundStyle(Theme.mute).lineLimit(1)
                if waiting && !device.lastIP.isEmpty { Text(device.lastIP).font(.ubMono(12)).foregroundStyle(Theme.mute) }
            }
            Spacer(minLength: 8)
            if device.deviceStatus == .denied { TextBadge(text: L("dev.status.denied"), tone: .bad) }
        }
        .padding(.horizontal, 12).padding(.vertical, 7)
        .frame(minHeight: 56)
        .background(waiting ? RoundedRectangle(cornerRadius: 14, style: .continuous).fill(Theme.warnS) : nil)
        .contentShape(Rectangle())
    }
}

// MARK: sheets

struct DeviceSheet: View {
    let model: DevicesModel
    let id: Int64
    let ask: (AdminAsk) -> Void
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster
    @State private var name = ""
    @State private var ready = false
    @State private var problem: String?

    var body: some View {
        if let d = model.device(id) {
            let title = d.title(platformName: platformName(d.platform))
            SheetFrame(title: title, subtitle: [d.model, d.user].filter { !$0.isEmpty }.joined(separator: " · ")) {
                VStack(alignment: .leading, spacing: 0) {
                    FactRow("dev.f.status", L("dev.status.\(d.deviceStatus.rawValue)"), tint: d.deviceStatus == .denied ? Theme.critT : d.deviceStatus == .pending ? Theme.warnT : Theme.okT)
                    FactRow("dev.f.user", d.user).padding(.top, 8)
                    FactRow("dev.f.app", d.versions.isEmpty ? "—" : d.versions).padding(.top, 8)
                    FactRow("dev.f.platform", platformName(d.platform)).padding(.top, 8)
                    FactRow("dev.f.ip", d.lastIP.isEmpty ? "—" : d.lastIP, mono: true).padding(.top, 8)
                    FactRow("dev.f.seen", seenText(d.lastSeen)).padding(.top, 8)
                    if !d.kex.isEmpty {
                        FactRow("dev.f.link", KeyExchange.isHybrid(d.kex) ? L("kex.hybrid") : L("kex.classic", KeyExchange.name(d.kex)), tint: KeyExchange.isHybrid(d.kex) ? nil : Theme.warnT).padding(.top, 8)
                    }
                    if d.current { UpdateNote(tone: .info, icon: "info", text: L("dev.thisNote")).padding(.horizontal, 16).padding(.top, 10) }
                    AdminField(title: L("dev.name"), text: $name, prompt: d.model).padding(.top, 14)
                    InlineError(text: problem)
                }
            } footer: {
                ShortButton(title: "", icon: "trash", danger: true, fixed: true) {
                    ask(AdminAsk(title: L("dev.delete.title"), message: L(d.current ? "dev.delete.self" : "dev.delete.text", title), button: L("common.delete")) {
                        Task { if await model.remove([id]) { toaster.show(L("dev.toast.removed", title)) } else { toaster.show(model.error ?? "") } }
                    })
                }
                if d.deviceStatus == .pending {
                    ShortButton(title: L("dev.deny")) { Task { if await model.deny([id]) { dismiss() } else { problem = model.error } } }
                    ShortButton(title: L("dev.approve"), primary: true) { Task { if await model.approve([id]) { dismiss() } else { problem = model.error } } }
                } else {
                    if d.deviceStatus == .denied {
                        ShortButton(title: L("dev.approve")) { Task { if await model.approve([id]) { dismiss() } else { problem = model.error } } }
                    }
                    ShortButton(title: L("common.save"), primary: true, busy: model.working) {
                        Task {
                            if await model.rename(id, name.trimmingCharacters(in: .whitespaces)) {
                                toaster.show(L("dev.toast.named"))
                                dismiss()
                            } else {
                                problem = model.error
                            }
                        }
                    }
                }
            }
            .onAppear {
                guard !ready else { return }
                ready = true
                name = d.label
            }
        } else {
            SheetFrame(title: "—") { Color.clear.frame(height: 1) } footer: { ShortButton(title: L("common.close")) { dismiss() } }
        }
    }
}

/// Turning the confirmation on: what to do with the applications that are signed in now.
struct EnableGateSheet: View {
    let model: DevicesModel
    @Environment(\.dismiss) private var dismiss
    @Environment(Toaster.self) private var toaster
    @State private var cut = false
    @State private var problem: String?

    var body: some View {
        SheetFrame(title: L("dev.enable.title"), subtitle: nil) {
            VStack(alignment: .leading, spacing: 0) {
                Text("dev.enable.text").font(.ub(14.5)).foregroundStyle(Theme.fg).fixedSize(horizontal: false, vertical: true).padding(.horizontal, 20).padding(.bottom, 12)
                VStack(spacing: 6) {
                    ChoiceCard(title: L("dev.enable.keep"), hint: L("dev.enable.keep.hint"), on: !cut) { cut = false }
                    ChoiceCard(title: L("dev.enable.cut"), hint: L("dev.enable.cut.hint"), on: cut) { cut = true }
                }
                .padding(.horizontal, 16)
                InlineError(text: problem).padding(.top, 8)
            }
        } footer: {
            ShortButton(title: L("common.cancel")) { dismiss() }
            ShortButton(title: L("dev.enable.do"), primary: true, busy: model.working) {
                Task {
                    if await model.setGate(true, keepSessions: !cut) {
                        toaster.show(L(cut ? "dev.toast.gateOnCut" : "dev.toast.gateOn"))
                        dismiss()
                    } else {
                        problem = model.error
                    }
                }
            }
        }
    }
}

// MARK: the panel of the select mode

struct DevicesPanel: View {
    let model: DevicesModel
    @Environment(Selection.self) private var selection
    @Environment(Toaster.self) private var toaster
    @Environment(PopCenter.self) private var pop

    var body: some View {
        let approve = PanelAction(icon: "check", title: L("dev.approve")) { ids in
            let list = ids.compactMap { model.device($0) }.filter { $0.deviceStatus != .approved }
            selection.end()
            if list.isEmpty { toaster.show(L("dev.none.approve")); return }
            Task { if await model.approve(list.map(\.id)) { toaster.show(L("dev.toast.approvedMany", list.count)) } else { toaster.show(model.error ?? "") } }
        }
        let deny = PanelAction(icon: "x", title: L("dev.deny")) { ids in
            let list = ids.compactMap { model.device($0) }
            selection.end()
            if list.contains(where: \.current) { toaster.show(L("dev.err.self")); return }
            Task { if await model.deny(list.map(\.id)) { toaster.show(L("dev.toast.deniedMany", list.count)) } else { toaster.show(model.error ?? "") } }
        }
        let delete = PanelAction(icon: "trash", title: L("common.delete"), destructive: true) { ids in
            let list = ids.compactMap { model.device($0) }
            selection.end()
            guard !list.isEmpty else { return }
            let self_ = list.contains(where: \.current)
            pop.ask(L(list.count > 1 ? "dev.delete.many" : "dev.delete.title", list.count), message: L(self_ ? "dev.delete.self" : "dev.delete.textMany"), button: L("common.delete")) {
                Task { if await model.remove(list.map(\.id)) { toaster.show(L("dev.toast.removedMany", list.count)) } else { toaster.show(model.error ?? "") } }
            }
        }
        let name = PanelAction(icon: "pencil", title: L("dev.name.short"), single: true) { ids in
            selection.end()
            if let id = ids.first.flatMap({ Int64($0) }) { model.sheet = .device(id) }
        }
        ActionPanel(main: [approve], icons: [deny, delete], more: [name])
    }
}
