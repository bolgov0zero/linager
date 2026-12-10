import Foundation
import Testing
@testable import LinagerKit

// The strings of the application are looked up by keys put together at run time: what the compiler cannot check.
struct StringKeyTests {
    private let app = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
        .appending(path: "../../App").standardizedFileURL

    // `LocalizedStringKey("a.\(x)")` is a format with the key "a.%@", not the key "a.x": the screen then shows the key.
    @Test func noKeyIsAnInterpolatedLiteral() throws {
        let files = try #require(FileManager.default.enumerator(at: app, includingPropertiesForKeys: nil))
        var seen = 0
        for case let file as URL in files where file.pathExtension == "swift" {
            seen += 1
            let source = try String(contentsOf: file, encoding: .utf8)
            for line in source.split(separator: "\n") where line.contains(#/LocalizedStringKey\("[^"]*\\\(/#) && !line.contains(#/^\s*\/\//#) {
                Issue.record("\(file.lastPathComponent): \(line.trimmingCharacters(in: .whitespaces))")
            }
        }
        #expect(seen > 20, "the sources of the application were not found")
    }

    @Test func everyWarningHasItsTexts() throws {
        let data = try Data(contentsOf: app.appending(path: "Localizable.xcstrings"))
        let root = try #require(try JSONSerialization.jsonObject(with: data) as? [String: Any])
        let strings = try #require(root["strings"] as? [String: Any])
        let keys = WarnKind.Group.allCases.map { "warn.group.\($0.rawValue)" }
            + WarnKind.allCases.flatMap { ["warn.k.\($0.rawValue)", "warn.k.\($0.rawValue).hint"] }
        for key in keys { #expect(strings[key] != nil, "no string \(key)") }
    }
}
