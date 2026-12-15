import Foundation

/// The last dashboard that was received, kept to be shown when the server cannot be reached ("data from 14:02").
public struct DashboardSnapshot: Codable, Equatable, Sendable {
    public var endpoint: Endpoint
    public var savedAt: Date
    public var cards: [ServerCard]
    public var folders: [Folder]

    public init(endpoint: Endpoint, savedAt: Date, cards: [ServerCard], folders: [Folder]) {
        self.endpoint = endpoint
        self.savedAt = savedAt
        self.cards = cards
        self.folders = folders
    }
}

public protocol SnapshotStore: Sendable {
    func load(for endpoint: Endpoint) -> DashboardSnapshot?
    func save(_ snapshot: DashboardSnapshot)
    /// Erases the snapshots of every server.
    func clear()
    /// Erases the snapshot of one server.
    func clear(for endpoint: Endpoint)
}

/// One snapshot for each server the phone knows, in one file in the Caches folder: not in backups, locked while the phone is locked.
/// The first versions kept a single snapshot in the file: it is read as the snapshot of its own server.
public struct FileSnapshotStore: SnapshotStore {
    private let url: URL
    private let options: Data.WritingOptions

    /// `options` are those of the write: locked while the phone is locked (a test has no such protection to give).
    public init(url: URL? = nil, options: Data.WritingOptions = [.atomic, .completeFileProtection]) {
        self.options = options
        self.url = url ?? (FileManager.default.urls(for: .cachesDirectory, in: .userDomainMask).first ?? FileManager.default.temporaryDirectory).appendingPathComponent("dashboard.json")
    }

    private static func key(_ e: Endpoint) -> String { "\(e.host):\(e.port)" }

    private func read() -> [String: DashboardSnapshot] {
        guard let data = try? Data(contentsOf: url) else { return [:] }
        if let many = try? JSONDecoder().decode([String: DashboardSnapshot].self, from: data) { return many }
        if let one = try? JSONDecoder().decode(DashboardSnapshot.self, from: data) { return [Self.key(one.endpoint): one] }
        return [:]
    }

    private func write(_ all: [String: DashboardSnapshot]) {
        if all.isEmpty {
            try? FileManager.default.removeItem(at: url)
            return
        }
        guard let data = try? JSONEncoder().encode(all) else { return }
        try? data.write(to: url, options: options)
    }

    public func load(for endpoint: Endpoint) -> DashboardSnapshot? { read()[Self.key(endpoint)] }

    public func save(_ snapshot: DashboardSnapshot) {
        var all = read()
        all[Self.key(snapshot.endpoint)] = snapshot
        write(all)
    }

    public func clear() { try? FileManager.default.removeItem(at: url) }

    public func clear(for endpoint: Endpoint) {
        var all = read()
        all[Self.key(endpoint)] = nil
        write(all)
    }
}

public final class MemorySnapshotStore: SnapshotStore, @unchecked Sendable {
    private let lock = NSLock()
    private var snapshots: [String: DashboardSnapshot] = [:]

    public init() {}

    private static func key(_ e: Endpoint) -> String { "\(e.host):\(e.port)" }

    public func load(for endpoint: Endpoint) -> DashboardSnapshot? { lock.withLock { snapshots[Self.key(endpoint)] } }
    public func save(_ s: DashboardSnapshot) { lock.withLock { snapshots[Self.key(s.endpoint)] = s } }
    public func clear() { lock.withLock { snapshots = [:] } }
    public func clear(for endpoint: Endpoint) { lock.withLock { snapshots[Self.key(endpoint)] = nil } }
}
