import Foundation

// The check of a newer release of the application: GitHub is asked, nothing is downloaded or installed. It is asked only when
// the person presses the button, and it is told nothing about them or their server.

/// "1.12.5" or "v1.13.0-beta.2", ordered as semantic versioning does (the rules of app/internal/update/version.go).
public struct AppVersion: Comparable, Sendable, CustomStringConvertible {
    public let numbers: [Int]
    /// The label of a beta ("beta.2"); empty for a stable release.
    public let pre: String

    public init?(_ text: String) {
        var s = Substring(text.trimmingCharacters(in: .whitespacesAndNewlines))
        if s.hasPrefix("v") { s = s.dropFirst() }
        s = s.prefix { $0 != "+" }
        let parts = s.split(separator: "-", maxSplits: 1, omittingEmptySubsequences: false)
        let numbers = (parts.first ?? "").split(separator: ".", omittingEmptySubsequences: false).map { Int($0) }
        guard numbers.count == 3, numbers.allSatisfy({ ($0 ?? -1) >= 0 }) else { return nil }
        self.numbers = numbers.compactMap { $0 }
        self.pre = parts.count > 1 ? String(parts[1]) : ""
    }

    public var isBeta: Bool { !pre.isEmpty }
    public var description: String { numbers.map(String.init).joined(separator: ".") + (isBeta ? "-" + pre : "") }

    public static func < (a: AppVersion, b: AppVersion) -> Bool {
        if a.numbers != b.numbers { return a.numbers.lexicographicallyPrecedes(b.numbers) }
        if a.pre == b.pre { return false }
        if a.pre.isEmpty { return false }
        if b.pre.isEmpty { return true }
        let x = a.pre.split(separator: ".", omittingEmptySubsequences: false)
        let y = b.pre.split(separator: ".", omittingEmptySubsequences: false)
        for (p, q) in zip(x, y) where p != q {
            // a number by its value (beta.9 is below beta.11), a number below a word
            switch (UInt(p), UInt(q)) {
            case let (m?, n?): if m != n { return m < n }
            case (_?, nil): return true
            case (nil, _?): return false
            case (nil, nil): return p < q
            }
        }
        return x.count < y.count
    }
}

/// A release the person can be told about.
public struct AppRelease: Equatable, Sendable, Identifiable {
    public let version: String
    /// The description of the release, in Markdown.
    public let notes: String
    public var id: String { version }

    public init(version: String, notes: String) {
        self.version = version
        self.notes = notes
    }
}

public enum AppUpdate {
    /// The file of the iPhone application among the files of a release: a release without it is not offered.
    public static let asset = "linager-ios_arm64.ipa"
    static let api = "https://api.github.com/repos/bolgov0zero/linager/releases"

    struct Release: Decodable {
        struct Asset: Decodable { let name: String }
        let tag_name: String
        let draft: Bool?
        let prerelease: Bool?
        let body: String?
        let assets: [Asset]?
    }

    /// The newest release above `current` that has the application, or nil. A stable build sees stable releases only, a beta
    /// build sees the betas too.
    static func pick(_ releases: [Release], current: AppVersion) -> AppRelease? {
        var best: (version: AppVersion, release: Release)?
        for r in releases {
            guard r.draft != true, let v = AppVersion(r.tag_name), v > current else { continue }
            if !current.isBeta && (v.isBeta || r.prerelease == true) { continue }
            guard r.assets?.contains(where: { $0.name == asset }) == true else { continue }
            if let b = best, !(v > b.version) { continue }
            best = (v, r)
        }
        guard let best else { return nil }
        let notes = (best.release.body ?? "").replacingOccurrences(of: "\r\n", with: "\n").trimmingCharacters(in: .whitespacesAndNewlines)
        return AppRelease(version: best.version.description, notes: notes)
    }

    public typealias Fetch = @Sendable (URL) async throws -> (Data, Int)

    /// Asks GitHub. nil: there is nothing newer. It throws when GitHub cannot be asked or its answer cannot be read.
    public static func check(current: String, fetch: Fetch = AppUpdate.fetch) async throws -> AppRelease? {
        guard let current = AppVersion(current) else { throw LinagerError.unreachable("unknown version of the application") }
        var releases: [Release] = []
        // "latest" is the newest stable release; GitHub has kept a published release out of its list for hours while this
        // address already answered with it. 404: there is no stable release at all.
        let latest = try await fetch(URL(string: api + "/latest")!)
        if latest.1 != 404 {
            releases.append(try decode(Release.self, latest))
        }
        if current.isBeta {
            releases += try decode([Release].self, try await fetch(URL(string: api + "?per_page=30")!))
        }
        return pick(releases, current: current)
    }

    private static func decode<T: Decodable>(_ type: T.Type, _ answer: (Data, Int)) throws -> T {
        guard answer.1 == 200 else { throw LinagerError.unreachable("GitHub: HTTP \(answer.1)") }
        return try JSONDecoder().decode(type, from: answer.0)
    }

    public static let fetch: Fetch = { url in
        var request = URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 15)
        request.setValue("application/vnd.github+json", forHTTPHeaderField: "Accept")
        request.setValue("Linager", forHTTPHeaderField: "User-Agent")
        // a session of its own: no cookies and nothing kept
        let session = URLSession(configuration: .ephemeral)
        defer { session.finishTasksAndInvalidate() }
        let (data, response) = try await session.data(for: request)
        return (data, (response as? HTTPURLResponse)?.statusCode ?? 0)
    }
}
