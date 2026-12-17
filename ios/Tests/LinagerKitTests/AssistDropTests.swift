import Foundation
import Testing
@testable import LinagerKit

@Suite("A file sent from the Assistant")
struct AssistDropTests {
    @Test("the answer with the folders is read")
    func dirs() throws {
        let json = #"{"ok":true,"user":"ACME\\ivan","dirs":[{"id":"desk","path":"C:\\Users\\ivan\\Desktop"},{"id":"down","path":"C:\\Users\\ivan\\Downloads"}]}"#
        let d = try JSONDecoder().decode(AssistDropDirs.self, from: Data(json.utf8))
        #expect(d.ok && !d.nobody)
        #expect(d.user == "ACME\\ivan")
        #expect(d.path(of: .desk) == "C:\\Users\\ivan\\Desktop")
        #expect(d.path(of: .docs) == nil) // this person has no such folder here
    }

    @Test("nobody signed in has no folders")
    func nobody() throws {
        let d = try JSONDecoder().decode(AssistDropDirs.self, from: Data(#"{"ok":false,"reason":"nobody"}"#.utf8))
        #expect(d.nobody)
        #expect(d.reason == "nobody")
        #expect(d.path(of: .docs) == nil)
    }

    @Test("what the computer says about the file is read")
    func answer() throws {
        let json = #"{"ok":true,"name":"a (1).pdf","path":"C:\\d\\a (1).pdf","renamed":true,"size":2400000,"user":"ACME\\ivan"}"#
        let a = try JSONDecoder().decode(AssistDropAnswer.self, from: Data(json.utf8))
        #expect(a.renamed && a.name == "a (1).pdf" && a.size == 2_400_000)
    }

    @Test("the batch mark is the one the server takes, and names have no folders in them")
    func marks() {
        let b = AssistDrop.newBatch()
        #expect(b.count >= 6 && b.count <= 64)
        #expect(b.allSatisfy { $0.isLetter || $0.isNumber })
        #expect(b != AssistDrop.newBatch())
        #expect(AssistDrop.cleanName("a/b\\c.txt") == "a_b_c.txt")
        #expect(AssistDrop.cleanName("  ") == "file")
        #expect(AssistDropFolder.allCases.map(\.rawValue) == ["desk", "docs", "down"])
    }
}
