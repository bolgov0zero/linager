import Foundation

// The updates of the server and of the agents: what the server says about them (`GET /api/updates`) and what can be asked of it. Only
// administrators may see and run them. The server does the work (a copy of the database, the check of the signature, the migrations, the restart
// and the check of itself, and the way back); the phone starts it and shows how it goes.

public struct UpdateStepInfo: Decodable, Hashable, Sendable, Identifiable {
    /// "verify", "backup", "stop", "replace", "migrate" or "start".
    public var id: String
    /// "pending", "running", "done" or "failed".
    public var state: String
    public var startedMs: Int64
    public var finishedMs: Int64

    enum CodingKeys: String, CodingKey {
        case id, state
        case startedMs = "started_ms"
        case finishedMs = "finished_ms"
    }

    public init(id: String, state: String, startedMs: Int64 = 0, finishedMs: Int64 = 0) {
        self.id = id
        self.state = state
        self.startedMs = startedMs
        self.finishedMs = finishedMs
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        state = try c.decodeIfPresent(String.self, forKey: .state) ?? "pending"
        startedMs = try c.decodeIfPresent(Int64.self, forKey: .startedMs) ?? 0
        finishedMs = try c.decodeIfPresent(Int64.self, forKey: .finishedMs) ?? 0
    }
}

/// The run of the update of the server that is going on or the last one.
public struct ServerUpdateRun: Decodable, Hashable, Sendable {
    public var runID: String
    /// "idle", "running", "done", "failed" or "rolled_back".
    public var state: String
    public var steps: [UpdateStepInfo]
    public var from: String
    public var to: String
    public var error: String
    public var startedAt: Int64
    public var finishedAt: Int64

    enum CodingKeys: String, CodingKey {
        case runID = "run_id", state, steps, from, to, error
        case startedAt = "started_at"
        case finishedAt = "finished_at"
    }

    public init(runID: String = "", state: String = "idle", steps: [UpdateStepInfo] = [], from: String = "", to: String = "", error: String = "", startedAt: Int64 = 0, finishedAt: Int64 = 0) {
        self.runID = runID
        self.state = state
        self.steps = steps
        self.from = from
        self.to = to
        self.error = error
        self.startedAt = startedAt
        self.finishedAt = finishedAt
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        runID = try c.decodeIfPresent(String.self, forKey: .runID) ?? ""
        state = try c.decodeIfPresent(String.self, forKey: .state) ?? "idle"
        steps = try c.decodeIfPresent([UpdateStepInfo].self, forKey: .steps) ?? []
        from = try c.decodeIfPresent(String.self, forKey: .from) ?? ""
        to = try c.decodeIfPresent(String.self, forKey: .to) ?? ""
        error = try c.decodeIfPresent(String.self, forKey: .error) ?? ""
        startedAt = try c.decodeIfPresent(Int64.self, forKey: .startedAt) ?? 0
        finishedAt = try c.decodeIfPresent(Int64.self, forKey: .finishedAt) ?? 0
    }

    public var isRunning: Bool { state == "running" }
    /// The run ended and left something to tell: it went through, it failed, or the server went back to the version it had.
    public var hasOutcome: Bool { state == "done" || state == "failed" || state == "rolled_back" }
}

public struct UpdateMigrations: Decodable, Hashable, Sendable {
    public var applied: Int
    public var shipped: Int
    public var pending: Int

    public init(applied: Int = 0, shipped: Int = 0, pending: Int = 0) {
        self.applied = applied
        self.shipped = shipped
        self.pending = pending
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: Keys.self)
        applied = try c.decodeIfPresent(Int.self, forKey: .applied) ?? 0
        shipped = try c.decodeIfPresent(Int.self, forKey: .shipped) ?? 0
        pending = try c.decodeIfPresent(Int.self, forKey: .pending) ?? 0
    }

    enum Keys: String, CodingKey { case applied, shipped, pending }
}

public struct UpdateServer: Decodable, Hashable, Sendable {
    public var current: String
    /// The version that can be installed, nil when the server is the newest.
    public var available: String?
    /// Unix seconds of the last check of the releases; 0 when there was none.
    public var checkedAt: Int64
    public var checkError: String
    /// The release notes of the latest known release, as lines.
    public var notes: [String]
    public var notesVersion: String?
    public var migrations: UpdateMigrations
    public var lastBackup: Int64
    public var source: String
    public var canUpdate: Bool
    public var run: ServerUpdateRun

    enum CodingKeys: String, CodingKey {
        case current, available, notes, source
        case checkedAt = "checked_at"
        case checkError = "check_error"
        case notesVersion = "notes_version"
        case migrations = "db_migrations"
        case lastBackup = "last_backup"
        case canUpdate = "can_update"
        case run = "update_run"
    }

