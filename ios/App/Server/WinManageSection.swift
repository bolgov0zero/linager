import LinagerKit
import SwiftUI

// The settings of a Windows computer (docs/design/ios/manage.html, variant A): the remote desktop and Ctrl+Alt+Del as two cards with a switch,
// then the sessions of Windows.

private struct SessionID: Identifiable { let id: Int }

struct WinManageSection: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(Selection.self) private var selection
    @Environment(PopCenter.self) private var pop
    @Environment(Toaster.self) private var toaster
    @State private var rdp: DesktopState?
    @State private var assist: AssistSessions?
    @State private var failure: LinagerError?
    @State private var sheet: SessionID?
    @State private var working: String?

    private var modules: [String] { shell.page?.detail?.modules ?? [] }
    /// The remote desktop has a module and a right of its own.
    private var hasDesktop: Bool { model.canUseDesktop && modules.contains("desktop") }
    /// Ending a session is the matter of the module of the accounts.
    private var canLogoff: Bool { card.online && (model.session?.can("users") ?? false) && (modules.isEmpty || modules.contains("users")) }

    private var sessions: [WinSession] { assist?.sessions ?? [] }
    private func session(_ id: Int) -> WinSession? { sessions.first { $0.id == id } }

    var body: some View {
        SectionScroll(ready: assist != nil || rdp != nil, failure: failure, retry: load) {
            if let rdp { desktopCard(rdp) }
            if let sas = assist?.sas { sasCard(sas) }
            if assist != nil {
                BlockTitle(title: L("srv.mng.sessions"))
                if sessions.isEmpty { Text("srv.mng.noSessions").font(.ub(14.5)).foregroundStyle(Theme.mute).padding(.horizontal, 20).padding(.vertical, 8) }
                ForEach(sessions) { row($0) }
            }
        }
        .refreshing(every: 15) { await load() }
        .overlay(alignment: .bottom) { if selection.on { panel() } }
        .pageSheet($sheet, detents: { _ in [.medium, .large] }) { value in sessionSheet(value.id) }
    }

    // MARK: the cards

    private func desktopCard(_ s: DesktopState) -> some View {
        let supported = s.supported != false
        let on = s.enabled == true
        let sub = !supported ? L("srv.mng.rdp.unavailable", s.edition ?? "Windows") : (on ? L("srv.mng.rdp.on", s.port ?? 3389) : L("srv.mng.rdp.off"))
        return InfoCard(icon: "monitor", title: L("srv.mng.rdp"), sub: sub, trailing: supported ? AnyView(toggle("rdp", on: on, label: L("srv.mng.rdp")) { askDesktop(on) }) : nil)
    }

    private func sasCard(_ sas: AssistSessions.Sas) -> some View {
        let on = sas.enabled == true
        return InfoCard(icon: "kbd", title: "Ctrl+Alt+Del", sub: L(on ? "srv.mng.sas.on" : "srv.mng.sas.off"), trailing: AnyView(toggle("sas", on: on, label: "Ctrl+Alt+Del") { askSas(on) }))
    }

    private func toggle(_ key: String, on: Bool, label: String, action: @escaping () -> Void) -> some View {
        Button(action: action) {
            if working == key { ProgressView().tint(Theme.mute).frame(width: 46, height: 28) } else { PillSwitch(isOn: on) }
        }
        .buttonStyle(.plain)
        .disabled(!card.online || working != nil)
        .accessibilityLabel(Text(label))
        .accessibilityValue(Text(on ? "common.on" : "common.off"))
    }

    // MARK: the sessions

    private func row(_ s: WinSession) -> some View {
        SwipeRow(id: String(s.id)) {
            Button { sheet = SessionID(id: s.id) } label: {
                ManageRecord(lead: { StateDot(color: (s.state ?? "").lowercased() == "active" ? Theme.ok : Theme.off) },
                             title: (s.user ?? "").isEmpty ? L("srv.mng.noUser") : s.user!, sub: winSessionText(s)) {
                    if s.screen == true { Icon("buoy", 20).foregroundStyle(Theme.accentT) }
                }
            }
            .buttonStyle(.plain)
        }
    }

    private func canAssist(_ s: WinSession) -> Bool { s.screen == true && model.canUseAssistant && card.online }

    private func panel() -> some View {
        let s = selection.ids.first.flatMap { Int($0) }.flatMap(session)
        var actions: [PanelAction] = []
        if let s, canAssist(s) { actions.append(PanelAction(icon: "buoy", title: L("srv.mng.assist")) { _ in selection.end(); openAssistant(s) }) }
        if let s, canLogoff { actions.append(PanelAction(icon: "x", title: L("srv.mng.end"), destructive: true) { _ in selection.end(); askLogoff(s, fromSheet: false) }) }
        actions.append(PanelAction(icon: "copy", title: L("ctx.copyName")) { _ in
            UIPasteboard.general.string = s?.user
            selection.end()
            toaster.show(L("common.copied"))
        })
        return ActionPanel(main: actions)
    }

    @ViewBuilder private func sessionSheet(_ id: Int) -> some View {
        if let s = session(id) {
            SheetFrame(title: (s.user ?? "").isEmpty ? L("srv.mng.noUser") : s.user!) {
                VStack(alignment: .leading, spacing: 0) {
                    SheetFact(title: L("srv.mng.f.session"), value: winSessionText(s))
                    SheetFact(title: "ID", value: String(s.id), mono: true)
                    if s.screen != true { NoteBlock(text: L("srv.mng.noScreen")) }
                    VStack(spacing: 0) {
                        if canAssist(s) {
                            ActionRow(icon: "buoy", title: L("srv.mng.assist"), sub: L("srv.mng.assist.sub")) {
                                sheet = nil
                                Task {
                                    try? await Task.sleep(for: .milliseconds(380))
                                    openAssistant(s)
                                }
                            }
                        }
                        if canLogoff {
                            ActionRow(icon: "x", title: L("srv.mng.end"), sub: L("srv.winses.endText"), danger: true) { sheet = nil; askLogoff(s, fromSheet: true) }
                        }
                    }
                    .padding(.top, 8)
                }
            } footer: {
                ShortButton(title: L("common.close")) { sheet = nil }
            }
        }
    }

    private func openAssistant(_ s: WinSession) {
        shell.assistantSession = s.type == "console" ? "console" : String(s.id)
        shell.open(card, .assistant, toast: toaster)
    }

    // MARK: what is asked first

    private func askDesktop(_ on: Bool) {
        selection.end()
        pop.ask(L(on ? "srv.mng.rdp.off.ask" : "srv.mng.rdp.on.ask"), message: L(on ? "srv.mng.rdp.off.text" : "srv.mng.rdp.on.text"),
                button: L(on ? "srv.mng.turnOff" : "srv.mng.turnOn"), destructive: on) {
            struct Body: Encodable, Sendable { var confirm = true }
            Task { await act("rdp", L(on ? "srv.mng.rdp.disabled" : "srv.mng.rdp.enabled")) { try await model.serverDo(card.id, "POST", on ? "desktop/disable" : "desktop/enable", body: Body()) } }
        }
    }

    private func askSas(_ on: Bool) {
        selection.end()
        pop.ask(L(on ? "srv.mng.sas.deny.ask" : "srv.mng.sas.allow.ask"), message: L("srv.mng.sas.text"),
                button: L(on ? "srv.mng.sas.deny" : "srv.mng.sas.allow"), destructive: on) {
            struct Body: Encodable, Sendable { let enable: Bool; var confirm = true }
            Task { await act("sas", L(on ? "srv.mng.sas.denied" : "srv.mng.sas.allowed")) { try await model.serverDo(card.id, "POST", "assistant/sas", body: Body(enable: !on)) } }
        }
    }

    private func askLogoff(_ s: WinSession, fromSheet: Bool) {
        let name = (s.user ?? "").isEmpty ? "#\(s.id)" : s.user!
        let question = AdminAsk(title: L("srv.usr.end.ask", name), message: L("srv.winses.endText"), button: L("srv.usr.end")) {
            struct Body: Encodable, Sendable { let id: Int; var confirm = true }
            Task { await act("end", L("srv.usr.end.done")) { try await model.serverDo(card.id, "POST", "win/users/logoff", body: Body(id: s.id)) } }
        }
        if fromSheet { askAfterSheet(pop, question) } else { pop.ask(question.title, message: question.message, button: question.button, action: question.run) }
    }

    // MARK: calls

    private func act(_ key: String, _ done: String, _ run: () async throws -> Void) async {
        working = key
        defer { working = nil }
        do {
            try await run()
            toaster.show(done)
        } catch {
            toaster.show(failText(error))
        }
        await load()
    }

    private func load() async {
        var first: Error?
        if hasDesktop {
            do { rdp = try await model.server(card.id, "GET", "desktop/state", as: DesktopState.self) } catch { first = error }
        }
        do { assist = try await model.server(card.id, "GET", "assistant/sessions", as: AssistSessions.self) } catch { first = error }
        if let first, rdp == nil && assist == nil { failure = pageFailure(first) } else { failure = nil }
    }
}
