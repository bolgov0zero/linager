import Foundation

// The administration of the server from the phone: the users, the snippets, the access to the application port and the devices (the same
// calls as the desktop application, administrators only). The shapes are the ones of app/frontend/src/lib/api.ts; the decoding is forgiving.

// MARK: users

public enum UserRole: String, CaseIterable, Sendable {
    case admin
    case `operator`
    case auditor
}

/// What an operator or an auditor may reach: servers, folders, tags, and for an operator the web resources and the modules of the agent.
public struct UserAccess: Codable, Hashable, Sendable {
    public var servers: [String]
    public var groups: [Int64]
    public var tags: [Int64]
    public var modules: [String]
    public var web: [Int64]
    /// The tags of Quick Support of an operator who has the right "quicksupport" (kept among the modules).
    public var qsTags: [Int64]
    /// An operator has the Devices section (the Console is open to every operator). Nil: an older server does not say, and nothing is sent.
    public var devices: Bool?

    public static let quickSupportModule = "quicksupport"

    public init(servers: [String] = [], groups: [Int64] = [], tags: [Int64] = [], modules: [String] = [], web: [Int64] = [], qsTags: [Int64] = [], devices: Bool? = nil) {
        self.servers = servers
        self.groups = groups
        self.tags = tags
        self.modules = modules
        self.web = web
        self.qsTags = qsTags
        self.devices = devices
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: Keys.self)
        servers = try c.decodeIfPresent([String].self, forKey: .servers) ?? []
        groups = try c.decodeIfPresent([Int64].self, forKey: .groups) ?? []
        tags = try c.decodeIfPresent([Int64].self, forKey: .tags) ?? []
        modules = try c.decodeIfPresent([String].self, forKey: .modules) ?? []
        web = try c.decodeIfPresent([Int64].self, forKey: .web) ?? []
        qsTags = try c.decodeIfPresent([Int64].self, forKey: .qsTags) ?? []
        devices = try c.decodeIfPresent(Bool.self, forKey: .devices)
    }

    enum Keys: String, CodingKey { case servers, groups, tags, modules, web, devices, qsTags = "qs_tags" }

    public func encode(to encoder: Encoder) throws {
        var c = encoder.container(keyedBy: Keys.self)
        try c.encode(servers, forKey: .servers)
        try c.encode(groups, forKey: .groups)
        try c.encode(tags, forKey: .tags)
        try c.encode(modules, forKey: .modules)
        try c.encode(web, forKey: .web)
        try c.encode(qsTags, forKey: .qsTags)
        try c.encodeIfPresent(devices, forKey: .devices)
    }

    /// The right "Quick Support".
    public var quickSupport: Bool {
        get { modules.contains(Self.quickSupportModule) }
        set {
            modules.removeAll { $0 == Self.quickSupportModule }
            if newValue { modules.append(Self.quickSupportModule) } else { qsTags = [] }
        }
    }

    /// The modules of the agent, without the right "Quick Support".
    public var agentModules: [String] { modules.filter { $0 != Self.quickSupportModule } }

    /// Servers, folders and tags together: the number the list shows.
    public var reach: Int { servers.count + groups.count + tags.count }
}

public struct UserRow: Decodable, Hashable, Sendable, Identifiable {
    public var id: Int64
    public var login: String
    public var name: String
    public var disabled: Bool
    public var notify: Bool
    public var role: String
    public var totpEnabled: Bool
    /// The recovery codes of the two-factor sign-in that are not used yet.
    public var recoveryLeft: Int
    public var createdAt: String
    /// The account of the person who looks.
    public var current: Bool
    public var access: UserAccess?

    enum CodingKeys: String, CodingKey {
        case id, login, name, disabled, notify, role, current, access
        case totpEnabled = "totp_enabled"
        case recoveryLeft = "recovery_left"
        case createdAt = "created_at"
    }

    public init(id: Int64, login: String, name: String = "", disabled: Bool = false, notify: Bool = false, role: String = "admin", totpEnabled: Bool = false, createdAt: String = "", current: Bool = false, access: UserAccess? = nil, recoveryLeft: Int = 0) {
        self.id = id
        self.login = login
        self.name = name
        self.disabled = disabled
        self.notify = notify
        self.role = role
        self.totpEnabled = totpEnabled
        self.recoveryLeft = recoveryLeft
        self.createdAt = createdAt
        self.current = current
        self.access = access
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decodeIfPresent(Int64.self, forKey: .id) ?? 0
        login = try c.decodeIfPresent(String.self, forKey: .login) ?? ""
        name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        disabled = try c.decodeIfPresent(Bool.self, forKey: .disabled) ?? false
        notify = try c.decodeIfPresent(Bool.self, forKey: .notify) ?? false
        role = try c.decodeIfPresent(String.self, forKey: .role) ?? "admin"
        totpEnabled = try c.decodeIfPresent(Bool.self, forKey: .totpEnabled) ?? false
        recoveryLeft = try c.decodeIfPresent(Int.self, forKey: .recoveryLeft) ?? 0
        createdAt = try c.decodeIfPresent(String.self, forKey: .createdAt) ?? ""
        current = try c.decodeIfPresent(Bool.self, forKey: .current) ?? false
        access = try c.decodeIfPresent(UserAccess.self, forKey: .access)
    }

