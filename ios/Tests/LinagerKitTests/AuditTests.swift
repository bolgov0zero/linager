import XCTest
@testable import LinagerKit

final class AuditTests: XCTestCase {
    func testDecodingOfARecord() throws {
        let json = #"{"items":[{"id":7,"ts":1700000000,"actor":"admin","action":"user.create","target_type":"user","target_name":"ivan","result":"ok","client_ip":"192.0.2.1","remote_addr":"192.0.2.1","details":{"role":"operator","n":2,"list":["a"]}},{"id":6,"action":"auth.logout","details":null}],"next_before":6}"#
        let page = try JSONDecoder().decode(AuditPage.self, from: Data(json.utf8))
        XCTAssertEqual(page.nextBefore, 6)
        XCTAssertEqual(page.items.map(\.action), ["user.create", "auth.logout"])
        XCTAssertEqual(page.items[0].targetName, "ivan")
        XCTAssertTrue(page.items[0].details.contains("\"role\" : \"operator\""))
        XCTAssertEqual(page.items[1].details, "")
        XCTAssertEqual(page.items[1].result, "ok")
    }

    func testQueryIsEncoded() {
        XCTAssertEqual(AuditQuery().query, "limit=50")
        XCTAssertEqual(AuditQuery(before: 9, action: "enroll.,server.", result: "failed", search: "a&b c").query,
                       "limit=50&before=9&action=enroll.%2Cserver.&result=failed&q=a%26b%20c")
    }
}
