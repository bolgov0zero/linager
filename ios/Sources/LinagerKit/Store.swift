import Foundation
import Security

/// What the phone keeps about a server it is connected to.
public struct Profile: Codable, Equatable, Sendable, Identifiable {
    public var endpoint: Endpoint
    /// The pinned certificate, "SHA256:<base64>".
    public var fingerprint: String
    public var login: String?
    /// The session cookie of the server; nil until the sign-in.
    public var token: String?
    public var csrf: String?
    /// The name the server gave itself (Settings, Connection of the server); nil until its first answer, and for a server that has none.
    public var name: String?

    public init(endpoint: Endpoint, fingerprint: String, login: String? = nil, token: String? = nil, csrf: String? = nil, name: String? = nil) {
        self.endpoint = endpoint
        self.fingerprint = fingerprint
        self.login = login
        self.token = token
        self.csrf = csrf
        self.name = name
    }

    public var credentials: Credentials { Credentials(token: token, csrf: csrf) }

    /// One server is one address: the same address is the same server.
    public var id: String { "\(endpoint.host):\(endpoint.port)" }

    /// What the lists call the server: the name it gave itself, else its host.
    public var title: String {
        let n = name?.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""
        return n.isEmpty ? endpoint.host : n
    }
}

/// Every server of the phone, in the order they were added, and which of them is open.
public struct ProfileBook: Codable, Equatable, Sendable {
    public var current: String?
    public var list: [Profile]

    public init(current: String? = nil, list: [Profile] = []) {
        self.current = current
        self.list = list
    }

    /// The open server.
    public var open: Profile? { list.first { $0.id == current } }

    /// Keeps a server (a new one goes to the end, a known one is replaced) and opens it.
    public mutating func save(_ profile: Profile) {
        if let i = list.firstIndex(where: { $0.id == profile.id }) { list[i] = profile } else { list.append(profile) }
        current = profile.id
    }

    /// Changes a known server; the open one stays the same.
    public mutating func update(_ profile: Profile) {
        if let i = list.firstIndex(where: { $0.id == profile.id }) { list[i] = profile }
    }

    public mutating func select(_ id: String) {
        if list.contains(where: { $0.id == id }) { current = id }
    }

    public mutating func remove(_ id: String) {
        list.removeAll { $0.id == id }
        if current == id { current = nil }
    }
}

public protocol ProfileStore: Sendable {
    /// The server that is open.
    func load() -> Profile?
    /// Keeps a server (a new one, or a known one by its address) and opens it.
    func save(_ profile: Profile)
    /// Forgets the server that is open.
    func clear()
    /// Every server of the phone, in the order they were added.
    func all() -> [Profile]
    /// Changes a known server without opening it.
    func update(_ profile: Profile)
    /// Opens a known server.
    func select(_ id: String)
    /// Forgets a server.
    func remove(_ id: String)
}

/// The servers in the Keychain: they hold the pins and the sessions, so they never leave the phone (not in backups, not to other devices).
/// The first versions kept one server in the item "profile": it is read once and moved into the book.
public struct KeychainProfileStore: ProfileStore {
    private let service: String
    private static let account = "profiles"
    private static let legacyAccount = "profile"
    /// A change reads the book and writes it back: two at once must not lose each other.
    private static let lock = NSLock()

    public init(service: String = "app.linager.ios") { self.service = service }

    private func query(_ account: String) -> [String: Any] {
        [kSecClass as String: kSecClassGenericPassword, kSecAttrService as String: service, kSecAttrAccount as String: account]
    }

    private func read(_ account: String) -> Data? {
        var q = query(account)
        q[kSecReturnData as String] = true
        q[kSecMatchLimit as String] = kSecMatchLimitOne
        var out: CFTypeRef?
        guard SecItemCopyMatching(q as CFDictionary, &out) == errSecSuccess else { return nil }
        return out as? Data
    }

    private func write(_ account: String, _ data: Data) {
        let update = [kSecValueData as String: data]
        if SecItemUpdate(query(account) as CFDictionary, update as CFDictionary) == errSecItemNotFound {
            var add = query(account)
            add[kSecValueData as String] = data
            add[kSecAttrAccessible as String] = kSecAttrAccessibleWhenUnlockedThisDeviceOnly
            SecItemAdd(add as CFDictionary, nil)
        }
    }

    private func book() -> ProfileBook {
        if let data = read(Self.account), let b = try? JSONDecoder().decode(ProfileBook.self, from: data) { return b }
        if let data = read(Self.legacyAccount), let p = try? JSONDecoder().decode(Profile.self, from: data) {
            let b = ProfileBook(current: p.id, list: [p])
            store(b)
            SecItemDelete(query(Self.legacyAccount) as CFDictionary)
            return b
        }
        return ProfileBook()
    }

    private func store(_ b: ProfileBook) {
        guard let data = try? JSONEncoder().encode(b) else { return }
        write(Self.account, data)
    }

    private func change(_ edit: (inout ProfileBook) -> Void) {
        Self.lock.withLock {
            var b = book()
            edit(&b)
            store(b)
        }
    }

    public func load() -> Profile? { Self.lock.withLock { book().open } }
    public func all() -> [Profile] { Self.lock.withLock { book().list } }
    public func save(_ profile: Profile) { change { $0.save(profile) } }
    public func update(_ profile: Profile) { change { $0.update(profile) } }
    public func select(_ id: String) { change { $0.select(id) } }
    public func remove(_ id: String) { change { $0.remove(id) } }
    public func clear() { change { if let id = $0.current { $0.remove(id) } } }
}

/// For the tests.
public final class MemoryProfileStore: ProfileStore, @unchecked Sendable {
    private let lock = NSLock()
    private var book = ProfileBook()

    public init(_ profile: Profile? = nil) {
        if let profile { book.save(profile) }
    }

    public init(book: ProfileBook) { self.book = book }

    public func load() -> Profile? { lock.withLock { book.open } }
    public func all() -> [Profile] { lock.withLock { book.list } }
    public func save(_ p: Profile) { lock.withLock { book.save(p) } }
    public func update(_ p: Profile) { lock.withLock { book.update(p) } }
    public func select(_ id: String) { lock.withLock { book.select(id) } }
    public func remove(_ id: String) { lock.withLock { book.remove(id) } }
    public func clear() { lock.withLock { if let id = book.current { book.remove(id) } } }
}