    public var userRole: UserRole { UserRole(rawValue: role) ?? .admin }
    /// The name of the person; the login for an account made before names existed.
    public var displayName: String { name.trimmingCharacters(in: .whitespaces).isEmpty ? login : name }

    /// "ИА": the first letters of the first two words of the name.
    public var initials: String {
        let letters = displayName.split(whereSeparator: { $0 == " " || $0 == "." || $0 == "_" || $0 == "-" }).prefix(2).compactMap { $0.first }
        return String(letters).uppercased()
    }
}

/// The filter of the list of users by role.
public enum UserFilter: String, CaseIterable, Sendable {
    case all, admin, `operator`, auditor

    public func passes(_ u: UserRow) -> Bool { self == .all || u.role == rawValue }
    public func count(in users: [UserRow]) -> Int { users.filter(passes).count }
}

/// The modules of the agent an operator can be given, in the groups of the choice, and the ones that give the access of root.
public enum AdminModules {
    public static let groups: [(key: String, modules: [String])] = [
        ("connect", ["terminal", "desktop", "assistant", "assistant_view"]),
        ("fs", ["files", "disk"]),
        ("system", ["services", "processes", "logs", "apt", "users"]),
        ("net", ["network", "firewall", "security"]),
        ("apps", ["docker", "virt"]),
    ]
    /// The choice of an operator without the Devices section: only what the Console reaches.
    public static let consoleGroups: [(key: String, modules: [String])] = [
        ("connect", ["terminal", "desktop", "assistant", "assistant_view"]),
        ("windows", ["files", "processes", "services", "users"]),
    ]
    /// The ways to connect to a device: an operator is given at least one of them (the server asks the same).
    public static let connect: Set<String> = ["terminal", "desktop", "assistant", "assistant_view"]
    public static let console: Set<String> = connect.union(["files", "processes", "services", "users"])
    public static let root: Set<String> = ["terminal", "desktop", "assistant", "files", "network", "firewall", "security", "users", "docker", "virt"]

    public static func hasRoot(_ modules: [String]) -> Bool { modules.contains { root.contains($0) } }
}

/// The checks the server makes of a new user, so that the form can say what is wrong before it asks.
public enum UserForm {
    public static func loginValid(_ s: String) -> Bool {
        guard (3...32).contains(s.count) else { return false }
        return s.allSatisfy { $0.isASCII && ($0.isLowercase || $0.isNumber || $0 == "." || $0 == "_" || $0 == "-") }
    }

    public static func passwordValid(_ s: String) -> Bool { s.count >= 12 }
}

// MARK: access to the application port

public struct AccessRule: Codable, Hashable, Sendable {
    /// An address, a network (`203.0.113.0/24`) or a host name.
    public var cidr: String
    public var note: String

    public init(cidr: String, note: String = "") {
        self.cidr = cidr
        self.note = note
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: Keys.self)
        cidr = try c.decodeIfPresent(String.self, forKey: .cidr) ?? ""
        note = try c.decodeIfPresent(String.self, forKey: .note) ?? ""
    }

    enum Keys: String, CodingKey { case cidr, note }
}

public enum AccessMode: String, CaseIterable, Codable, Sendable {
    case off, white, black
}

public struct AppAccessConfig: Codable, Hashable, Sendable {
    public var mode: AccessMode
    public var white: [AccessRule]
    public var black: [AccessRule]
    /// How often the server asks DNS about the host names of the lists, in seconds; 60 for a server that does not say.
    public var interval: Int

    /// The choices of the page, in seconds (the server takes 5 to 300).
    public static let intervals = [5, 10, 30, 60, 300]
    public static let defaultInterval = 60

