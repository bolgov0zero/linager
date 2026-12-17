import Foundation

/// The folders of the person at the computer that a file can be sent into from the Assistant. The computer finds the paths itself.
public enum AssistDropFolder: String, CaseIterable, Sendable, Identifiable {
    case desk, docs, down
    public var id: String { rawValue }
}

/// Whose folders a file would go into (`ok` false with the reason "nobody": nobody is signed in to the session).
public struct AssistDropDirs: Decodable, Equatable, Sendable {
    public struct Dir: Decodable, Equatable, Sendable {
        public let id: String
        public let path: String

        public init(id: String, path: String) {
            self.id = id
            self.path = path
        }
    }

    public let ok: Bool
    public let reason: String?
    public let user: String?
    public let dirs: [Dir]?

    public init(ok: Bool, reason: String? = nil, user: String? = nil, dirs: [Dir]? = nil) {
        self.ok = ok
        self.reason = reason
        self.user = user
        self.dirs = dirs
    }

    /// Nobody is signed in: there are no folders.
    public var nobody: Bool { !ok }

    public func path(of folder: AssistDropFolder) -> String? { dirs?.first { $0.id == folder.rawValue }?.path }
}

/// What the computer said about the file it took.
public struct AssistDropAnswer: Decodable, Equatable, Sendable {
    public let ok: Bool
    /// The name it was saved under and where it is now.
    public let name: String
    public let path: String
    /// The name was taken, so the file got a number.
    public let renamed: Bool
    public let size: Int64
    public let user: String

    public init(ok: Bool = true, name: String, path: String, renamed: Bool = false, size: Int64 = 0, user: String = "") {
        self.ok = ok
        self.name = name
        self.path = path
        self.renamed = renamed
        self.size = size
        self.user = user
    }
}

public enum AssistDrop {
    /// The mark of one drop: all its files carry it. The server takes letters, digits, "_" and "-", 6 to 64 of them.
    public static func newBatch() -> String {
        UUID().uuidString.replacingOccurrences(of: "-", with: "").lowercased()
    }

    /// The name of a file as it goes in the path of the request: no folders in it.
    public static func cleanName(_ name: String) -> String {
        let n = name.replacingOccurrences(of: "/", with: "_").replacingOccurrences(of: "\\", with: "_").trimmingCharacters(in: .whitespaces)
        return n.isEmpty ? "file" : n
    }
}
