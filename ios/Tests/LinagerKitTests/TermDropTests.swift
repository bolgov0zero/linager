import Foundation
import Testing
@testable import LinagerKit

@Suite("A file sent to the folder of a terminal")
struct TermDropTests {
    @Test("the answer with the folder is read")
    func dir() throws {
        let d = try JSONDecoder().decode(TermDropDir.self, from: Data(#"{"ok":true,"path":"/srv/www","user":"deploy"}"#.utf8))
        #expect(d.usable)
        #expect(d.path == "/srv/www" && d.user == "deploy")
    }

    @Test("a closed terminal and a folder that is gone are not a place")
    func gone() throws {
        let closed = try JSONDecoder().decode(TermDropDir.self, from: Data(#"{"ok":false,"reason":"closed"}"#.utf8))
        #expect(!closed.usable && closed.reason == "closed")
        let empty = try JSONDecoder().decode(TermDropDir.self, from: Data(#"{"ok":true,"path":""}"#.utf8))
        #expect(!empty.usable)
    }

    @Test("the mark of a terminal is the one the server takes")
    func mark() {
        let m = TermDrop.newMark()
        #expect(m.count >= 16 && m.count <= 64)
        #expect(m.allSatisfy { $0.isLetter || $0.isNumber })
        #expect(m != TermDrop.newMark())
    }
}
