import LinagerKit
import SwiftUI

/// What the page of one server knows: the detail the server gave, the last hour of the network, and which sections this account and this server
/// have. The page and the menu read it; the page keeps it fresh.
@MainActor
@Observable
final class ServerPageModel {
    let id: String
    private(set) var detail: ServerDetail?
    private(set) var recent: [HistoryPoint] = []
    private(set) var failure: LinagerError?
    private var loadedAt: Date?
    private var recentAt: Date?

    /// The chart of the last hour hardly changes within a minute: it is not asked for with every refresh.
    private static let chartEvery = 60.0

    init(id: String) { self.id = id }

    /// The sections that the server and the account have (an operator: the modules given, an agent: its modules; an old agent that does not report
    /// them is trusted with the pages it always had).
    func available(_ card: ServerCard, session: SessionInfo?) -> [ServerSection] {
        let windows = isWindows(card.os)
        let modules = detail?.modules ?? []
        let admin = session?.role == "admin"
        // an administrator may open the files of every server; another account only where the module is on for this server
        let canFiles = admin || detail == nil || modules.contains("files")
        return ServerSection.allCases.filter { s in
            switch s {
            case .overview, .metrics: true
            case .files: canFiles
            default:
                s.offered(onWindows: windows) && (session?.can(s.right) ?? false) && (modules.isEmpty ? s.knownByOldAgents : modules.contains(s.module(windows: windows, mac: isMac(card.os))))
            }
        }
    }

    /// `onlyIfOlderThan`: the seconds the last answer may be old before it is asked for again. `force` is a pull to refresh: the chart is asked for too.
    func load(_ model: AppModel, chart: Bool, onlyIfOlderThan age: Double = 0, force: Bool = false) async {
        if age > 0, let at = loadedAt, Date().timeIntervalSince(at) < age { return }
        loadedAt = Date()
        do {
            detail = try await model.serverDetail(serverID: id)
            failure = nil
            // the chart is a gentle extra: when it cannot be had the overview stays as it is
            if chart, force || recentAt.map({ Date().timeIntervalSince($0) >= Self.chartEvery }) ?? true {
                if let h = try? await model.history(serverID: id, period: .hour) {
                    recent = h.points
                    recentAt = Date()
                }
            }
        } catch let e as LinagerError {
            failure = e
        } catch {
            failure = .unreachable(error.localizedDescription)
        }
    }
}
