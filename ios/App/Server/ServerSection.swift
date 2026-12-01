import SwiftUI

/// The sections of the page of a server, in the order of the menu (the groups of the menu are in ServerMenu).
enum ServerSection: String, CaseIterable, Hashable {
    case overview, metrics, files, services, processes, docker, logs, disk, updates

    var icon: String {
        switch self {
        case .overview: "pulse"
        case .metrics: "chart"
        case .files: "file"
        case .services: "gears"
        case .processes: "cpu"
        case .docker: "box"
        case .logs: "lines"
        case .disk: "disk"
        case .updates: "update"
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

    /// The module of the agent behind the page.
    func module(windows: Bool) -> String { self == .updates ? (windows ? "winupdate" : "apt") : rawValue }
    /// The right of an operator that opens the page.
    var right: String { self == .updates ? "apt" : rawValue }
    /// A Windows computer has four of the pages (services, processes, disk, Windows Update); Docker and the journal are the matter of a Linux server.
    func offered(onWindows: Bool) -> Bool { !onWindows || self == .services || self == .processes || self == .disk || self == .updates }
    /// What an agent that does not report its modules (an old one) is trusted to have.
    var knownByOldAgents: Bool { self == .services || self == .processes || self == .logs || self == .updates }
}