    public init(mode: AccessMode = .off, white: [AccessRule] = [], black: [AccessRule] = [], interval: Int = AppAccessConfig.defaultInterval) {
        self.mode = mode
        self.white = white
        self.black = black
        self.interval = interval
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: Keys.self)
        mode = (try? c.decodeIfPresent(AccessMode.self, forKey: .mode)) ?? .off
        white = try c.decodeIfPresent([AccessRule].self, forKey: .white) ?? []
        black = try c.decodeIfPresent([AccessRule].self, forKey: .black) ?? []
        let seconds = try c.decodeIfPresent(Int.self, forKey: .interval) ?? 0
        interval = seconds > 0 ? seconds : Self.defaultInterval
    }

    enum Keys: String, CodingKey { case mode, white, black, interval }

    /// The list the current mode uses (the one that is edited); empty when the restriction is off.
    public var rules: [AccessRule] {
        get { mode == .white ? white : mode == .black ? black : [] }
        set {
            if mode == .white { white = newValue } else if mode == .black { black = newValue }
        }
    }
}

/// What a name of a list points to now.
public struct AccessHost: Decodable, Hashable, Sendable {
    public var ips: [String]
    /// Unix seconds of the last good lookup; 0 when there was none.
    public var checkedAt: Int64
    public var failing: Bool
    public var expired: Bool
    public var error: String

    enum CodingKeys: String, CodingKey {
        case ips, failing, expired, error
        case checkedAt = "checked_at"
    }

    public init(ips: [String] = [], checkedAt: Int64 = 0, failing: Bool = false, expired: Bool = false, error: String = "") {
        self.ips = ips
        self.checkedAt = checkedAt
        self.failing = failing
        self.expired = expired
        self.error = error
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        ips = try c.decodeIfPresent([String].self, forKey: .ips) ?? []
        checkedAt = try c.decodeIfPresent(Int64.self, forKey: .checkedAt) ?? 0
        failing = try c.decodeIfPresent(Bool.self, forKey: .failing) ?? false
        expired = try c.decodeIfPresent(Bool.self, forKey: .expired) ?? false
        error = try c.decodeIfPresent(String.self, forKey: .error) ?? ""
    }
}

/// The verdict of the server on an address: yours, or the one that was asked about.
public struct AccessVerdict: Decodable, Hashable, Sendable {
    public var ip: String
    public var allowed: Bool
    /// "off", "in_white", "not_in_white", "in_black", "not_in_black" or "bad_address".
    public var reason: String

    public init(ip: String = "", allowed: Bool = true, reason: String = "") {
        self.ip = ip
        self.allowed = allowed
        self.reason = reason
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: Keys.self)
        ip = try c.decodeIfPresent(String.self, forKey: .ip) ?? ""
        allowed = try c.decodeIfPresent(Bool.self, forKey: .allowed) ?? true
        reason = try c.decodeIfPresent(String.self, forKey: .reason) ?? ""
    }

    enum Keys: String, CodingKey { case ip, allowed, reason }
}

public struct AppAccessState: Decodable, Hashable, Sendable {
    public var config: AppAccessConfig
    public var you: AccessVerdict?
    public var denied24h: Int
    public var hosts: [String: AccessHost]

    enum CodingKeys: String, CodingKey {
        case config, you, hosts
        case denied24h = "denied_24h"
    }

    public init(config: AppAccessConfig = AppAccessConfig(), you: AccessVerdict? = nil, denied24h: Int = 0, hosts: [String: AccessHost] = [:]) {
        self.config = config
        self.you = you
        self.denied24h = denied24h
        self.hosts = hosts
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        config = try c.decodeIfPresent(AppAccessConfig.self, forKey: .config) ?? AppAccessConfig()
        you = try c.decodeIfPresent(AccessVerdict.self, forKey: .you)
        denied24h = try c.decodeIfPresent(Int.self, forKey: .denied24h) ?? 0
        hosts = try c.decodeIfPresent([String: AccessHost].self, forKey: .hosts) ?? [:]
    }
}

/// Why the server will not take a change of the list.
public struct AccessProblem: Decodable, Hashable, Sendable {
    /// "white_empty", "lockout" or "host_unresolved".
    public var code: String
    public var ip: String
    public var reason: String
    public var host: String

    public init(code: String, ip: String = "", reason: String = "", host: String = "") {
        self.code = code
        self.ip = ip
        self.reason = reason
        self.host = host
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: Keys.self)
        code = try c.decodeIfPresent(String.self, forKey: .code) ?? ""
        ip = try c.decodeIfPresent(String.self, forKey: .ip) ?? ""
        reason = try c.decodeIfPresent(String.self, forKey: .reason) ?? ""
        host = try c.decodeIfPresent(String.self, forKey: .host) ?? ""
    }

    enum Keys: String, CodingKey { case code, ip, reason, host }
}

