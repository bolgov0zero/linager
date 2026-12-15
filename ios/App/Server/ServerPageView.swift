import LinagerKit
import SwiftUI

/// The page of a server: one section on the whole screen. The sections are in the menu; the ways to connect are the tiles of the overview.
struct ServerPageView: View {
    let card: ServerCard
    @Environment(AppModel.self) private var model
    @Environment(ShellModel.self) private var shell
    @Environment(Toaster.self) private var toaster
    @Environment(\.scenePhase) private var phase

    /// The card as the dashboard has it now (it stays alive while the page is open).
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
            ScreenHeader(icon: nil, showsServer: false, title: { title }, trailing: { EmptyView() })
            Group {
                switch shown {
                case .overview: OverviewSection(card: live, page: page, actions: actions)
                case .metrics: MetricsSection(card: live)
                case .files: FilesSection(card: live)
                case .services: ServicesSection(card: live)
                case .processes: ProcessesSection(card: live)
                case .docker: DockerSection(card: live)
                case .virt: VirtSection(card: live)
                case .logs: LogsSection(card: live)
                case .disk: DiskSection(card: live)
                case .updates:
                    if windows { WinUpdatesSection(card: live) } else if isMac(live.os) { MacUpdatesSection(card: live) } else { UpdatesSection(card: live) }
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

    private var title: some View {
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            // the dot stands in the middle of the line of the name, whatever its size; the note keeps the baseline of the name
            HStack(alignment: .center, spacing: 10) {
                LevelDot(level: levelOf(live), size: 10)
                Text(live.name).font(.ub(30, .bold, relativeTo: .largeTitle)).tracking(-0.6).foregroundStyle(Theme.fg).lineLimit(1).minimumScaleFactor(0.6)
            }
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
