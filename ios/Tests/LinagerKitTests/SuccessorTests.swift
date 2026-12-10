import Foundation
import Testing
@testable import LinagerKit

// The certificates of internal/pki/testdata/successor.json are made by the server's own code: the phone must read them
// the same way.
struct SuccessorTests {
    private struct Case: Decodable { let pins: [String]; let leafs: [String]; let other: String; let forged: String }

    private func cases() throws -> [String: Case] {
        let url = URL(fileURLWithPath: #filePath).deletingLastPathComponent()
            .appending(path: "../../../internal/pki/testdata/successor.json").standardizedFileURL
        return try JSONDecoder().decode([String: Case].self, from: Data(contentsOf: url))
    }

    @Test func anyEarlierCertificateLeadsToTheLast() throws {
        let all = try cases()
        #expect(all.count == 2)
        for (kind, c) in all {
            let leafs = try c.leafs.map { try #require(Data(base64Encoded: $0)) }
            let last = leafs[leafs.count - 1]
            let want = c.pins[c.pins.count - 1]
            #expect(Successor.identity(of: last) == want, "\(kind)")
            #expect(Successor.identity(of: leafs[0]) == c.pins[0], "\(kind)")
            for pin in c.pins { #expect(Successor.accept(leaf: last, pinned: pin) == want, "\(kind)") }
            #expect(Successor.accept(leaf: leafs[0], pinned: want) == nil, "\(kind): back to an older one")
            #expect(Successor.accept(leaf: last, pinned: c.other) == nil, "\(kind): another server")
        }
    }

    @Test func aDamagedSignatureIsRefused() throws {
        for (kind, c) in try cases() {
            let forged = try #require(Data(base64Encoded: c.forged))
            #expect(Successor.accept(leaf: forged, pinned: c.pins[0]) == nil, "\(kind)")
        }
    }
}