    public init(current: String = "", available: String? = nil, checkedAt: Int64 = 0, checkError: String = "", notes: [String] = [], notesVersion: String? = nil, migrations: UpdateMigrations = UpdateMigrations(), lastBackup: Int64 = 0, source: String = "", canUpdate: Bool = true, run: ServerUpdateRun = ServerUpdateRun()) {
        self.current = current
        self.available = available
        self.checkedAt = checkedAt
        self.checkError = checkError
        self.notes = notes
        self.notesVersion = notesVersion
        self.migrations = migrations
        self.lastBackup = lastBackup
        self.source = source
        self.canUpdate = canUpdate
        self.run = run
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        current = try c.decodeIfPresent(String.self, forKey: .current) ?? ""
        available = try c.decodeIfPresent(String.self, forKey: .available)
        checkedAt = try c.decodeIfPresent(Int64.self, forKey: .checkedAt) ?? 0
        checkError = try c.decodeIfPresent(String.self, forKey: .checkError) ?? ""
        notes = try c.decodeIfPresent([String].self, forKey: .notes) ?? []
        notesVersion = try c.decodeIfPresent(String.self, forKey: .notesVersion)
        migrations = try c.decodeIfPresent(UpdateMigrations.self, forKey: .migrations) ?? UpdateMigrations()
        lastBackup = try c.decodeIfPresent(Int64.self, forKey: .lastBackup) ?? 0
        source = try c.decodeIfPresent(String.self, forKey: .source) ?? ""
        canUpdate = try c.decodeIfPresent(Bool.self, forKey: .canUpdate) ?? true
        run = try c.decodeIfPresent(ServerUpdateRun.self, forKey: .run) ?? ServerUpdateRun()
    }

    /// A newer version than the one that runs can be installed.
    public var hasNewer: Bool { (available ?? "").isEmpty == false && available != current }
}

public struct UpdateCacheItem: Decodable, Hashable, Sendable, Identifiable {
    public var version: String
    public var size: Int64
    public var downloadedAt: Int64
    public var verified: Bool
    public var downloaded: Bool
    public var id: String { version }

    enum CodingKeys: String, CodingKey {
        case version, size, verified, downloaded
        case downloadedAt = "downloaded_at"
    }

    public init(version: String, size: Int64 = 0, downloadedAt: Int64 = 0, verified: Bool = true, downloaded: Bool = true) {
        self.version = version
        self.size = size
        self.downloadedAt = downloadedAt
        self.verified = verified
        self.downloaded = downloaded
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        version = try c.decodeIfPresent(String.self, forKey: .version) ?? ""
        size = try c.decodeIfPresent(Int64.self, forKey: .size) ?? 0
        downloadedAt = try c.decodeIfPresent(Int64.self, forKey: .downloadedAt) ?? 0
        verified = try c.decodeIfPresent(Bool.self, forKey: .verified) ?? false
        downloaded = try c.decodeIfPresent(Bool.self, forKey: .downloaded) ?? false
    }
}

/// A stage of the update of one agent.
public struct AgentStepInfo: Decodable, Hashable, Sendable, Identifiable {
    /// "download", "verify", "backup", "replace", "restart", "offline", "reconnect" or "confirm".
    public var id: String
    public var state: String
    public var detail: String

    enum CodingKeys: String, CodingKey { case id, state, detail }

    public init(id: String, state: String, detail: String = "") {
        self.id = id
        self.state = state
        self.detail = detail
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        state = try c.decodeIfPresent(String.self, forKey: .state) ?? "pending"
        detail = try c.decodeIfPresent(String.self, forKey: .detail) ?? ""
    }
}

public struct UpdateAgent: Decodable, Hashable, Sendable, Identifiable {
    public var id: String
    public var name: String
    public var os: String
    public var address: String
    public var version: String
    /// "current", "available", "unsupported", "updating", "queued", "rollback" or "failed".
    public var status: String
    public var online: Bool
    public var target: String?
    public var step: Int
    public var stepsTotal: Int
    public var stepID: String?
    public var message: String
    /// A Windows agent whose newer version is installed with its MSI package, not from the panel.
    public var manual: Bool
    public var steps: [AgentStepInfo]
    /// Unix seconds: when the agent restores its old file if the new one has not confirmed itself.
    public var rollbackAt: Int64

    enum CodingKeys: String, CodingKey {
        case id, name, os, address, version, status, online, target, step, message, manual, steps
        case stepsTotal = "steps_total"
        case stepID = "step_id"
        case rollbackAt = "rollback_at"
    }

