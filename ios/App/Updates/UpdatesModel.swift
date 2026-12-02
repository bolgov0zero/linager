import LinagerKit
import SwiftUI

/// The parts of the page of the updates.
enum UpdatesTab: String, CaseIterable, Hashable {
    case agents, cache, history

    var title: LocalizedStringKey {
        switch self {
        case .agents: "upd.tab.agents"
        case .cache: "upd.tab.cache"
        case .history: "upd.tab.history"
        }
    }
}

/// What the sheet over the page shows.
enum UpdatesSheet: Identifiable, Equatable {
    case notes
    case confirmServer
    case serverRun
    case rollout([String])
    case agent(String)
    case history(Int64)

    var id: String {
        switch self {
        case .notes: "notes"
        case .confirmServer: "confirmServer"
        case .serverRun: "serverRun"
        case .rollout(let ids): "rollout:" + ids.joined(separator: ",")
        case .agent(let id): "agent:" + id
        case .history(let id): "history:\(id)"
        }
    }
}

/// The page of the updates: what the server says, the calls to it and the asking again while something is going on. Only an administrator gets
/// this far; the server refuses anyone else.
@MainActor
@Observable
final class UpdatesModel {
    private(set) var info: UpdatesInfo?
    private(set) var loading = false
    private(set) var error: String?
    /// The check of the releases is going on.
    private(set) var checking = false
    /// A call that starts something is on its way (the buttons of the sheets wait for it).
    private(set) var working = false
    /// The server restarts: it does not answer for a while, and the page keeps asking.
    private(set) var reconnecting = false
    var tab: UpdatesTab = .agents
    var filter: UpdateFilter = .all
    var mode: UpdateRolloutMode = .firstThenRest
    var stopOnError = true
    var sheet: UpdatesSheet?

    private weak var app: AppModel?
    private var poll: Task<Void, Never>?
    /// This run of the update of the server was started here: the sheet of its progress opens for it, and the page waits for the restart.
    private var watchedRun: String?
    /// From the start of an update here until the server tells of the new run: the id of the run that was the latest before it. The server only
    /// takes down the request, so for a moment it still answers with that earlier run, finished and with all its marks.
    private var staleRun: String?
    private var staleAnswers = 0

    /// The server took the update and has not told of its run yet.
    var starting: Bool { staleRun != nil }
    /// The run to show: nothing of the earlier one while the new one is awaited.
    var run: ServerUpdateRun { starting ? ServerUpdateRun(state: "running") : info?.server.run ?? ServerUpdateRun() }

    func attach(_ model: AppModel) { app = model }

    // MARK: asking

    /// Reads the answer of the server; `quiet`: no spinner, no error (a refresh behind the screen).
    func load(quiet: Bool = false) async {
        guard let app else { return }
        if !quiet { loading = true; error = nil }
        defer { loading = false }
        do {
            apply(try await app.updates())
        } catch {
            if !quiet { self.error = Self.text(error) }
            if watchedRun != nil { reconnecting = true }
        }
        keepAsking()
    }

    private func apply(_ new: UpdatesInfo) {
        let was = info?.server.run.isRunning == true
        info = new
        reconnecting = false
        error = nil
        // a run that began elsewhere (another phone, the desktop) is shown here too while it is going on
        if new.server.run.isRunning, sheet == nil { watchedRun = new.server.run.runID }
        if was && !new.server.run.isRunning { watchedRun = nil }
        guard let old = staleRun else { return }
        if new.server.run.runID != old {
            staleRun = nil
            if !new.server.run.isRunning { watchedRun = nil }
        } else {
            staleAnswers += 1
            // the updater takes the request within seconds; after about a minute of the earlier run it is not coming
            if staleAnswers > 30 { giveUpStart() }
        }
    }

    private func giveUpStart() {
        staleRun = nil
        watchedRun = nil
        if sheet == .serverRun { sheet = nil }
        error = L("upd.run.noStart")
    }

