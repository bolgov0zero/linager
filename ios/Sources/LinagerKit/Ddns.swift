import Foundation
import Network
import Observation
import Security

// DDNS of the phone: it tells DuckDNS (https://www.duckdns.org/spec.jsp) the address the phone has now, so that a name of the "Server access" list
// of the Linager server points to the phone. The call goes straight to DuckDNS, not through the Linager server; DuckDNS reads the IPv4 address
// from the call itself. The token never leaves the Keychain except in that call, and is never logged or shown.

/// What started an update: it decides what the history says and whether the update is held back.
public enum DdnsSource: String, Codable, Sendable, Equatable {
    case launch, manual, network, background

    /// Every update is written to the history, or only one that found another address.
    public var alwaysRecorded: Bool { self == .launch || self == .manual }
}

/// Why the last update did not work.
public enum DdnsFailure: String, Codable, Sendable, Equatable {
    /// DuckDNS said KO: the token or the name is wrong.
    case rejected
    /// No answer, or one that is not DuckDNS's.
    case offline
}

public enum DdnsStatus: String, Codable, Sendable, Equatable {
    case idle, ok, failed
}

public struct DdnsEntry: Codable, Sendable, Equatable, Identifiable {
    public var time: Date
    public var ip: String
    public var source: DdnsSource
    /// The address was another than the one before.
    public var changed: Bool
    public var id: Double { time.timeIntervalSince1970 }

    public init(time: Date, ip: String, source: DdnsSource, changed: Bool) {
        self.time = time
        self.ip = ip
        self.source = source
        self.changed = changed
    }
}

/// What is kept between starts (the token is not here: it is in the Keychain).
public struct DdnsState: Codable, Sendable, Equatable {
    public var enabled = false
    public var name = ""
    public var status: DdnsStatus = .idle
    public var failure: DdnsFailure?
    public var lastTime: Date?
    public var lastIP = ""
    public var history: [DdnsEntry] = []

    public init() {}
}

/// The answer of DuckDNS to `update?...&verbose=true`: "OK", the IPv4, the IPv6 (both may be empty) and "UPDATED" or "NOCHANGE"; or "KO".
public enum DdnsAnswer: Sendable, Equatable {
    case ok(ip4: String, ip6: String, updated: Bool)
    case rejected
    /// Something else (a page of a hotspot, an error of a proxy).
    case unknown

    public static func parse(_ body: String) -> DdnsAnswer {
        let lines = body.split(omittingEmptySubsequences: false, whereSeparator: \.isNewline).map { $0.trimmingCharacters(in: .whitespaces) }
        switch lines.first {
        case "OK":
            let ip4 = lines.count > 1 ? lines[1] : ""
            let ip6 = lines.count > 2 ? lines[2] : ""
            return .ok(ip4: ip4, ip6: ip6, updated: lines.count > 3 && lines[3] == "UPDATED")
        case "KO": return .rejected
        default: return .unknown
        }
    }

    /// The address to show: the IPv4, or the IPv6 when there is no IPv4.
    public var address: String {
        if case .ok(let v4, let v6, _) = self { return v4.isEmpty ? v6 : v4 }
        return ""
    }
}

public enum DdnsName {
    /// What a person pastes into the field, as the name DuckDNS wants: no scheme, no suffix ".duckdns.org", lowercase.
    public static func normalize(_ raw: String) -> String {
        var s = raw.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        for scheme in ["https://", "http://"] where s.hasPrefix(scheme) { s.removeFirst(scheme.count) }
        while s.hasSuffix("/") { s.removeLast() }
        if s.hasSuffix(".duckdns.org") { s.removeLast(".duckdns.org".count) }
        return s
    }

    /// Letters, digits and hyphens, up to 63 of them: what a name of DuckDNS can be.
    public static func isValid(_ name: String) -> Bool {
        !name.isEmpty && name.count <= 63 && name.unicodeScalars.allSatisfy { ("a"..."z").contains($0) || ("0"..."9").contains($0) || $0 == "-" }
    }
}

/// The call to DuckDNS and nothing else (a test brings its own).
public protocol DdnsTransport: Sendable {
    /// The body of the answer; throws when there was none.
    func get(_ url: URL) async throws -> String
}

public struct URLSessionDdnsTransport: DdnsTransport {
    public init() {}

