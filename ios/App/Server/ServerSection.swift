import SwiftUI

/// The sections of the page of a server, in the order of the menu (the groups of the menu are in ServerMenu).
enum ServerSection: String, CaseIterable, Hashable {
    case overview, metrics, services, processes, logs, updates, files, disk, network, manage, firewall, security, users, docker, virt

    var icon: String {
        switch self {
        case .overview: "pulse"
        case .metrics: "chart"
        case .files: "file"
        case .services: "gears"
        case .processes: "cpu"
        case .docker: "box"
        case .virt: "boxes"
        case .logs: "lines"
        case .disk: "disk"
        case .updates: "update"
        case .network: "network"
        case .manage: "sliders"
        case .firewall: "shieldok"
        case .security: "lockc"
        case .users: "users"
        }
    }

    var title: LocalizedStringKey {
        switch self {
        case .overview: "srv.overview"
        case .metrics: "srv.metrics"
        case .files: "srv.files"
        default: LocalizedStringKey("srv.sec." + rawValue)
        }
    }

    var titleText: String {
        switch self {
        case .overview: L("srv.overview")
        case .metrics: L("srv.metrics")
        case .files: L("srv.files")
        default: L("srv.sec." + rawValue)
        }
    }

    /// The pages of management are the ones that an agent has as a module and that an operator is given as a right.
    var isManage: Bool { self != .overview && self != .metrics && self != .files }

    /// The module of the agent behind the page (the settings of Windows are the matter of the module of the Assistant).
    func module(windows: Bool, mac: Bool = false) -> String {
        switch self {
        case .updates: windows ? "winupdate" : mac ? "macupdate" : "apt"
        case .manage: "assistant"
        default: rawValue
        }
    }

    /// The right of an operator that opens the page.
    var right: String {
        switch self {
        case .updates: "apt"
        case .manage: "assistant"
        default: rawValue
        }
    }

    /// A Windows computer has no firewall, security, Docker and journal pages of ours; the settings of Windows are its own page.
    func offered(onWindows: Bool) -> Bool {
        switch self {
        case .logs, .firewall, .security, .docker: !onWindows
        case .manage: onWindows
        default: true
        }
    }

    /// What an agent that does not report its modules (an old one) is trusted to have.
    var knownByOldAgents: Bool {
        switch self {
        case .services, .processes, .logs, .updates, .network, .firewall: true
        default: false
        }
    }
}
