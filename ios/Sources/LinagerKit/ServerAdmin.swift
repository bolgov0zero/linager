import Foundation

// The management of a server beyond the services and the processes: its accounts, firewall, network, security, the Windows
// settings and Docker. The calls go through one door of the API (`manage`), and the answers are read here.

// MARK: reading and writing JSON

public enum ServerJSON {
    public static func decode<T: Decodable>(_ type: T.Type, _ data: Data) throws -> T {
        let d = JSONDecoder()
        d.keyDecodingStrategy = .convertFromSnakeCase
        do { return try d.decode(T.self, from: data.isEmpty ? Data("{}".utf8) : data) } catch { throw LinagerError.badResponse }
    }

    public static func encode(_ value: any Encodable) throws -> Data {
        let e = JSONEncoder()
        e.keyEncodingStrategy = .convertToSnakeCase
        return try e.encode(Box(value))
    }

    private struct Box: Encodable {
        let value: any Encodable
        init(_ value: any Encodable) { self.value = value }
        func encode(to encoder: Encoder) throws { try value.encode(to: encoder) }
    }

    /// A piece of a path (a name of an account, an id).
    public static func escaped(_ s: String) -> String {
        s.addingPercentEncoding(withAllowedCharacters: CharacterSet.alphanumerics.union(CharacterSet(charactersIn: "-._~"))) ?? s
    }
}

/// An answer that is not read.
public struct Nothing: Decodable, Sendable { public init() {} }

public extension AppModel {
    /// A call about one server: `tail` is what follows `api/servers/{id}/`.
    func server<T: Decodable & Sendable>(_ serverID: String, _ method: String, _ tail: String, body: (any Encodable & Sendable)? = nil, as type: T.Type = T.self) async throws -> T {
        let data = try body.map { try ServerJSON.encode($0) }
        let answer = try await page { try await $0.manage(method, "api/servers/\(ServerJSON.escaped(serverID))/\(tail)", body: data) }
        return try ServerJSON.decode(T.self, answer)
    }

    /// A call that changes something and whose answer is not needed.
    func serverDo(_ serverID: String, _ method: String, _ tail: String, body: (any Encodable & Sendable)? = nil) async throws {
        _ = try await server(serverID, method, tail, body: body, as: Nothing.self)
    }
}

// MARK: accounts

public struct HostUser: Decodable, Hashable, Sendable, Identifiable {
    public var name: String
    public var uid: Int?
    public var gecos: String?
    public var home: String?
    public var shell: String?
    public var groups: [String]?
    /// "none", "pw", "nopw" or "root".
    public var sudo: String?
    public var locked: Bool?
    public var lastLogin: Int64?
    public var lastFrom: String?
    public var sessions: Int?
    public var human: Bool?
    public var protected: Bool?
    public var noShell: Bool?

    public var id: String { name }
    public var isAdmin: Bool { (sudo ?? "none") != "none" }
}

public struct HostUsersState: Decodable, Hashable, Sendable {
    public var users: [HostUser]?
    public var groups: [String]?
    public var rootLogin: Bool?
    public var shells: [String]?

    public init() {}

    /// True when the account is the only unlocked one with sudo while root cannot log in: taking its rights would leave nobody.
    public func isLastAdmin(_ name: String) -> Bool {
        if rootLogin == true { return false }
        return !(users ?? []).contains { $0.name != name && $0.human == true && $0.isAdmin && $0.locked != true }
    }
}

public struct HostUserAdd: Encodable, Sendable {
    public var name: String
    public var gecos: String
    public var shell: String
    public var home: String
    public var groups: [String]
    public var sudo: String
    public var password: String
    public var sshKey: String
    public var confirm = true

    public init(name: String, gecos: String, shell: String, home: String, groups: [String], sudo: String, password: String, sshKey: String = "") {
        self.name = name
        self.gecos = gecos
        self.shell = shell
        self.home = home
        self.groups = groups
        self.sudo = sudo
        self.password = password
        self.sshKey = sshKey
    }
}

public struct WinUser: Decodable, Hashable, Sendable, Identifiable {
    public var name: String
    public var fullName: String?
    public var description: String?
    public var enabled: Bool?
    public var sid: String?
    public var builtin: Bool?
    public var lastLogon: Int64?
    public var groups: [String]?