    public func get(_ url: URL) async throws -> String {
        let config = URLSessionConfiguration.ephemeral
        config.timeoutIntervalForRequest = 15
        config.waitsForConnectivity = false
        let session = URLSession(configuration: config)
        defer { session.finishTasksAndInvalidate() }
        let (data, response) = try await session.data(from: url)
        guard (response as? HTTPURLResponse)?.statusCode == 200 else { throw URLError(.badServerResponse) }
        return String(decoding: data.prefix(2048), as: UTF8.self)
    }
}

public protocol DdnsTokenStore: Sendable {
    func load() -> String
    func save(_ token: String)
}

/// The token in the Keychain: it never leaves the phone (not in backups, not to other devices).
public struct KeychainDdnsTokenStore: DdnsTokenStore {
    private let service: String
    private let account = "ddns-token"

    public init(service: String = "app.linager.ios") { self.service = service }

    private var query: [String: Any] {
        [kSecClass as String: kSecClassGenericPassword, kSecAttrService as String: service, kSecAttrAccount as String: account]
    }

    public func load() -> String {
        var q = query
        q[kSecReturnData as String] = true
        q[kSecMatchLimit as String] = kSecMatchLimitOne
        var out: CFTypeRef?
        guard SecItemCopyMatching(q as CFDictionary, &out) == errSecSuccess, let data = out as? Data else { return "" }
        return String(decoding: data, as: UTF8.self)
    }

    public func save(_ token: String) {
        if token.isEmpty {
            SecItemDelete(query as CFDictionary)
            return
        }
        let data = Data(token.utf8)
        let update = [kSecValueData as String: data]
        if SecItemUpdate(query as CFDictionary, update as CFDictionary) == errSecItemNotFound {
            var add = query
            add[kSecValueData as String] = data
            add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly // the update runs in the background too
            SecItemAdd(add as CFDictionary, nil)
        }
    }
}

public final class MemoryDdnsTokenStore: DdnsTokenStore, @unchecked Sendable {
    private let lock = NSLock()
    private var token: String
    public init(_ token: String = "") { self.token = token }
    public func load() -> String { lock.withLock { token } }
    public func save(_ token: String) { lock.withLock { self.token = token } }
}

/// The DDNS of the phone: the fields, the state of the last update, the history, and the triggers (the start, the network, a timer).
@MainActor
@Observable
public final class DdnsModel {
    public static let shared = DdnsModel()

    public private(set) var state: DdnsState
    public private(set) var token: String
    public private(set) var busy = false
    /// The spacing of automatic updates and the pause of the timer, in seconds.
    public static let minGap: TimeInterval = 20
    public static let timerEvery: TimeInterval = 300
    static let keep = 4

    /// Told when the update starts or stops needing the application to stay alive in the background (it is on and the fields are filled).
    @ObservationIgnored public var onActiveChange: ((Bool) -> Void)? {
        didSet { onActiveChange?(active) }
    }

    @ObservationIgnored private let defaults: UserDefaults
    @ObservationIgnored private let tokens: DdnsTokenStore
    @ObservationIgnored private let transport: DdnsTransport
    @ObservationIgnored private let now: () -> Date
    @ObservationIgnored private var lastAttempt: Date?
    @ObservationIgnored private var monitor: NWPathMonitor?
    @ObservationIgnored private var lastPath: String?
    @ObservationIgnored private var timer: Task<Void, Never>?
    @ObservationIgnored private var started = false
    @ObservationIgnored private var tried = ""
    @ObservationIgnored private var reported = false
    private static let stateKey = "ddns.state"

    public init(defaults: UserDefaults = .standard, tokens: DdnsTokenStore = KeychainDdnsTokenStore(), transport: DdnsTransport = URLSessionDdnsTransport(),
                now: @escaping () -> Date = { Date() }) {
        self.defaults = defaults
        self.tokens = tokens
        self.transport = transport
        self.now = now
        if let data = defaults.data(forKey: Self.stateKey), let s = try? JSONDecoder().decode(DdnsState.self, from: data) { state = s } else { state = DdnsState() }
        token = tokens.load()
        reported = active
    }

    /// How the application tells whether it is in the background (set once at the start of the application).
    @ObservationIgnored public var inBackground: () -> Bool = { false }

    // MARK: what the page reads

    public var configured: Bool { DdnsName.isValid(state.name) && !token.isEmpty }
    /// It runs by itself: on and filled in.
    public var active: Bool { state.enabled && configured }
    public var address: String { state.name.isEmpty ? "" : state.name + ".duckdns.org" }

    // MARK: what the page changes

