import LinagerKit
import SwiftUI

/// The page of a server: one section on the whole screen. The sections are in the menu; the terminal is a round button at the corner.
struct ServerPageView: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(Selection.self) private var selection
    @Environment(Toaster.self) private var toaster
    @Environment(PopCenter.self) private var pop
    @Environment(\.scenePhase) private var phase
    @Environment(\.shellInsets) private var insets

    /// The card as the dashboard has it now (it stays alive while the page is open).
    /// A section shows a bar at the bottom (a draft that waits to be applied).
    @State private var bottomBar = false
    private var live: ServerCard { model.cards.first { $0.id == card.id } ?? card }
    private var page: ServerPageModel? { shell.page }
    private var isAdmin: Bool { model.session?.role == "admin" }
    private var windows: Bool { isWindows(live.os) }

    private var available: [ServerSection] { page?.available(live, session: model.session) ?? [.overview, .metrics] }
    /// The section on the screen (the overview when the one chosen is no longer there).
    private var shown: ServerSection { available.contains(shell.pageSection) ? shell.pageSection : .overview }

    private static let pollEvery = 15.0
    private static let newsEvery = 5.0

    var body: some View {
        VStack(spacing: 0) {
            ScreenHeader(icon: nil, title: { title }, trailing: {
                IconButton(icon: "back", label: "srv.backToList") { shell.closePage() }
            })
            Group {
                switch shown {
                case .overview: OverviewSection(card: live, page: page, actions: actions)
                case .metrics: MetricsSection(card: live)
                case .files: FilesSection(card: live)
                case .services: ServicesSection(card: live)
                case .processes: ProcessesSection(card: live)
                case .docker: DockerSection(card: live)
                case .logs: LogsSection(card: live)
                case .disk: DiskSection(card: live)
                case .updates:
                    if windows { WinUpdatesSection(card: live) } else { UpdatesSection(card: live) }
                case .network:
                    if windows { WinNetworkSection(card: live) } else { NetworkSection(card: live) }
                case .manage: WinManageSection(card: live)
                case .firewall: FirewallSection(card: live)
                case .security: SecuritySection(card: live)
                case .users:
                    if windows { WinUsersSection(card: live) } else { HostUsersSection(card: live) }
                }
            }
            .id(shown)
            .transition(.opacity)
        }
        .animation(Theme.quick, value: shown)
        .onPreferenceChange(BottomBarKey.self) { bottomBar = $0 }
        .overlay(alignment: .bottomTrailing) {
            if !ways.isEmpty && !selection.on && !bottomBar {
                Button { connect() } label: {
                    // one way to connect: its own icon; several: a menu of them
                    Icon(ways.count == 1 ? ways[0].icon : "plug", 26).foregroundStyle(Theme.onAccent)
                        .frame(width: 56, height: 56)
                        .background(Circle().fill(Theme.accent))
                        .shadow(color: Theme.shadow, radius: 14, y: 8)
                }
                .buttonStyle(.plain)
                .padding(.trailing, 20).padding(.bottom, insets.bottom + 20)
                .accessibilityLabel(Text(ways.count == 1 ? ways[0].title : L("srv.connect")))
                .transition(.scale.combined(with: .opacity))
            }
        }
        // the page keeps itself fresh as the desktop application does: every 15 seconds, when the dashboard has had news (not more often than every
        // 5 seconds) and on the return of the application from the background
        .task {
            while !Task.isCancelled {
                await page?.load(model, chart: shown == .overview)
                try? await Task.sleep(for: .seconds(Self.pollEvery))
            }
        }
        .onChange(of: model.updatedAt) { Task { await page?.load(model, chart: shown == .overview, onlyIfOlderThan: Self.newsEvery) } }
        .onChange(of: phase) { _, new in if new == .active { Task { await page?.load(model, chart: shown == .overview) } } }
    }

    /// The ways this account may connect to this server.
    private var ways: [(icon: String, title: String, run: () -> Void)] {
        var w: [(icon: String, title: String, run: () -> Void)] = []
        if let a = actions.terminal { w.append(("terminal", L("kind.terminal"), a)) }
        if let a = actions.rdp { w.append(("monitor", L("kind.rdp"), a)) }
        if let a = actions.assistant { w.append(("buoy", L("kind.assistant"), a)) }
        return w
    }

    /// The round button: the only way is opened at once, several are offered in a menu over the button.
    private func connect() {
        let list = ways
        if list.count == 1 { list[0].run(); return }
        pop.show(.bottomTrailing, bottomInset: insets.bottom + 90) {
            ForEach(list.indices, id: \.self) { i in
                PopRow(icon: list[i].icon, title: list[i].title) { list[i].run() }
            }
        }
    }

    private var title: some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            LevelDot(level: levelOf(live), size: 10).alignmentGuide(.firstTextBaseline) { $0[VerticalAlignment.center] + 4 }
            Text(live.name).font(.ub(30, .bold, relativeTo: .largeTitle)).tracking(-0.6).foregroundStyle(Theme.fg).lineLimit(1).minimumScaleFactor(0.6)
            Text(shown.titleText).font(.ub(14)).foregroundStyle(Theme.mute).lineLimit(1)
        }
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isHeader)
    }

    /// What the page can open: nil where the account has no right to it or the server does not have it.
    private var actions: ServerActions {
        ServerActions(
            terminal: model.canUseTerminal ? { shell.open(live, .terminal, toast: toaster) } : nil,
            assistant: model.canUseAssistant && assistantOffered(live) ? { shell.open(live, .assistant, toast: toaster) } : nil,
            rdp: model.canUseDesktop && ConnectKind.rdp.offers(live) ? { shell.open(live, .rdp, toast: toaster) } : nil,
            reboot: isAdmin ? {
                shell.confirm(.reboot, live) {
                    do {
                        try await model.reboot(serverID: live.id)
                        toaster.show(L("srv.danger.rebooting", live.name))
                    } catch {
                        toaster.show((error as? LinagerError)?.text() ?? error.localizedDescription)
                    }
                }
            } : nil
        )
    }
}

/// The ways to connect that the page offers (nil where the account has no right to it or the server does not have it), and the restart.
struct ServerActions {
    var terminal: (() -> Void)?
    var assistant: (() -> Void)?
    var rdp: (() -> Void)?
    var reboot: (() -> Void)?
}