    public var id: String { name }
    public var isAdmin: Bool { (groups ?? []).contains { $0 == "Administrators" || $0 == "Администраторы" } }
    /// The built-in accounts that stand turned off: the administrator (500), the guest (501), DefaultAccount (503), WDAG (504).
    public var isSystem: Bool {
        guard enabled == false, let sid else { return false }
        return sid.range(of: #"^S-1-5-21-.*-50[0134]$"#, options: .regularExpression) != nil
    }
}

public struct WinSession: Decodable, Hashable, Sendable, Identifiable {
    public var id: Int
    public var user: String?
    public var state: String?
    public var type: String?
    public var client: String?
    public var screen: Bool?
}

public struct WinUsersState: Decodable, Hashable, Sendable {
    public var users: [WinUser]?
    public var groups: [String]?
    public var sessions: [WinSession]?
}

// MARK: security

public struct SecSession: Decodable, Hashable, Sendable, Identifiable {
    public var id: String
    public var user: String
    public var ip: String?
    public var since: Int64?
}

public struct SecSSH: Decodable, Hashable, Sendable {
    public var installed: Bool?
    public var ports: [String]?
    public var permitRootLogin: String?
    public var passwordAuth: String?
    public var pubkeyAuth: String?
    public var permitEmptyPasswords: String?
}

public struct SecBan: Decodable, Hashable, Sendable, Identifiable {
    public var ip: String
    public var jail: String?
    public var unbanAt: Int64?
    public var attempts: Int?

    public var id: String { ip }
}

public struct F2bSettings: Codable, Hashable, Sendable {
    public var maxretry: Int
    public var findtime: Int
    public var bantime: Int
    public var increment: Bool?
    public var recidive: Bool?
    public var ignore: [String]?
}

public struct SecFail2ban: Decodable, Hashable, Sendable {
    public struct Jail: Decodable, Hashable, Sendable { public var name: String; public var totalBanned: Int? }
    public var installed: Bool?
    public var active: Bool?
    public var jails: [Jail]?
    public var bans: [SecBan]?
    public var settings: F2bSettings?

    public var totalBanned: Int { (jails ?? []).reduce(0) { $0 + ($1.totalBanned ?? 0) } }
}

public struct SecLogin: Decodable, Hashable, Sendable {
    public var time: Int64
    public var user: String
    public var ip: String?
    public var method: String?
    public var priorFailures: Int?
}

public struct SecFailures: Decodable, Hashable, Sendable {
    public struct IP: Decodable, Hashable, Sendable { public var ip: String; public var count: Int; public var users: Int? }
    public var total: Int?
    public var addresses: Int?
    public var byDay: [Int]?
    public var topIps: [IP]?
}

public struct SecAuthorizedKey: Decodable, Hashable, Sendable, Identifiable {
    public var user: String
    public var file: String
    public var type: String?
    public var bits: Int?
    public var fingerprint: String
    public var comment: String?
    public var weak: Bool?
    public var mtime: Int64?

