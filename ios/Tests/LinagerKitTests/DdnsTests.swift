import Foundation
import Testing
@testable import LinagerKit

private final class Fake: DdnsTransport, @unchecked Sendable {
    private let lock = NSLock()
    private var bodies: [String]
    private(set) var calls = 0
    private(set) var urls: [URL] = []
    init(_ bodies: [String]) { self.bodies = bodies }
    func get(_ url: URL) async throws -> String {
        let body: String? = lock.withLock {
            calls += 1
            urls.append(url)
            guard !bodies.isEmpty else { return nil }
            return bodies.count > 1 ? bodies.removeFirst() : bodies[0]
        }
        guard let body else { throw URLError(.notConnectedToInternet) }
        return body
    }
}

private final class Clock: @unchecked Sendable {
    var time = Date(timeIntervalSince1970: 1_800_000_000)
}

@Suite("DDNS")
struct DdnsTests {
    @Test("the answer of DuckDNS: the address, the IPv6 when there is no IPv4, the refusal, anything else")
    func answer() {
        #expect(DdnsAnswer.parse("OK\n203.0.113.9\n\nUPDATED").address == "203.0.113.9")
        #expect(DdnsAnswer.parse("OK\r\n\r\n2001:db8::7\r\nNOCHANGE").address == "2001:db8::7")
        #expect(DdnsAnswer.parse("KO") == .rejected)
        #expect(DdnsAnswer.parse("<html>Log in to the hotspot</html>") == .unknown)
    }

    @Test("a pasted address becomes the name: no scheme, no suffix, lowercase")
    func name() {
        #expect(DdnsName.normalize("  https://MyPhone.DuckDNS.org/ ") == "myphone")
        #expect(DdnsName.normalize("my-phone") == "my-phone")
        #expect(DdnsName.isValid("my-phone"))
        #expect(!DdnsName.isValid("my phone") && !DdnsName.isValid("a,b") && !DdnsName.isValid(""))
    }

    @Test("the token is escaped in the call")
    func url() {
        let u = DdnsModel.url(name: "phone", token: "a b&c")
        #expect(u?.absoluteString == "https://www.duckdns.org/update?domains=phone&token=a%20b%26c&verbose=true")
    }

    @Test("DDNS keeps the application alive like a connection, when the location is allowed and wanted")
    func hold() {
        #expect(holdsInBackground(access: .allowed, wanted: true, connections: 0, ddns: true))
        #expect(!holdsInBackground(access: .allowed, wanted: true, connections: 0, ddns: false))
        #expect(!holdsInBackground(access: .allowed, wanted: false, connections: 0, ddns: true))
        #expect(!holdsInBackground(access: .denied, wanted: true, connections: 1, ddns: true))
    }

    @Test("the interval of the name lookups of the server: absent means a minute")
    func interval() throws {
        let none = try JSONDecoder().decode(AppAccessConfig.self, from: Data(#"{"mode":"white","white":[],"black":[]}"#.utf8))
        #expect(none.interval == 60)
        let five = try JSONDecoder().decode(AppAccessConfig.self, from: Data(#"{"mode":"white","white":[],"black":[],"interval":5}"#.utf8))
        #expect(five.interval == 5)
        #expect(String(decoding: try JSONEncoder().encode(five), as: UTF8.self).contains("\"interval\":5"))
    }

    @MainActor
    private func model(_ fake: Fake, _ clock: Clock) -> DdnsModel {
        let defaults = UserDefaults(suiteName: "ddns.test.\(UUID().uuidString)")!
        var s = DdnsState()
        s.enabled = true
        s.name = "phone"
        defaults.set(try? JSONEncoder().encode(s), forKey: "ddns.state")
        return DdnsModel(defaults: defaults, tokens: MemoryDdnsTokenStore("secret"), transport: fake, now: { clock.time })
    }

    @MainActor
    @Test("the history takes a start and a press always, other updates only when the address changed; the time moves on every one")
    func history() async {
        let clock = Clock()
        let fake = Fake(["OK\n203.0.113.9\n\nUPDATED", "OK\n203.0.113.9\n\nNOCHANGE", "OK\n198.51.100.4\n\nUPDATED"])
        let m = model(fake, clock)
        await m.run(.launch)
        #expect(m.state.status == .ok && m.state.lastIP == "203.0.113.9" && m.state.history.count == 1 && m.state.history[0].changed)
        clock.time += 60
        await m.run(.network)
        #expect(m.state.history.count == 1 && m.state.lastTime == clock.time)
        clock.time += 60
        await m.run(.network)
        #expect(m.state.history.count == 2 && m.state.history[0].ip == "198.51.100.4" && m.state.history[0].changed)
        #expect(fake.urls.allSatisfy { !$0.absoluteString.contains("ip=") })
    }

    @MainActor
    @Test("an automatic update right after another is held back; a refusal is told apart from no answer")
    func throttleAndFailure() async {
        let clock = Clock()
        let fake = Fake(["KO"])
        let m = model(fake, clock)
        await m.run(.manual)
        #expect(m.state.status == .failed && m.state.failure == .rejected)
        clock.time += 5
        await m.run(.network)
        #expect(fake.calls == 1)
        clock.time += 30
        let off = Fake([])
        let m2 = model(off, clock)
        await m2.run(.manual)
        #expect(m2.state.failure == .offline)
    }
}
