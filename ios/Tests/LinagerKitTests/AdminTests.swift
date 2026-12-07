import Foundation
import Testing
@testable import LinagerKit

private func json<T: Decodable>(_ s: String) throws -> T { try JSONDecoder().decode(T.self, from: Data(s.utf8)) }

@Suite("Users")
struct UserTests {
    @Test func decodesAnOperatorWithItsAccess() throws {
        let u: UserRow = try json(#"{"id":4,"login":"p.orlov","name":"Павел Орлов","role":"operator","totp_enabled":true,"created_at":"2026-11-18T10:00:00Z","current":false,"notify":true,"access":{"servers":["web-01"],"groups":[2,3],"tags":[1],"modules":["terminal","logs"],"web":[5]}}"#)
        #expect(u.userRole == .operator)
        #expect(u.access?.reach == 4)
        #expect(u.access?.modules == ["terminal", "logs"])
        #expect(u.initials == "ПО")
        #expect(u.notify && u.totpEnabled && !u.disabled)
    }

    @Test func anOlderServerMissesNames() throws {
        let u: UserRow = try json(#"{"id":1,"login":"admin"}"#)
        #expect(u.displayName == "admin")
        #expect(u.userRole == .admin)
        #expect(u.access == nil)
    }

    @Test func filterByRole() {
        let list = [UserRow(id: 1, login: "a", role: "admin"), UserRow(id: 2, login: "b", role: "operator"), UserRow(id: 3, login: "c", role: "operator")]
        #expect(UserFilter.all.count(in: list) == 3)
        #expect(UserFilter.operator.count(in: list) == 2)
        #expect(UserFilter.auditor.count(in: list) == 0)
    }

    @Test func formChecks() {
        #expect(UserForm.loginValid("p.orlov"))
        #expect(!UserForm.loginValid("Pavel"))
        #expect(!UserForm.loginValid("ab"))
        #expect(!UserForm.loginValid(String(repeating: "a", count: 33)))
        #expect(UserForm.passwordValid("twelve-chars"))
        #expect(!UserForm.passwordValid("short"))
    }

    @Test func rootModules() {
        #expect(AdminModules.hasRoot(["logs", "files"]))
        #expect(!AdminModules.hasRoot(["logs", "services", "apt"]))
        #expect(AdminModules.groups.flatMap(\.modules).count == 16)
    }
}

@Suite("Access to the server")
struct AccessTests {
    @Test func decodesTheState() throws {
        let s: AppAccessState = try json(#"{"config":{"mode":"white","white":[{"cidr":"203.0.113.7","note":"home"},{"cidr":"home.example.org","note":""}],"black":[]},"you":{"ip":"203.0.113.7","allowed":true,"reason":"in_white"},"denied_24h":3,"hosts":{"home.example.org":{"ips":["203.0.113.7"],"checked_at":1700000000,"failing":false,"expired":false}}}"#)
        #expect(s.config.mode == .white)
        #expect(s.config.rules.count == 2)
        #expect(s.you?.allowed == true)
        #expect(s.denied24h == 3)
        #expect(s.hosts["home.example.org"]?.ips == ["203.0.113.7"])
    }

    @Test func rulesFollowTheMode() {
        var c = AppAccessConfig(mode: .black, white: [AccessRule(cidr: "10.0.0.0/8")], black: [])
        #expect(c.rules.isEmpty)
        c.rules.append(AccessRule(cidr: "192.0.2.44"))
        #expect(c.black.count == 1 && c.white.count == 1)
        c.mode = .off
        c.rules.append(AccessRule(cidr: "1.1.1.1"))
        #expect(c.black.count == 1 && c.white.count == 1)
    }

    @Test func encodesTheConfigForTheServer() throws {
        let c = AppAccessConfig(mode: .white, white: [AccessRule(cidr: "10.0.0.0/8", note: "lan")])
        let d = try JSONEncoder().encode(c)
        let o = try #require(try JSONSerialization.jsonObject(with: d) as? [String: Any])
        #expect(o["mode"] as? String == "white")
        #expect((o["white"] as? [[String: String]])?.first?["cidr"] == "10.0.0.0/8")
        #expect(o["black"] != nil)
    }

    @Test func decodesProblemsAndTheVerdict() throws {
        let c: AppAccessCheck = try json(#"{"problems":[{"code":"lockout","ip":"203.0.113.7","reason":"not_in_white"},{"code":"host_unresolved","host":"x.invalid"}],"you":{"ip":"203.0.113.7","allowed":false,"reason":"not_in_white"},"test":{"ip":"1.2.3.4","allowed":true,"reason":"in_white"}}"#)
        #expect(c.problems.map(\.code) == ["lockout", "host_unresolved"])
        #expect(c.problems[1].host == "x.invalid")
        #expect(c.you?.allowed == false)
        #expect(c.test?.ip == "1.2.3.4")
    }

    @Test func decodesTheLog() throws {
        let r: AccessLogRow = try json(#"{"id":9,"ts":1700000000,"client_ip":"192.0.2.44","event":"denied","login":"","reason":"not_in_white"}"#)
        #expect(r.clientIP == "192.0.2.44" && r.event == "denied")
    }

    @Test func addressKinds() {
        #expect(AccessAddress.kind("203.0.113.7") == .ipv4)
        #expect(AccessAddress.kind("203.0.113.0/24") == .ipv4)
        #expect(AccessAddress.kind("203.0.113.0/33") == nil)
        #expect(AccessAddress.kind("300.1.1.1") == nil)
        #expect(AccessAddress.kind("2001:db8::1") == .ipv6)
        #expect(AccessAddress.kind("2001:db8::/32") == .ipv6)
        #expect(AccessAddress.kind("home.example.duckdns.org") == .host)
        #expect(AccessAddress.kind("localhost") == nil)
        #expect(AccessAddress.kind("") == nil)
        #expect(AccessAddress.kind("a/b/c") == nil)
        #expect(AccessAddress.isHost("my.host") && !AccessAddress.isHost("1.2.3.4"))
    }
}

@Suite("Devices")
struct DeviceTests {
    @Test func decodesTheState() throws {
        let s: DevicesState = try json(#"{"enabled":true,"pending":1,"can_enable":true,"devices":[{"id":1,"user_id":1,"user":"admin","platform":"ios","app_version":"1.7.0","os_version":"iOS 27.1","model":"iPhone18,1","label":"","status":"approved","last_ip":"203.0.113.7","last_seen":"2026-12-01T16:00:00Z","current":true},{"id":2,"user":"a.lebedeva","platform":"ios","status":"pending","model":"iPhone15,4"}]}"#)
        #expect(s.enabled && s.canEnable)
        #expect(s.waiting.map(\.id) == [2])
        #expect(s.others.map(\.id) == [1])
        #expect(s.devices[0].current)
        #expect(s.devices[0].versions == "1.7.0 · iOS 27.1")
        #expect(s.devices[1].versions.isEmpty)
    }

    @Test func titleIsTheNameThenTheModel() {
        #expect(DeviceRow(id: 1, model: "iPhone18,1", label: "Мой").title(platformName: "iPhone") == "Мой")
        #expect(DeviceRow(id: 1, model: "iPhone18,1").title(platformName: "iPhone") == "iPhone18,1")
        #expect(DeviceRow(id: 1).title(platformName: "iPhone") == "iPhone")
        #expect(DeviceRow(id: 1, platform: "ios").isMobile && !DeviceRow(id: 1, platform: "windows").isMobile)
    }
}

@Suite("Reorder")
struct ReorderTests {
    @Test func movesARow() {
        #expect(Reorder.moved([1, 2, 3, 4], from: 0, to: 2) == [2, 3, 1, 4])
        #expect(Reorder.moved([1, 2, 3, 4], from: 3, to: 0) == [4, 1, 2, 3])
        #expect(Reorder.moved([1, 2, 3], from: 1, to: 1) == [1, 2, 3])
        #expect(Reorder.moved([1, 2, 3], from: 5, to: 0) == [1, 2, 3])
    }

    @Test func targetFromADrag() {
        #expect(Reorder.target(from: 1, offset: 0, height: 60, count: 5) == 1)
        #expect(Reorder.target(from: 1, offset: 70, height: 60, count: 5) == 2)
        #expect(Reorder.target(from: 1, offset: 100, height: 60, count: 5) == 3)
        #expect(Reorder.target(from: 1, offset: -400, height: 60, count: 5) == 0)
        #expect(Reorder.target(from: 3, offset: 900, height: 60, count: 5) == 4)
    }
}
