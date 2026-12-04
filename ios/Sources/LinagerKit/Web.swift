import CryptoKit
import Foundation

// Web resources (a web interface that only a server can reach, opened through the intermediary of that server) and the favorites of the
// console. The shapes are the ones of app/frontend/src/lib/api.ts (WebResource, Favorite); the decoding is forgiving like the rest.

/// A record of the console that the person marked: a server and the way it is opened ("term", "rdp" or "asst").
public struct Favorite: Codable, Hashable, Sendable, Identifiable {
    public let serverId: String
    public let mode: String

    public var id: String { serverId + ":" + mode }

    public init(serverId: String, mode: String) {
        self.serverId = serverId
        self.mode = mode
    }

    enum CodingKeys: String, CodingKey {
        case serverId = "server_id"
        case mode
    }
}

/// A web resource as the server shows it to this account.
public struct WebResource: Codable, Hashable, Sendable, Identifiable {
    public let id: Int64
    public var name: String
    /// A name of the icon pack of the resource (Lucide names); the application draws the ones it has and a globe for the rest.
    public var icon: String
    public var address: String
    public var serverId: String
    public var serverName: String
    /// The folder it stands in (its own, or the one of its server).
    public var folderId: Int64?
    public var online: Bool
    /// The intermediary of the server is on: without it the resource cannot be opened.
    public var proxyOn: Bool
    public var favorite: Bool
    /// "ok", "warn", "crit", "unknown" or "off": the last check, or "off" when nothing can be checked.
    public var state: String
    public var text: String
    public var ms: Int?
    /// How the certificate of an https address is judged: "off" (any), "pin" (only the fingerprint `tlsPin`) or "verify" (valid for the name).
    public var tlsMode: String
    public var tlsPin: String

    public init(id: Int64, name: String, icon: String = "globe", address: String = "", serverId: String = "", serverName: String = "", folderId: Int64? = nil,
                online: Bool = true, proxyOn: Bool = true, favorite: Bool = false, state: String = "ok", text: String = "", ms: Int? = nil, tlsMode: String = "off", tlsPin: String = "") {
        self.id = id
        self.name = name
        self.icon = icon
        self.address = address
        self.serverId = serverId
        self.serverName = serverName
        self.folderId = folderId
        self.online = online
        self.proxyOn = proxyOn
        self.favorite = favorite
        self.state = state
        self.text = text
        self.ms = ms
        self.tlsMode = tlsMode
        self.tlsPin = tlsPin
    }

    /// The colour of the dot of the record; nil while there has been no check.
    public var level: Level? {
        switch state {
        case "ok": .ok
        case "warn": .warn
        case "crit": .crit
        case "off": .off
        default: nil
        }
    }

    enum CodingKeys: String, CodingKey {
        case id, name, icon, address, online, favorite, state, text, ms
        case tlsMode = "tls_mode"
        case tlsPin = "tls_pin"
        case serverId = "server_id"
        case serverName = "server_name"
        case folderId = "group_id"
        case proxyOn = "proxy_on"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        id = try c.decode(Int64.self, forKey: .id)
        name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        icon = try c.decodeIfPresent(String.self, forKey: .icon) ?? "globe"
        address = try c.decodeIfPresent(String.self, forKey: .address) ?? ""
        serverId = try c.decodeIfPresent(String.self, forKey: .serverId) ?? ""
        serverName = try c.decodeIfPresent(String.self, forKey: .serverName) ?? ""
        folderId = try c.decodeIfPresent(Int64.self, forKey: .folderId)
        online = try c.decodeIfPresent(Bool.self, forKey: .online) ?? false
        proxyOn = try c.decodeIfPresent(Bool.self, forKey: .proxyOn) ?? false
        favorite = try c.decodeIfPresent(Bool.self, forKey: .favorite) ?? false
        state = try c.decodeIfPresent(String.self, forKey: .state) ?? "unknown"
        text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        ms = try c.decodeIfPresent(Int.self, forKey: .ms)
        tlsMode = try c.decodeIfPresent(String.self, forKey: .tlsMode) ?? "off"
        tlsPin = try c.decodeIfPresent(String.self, forKey: .tlsPin) ?? ""
    }

    /// Whether the check found it answering.
    public var reachable: Bool { state == "ok" || state == "warn" }

    /// The address split into what the application needs: the scheme, the host and the port (the port of the scheme when none is written).
    public var target: WebTarget? { WebTarget(address: address) }
}

/// The fingerprint of a certificate as the server writes it: `SHA256:` and the base64 of the hash without the padding.
public enum CertPin {
    public static func pin(of der: Data) -> String {
        "SHA256:" + Data(SHA256.hash(data: der)).base64EncodedString().replacingOccurrences(of: "=", with: "")
    }
}

/// The address of a web resource.
public struct WebTarget: Hashable, Sendable {
    public let scheme: String
    public let host: String
    public let port: Int
    /// What follows the port: the path and the query, always starting with a slash.
    public let path: String

