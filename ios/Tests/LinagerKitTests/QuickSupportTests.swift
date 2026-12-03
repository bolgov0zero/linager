import XCTest
@testable import LinagerKit

final class QuickSupportTests: XCTestCase {
    func testDecodingSortingAndSearch() throws {
        let json = #"{"computers":[{"id":"b","name":"zeta","user":"PC\\ivan","elevated":true,"tags":[{"id":1,"name":"Client","color":"blue"}]},{"id":"a","name":"Alpha"}]}"#
        struct Reply: Decodable { let computers: [QSComputer] }
        let list = QSComputer.sorted(try JSONDecoder().decode(Reply.self, from: Data(json.utf8)).computers)
        XCTAssertEqual(list.map(\.name), ["Alpha", "zeta"])
        XCTAssertEqual(list[1].shortUser, "ivan")
        XCTAssertTrue(list[1].elevated)
        XCTAssertFalse(list[0].elevated)
        XCTAssertTrue(list[1].matches("clie"))
        XCTAssertFalse(list[0].matches("ivan"))
        XCTAssertTrue(list[1].card.online)
    }

    func testRightsKeepTheTags() throws {
        let a = try JSONDecoder().decode(UserAccess.self, from: Data(#"{"modules":["quicksupport"],"qs_tags":[3]}"#.utf8))
        XCTAssertEqual(a.qsTags, [3])
        XCTAssertTrue(a.quickSupport)
        XCTAssertEqual(a.agentModules, [])
    }

    func testConsentFrame() {
        var frame = Data([AssistFrameType.consent])
        frame.append(Data(#"{"state":"waiting"}"#.utf8))
        XCTAssertEqual(AssistProtocol.event(from: frame), .consent(waiting: true))
    }
}
