import Foundation

/// A computer that runs a Quick Support program now: it is listed on top of the Assistant mode of the console and is gone when the program closes.
public struct QSComputer: Decodable, Hashable, Sendable, Identifiable {
    public let id: String
    public var name: String
    /// DOMAIN\name of the person who started the program.
    public var user: String
    public var os: String
    public var address: String
    /// The program has the rights of an administrator.
    public var elevated: Bool
    public var tags: [TagItem]
    /// The login of the operator whose Assistant is open, or empty.
    public var busy: String
    /// The program is being replaced by a copy with the rights of an administrator.
    public var switching: Bool

    public init(id: String, name: String, user: String = "", os: String = "Windows", address: String = "", elevated: Bool = false, tags: [TagItem] = [], busy: String = "", switching: Bool = false) {
        self.id = id
        self.name = name
        self.user = user
        self.os = os
        self.address = address
        self.elevated = elevated
        self.tags = tags
        self.busy = busy
        self.switching = switching
    }

    enum CodingKeys: String, CodingKey { case id, name, user, os, address, elevated, tags, busy, switching }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(String.self, forKey: .id)
        name = try c.decodeIfPresent(String.self, forKey: .name) ?? id
        user = try c.decodeIfPresent(String.self, forKey: .user) ?? ""
        os = try c.decodeIfPresent(String.self, forKey: .os) ?? "Windows"
        address = try c.decodeIfPresent(String.self, forKey: .address) ?? ""
        elevated = try c.decodeIfPresent(Bool.self, forKey: .elevated) ?? false
        tags = try c.decodeIfPresent([TagItem].self, forKey: .tags) ?? []
        busy = try c.decodeIfPresent(String.self, forKey: .busy) ?? ""
        switching = try c.decodeIfPresent(Bool.self, forKey: .switching) ?? false
    }

    /// The computer as the screens of a connection take a server.
    public var card: ServerCard { ServerCard(id: id, name: name, address: address, os: os, online: true, tags: tags) }

    /// The name of the person without the computer or the domain.
    public var shortUser: String { user.split(separator: "\\").last.map(String.init) ?? "" }

    /// The search of the console: the name, the person, the address or a tag.
    public func matches(_ query: String) -> Bool {
        let q = query.trimmingCharacters(in: .whitespaces)
        return q.isEmpty || ([name, user, address] + tags.map(\.name)).contains { $0.localizedCaseInsensitiveContains(q) }
    }

    /// By the name of the computer.
    public static func sorted(_ list: [QSComputer]) -> [QSComputer] {
        list.sorted {
            let r = $0.name.localizedCaseInsensitiveCompare($1.name)
            return r == .orderedSame ? $0.id < $1.id : r == .orderedAscending
        }
    }
}

/// Why a computer of Quick Support ended the connection.
public enum QSEndReason: String, Sendable {
    case denied = "qs_denied"
    case disconnected = "qs_disconnected"
    case revoked = "qs_revoked"
    case busy
}
