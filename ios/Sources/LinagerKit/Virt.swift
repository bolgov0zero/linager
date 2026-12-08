import Foundation

// The virtual machines of a hypervisor host (Proxmox VE or Hyper-V): the shapes of the answers of the server, the calls and what the page decides
// without drawing (the actions of a state, the check of a name of a snapshot).

public struct VirtNode: Decodable, Hashable, Sendable, Identifiable {
    public var name: String
    public var online: Bool
    public var cpu: Double
    public var mem: Int64
    public var maxMem: Int64
    public var id: String { name }
}

public struct VirtTask: Decodable, Hashable, Sendable {
    public var action: String
    public var since: Int64?
    public var error: String?
}

public struct VirtMachine: Decodable, Hashable, Sendable, Identifiable {
    public var id: String
    public var name: String
    public var kind: String
    public var node: String
    public var state: String
    public var cpu: Double
    public var cores: Int
    public var mem: Int64
    public var maxMem: Int64
    public var disk: Int64
    public var uptime: Int64
    public var task: VirtTask?

    public init(id: String, name: String, kind: String, node: String, state: String, cpu: Double = 0, cores: Int = 1, mem: Int64 = 0, maxMem: Int64 = 0, disk: Int64 = 0, uptime: Int64 = 0, task: VirtTask? = nil) {
        (self.id, self.name, self.kind, self.node, self.state, self.cpu, self.cores) = (id, name, kind, node, state, cpu, cores)
        (self.mem, self.maxMem, self.disk, self.uptime, self.task) = (mem, maxMem, disk, uptime, task)
    }

    public var isContainer: Bool { kind == "lxc" }
    public var isTemplate: Bool { state == "template" }
    /// A task that is running (a failed one is only shown).
    public var isBusy: Bool { task != nil && (task?.error ?? "").isEmpty }
    public var memoryPercent: Double { maxMem > 0 ? min(100, Double(mem) / Double(maxMem) * 100) : 0 }
}

public struct VirtList: Decodable, Hashable, Sendable {
    public var available: Bool?
    public var platform: String
    public var version: String
    public var cluster: String?
    public var nodes: [VirtNode]
    public var machines: [VirtMachine]

    public var isHyperV: Bool { platform == "hyperv" }

    private enum CodingKeys: String, CodingKey { case available, platform, version, cluster, nodes, machines }
    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        available = try c.decodeIfPresent(Bool.self, forKey: .available)
        platform = try c.decodeIfPresent(String.self, forKey: .platform) ?? "proxmox"
        version = try c.decodeIfPresent(String.self, forKey: .version) ?? ""
        cluster = try c.decodeIfPresent(String.self, forKey: .cluster)
        nodes = try c.decodeIfPresent([VirtNode].self, forKey: .nodes) ?? []
        machines = try c.decodeIfPresent([VirtMachine].self, forKey: .machines) ?? []
    }
}

public struct VirtSnapshot: Decodable, Hashable, Sendable, Identifiable {
    public var id: String
    public var name: String
    public var parent: String?
    public var time: Int64
    public var description: String?
    public var memory: Bool
    public var type: String?
}

public struct VirtInfo: Decodable, Hashable, Sendable {
    public var state: String
    public var addresses: [String]
    public var system: String?
    /// Hyper-V: 1 or 2; an older agent does not say.
    public var generation: Int?
    public var guestAgent: String?
    public var autostart: Bool
    public var description: String?
    public var tags: [String]
    public var networks: [String]
    public var storage: String?
    public var disk: Int64
    public var canSnapshot: Bool
    public var snapshots: [VirtSnapshot]
    public var current: String?

    public func children(of parent: String) -> [VirtSnapshot] { snapshots.filter { ($0.parent ?? "") == parent } }
}

public enum VirtAction: String, CaseIterable, Sendable {
    case start, shutdown, reboot, stop, reset, resume, pause, save