    public var id: String { user + "|" + file + "|" + fingerprint }
    /// "RSA 2048", "ED25519".
    public var typeName: String {
        let t = type ?? ""
        if t == "ssh-ed25519" { return "ED25519" }
        if t == "ssh-rsa" { return bits.map { "RSA \($0)" } ?? "RSA" }
        if t.hasPrefix("ecdsa-sha2-") { return "ECDSA " + t.dropFirst("ecdsa-sha2-".count) }
        return t
    }
}

public struct SecState: Decodable, Hashable, Sendable {
    public var periodDays: Int?
    public var selfIp: String?
    public var ssh: SecSSH?
    public var fail2ban: SecFail2ban?
    public var autoUpdates: Bool?
    public var logins: [SecLogin]?
    public var failures: SecFailures?
    public var keys: [SecAuthorizedKey]?
    public var sessions: [SecSession]?
}

/// One line of the checks of the security: what is looked at, what it says and how worrying it is (as sec-util.ts of the desktop).
public struct SecCheck: Hashable, Sendable {
    public enum Tone: Sendable { case ok, warn, crit, muted }
    public var label: String
    public var value: String
    public var tone: Tone
}

public enum SecChecks {
    /// The keys of the texts, not the texts: the application words them. `securityUpdates` is -1 when it is not known.
    public static func list(_ s: SecState, securityUpdates: Int = -1, rebootRequired: Bool = false) -> [SecCheck] {
        var out: [SecCheck] = []
        if let ssh = s.ssh, ssh.installed == true {
            switch ssh.permitRootLogin {
            case "yes": out.append(.init(label: "sec.chk.root", value: "sec.root.yes", tone: .crit))
            case "no": out.append(.init(label: "sec.chk.root", value: "sec.root.no", tone: .ok))
            case "prohibit-password", "without-password", "forced-commands-only": out.append(.init(label: "sec.chk.root", value: "sec.root.key", tone: .ok))
            default: break
            }
            if ssh.passwordAuth == "yes" { out.append(.init(label: "sec.chk.password", value: "sec.password.yes", tone: .warn)) }
            if ssh.passwordAuth == "no" { out.append(.init(label: "sec.chk.password", value: "sec.password.no", tone: .ok)) }
            out.append(ssh.pubkeyAuth == "no" ? .init(label: "sec.chk.pubkey", value: "sec.pubkey.no", tone: .warn) : .init(label: "sec.chk.pubkey", value: "sec.pubkey.yes", tone: .ok))
            if ssh.permitEmptyPasswords == "yes" { out.append(.init(label: "sec.chk.empty", value: "sec.empty.yes", tone: .crit)) }
        }
        if s.fail2ban?.installed != true { out.append(.init(label: "sec.chk.f2b", value: "sec.f2b.none", tone: .warn)) }
        else if s.fail2ban?.active != true { out.append(.init(label: "sec.chk.f2b", value: "sec.f2b.stopped", tone: .warn)) }
        out.append(s.autoUpdates == true ? .init(label: "sec.chk.auto", value: "sec.auto.on", tone: .ok) : .init(label: "sec.chk.auto", value: "sec.auto.off", tone: .warn))
        if securityUpdates > 0 { out.append(.init(label: "sec.chk.secupd", value: "sec.secupd.some", tone: .warn)) }
        if rebootRequired { out.append(.init(label: "sec.chk.reboot", value: "sec.reboot.yes", tone: .warn)) }
        return out
    }
}

// MARK: a change with a rollback (network, firewall)

public struct PendingChange: Decodable, Hashable, Sendable {
    public var id: String
    /// Unix seconds: when the agent rolls the change back unless it is confirmed.
    public var deadline: Double
}

/// The risks the server sees in applying a draft of the network or of the firewall (a 409 with the list): the person confirms them or not.
public struct ApplyWarnings: Error, Equatable, Sendable {
    public let messages: [String]
    public init(messages: [String]) { self.messages = messages }

    public static func read(_ data: Data) -> ApplyWarnings? {
        struct Answer: Decodable { struct Warning: Decodable { let message: String }; let warnings: [Warning]? }
        guard let list = (try? JSONDecoder().decode(Answer.self, from: data))?.warnings, !list.isEmpty else { return nil }
        return ApplyWarnings(messages: list.map(\.message))
    }
}

// MARK: firewall

public struct FwSet: Codable, Hashable, Sendable, Identifiable {
    public var name: String
    public var family: String
    public var elements: [String]
    public var id: String { name }

    public init(name: String, family: String = "ipv4", elements: [String] = []) {
        self.name = name
        self.family = family
        self.elements = elements
    }
}

public struct FwRule: Codable, Hashable, Sendable {
    public var text: String
    public var packets: Int64?
    public var bytes: Int64?

    public init(text: String) { self.text = text }
}

public struct FwChain: Codable, Hashable, Sendable, Identifiable {
    public var name: String
    public var policy: String
    public var rules: [FwRule]?
    public var id: String { name }

    public init(name: String, policy: String, rules: [FwRule]) {
        self.name = name
        self.policy = policy
        self.rules = rules
    }
}

/// What is edited and not applied yet: kept by the server, the same for every client.
public struct FwDraft: Codable, Hashable, Sendable {
    public var sets: [FwSet]?
    public var chains: [FwChain]