    public init?(address: String) {
        let raw = address.trimmingCharacters(in: .whitespaces)
        let full = raw.contains("://") ? raw : "http://" + raw
        guard let u = URLComponents(string: full), let scheme = u.scheme?.lowercased(), scheme == "http" || scheme == "https", let host = u.host, !host.isEmpty else { return nil }
        self.scheme = scheme
        self.host = host
        self.port = u.port ?? (scheme == "https" ? 443 : 80)
        var path = u.percentEncodedPath
        if path.isEmpty { path = "/" }
        if let q = u.percentEncodedQuery { path += "?" + q }
        self.path = path
    }

    public var isSecure: Bool { scheme == "https" }
}

/// One TCP connection to the address of a web resource, carried by the server and its agent as a WebSocket of binary messages: what is
/// written here reaches the resource and what the resource says comes out of `incoming`.
public final class ByteTunnel: @unchecked Sendable {
    public let incoming: AsyncStream<Data>

    private let task: URLSessionWebSocketTask
    private let continuation: AsyncStream<Data>.Continuation
    private let lock = NSLock()
    private var ended = false
    private var reader: Task<Void, Never>?
    private let owner: AnyObject

    init(task: URLSessionWebSocketTask, owner: AnyObject) {
        self.task = task
        self.owner = owner
        var c: AsyncStream<Data>.Continuation!
        incoming = AsyncStream(bufferingPolicy: .unbounded) { c = $0 }
        continuation = c
    }

    func start() {
        reader = Task { [weak self] in
            guard let self else { return }
            do {
                while !Task.isCancelled {
                    switch try await self.task.receive() {
                    case .data(let d): self.continuation.yield(d)
                    case .string: break
                    @unknown default: break
                    }
                }
            } catch {
                self.finish()
            }
        }
    }

    /// Sends bytes to the resource; false when the tunnel is gone.
    @discardableResult
    public func send(_ data: Data) async -> Bool {
        guard !data.isEmpty else { return true }
        do {
            try await task.send(.data(data))
            return true
        } catch {
            finish()
            return false
        }
    }

    public func close() {
        reader?.cancel()
        task.cancel(with: .normalClosure, reason: nil)
        finish()
    }

    private func finish() {
        let first: Bool = lock.withLock {
            defer { ended = true }
            return !ended
        }
        if first { continuation.finish() }
    }
}

/// The head of an HTTP request on its way to a web resource. The browser of the phone talks to a loopback address, so its `Host` is the wrong
/// one for the resource (a server with several sites, or one that checks it, answers another page): the head is rewritten with the address of
/// the resource. Every request but an upgrade (a WebSocket) is asked to close its connection, so that the next request gets its own head and
/// its own rewrite; an upgrade goes on as it is, and what follows is bytes.
public enum WebHead {
    /// The place after the empty line that ends a head, or nil while the head is not complete.
    public static func end(of buffer: Data) -> Int? {
        let sep: [UInt8] = [13, 10, 13, 10]
        guard buffer.count >= 4 else { return nil }
        let bytes = [UInt8](buffer)
        var i = 0
        while i + 4 <= bytes.count {
            if bytes[i] == sep[0], bytes[i + 1] == sep[1], bytes[i + 2] == sep[2], bytes[i + 3] == sep[3] { return i + 4 }
            i += 1
        }
        return nil
    }

    /// The head (everything up to and with the empty line) with `Host` set for `target`; `upgrade` tells that the request asks to switch the protocol.
    public static func rewrite(_ head: Data, for target: WebTarget) -> (data: Data, upgrade: Bool) {
        let text = String(decoding: head, as: UTF8.self)
        var lines = text.components(separatedBy: "\r\n")
        // the last two elements are the empty line that ends the head
        while lines.last == "" { lines.removeLast() }
        guard !lines.isEmpty else { return (head, false) }
        let request = lines.removeFirst()
        let upgrade = lines.contains { $0.lowercased().hasPrefix("upgrade:") }
        let defaultPort = target.isSecure ? 443 : 80
        let hostValue = target.port == defaultPort ? target.host : "\(target.host):\(target.port)"
        var out = [request]
        var sawHost = false
        for line in lines {
            let lower = line.lowercased()
            if lower.hasPrefix("host:") {
                if !sawHost { out.append("Host: " + hostValue) }
                sawHost = true
            } else if !upgrade && (lower.hasPrefix("connection:") || lower.hasPrefix("proxy-connection:") || lower.hasPrefix("keep-alive:")) {
                continue
            } else {
                out.append(line)
            }
        }
        if !sawHost { out.append("Host: " + hostValue) }
        if !upgrade { out.append("Connection: close") }
        return (Data((out.joined(separator: "\r\n") + "\r\n\r\n").utf8), upgrade)
    }
}
