import Foundation
import Testing
@testable import LinagerKit

@Suite struct MacTests {
    @Test func aMacIsToldByTheNameOfItsSystem() {
        #expect(isMac("macOS 26.2"))
        #expect(!isMac("Debian 12") && !isMac("Windows 11 Pro"))
        #expect(!isWindows("macOS 26.2"))
    }

    @Test func theListOfUpdatesIsRead() throws {
        let json = #"{"updates":[{"label":"macOS Tahoe 26.2-25C56","title":"macOS Tahoe 26.2","version":"26.2","size":2097152,"recommended":true,"restart":true}],"checked":1}"#
        let list = try JSONDecoder().decode(MacUpdateList.self, from: Data(json.utf8))
        #expect(list.updates.count == 1 && list.updates[0].restart && list.updates[0].size == 2_097_152)
        #expect(try JSONDecoder().decode(MacUpdateList.self, from: Data("{}".utf8)).updates.isEmpty)
    }

    @Test func theHelloOfAMacSaysWhenItCanOnlyBeWatched() throws {
        let h = try JSONDecoder().decode(AssistHello.self, from: Data(#"{"w":10,"h":10,"platform":"mac","no_input":true}"#.utf8))
        #expect(h.isMac && h.noInput && !h.isLinux)
        #expect(!(try JSONDecoder().decode(AssistHello.self, from: Data(#"{"w":10,"h":10}"#.utf8))).noInput)
    }
}
