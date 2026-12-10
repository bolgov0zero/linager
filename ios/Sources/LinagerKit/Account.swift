import Foundation

// The own account of the person (Settings, Profile) and the warnings of the server (Settings, Warnings): the same requests
// the desktop application makes.

/// What the server says of the person who is signed in (`api/me`).
public struct Account: Decodable, Hashable, Sendable {
    public var id: Int64 = 0
    public var login = ""
    public var name = ""
    public var role = ""
    /// The computers this person connects to show a notice.
    public var notify = false
    public var totpEnabled = false
    public var recoveryLeft = 0

    enum CodingKeys: String, CodingKey {
        case id, login, name, role, notify
        case totpEnabled = "totp_enabled"
        case recoveryLeft = "recovery_left"
    }

    public init() {}

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decodeIfPresent(Int64.self, forKey: .id) ?? 0
        login = try c.decodeIfPresent(String.self, forKey: .login) ?? ""
        name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        role = try c.decodeIfPresent(String.self, forKey: .role) ?? ""
        notify = try c.decodeIfPresent(Bool.self, forKey: .notify) ?? false
        totpEnabled = try c.decodeIfPresent(Bool.self, forKey: .totpEnabled) ?? false
        recoveryLeft = try c.decodeIfPresent(Int.self, forKey: .recoveryLeft) ?? 0
    }
}

/// The secret of a second step that waits for the first code.
public struct TotpSetup: Decodable, Hashable, Sendable {
    public let secret: String
    public let uri: String
}

/// One kind of trouble of a device. The server decides which count; the limits below mirror server/warnings.go and are
/// used only for the number the page shows before the choice is saved.
public enum WarnKind: String, CaseIterable, Sendable {
    case cpu, mem, disk, svc, reboot, upd, img, agent, off

    public enum Group: String, CaseIterable, Sendable { case res, sys, more }

    public var group: Group {
        switch self {
        case .cpu, .mem, .disk: .res
        case .svc, .reboot, .upd: .sys
        case .img, .agent, .off: .more
        }
    }

    /// Every kind of trouble a device has, whether it counts or not. A device that is not connected has no trouble but that.
    public static func trouble(of c: ServerCard, agent: AgentFlag?) -> Set<WarnKind> {
        if !c.online { return [.off] }
        var out: Set<WarnKind> = []
        if let s = c.sample {
            if s.cpu > 75 { out.insert(.cpu) }
            if s.memPct > 85 { out.insert(.mem) }
            if s.diskPct > 80 { out.insert(.disk) }
            if s.failedServices > 0 { out.insert(.svc) }
            if s.rebootRequired { out.insert(.reboot) }
            if s.updates >= 10 { out.insert(.upd) }
            if s.imageUpdates >= 5 { out.insert(.img) }
        }
        if agent != nil { out.insert(.agent) }
        return out
    }
}

extension AppModel {
    private func accountCall(_ method: String, _ path: String, _ body: [String: Any]? = nil) async throws -> Data {
        let data = try body.map { try JSONSerialization.data(withJSONObject: $0) }
        return try await page { try await $0.manage(method, path, body: data) }
    }

    public func account() async throws -> Account {
        try JSONDecoder().decode(Account.self, from: try await accountCall("GET", "api/me"))
    }

    public func changePassword(current: String, new: String) async throws {
        _ = try await accountCall("POST", "api/me/password", ["current": current, "password": new])
    }

    public func totpSetup() async throws -> TotpSetup {
        try JSONDecoder().decode(TotpSetup.self, from: try await accountCall("POST", "api/me/totp/setup", [:]))
    }

    private struct Codes: Decodable {
        let codes: [String]
        enum CodingKeys: String, CodingKey { case codes = "recovery_codes" }
    }

    /// Turns the second step on; the answer is the recovery codes, shown once.
    public func totpEnable(code: String) async throws -> [String] {
        try JSONDecoder().decode(Codes.self, from: try await accountCall("POST", "api/me/totp/enable", ["code": code])).codes
    }

    public func totpDisable(password: String) async throws {
        _ = try await accountCall("POST", "api/me/totp/disable", ["password": password])
    }

    public func newRecoveryCodes(password: String) async throws -> [String] {
        try JSONDecoder().decode(Codes.self, from: try await accountCall("POST", "api/me/recovery-codes", ["password": password])).codes
    }

    private struct Warnings: Decodable { let kinds: [String] }

    /// The kinds of trouble that make a device a "problem" one: one setting of the server for every client.
    public func warnings() async throws -> Set<WarnKind> {
        Set(try JSONDecoder().decode(Warnings.self, from: try await accountCall("GET", "api/warnings")).kinds.compactMap(WarnKind.init))
    }

    public func setWarnings(_ chosen: Set<WarnKind>) async throws -> Set<WarnKind> {
        let kinds = WarnKind.allCases.filter(chosen.contains).map(\.rawValue)
        return Set(try JSONDecoder().decode(Warnings.self, from: try await accountCall("PUT", "api/warnings", ["kinds": kinds])).kinds.compactMap(WarnKind.init))
    }
}