    public init(sets: [FwSet]?, chains: [FwChain]) {
        self.sets = sets
        self.chains = chains
    }
}

public struct FirewallInfo: Decodable, Hashable, Sendable {
    public static let chainNames = ["input", "forward", "output"]

    public var available: Bool?
    public var ufwActive: Bool?
    public var chains: [FwChain]?
    public var sets: [FwSet]?
    public var ruleset: String?
    public var otherTables: [String]?
    public var pending: PendingChange?
    public var draft: FwDraft?

    /// The draft that is shown: the one of the server, else the live rules (without the rule of the system in each chain).
    public var shown: FwDraft {
        let source = draft?.chains ?? chains ?? []
        let list = Self.chainNames.map { name -> FwChain in
            let c = source.first { $0.name == name }
            return FwChain(name: name, policy: c?.policy ?? "accept", rules: (c?.rules ?? []).filter { !FwRules.isSystem($0.text) })
        }
        return FwDraft(sets: draft?.sets ?? sets ?? [], chains: list)
    }

    /// The live counters of a rule of a chain.
    public func live(_ chain: String, _ text: String) -> FwRule? { chains?.first { $0.name == chain }?.rules?.first { $0.text == text } }

    /// What the draft changes: the added and removed rules, the policies, the order, the lists.
    public var changes: [String] {
        guard draft != nil else { return [] }
        let after = shown
        var out: [String] = []
        for c in after.chains {
            let before = chains?.first { $0.name == c.name }
            if let before, before.policy != c.policy { out.append("\(c.name): \(before.policy) → \(c.policy)") }
            let was = (before?.rules ?? []).map(\.text).filter { !FwRules.isSystem($0) }
            let next = (c.rules ?? []).map(\.text)
            let added = next.filter { !was.contains($0) }
            let removed = was.filter { !next.contains($0) }
            out += added.map { "\(c.name): + \($0)" } + removed.map { "\(c.name): − \($0)" }
            if added.isEmpty && removed.isEmpty && was != next { out.append("\(c.name): ⇅") }
        }
        let oldSets = sets ?? []
        for s in after.sets ?? [] where oldSets.first(where: { $0.name == s.name })?.elements != s.elements { out.append("@\(s.name)") }
        for s in oldSets where !(after.sets ?? []).contains(where: { $0.name == s.name }) { out.append("− @\(s.name)") }
        return out
    }
}

public struct FwListener: Decodable, Hashable, Sendable, Identifiable {
    public var proto: String
    public var port: Int
    public var addrs: [String]?
    public var process: String?
    public var conns: Int?
    /// "allowed", "restricted", "blocked", "open" (no rule), "policy", "local" or "docker".
    public var firewall: String?
    public var risky: Bool?

    public var id: String { "\(proto)/\(port)/\(process ?? "")/\((addrs ?? []).joined())" }
}

public struct FwPortsState: Decodable, Hashable, Sendable {
    public var available: Bool?
    public var listeners: [FwListener]?
}

public struct FwLogEvent: Decodable, Hashable, Sendable {
    public var time: Double
    public var chain: String?
    public var action: String?
    public var src: String?
    public var dport: Int?
    public var proto: String?
}

public struct FwLogState: Decodable, Hashable, Sendable {
    public var events: [FwLogEvent]?
}

public struct FwCheck: Decodable, Hashable, Sendable {
    public var ok: Bool?
    public var error: String?
}

// MARK: network

public struct NetInterface: Decodable, Hashable, Sendable, Identifiable {
    public var name: String
    /// "UP" or "DOWN".
    public var state: String?
    /// "physical", "virtual" or "loopback".
    public var kind: String?
    public var mac: String?
    public var mtu: Int?
    public var mode: String?
    public var addresses: [String]?
    public var gateway: String?
    public var speedMbps: Int?
    public var rxBytes: Int64?
    public var txBytes: Int64?
    public var primary: Bool?
    public var editable: Bool?

