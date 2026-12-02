import Foundation

/// What a connection that can be minimized is.
public enum ConnectionType: String, Sendable, CaseIterable {
    case terminal, rdp, assistant, web
}

/// Which connection this is. There is one connection of a type for a server: what is minimized comes back instead of a second one.
public struct ConnectionKey: Hashable, Sendable {
    public let type: ConnectionType
    /// The id of the server; for a web resource the id of the resource.
    public let target: String
    /// The account of a terminal, or the Windows session the Assistant looks at ("": the default one).
    public let variant: String

    public init(_ type: ConnectionType, target: String, variant: String = "") {
        self.type = type
        self.target = target
        self.variant = variant
    }
}

public protocol ShelvedConnection: AnyObject {
    var key: ConnectionKey { get }
}

/// The minimized connections, in the order they were put away (the newest is the last).
public struct ConnectionShelf<Item: ShelvedConnection> {
    public private(set) var items: [Item] = []

    public init() {}

    public var isEmpty: Bool { items.isEmpty }
    public var count: Int { items.count }

    public mutating func put(_ item: Item) {
        remove(item)
        items.append(item)
    }

    public mutating func remove(_ item: Item) {
        items.removeAll { $0 === item }
    }

    /// The connection that answers a request to open `key`. A request that names an account (or a session) takes only that one; a request
    /// that names none takes the default one, or else the newest of the server.
    public func match(_ key: ConnectionKey) -> Item? {
        if let exact = items.last(where: { $0.key == key }) { return exact }
        guard key.variant.isEmpty else { return nil }
        return items.last { $0.key.type == key.type && $0.key.target == key.target }
    }

    public mutating func removeAll() { items = [] }
}