    /// These can lose data.
    public var isDanger: Bool { self == .stop || self == .reset }
    /// What stops or restarts a machine is asked about first.
    public var needsAsk: Bool { self == .shutdown || self == .reboot || self == .stop || self == .reset }
    public var icon: String {
        switch self {
        case .start, .resume: "play"
        case .shutdown: "power"
        case .reboot: "rotate"
        case .stop: "square"
        case .reset: "zap"
        case .pause: "pause"
        case .save: "download"
        }
    }

    /// The actions a machine offers in its state. A container has no reset; pause and save are for Hyper-V.
    public static func offered(hyperV: Bool, state: String, container: Bool) -> [VirtAction] {
        switch state {
        case "stopped", "saved": return [.start]
        case "paused": return [.resume, .stop]
        case "running":
            var out: [VirtAction] = [.shutdown, .reboot]
            if hyperV { out += [.pause, .save] }
            out.append(.stop)
            if !container { out.append(.reset) }
            return out
        default: return []
        }
    }
}

public enum VirtRules {
    /// Why a name of a new snapshot cannot be taken: a key of the strings, or nil. Proxmox wants a letter first and then letters, digits, "-" and "_"
    /// (2 to 40) and keeps "current" for itself; Hyper-V takes any line of text.
    public static func nameError(hyperV: Bool, snapshots: [VirtSnapshot], name: String) -> String? {
        if name.trimmingCharacters(in: .whitespaces).isEmpty { return "virt.snap.err.empty" }
        if hyperV { return name.count > 100 ? "virt.snap.err.long" : nil }
        if name.range(of: "^[A-Za-z][A-Za-z0-9_-]{1,39}$", options: .regularExpression) == nil { return "virt.snap.err.chars" }
        if name == "current" || snapshots.contains(where: { $0.name == name }) { return "virt.snap.err.taken" }
        return nil
    }

    public static func canKeepMemory(hyperV: Bool, container: Bool, state: String) -> Bool {
        !hyperV && !container && (state == "running" || state == "paused")
    }
}

private struct VirtActionBody: Encodable, Sendable {
    var kind: String
    var node: String
    var machine: String
    var confirm = true
    var force = false
    var name: String?
    var description: String?
    var memory: Bool?
    var first: Bool?
    var start: Bool?
}

@MainActor
public extension AppModel {
    private func virtPath(_ m: VirtMachine) -> String { "virt/machines/\(ServerJSON.escaped(m.id))" }

    func virtList(serverID: String) async throws -> VirtList { try await server(serverID, "GET", "virt", as: VirtList.self) }

    func virtInfo(serverID: String, machine m: VirtMachine) async throws -> VirtInfo {
        try await server(serverID, "GET", "\(virtPath(m))?kind=\(m.kind)&node=\(ServerJSON.escaped(m.node))", as: VirtInfo.self)
    }

    /// The question is asked before the call, so the confirmation goes with it.
    func virtAction(serverID: String, machine m: VirtMachine, action: VirtAction, force: Bool = false) async throws {
        try await serverDo(serverID, "POST", "\(virtPath(m))/\(action.rawValue)", body: VirtActionBody(kind: m.kind, node: m.node, machine: m.name, force: force))
    }

    func virtSnapshot(serverID: String, machine m: VirtMachine, name: String, description: String, memory: Bool) async throws {
        try await serverDo(serverID, "POST", "\(virtPath(m))/snapshots", body: VirtActionBody(kind: m.kind, node: m.node, machine: m.name, name: name, description: description, memory: memory))
    }

    func virtRollback(serverID: String, machine m: VirtMachine, snapshot: String, first: Bool, start: Bool) async throws {
        try await serverDo(serverID, "POST", "\(virtPath(m))/snapshots/\(ServerJSON.escaped(snapshot))/rollback", body: VirtActionBody(kind: m.kind, node: m.node, machine: m.name, first: first, start: start))
    }

    func virtDeleteSnapshot(serverID: String, machine m: VirtMachine, snapshot: String) async throws {
        try await serverDo(serverID, "POST", "\(virtPath(m))/snapshots/\(ServerJSON.escaped(snapshot))/delete", body: VirtActionBody(kind: m.kind, node: m.node, machine: m.name))
    }
}
