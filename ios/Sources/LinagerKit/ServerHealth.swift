import Foundation

// The health of the Linager server itself (Settings, Server health; administrators only).

public struct HealthIssue: Decodable, Hashable, Sendable {
    public var key: String
    public var level: String
    public var subject: String?
    public var value: Double
    public var limit: Double

    public var id: String { key + "/" + (subject ?? "") }
}

public struct HealthThresholds: Codable, Hashable, Sendable {
    public var diskFree: Int
    public var memory: Int
    public var cpu: Int
    public var cpuMinutes: Int
    public var poolWaits: Int
    public var problems: Bool
    public var audit: Bool

    /// The same ranges as the server checks.
    public var isValid: Bool {
        (1...50).contains(diskFree) && (50...99).contains(memory) && (50...100).contains(cpu) && (1...120).contains(cpuMinutes) && (1...1000).contains(poolWaits)
    }
}

public struct ServerHealth: Decodable, Hashable, Sendable {
    public struct Host: Decodable, Hashable, Sendable {
        public var cpu: Double
        public var cores: Int
        public var load1: Double
        public var memUsed: Int64
        public var memTotal: Int64
        public var memPct: Double
    }
    public struct ServerProcess: Decodable, Hashable, Sendable {
        public var version: String
        public var uptime: Int64
        public var cpu: Double
        public var rss: Int64
        public var goroutines: Int
        public var files: Int
        public var filesMax: Int64
    }
    public struct Database: Decodable, Hashable, Sendable {
        public var version: String
        public var size: Int64
        public var growDay: Int64?
        public var metrics: Int64
        public var audit: Int64
        public var connections: Int
        public var maxConnections: Int
        public var longestQuery: Double
        public var writing: Bool
        public var other: Int64 { max(0, size - metrics - audit) }
    }
    public struct Pool: Decodable, Hashable, Sendable, Identifiable {
        public var name: String
        public var used: Int
        public var max: Int
        public var waitsHour: Int
        public var waitsDay: Int
        public var id: String { name }
        public var short: String { name.hasPrefix("linager-") ? String(name.dropFirst(8)) : name }
    }
    public struct Disk: Decodable, Hashable, Sendable, Identifiable {
        public var key: String
        public var path: String
        public var total: Int64
        public var free: Int64
        public var id: String { key }
        public var freePercent: Double { total > 0 ? Double(free) / Double(total) * 100 : 100 }
    }
    public struct Agents: Decodable, Hashable, Sendable {
        public var online: Int
        public var total: Int
    }
    public struct History: Decodable, Hashable, Sendable {
        public var step: Int
        public var ts: [Int64]
        public var cpu: [Double]
        public var mem: [Double]
    }

    public var updated: Int64
    public var level: String
    public var issues: [HealthIssue]
    public var host: Host
    public var process: ServerProcess
    public var database: Database
    public var pools: [Pool]
    public var disks: [Disk]?
    public var agents: Agents
    public var windows: Int
    public var thresholds: HealthThresholds
    public var history: History

    public var databaseDisk: Disk? { disks?.first { $0.key == "database" } }
}

@MainActor
public extension AppModel {
    func serverHealth(period: String) async throws -> ServerHealth {
        let data = try await page { try await $0.manage("GET", "api/server/health?period=\(period)", body: nil) }
        return try ServerJSON.decode(ServerHealth.self, data)
    }

    func setHealthThresholds(_ t: HealthThresholds) async throws {
        let body = try ServerJSON.encode(t)
        _ = try await page { try await $0.manage("PUT", "api/server/health/thresholds", body: body) }
    }
}