    public init(id: String, name: String, os: String = "", address: String = "", version: String = "", status: String = "current", online: Bool = true, target: String? = nil, step: Int = 0, stepsTotal: Int = 0, stepID: String? = nil, message: String = "", manual: Bool = false, steps: [AgentStepInfo] = [], rollbackAt: Int64 = 0) {
        self.id = id
        self.name = name
        self.os = os
        self.address = address
        self.version = version
        self.status = status
        self.online = online
        self.target = target
        self.step = step
        self.stepsTotal = stepsTotal
        self.stepID = stepID
        self.message = message
        self.manual = manual
        self.steps = steps
        self.rollbackAt = rollbackAt
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        os = try c.decodeIfPresent(String.self, forKey: .os) ?? ""
        address = try c.decodeIfPresent(String.self, forKey: .address) ?? ""
        version = try c.decodeIfPresent(String.self, forKey: .version) ?? ""
        status = try c.decodeIfPresent(String.self, forKey: .status) ?? "current"
        online = try c.decodeIfPresent(Bool.self, forKey: .online) ?? false
        target = try c.decodeIfPresent(String.self, forKey: .target)
        step = try c.decodeIfPresent(Int.self, forKey: .step) ?? 0
        stepsTotal = try c.decodeIfPresent(Int.self, forKey: .stepsTotal) ?? 0
        stepID = try c.decodeIfPresent(String.self, forKey: .stepID)
        message = try c.decodeIfPresent(String.self, forKey: .message) ?? ""
        manual = try c.decodeIfPresent(Bool.self, forKey: .manual) ?? false
        steps = try c.decodeIfPresent([AgentStepInfo].self, forKey: .steps) ?? []
        rollbackAt = try c.decodeIfPresent(Int64.self, forKey: .rollbackAt) ?? 0
    }

    public var isWindows: Bool { os.lowercased().contains("windows") }
    public var isMac: Bool { os.lowercased().hasPrefix("macos") }
    /// An update can be started now: it is offered (or the last one failed and can be tried again), the agent is on the line and the panel may
    /// install it (not a Windows agent that needs its MSI).
    public var canUpdate: Bool { (status == "available" || status == "failed") && online && !manual }
    /// An update of this agent is going on or waits for its turn.
    public var isBusy: Bool { status == "updating" || status == "queued" || status == "rollback" }
    /// Something is wrong with it: the last update failed, or it is not on the line.
    public var isProblem: Bool { status == "failed" || !online }
    /// How far the update has gone, 0...1, when the server tells the steps.
    public var progress: Double { stepsTotal > 0 ? min(1, Double(step) / Double(stepsTotal)) : 0 }
}

public struct UpdateRollout: Decodable, Hashable, Sendable {
    /// "running", "done" or "stopped".
    public var state: String
    /// "first_then_rest", "one_by_one" or "all".
    public var mode: String
    public var stopOnError: Bool
    public var version: String

    enum CodingKeys: String, CodingKey {
        case state, mode, version
        case stopOnError = "stop_on_error"
    }

    public init(state: String = "done", mode: String = "first_then_rest", stopOnError: Bool = true, version: String = "") {
        self.state = state
        self.mode = mode
        self.stopOnError = stopOnError
        self.version = version
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        state = try c.decodeIfPresent(String.self, forKey: .state) ?? "done"
        mode = try c.decodeIfPresent(String.self, forKey: .mode) ?? "first_then_rest"
        stopOnError = try c.decodeIfPresent(Bool.self, forKey: .stopOnError) ?? true
        version = try c.decodeIfPresent(String.self, forKey: .version) ?? ""
    }
}

public struct UpdateHistoryItem: Decodable, Hashable, Sendable, Identifiable {
    public var id: Int64
    /// Unix seconds.
    public var ts: Int64
    /// "server" or "agents".
    public var kind: String
    public var from: String
    public var to: String
    /// "success", "failed" or "rolled_back".
    public var status: String
    public var detail: String

    enum CodingKeys: String, CodingKey { case id, ts, kind, from, to, status, detail }

    public init(id: Int64, ts: Int64 = 0, kind: String = "server", from: String = "", to: String = "", status: String = "success", detail: String = "") {
        self.id = id
        self.ts = ts
        self.kind = kind
        self.from = from
        self.to = to
        self.status = status
        self.detail = detail
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decodeIfPresent(Int64.self, forKey: .id) ?? 0
        ts = try c.decodeIfPresent(Int64.self, forKey: .ts) ?? 0
        kind = try c.decodeIfPresent(String.self, forKey: .kind) ?? "server"
        from = try c.decodeIfPresent(String.self, forKey: .from) ?? ""
        to = try c.decodeIfPresent(String.self, forKey: .to) ?? ""
        status = try c.decodeIfPresent(String.self, forKey: .status) ?? "success"
        detail = try c.decodeIfPresent(String.self, forKey: .detail) ?? ""
    }
}