    public func setEnabled(_ on: Bool) {
        guard state.enabled != on else { return }
        state.enabled = on
        save()
        if on, configured { Task { await run(.manual) } }
    }

    public func setName(_ raw: String) {
        let n = DdnsName.normalize(raw)
        guard n != state.name else { return }
        state.name = n
        save()
    }

    public func setToken(_ raw: String) {
        let t = raw.trimmingCharacters(in: .whitespacesAndNewlines)
        guard t != token else { return }
        token = t
        tokens.save(t)
        notifyActive()
    }

    /// The person left a field: when the fields are new, the address is sent at once, so that a mistake shows now.
    public func commit() {
        guard state.enabled, configured, "\(state.name)|\(token)" != tried else { return }
        Task { await run(.manual) }
    }

    // MARK: the triggers

    /// The application opened: the first update, the watching of the network, the timer.
    public func start() {
        guard !started else { return }
        started = true
        let monitor = NWPathMonitor()
        monitor.pathUpdateHandler = { [weak self] path in
            let key = "\(path.status)|" + [NWInterface.InterfaceType.wifi, .cellular, .wiredEthernet, .other].filter { path.usesInterfaceType($0) }.map { "\($0)" }.joined(separator: ",")
            Task { @MainActor in self?.pathChanged(key, satisfied: path.status == .satisfied) }
        }
        monitor.start(queue: DispatchQueue(label: "app.linager.ddns"))
        self.monitor = monitor
        timer = Task { [weak self] in
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(Self.timerEvery))
                guard !Task.isCancelled else { return }
                await self?.run(self?.automaticSource ?? .network)
            }
        }
        Task { await run(.launch) }
    }

    /// The application came back to the front.
    public func becameActive() {
        if started { Task { await run(.launch) } }
    }

    private func pathChanged(_ key: String, satisfied: Bool) {
        defer { lastPath = key }
        guard lastPath != nil, lastPath != key, satisfied else { return } // the first report is the state at the start
        Task { await run(automaticSource) }
    }

    private var automaticSource: DdnsSource { inBackground() ? .background : .network }

    // MARK: the update

    /// Sends the address. Automatic updates are held back when there is one going on or one just made; the start and the button are not.
    public func run(_ source: DdnsSource) async {
        guard active, !busy else { return }
        let t = now()
        if !source.alwaysRecorded, let last = lastAttempt, t.timeIntervalSince(last) < Self.minGap { return }
        if source == .launch, let last = lastAttempt, t.timeIntervalSince(last) < Self.minGap { return } // a return to the front right after a start
        busy = true
        lastAttempt = t
        tried = "\(state.name)|\(token)"
        defer { busy = false }
        guard let url = Self.url(name: state.name, token: token) else { return }
        do {
            let answer = DdnsAnswer.parse(try await transport.get(url))
            apply(answer, source: source)
        } catch {
            fail(.offline)
        }
    }

    private func apply(_ answer: DdnsAnswer, source: DdnsSource) {
        switch answer {
        case .ok:
            let ip = answer.address
            let time = now()
            let changed = !state.lastIP.isEmpty && ip != state.lastIP || state.history.isEmpty
            state.status = .ok
            state.failure = nil
            state.lastTime = time
            if !ip.isEmpty {
                if source.alwaysRecorded || changed {
                    state.history.insert(DdnsEntry(time: time, ip: ip, source: source, changed: changed), at: 0)
                    if state.history.count > Self.keep { state.history.removeLast(state.history.count - Self.keep) }
                }
                state.lastIP = ip
            }
            save()
        case .rejected:
            fail(.rejected)
        case .unknown:
            fail(.offline)
        }
    }

    private func fail(_ why: DdnsFailure) {
        state.status = .failed
        state.failure = why
        save()
    }

    /// The call, with the token escaped by the machinery of the URL.
    public nonisolated static func url(name: String, token: String) -> URL? {
        var c = URLComponents()
        c.scheme = "https"
        c.host = "www.duckdns.org"
        c.path = "/update"
        c.queryItems = [URLQueryItem(name: "domains", value: name), URLQueryItem(name: "token", value: token), URLQueryItem(name: "verbose", value: "true")]
        return c.url
    }

    private func save() {
        if let data = try? JSONEncoder().encode(state) { defaults.set(data, forKey: Self.stateKey) }
        notifyActive()
    }

    private func notifyActive() {
        let on = active
        guard on != reported else { return }
        reported = on
        onActiveChange?(on)
    }
}
