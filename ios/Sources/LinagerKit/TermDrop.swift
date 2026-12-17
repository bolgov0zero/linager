import Foundation

/// The folder a file sent to a terminal goes into: the working folder of what runs in the terminal now (`ok` false with a reason when the
/// terminal is closed, or its folder is gone). The computer finds it itself and writes as the account the shell runs as.
public struct TermDropDir: Decodable, Equatable, Sendable {
    public let ok: Bool
    public let reason: String?
    public let path: String?
    public let user: String?

    public init(ok: Bool, reason: String? = nil, path: String? = nil, user: String? = nil) {
        self.ok = ok
        self.reason = reason
        self.path = path
        self.user = user
    }

    /// The folder is there and a file can go into it.
    public var usable: Bool { ok && !(path ?? "").isEmpty }
}

public enum TermDrop {
    /// The mark a terminal is opened with. The server takes letters, digits, "_" and "-", 16 to 64 of them.
    public static func newMark() -> String {
        UUID().uuidString.replacingOccurrences(of: "-", with: "").lowercased()
    }
}