/// The order in which the agents are given the new version.
public enum UpdateRolloutMode: String, CaseIterable, Sendable {
    case firstThenRest = "first_then_rest"
    case oneByOne = "one_by_one"
    case all
}

/// What `GET /api/updates` says.
public struct UpdatesInfo: Decodable, Hashable, Sendable {
    /// "stable" or "beta".
    public var channel: String
    public var server: UpdateServer
    public var cache: [UpdateCacheItem]
    /// How many cached releases "delete the old ones" would remove.
    public var cachePrunable: Int
    public var agents: [UpdateAgent]
    public var rollout: UpdateRollout?
    public var history: [UpdateHistoryItem]
    /// The version the agents are given: the one of the server.
    public var agentsTarget: String
    public var latestKnown: String?

    enum CodingKeys: String, CodingKey {
        case channel, server, cache, agents, rollout, history
        case cachePrunable = "cache_prunable"
        case agentsTarget = "agents_target"
        case latestKnown = "latest_known"
    }

    public init(channel: String = "stable", server: UpdateServer = UpdateServer(), cache: [UpdateCacheItem] = [], cachePrunable: Int = 0, agents: [UpdateAgent] = [], rollout: UpdateRollout? = nil, history: [UpdateHistoryItem] = [], agentsTarget: String = "", latestKnown: String? = nil) {
        self.channel = channel
        self.server = server
        self.cache = cache
        self.cachePrunable = cachePrunable
        self.agents = agents
        self.rollout = rollout
        self.history = history
        self.agentsTarget = agentsTarget
        self.latestKnown = latestKnown
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        channel = try c.decodeIfPresent(String.self, forKey: .channel) ?? "stable"
        server = try c.decodeIfPresent(UpdateServer.self, forKey: .server) ?? UpdateServer()
        cache = try c.decodeIfPresent([UpdateCacheItem].self, forKey: .cache) ?? []
        cachePrunable = try c.decodeIfPresent(Int.self, forKey: .cachePrunable) ?? 0
        agents = try c.decodeIfPresent([UpdateAgent].self, forKey: .agents) ?? []
        rollout = try c.decodeIfPresent(UpdateRollout.self, forKey: .rollout)
        history = try c.decodeIfPresent([UpdateHistoryItem].self, forKey: .history) ?? []
        agentsTarget = try c.decodeIfPresent(String.self, forKey: .agentsTarget) ?? ""
        latestKnown = try c.decodeIfPresent(String.self, forKey: .latestKnown)
    }

    /// The agents an update can be started for now.
    public var agentsToUpdate: [UpdateAgent] { agents.filter(\.canUpdate) }
    /// The agents that are being updated or wait for their turn.
    public var agentsBusy: [UpdateAgent] { agents.filter(\.isBusy) }
    public var agentsWithProblems: [UpdateAgent] { agents.filter(\.isProblem) }
    /// The rollout of the agents is going on.
    public var rolloutRunning: Bool { rollout?.state == "running" }
    /// Something changes by itself: the server updates, the agents are given the version. The page asks again and again meanwhile.
    public var isBusy: Bool { server.run.isRunning || rolloutRunning || !agentsBusy.isEmpty }
}

/// The counts the lists show next to the filters of the agents.
public struct UpdateCounts: Equatable, Sendable {
    public var all: Int
    public var need: Int
    public var problems: Int

    public init(_ info: UpdatesInfo) {
        all = info.agents.count
        need = info.agentsToUpdate.count + info.agentsBusy.count
        problems = info.agentsWithProblems.count
    }
}

/// Which of the agents a filter lets through.
public enum UpdateFilter: String, CaseIterable, Sendable {
    case all, need, problems

    public func passes(_ a: UpdateAgent) -> Bool {
        switch self {
        case .all: true
        case .need: a.canUpdate || a.isBusy
        case .problems: a.isProblem
        }
    }
}

extension String {
    /// A version as the phone shows it: one "v" in front, whether the server wrote it with one ("v1.7.0") or without ("1.7.0"). Empty stays empty.
    public var versionLabel: String {
        let bare = hasPrefix("v") || hasPrefix("V") ? String(dropFirst()) : self
        return bare.isEmpty ? "" : "v" + bare
    }
}