    /// Asks again every two seconds while something changes by itself (a run of the server, a rollout, an agent that updates), and while the
    /// server restarts. It stops when nothing is going on.
    private func keepAsking() {
        guard poll == nil, info?.isBusy == true || reconnecting || starting else { return }
        poll = Task { [weak self] in
            var silent = 0
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(2))
                guard let self, !Task.isCancelled else { return }
                if let app = self.app {
                    do {
                        let new = try await app.updates()
                        silent = 0
                        self.apply(new)
                    } catch {
                        silent += 1
                        // the restart takes seconds; after three minutes of silence the page gives it up
                        if self.watchedRun != nil { self.reconnecting = true }
                        if silent > 90 {
                            self.reconnecting = false
                            self.watchedRun = nil
                            if self.starting { self.giveUpStart() }
                        }
                    }
                }
                if self.info?.isBusy != true && !self.reconnecting && !self.starting { break }
            }
            self?.poll = nil
        }
    }

    func stopAsking() {
        poll?.cancel()
        poll = nil
    }

    func check() async {
        guard let app, !checking else { return }
        checking = true
        defer { checking = false }
        do {
            apply(try await app.updatesCheck())
        } catch {
            self.error = Self.text(error)
        }
    }

    func setChannel(_ channel: String) async {
        guard let app, info?.channel != channel else { return }
        do { apply(try await app.updatesChannel(channel)) } catch { self.error = Self.text(error) }
    }

    func prefetch() async {
        guard let app, let v = info?.server.available else { return }
        working = true
        defer { working = false }
        do { apply(try await app.updatesPrefetch(version: v)) } catch { self.error = Self.text(error) }
    }

    func prune() async {
        guard let app else { return }
        working = true
        defer { working = false }
        do { apply(try await app.updatesPrune()) } catch { self.error = Self.text(error) }
    }

    /// Starts the update of the server. Returns whether the server took it; the sheet of the progress opens and the page asks until it is over.
    @discardableResult
    func updateServer() async -> Bool {
        guard let app, let v = info?.server.available else { return false }
        working = true
        defer { working = false }
        let before = info?.server.run.runID ?? ""
        do {
            try await app.updatesServer(version: v)
            staleRun = before
            staleAnswers = 0
            watchedRun = "started"
            sheet = .serverRun
            await load(quiet: true) // goes on asking while the run of this update is awaited
            return true
        } catch {
            self.error = Self.text(error)
            return false
        }
    }

    /// Gives the agents the version of the server; `ids` nil is all that can take it.
    func updateAgents(_ ids: [String]?) async -> Bool {
        guard let app else { return false }
        working = true
        defer { working = false }
        do {
            apply(try await app.updatesAgents(serverIDs: ids, mode: mode, stopOnError: stopOnError))
            keepAsking()
            return true
        } catch {
            self.error = Self.text(error)
            return false
        }
    }

    // MARK: what the page shows

    var counts: UpdateCounts { UpdateCounts(info ?? UpdatesInfo()) }
    var agents: [UpdateAgent] { (info?.agents ?? []).filter(filter.passes) }
    func agent(_ id: String) -> UpdateAgent? { info?.agents.first { $0.id == id } }

    /// A run that has just ended and says how: shown in the card for an hour.
    var recentOutcome: ServerUpdateRun? {
        guard !starting, let run = info?.server.run, run.hasOutcome else { return nil }
        return Date().timeIntervalSince1970 - Double(run.finishedAt) < 3600 ? run : nil
    }

    /// The line under the row of the updates in the Settings: the version, and what waits.
    var summary: String {
        guard let i = info else { return "" }
        if starting || i.server.run.isRunning { return L("upd.sub.running") }
        if i.server.hasNewer { return L("upd.sub.newer", i.server.current.versionLabel, (i.server.available ?? "").versionLabel) }
        let n = i.agentsToUpdate.count
        return n > 0 ? L("upd.sub.agents", i.server.current.versionLabel, n) : L("upd.sub.current", i.server.current.versionLabel)
    }

    /// Something needs a look: a newer server, agents to update, a failed one.
    var needsLook: Bool {
        guard let i = info else { return false }
        return i.server.hasNewer || !i.agentsToUpdate.isEmpty || i.agents.contains { $0.status == "failed" }
    }

    static func text(_ error: Error) -> String { (error as? LinagerError)?.text() ?? error.localizedDescription }
}