    public var id: String { name }
    public var up: Bool { state == "UP" }
}

public struct NetRoute: Decodable, Hashable, Sendable {
    public var dst: String
    public var gateway: String?
    public var dev: String?
}

public struct NetChange: Codable, Hashable, Sendable {
    public var iface: String
    /// "static" or "dhcp".
    public var mode: String
    public var address: String
    public var gateway: String
    public var mtu: Int
    public var up: Bool

    public init(iface: String, mode: String, address: String, gateway: String, mtu: Int, up: Bool) {
        self.iface = iface
        self.mode = mode
        self.address = address
        self.gateway = gateway
        self.mtu = mtu
        self.up = up
    }

    /// The live settings of an interface in the shape of a change.
    public init(_ i: NetInterface) {
        self.init(iface: i.name, mode: i.mode == "dhcp" ? "dhcp" : "static", address: i.addresses?.first ?? "", gateway: i.gateway ?? "", mtu: i.mtu ?? 1500, up: i.up)
    }

    /// As the server takes it: under DHCP the address and the gateway mean nothing and are sent empty.
    public var cleaned: NetChange {
        var c = self
        c.address = mode == "dhcp" ? "" : address.trimmingCharacters(in: .whitespaces)
        c.gateway = mode == "dhcp" ? "" : gateway.trimmingCharacters(in: .whitespaces)
        return c
    }
}

public struct NetDraft: Codable, Hashable, Sendable {
    public var changes: [NetChange]
    public init(changes: [NetChange]) { self.changes = changes }
}

public struct NetworkInfo: Decodable, Hashable, Sendable {
    public struct DNS: Decodable, Hashable, Sendable { public var nameservers: [String]?; public var search: [String]? }
    public struct File: Decodable, Hashable, Sendable { public var name: String; public var text: String? }

    public var backend: String?
    public var editable: Bool?
    public var interfaces: [NetInterface]?
    public var dns: DNS?
    public var dnsEditable: Bool?
    public var routes: [NetRoute]?
    public var configPreview: String?
    public var configEditable: Bool?
    public var netplanFiles: [File]?
    public var pending: PendingChange?
    public var draft: NetDraft?

    /// The interface the passport of the page is about: the one the agent talks through, else a physical one that is up.
    public var main: NetInterface? {
        let all = interfaces ?? []
        return all.first { $0.primary == true } ?? all.first { $0.kind == "physical" && $0.up } ?? all.first
    }
}

public struct NetFieldError: Decodable, Hashable, Sendable { public var iface: String?; public var field: String?; public var message: String }
public struct NetCheck: Decodable, Hashable, Sendable { public var errors: [NetFieldError]? }

public struct WinAdapter: Decodable, Hashable, Sendable, Identifiable {
    public var index: Int
    public var name: String
    public var description: String?
    public var mac: String?
    public var up: Bool?
    public var virtual: Bool?
    public var mtu: Int?
    public var speedMbps: Int?
    public var dhcp: Bool?
    public var ipv4: [String]?
    public var gateway: String?
    public var dns: [String]?

    public var id: Int { index }
    public var hasGateway: Bool { !(gateway ?? "").isEmpty && gateway != "0.0.0.0" }
}

public struct WinNetState: Decodable, Hashable, Sendable {
    public var adapters: [WinAdapter]?
    public var pending: PendingChange?

    /// The adapter the computer talks through: up and with a gateway (a physical one first), else any that is up.
    public var main: WinAdapter? {
        let all = adapters ?? []
        return all.first { $0.up == true && $0.virtual != true && $0.hasGateway } ?? all.first { $0.up == true && $0.hasGateway } ?? all.first { $0.up == true } ?? all.first
    }
}

// MARK: Windows management

public struct DesktopState: Decodable, Hashable, Sendable {
    public var enabled: Bool?
    public var listening: Bool?
    public var port: Int?
    public var service: String?
    public var supported: Bool?
    public var edition: String?
}

public struct AssistSessions: Decodable, Hashable, Sendable {
    public struct Sas: Decodable, Hashable, Sendable { public var policy: Int?; public var enabled: Bool? }
    public var sessions: [WinSession]?
    public var sas: Sas?
}

// MARK: Docker

public struct DockerCheckResult: Decodable, Hashable, Sendable {
    public var new: Int?
}
