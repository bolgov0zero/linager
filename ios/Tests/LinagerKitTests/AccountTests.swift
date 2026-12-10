import XCTest
@testable import LinagerKit

final class AccountTests: XCTestCase {
    func testTheAccountIsReadFromWhoAmI() throws {
        let json = #"{"csrf":"x","id":3,"login":"ivan","name":"Ivan","role":"admin","notify":true,"totp_enabled":true,"recovery_left":2}"#
        let a = try JSONDecoder().decode(Account.self, from: Data(json.utf8))
        XCTAssertEqual(a.id, 3)
        XCTAssertEqual(a.name, "Ivan")
        XCTAssertTrue(a.notify)
        XCTAssertEqual(a.recoveryLeft, 2)
    }

    func testTroubleFollowsTheLimitsOfTheServer() {
        let busy = ServerCard(id: "a", name: "a", sample: Sample(cpu: 76, memPct: 85, diskPct: 81, updates: 10, imageUpdates: -1))
        XCTAssertEqual(WarnKind.trouble(of: busy, agent: nil), [.cpu, .disk, .upd])
        let gone = ServerCard(id: "b", name: "b", online: false, sample: Sample(cpu: 99))
        XCTAssertEqual(WarnKind.trouble(of: gone, agent: .available), [.off])
        XCTAssertEqual(WarnKind.trouble(of: ServerCard(id: "c", name: "c"), agent: .unsupported), [.agent])
    }
}