public struct AppAccessCheck: Decodable, Hashable, Sendable {
    public var problems: [AccessProblem]
    public var you: AccessVerdict?
    public var test: AccessVerdict?
    public var hosts: [String: AccessHost]

    public init(problems: [AccessProblem] = [], you: AccessVerdict? = nil, test: AccessVerdict? = nil, hosts: [String: AccessHost] = [:]) {
        self.problems = problems
        self.you = you
        self.test = test
        self.hosts = hosts
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: Keys.self)
        problems = try c.decodeIfPresent([AccessProblem].self, forKey: .problems) ?? []
        you = try c.decodeIfPresent(AccessVerdict.self, forKey: .you)
        test = try c.decodeIfPresent(AccessVerdict.self, forKey: .test)
        hosts = try c.decodeIfPresent([String: AccessHost].self, forKey: .hosts) ?? [:]
    }

    enum Keys: String, CodingKey { case problems, you, test, hosts }
}

public enum AccessLogFilter: String, CaseIterable, Sendable {
    case all, denied, login, fail
}

public struct AccessLogRow: Decodable, Hashable, Sendable, Identifiable {
    public var id: Int64
    /// Unix seconds.
    public var ts: Int64
    public var clientIP: String
    /// "page", "login.ok", "login.fail" or "denied".
    public var event: String
    public var login: String
    public var reason: String

    enum CodingKeys: String, CodingKey {
        case id, ts, event, login, reason
        case clientIP = "client_ip"
    }

    public init(id: Int64, ts: Int64 = 0, clientIP: String, event: String, login: String = "", reason: String = "") {
        self.id = id
        self.ts = ts
        self.clientIP = clientIP
        self.event = event
        self.login = login
        self.reason = reason
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decodeIfPresent(Int64.self, forKey: .id) ?? 0
        ts = try c.decodeIfPresent(Int64.self, forKey: .ts) ?? 0
        clientIP = try c.decodeIfPresent(String.self, forKey: .clientIP) ?? ""
        event = try c.decodeIfPresent(String.self, forKey: .event) ?? ""
        login = try c.decodeIfPresent(String.self, forKey: .login) ?? ""
        reason = try c.decodeIfPresent(String.self, forKey: .reason) ?? ""
    }
}

/// What a string typed into the list of addresses is.
public enum AccessAddress {
    public enum Kind: Equatable, Sendable { case ipv4, ipv6, host }

    /// An address, a network (`/24`) or a name with a dot; nil when it is none of them. The server judges again.
    public static func kind(_ raw: String) -> Kind? {
        let s = raw.trimmingCharacters(in: .whitespaces)
        guard !s.isEmpty else { return nil }
        let parts = s.split(separator: "/", omittingEmptySubsequences: false)
        guard parts.count <= 2 else { return nil }
        let addr = String(parts[0])
        let mask = parts.count == 2 ? Int(parts[1]) : nil
        if parts.count == 2, mask == nil { return nil }
        let v4 = addr.split(separator: ".", omittingEmptySubsequences: false)
        if v4.count == 4, v4.allSatisfy({ !$0.isEmpty && $0.count <= 3 && $0.allSatisfy(\.isNumber) && (Int($0) ?? 999) <= 255 }) {
            return (mask ?? 0) <= 32 ? .ipv4 : nil
        }
        if addr.contains(":"), addr.allSatisfy({ $0.isHexDigit || $0 == ":" || $0 == "." }) {
            return (mask ?? 0) <= 128 ? .ipv6 : nil
        }
        if parts.count == 1, addr.contains("."), addr.contains(where: \.isLetter), addr.split(separator: ".", omittingEmptySubsequences: false).allSatisfy({ !$0.isEmpty && $0.allSatisfy { $0.isASCII && ($0.isLetter || $0.isNumber || $0 == "-") } }) {
            return .host
        }
        return nil
    }

    public static func isHost(_ s: String) -> Bool { kind(s) == .host }
}

// MARK: devices

public enum DeviceStatus: String, Sendable {
    case pending, approved, denied
}

public struct DeviceRow: Decodable, Hashable, Sendable, Identifiable {
    public var id: Int64
    public var userID: Int64
    public var user: String
    /// What the application said of itself: "ios", "android", "windows", "macos", "linux".
    public var platform: String
    public var appVersion: String
    public var osVersion: String
    public var model: String
    /// The name the administrator gave.
    public var label: String
    public var status: String
    public var lastIP: String
    /// The TLS key exchange of the last request; empty when not known.
    public var kex = ""
    /// ISO time of the last request.
    public var lastSeen: String
    /// The device of this very application.
    public var current: Bool

