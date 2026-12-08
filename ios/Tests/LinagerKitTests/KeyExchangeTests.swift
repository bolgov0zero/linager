import LinagerKit
import XCTest

final class KeyExchangeTests: XCTestCase {
    func testHybridAndClassical() {
        XCTAssertTrue(KeyExchange.isHybrid("X25519MLKEM768"))
        XCTAssertFalse(KeyExchange.isHybrid("X25519"))
        XCTAssertEqual(KeyExchange.name("CurveP256"), "P256")
        XCTAssertEqual(KeyExchange.name("X25519"), "X25519")
    }
}
