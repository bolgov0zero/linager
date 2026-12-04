import Foundation

// The journal of the actions of the server (`GET api/audit`, administrators only).

/// A record of the journal.
public struct AuditItem: Decodable, Hashable, Sendable, Identifiable {
    public var id: Int64
    /// Unix seconds.
    public var ts: Int64
    public var actor: String
    public var action: String
    public var targetType: String
    public var targetName: String
    /// "ok", "failed" or a reason of a refusal.
    public var result: String
    public var clientIP: String
    public var remoteAddr: String
    /// What else was written, as an indented JSON text; empty: nothing.
    public var details: String

    enum CodingKeys: String, CodingKey {
        case id, ts, actor, action, result, details
        case targetType = "target_type"
        case targetName = "target_name"
        case clientIP = "client_ip"
        case remoteAddr = "remote_addr"
    }

    public init(id: Int64, ts: Int64 = 0, actor: String = "", action: String, targetType: String = "", targetName: String = "", result: String = "ok", clientIP: String = "", remoteAddr: String = "", details: String = "") {
        self.id = id
        self.ts = ts
        self.actor = actor
        self.action = action
        self.targetType = targetType
        self.targetName = targetName
        self.result = result
        self.clientIP = clientIP
        self.remoteAddr = remoteAddr
        self.details = details
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(Int64.self, forKey: .id)
        ts = try c.decodeIfPresent(Int64.self, forKey: .ts) ?? 0
        actor = try c.decodeIfPresent(String.self, forKey: .actor) ?? ""
        action = try c.decodeIfPresent(String.self, forKey: .action) ?? ""
        targetType = try c.decodeIfPresent(String.self, forKey: .targetType) ?? ""
        targetName = try c.decodeIfPresent(String.self, forKey: .targetName) ?? ""
        result = try c.decodeIfPresent(String.self, forKey: .result) ?? "ok"
        clientIP = try c.decodeIfPresent(String.self, forKey: .clientIP) ?? ""
        remoteAddr = try c.decodeIfPresent(String.self, forKey: .remoteAddr) ?? ""
        details = (try c.decodeIfPresent(AuditValue.self, forKey: .details))?.text ?? ""
    }
}

/// Any value of the details of a record.
enum AuditValue: Decodable {
    case null, bool(Bool), int(Int64), double(Double), string(String), array([AuditValue]), object([String: AuditValue])

    init(from decoder: Decoder) throws {
        let c = try decoder.singleValueContainer()
        if c.decodeNil() { self = .null }
        else if let v = try? c.decode(Bool.self) { self = .bool(v) }
        else if let v = try? c.decode(Int64.self) { self = .int(v) }
        else if let v = try? c.decode(Double.self) { self = .double(v) }
        else if let v = try? c.decode(String.self) { self = .string(v) }
        else if let v = try? c.decode([AuditValue].self) { self = .array(v) }
        else { self = .object(try c.decode([String: AuditValue].self)) }
    }

    private var plain: Any {
        switch self {
        case .null: NSNull()
        case .bool(let v): v
        case .int(let v): v
        case .double(let v): v
        case .string(let v): v
        case .array(let v): v.map(\.plain)
        case .object(let v): v.mapValues(\.plain)
        }
    }

    var text: String {
        if case .null = self { return "" }
        if case .object(let o) = self, o.isEmpty { return "" }
        let data = try? JSONSerialization.data(withJSONObject: plain, options: [.prettyPrinted, .sortedKeys, .fragmentsAllowed, .withoutEscapingSlashes])
        return data.map { String(decoding: $0, as: UTF8.self) } ?? ""
    }
}

public struct AuditPage: Decodable, Sendable {
    public var items: [AuditItem]
    /// Ask with this as `before` for the older records; 0: there are none.
    public var nextBefore: Int64

    enum CodingKeys: String, CodingKey {
        case items
        case nextBefore = "next_before"
    }

    public init(items: [AuditItem] = [], nextBefore: Int64 = 0) {
        self.items = items
        self.nextBefore = nextBefore
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        items = try c.decodeIfPresent([AuditItem].self, forKey: .items) ?? []
        nextBefore = try c.decodeIfPresent(Int64.self, forKey: .nextBefore) ?? 0
    }
}

/// What is asked of the journal. `action` is one or more prefixes with commas between them, `search` a text of the action or the object.
public struct AuditQuery: Equatable, Sendable {
    public var before: Int64
    public var action: String
    public var actor: String
    public var result: String
    public var search: String

    public init(before: Int64 = 0, action: String = "", actor: String = "", result: String = "", search: String = "") {
        self.before = before
        self.action = action
        self.actor = actor
        self.result = result
        self.search = search
    }

    /// The query of the request, the values percent-encoded.
    public var query: String {
        var parts = ["limit=50"]
        if before > 0 { parts.append("before=\(before)") }
        for (key, value) in [("action", action), ("actor", actor), ("result", result), ("q", search)] where !value.isEmpty {
            let allowed = CharacterSet(charactersIn: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~")
            parts.append("\(key)=\(value.addingPercentEncoding(withAllowedCharacters: allowed) ?? "")")
        }
        return parts.joined(separator: "&")
    }
}