    enum CodingKeys: String, CodingKey {
        case id, user, platform, model, label, status, current, kex
        case userID = "user_id"
        case appVersion = "app_version"
        case osVersion = "os_version"
        case lastIP = "last_ip"
        case lastSeen = "last_seen"
    }

    public init(id: Int64, userID: Int64 = 0, user: String = "", platform: String = "ios", appVersion: String = "", osVersion: String = "", model: String = "", label: String = "", status: String = "approved", lastIP: String = "", lastSeen: String = "", current: Bool = false) {
        self.id = id
        self.userID = userID
        self.user = user
        self.platform = platform
        self.appVersion = appVersion
        self.osVersion = osVersion
        self.model = model
        self.label = label
        self.status = status
        self.lastIP = lastIP
        self.lastSeen = lastSeen
        self.current = current
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decodeIfPresent(Int64.self, forKey: .id) ?? 0
        userID = try c.decodeIfPresent(Int64.self, forKey: .userID) ?? 0
        user = try c.decodeIfPresent(String.self, forKey: .user) ?? ""
        platform = try c.decodeIfPresent(String.self, forKey: .platform) ?? ""
        appVersion = try c.decodeIfPresent(String.self, forKey: .appVersion) ?? ""
        osVersion = try c.decodeIfPresent(String.self, forKey: .osVersion) ?? ""
        model = try c.decodeIfPresent(String.self, forKey: .model) ?? ""
        label = try c.decodeIfPresent(String.self, forKey: .label) ?? ""
        status = try c.decodeIfPresent(String.self, forKey: .status) ?? "pending"
        lastIP = try c.decodeIfPresent(String.self, forKey: .lastIP) ?? ""
        kex = try c.decodeIfPresent(String.self, forKey: .kex) ?? ""
        lastSeen = try c.decodeIfPresent(String.self, forKey: .lastSeen) ?? ""
        current = try c.decodeIfPresent(Bool.self, forKey: .current) ?? false
    }

    public var deviceStatus: DeviceStatus { DeviceStatus(rawValue: status) ?? .pending }
    public var isMobile: Bool { platform == "ios" || platform == "android" }

    /// What the person knows the device by: the name they gave it, else the model, else the platform.
    public func title(platformName: String) -> String {
        let l = label.trimmingCharacters(in: .whitespaces)
        if !l.isEmpty { return l }
        let m = model.trimmingCharacters(in: .whitespaces)
        return m.isEmpty ? platformName : m
    }

    /// "1.7.0 · iOS 27.1": what is not known is left out.
    public var versions: String { [appVersion, osVersion].filter { !$0.trimmingCharacters(in: .whitespaces).isEmpty }.joined(separator: " · ") }
}

public struct DevicesState: Decodable, Hashable, Sendable {
    public var enabled: Bool
    public var pending: Int
    /// This application has a device on the server, so the confirmation can be turned on without locking the person out.
    public var canEnable: Bool
    public var devices: [DeviceRow]

    enum CodingKeys: String, CodingKey {
        case enabled, pending, devices
        case canEnable = "can_enable"
    }

    public init(enabled: Bool = false, pending: Int = 0, canEnable: Bool = true, devices: [DeviceRow] = []) {
        self.enabled = enabled
        self.pending = pending
        self.canEnable = canEnable
        self.devices = devices
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        enabled = try c.decodeIfPresent(Bool.self, forKey: .enabled) ?? false
        pending = try c.decodeIfPresent(Int.self, forKey: .pending) ?? 0
        canEnable = try c.decodeIfPresent(Bool.self, forKey: .canEnable) ?? false
        devices = try c.decodeIfPresent([DeviceRow].self, forKey: .devices) ?? []
    }

    /// The devices that wait for a decision, and the rest.
    public var waiting: [DeviceRow] { devices.filter { $0.deviceStatus == .pending } }
    public var others: [DeviceRow] { devices.filter { $0.deviceStatus != .pending } }
}

// MARK: order

public enum Reorder {
    /// The list with the item at `from` put where the item at `to` stood (a drag of a row).
    public static func moved<T>(_ items: [T], from: Int, to: Int) -> [T] {
        guard items.indices.contains(from), from != to else { return items }
        var list = items
        let item = list.remove(at: from)
        list.insert(item, at: min(max(to, 0), list.count))
        return list
    }

    /// Where a row ends up when it is dragged `offset` points, rows being `height` tall.
    public static func target(from: Int, offset: Double, height: Double, count: Int) -> Int {
        guard height > 0, count > 0 else { return from }
        return min(max(from + Int((offset / height).rounded()), 0), count - 1)
    }
}
