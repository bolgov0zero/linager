import XCTest
@testable import LinagerKit

final class ServerAdminTests: XCTestCase {
    private let lists = [FwSet(name: "office")]

    func testARuleOfTheFormOpensInTheFormAgain() throws {
        let forms = [
            FwRuleForm(proto: .tcp, port: "22", source: "192.168.1.0/24", action: .accept, comment: "SSH"),
            FwRuleForm(proto: .tcp, port: "80,443"),
            FwRuleForm(proto: .udp, source: "@office", action: .drop),
            FwRuleForm(proto: .icmp, comment: "ping"),
            FwRuleForm(proto: .any, source: "10.0.0.7", action: .reject),
        ]
        for f in forms {
            let text = try FwRules.build(f, lists: lists).get()
            XCTAssertEqual(FwRules.form(of: text, lists: lists), f, text)
            let listed = FwRules.setLogged(text, chain: "input", on: true).replacingOccurrences(of: "counter", with: "counter packets 5 bytes 300")
            XCTAssertEqual(FwRules.form(of: listed, lists: lists), f, listed)
        }
        for text in ["iifname \"docker0\" counter accept", "ct state invalid drop", "ip saddr { 1.1.1.1, 2.2.2.2 } drop", "counter drop", "tcp sport 22 accept"] {
            XCTAssertNil(FwRules.form(of: text, lists: lists), text)
        }
        XCTAssertEqual(FwRules.build(FwRuleForm(proto: .icmp, port: "1")), .failure(.portProto))
        XCTAssertEqual(FwRules.build(FwRuleForm(port: "70000")), .failure(.portRange))
        XCTAssertEqual(FwRules.build(FwRuleForm(source: "@nope")), .failure(.list))
    }

    /// The ids are the ones the desktop application computes (fw-view.ts): the journal of both tells the rules apart by them.
    func testTheJournalPartAndTheSystemRule() {
        let rule = "tcp dport 22 counter accept"
        XCTAssertEqual(FwRules.logID(rule), "2568")
        let logged = FwRules.setLogged(rule, chain: "input", on: true)
        XCTAssertEqual(logged, "tcp dport 22 limit rate 5/second log prefix \"lg:input:2568:A \" counter accept".split(whereSeparator: \.isWhitespace).joined(separator: " "))
        XCTAssertEqual(FwRules.setLogged(logged, chain: "input", on: false), rule)
        XCTAssertTrue(FwRules.isSystem("ct state established,related accept"))
        XCTAssertEqual(FwRules.parse("ip saddr 10.0.0.0/8 tcp dport { 80, 443 } accept comment \"web\"").what, "TCP 80, 443")
    }

    func testTheAddressListsAndTheWarningsOfAnApplication() {
        let parsed = FwRules.addresses("198.51.100.20, 10.20.0.0/24;\n10.20.0.0/24 300.1.1.1 2001:db8::/32", family: "ipv4")
        XCTAssertEqual(parsed.items, ["198.51.100.20", "10.20.0.0/24"])
        XCTAssertEqual(parsed.bad, ["300.1.1.1", "2001:db8::/32"])
        XCTAssertTrue(FwRules.isIPv6("2001:db8::/32"))
        XCTAssertFalse(FwRules.isIPv6("2001:::1"))
        XCTAssertEqual(FwRules.uses(of: "web", in: ["ip saddr @web accept", "ip saddr @web2 drop"]), 1)
        let body = Data(#"{"error":"confirmation required","dangerous":true,"warnings":[{"message":"SSH will be closed"}]}"#.utf8)
        XCTAssertEqual(ApplyWarnings.read(body), ApplyWarnings(messages: ["SSH will be closed"]))
        XCTAssertNil(ApplyWarnings.read(Data(#"{"error":"another change"}"#.utf8)))
    }

    func testTheDraftOfTheFirewallHidesTheSystemRuleAndTellsItsChanges() throws {
        let json = #"{"available":true,"chains":[{"name":"input","policy":"drop","rules":[{"text":"ct state established,related accept"},{"text":"tcp dport 22 accept"}]}],"sets":[],"draft":{"chains":[{"name":"input","policy":"accept","rules":[{"text":"tcp dport 443 accept"}]}]}}"#
        let info = try ServerJSON.decode(FirewallInfo.self, Data(json.utf8))
        XCTAssertEqual(info.shown.chains.map(\.name), ["input", "forward", "output"])
        XCTAssertEqual(info.shown.chains[0].rules?.map(\.text), ["tcp dport 443 accept"])
        XCTAssertEqual(info.changes, ["input: drop → accept", "input: + tcp dport 443 accept", "input: − tcp dport 22 accept"])
    }

    func testTheAnswersWithSnakeCaseNamesAreRead() throws {
        let users = try ServerJSON.decode(HostUsersState.self, Data(#"{"users":[{"name":"a","human":true,"sudo":"pw","last_login":5,"no_shell":false}],"root_login":false}"#.utf8))
        XCTAssertEqual(users.users?.first?.lastLogin, 5)
        XCTAssertTrue(users.isLastAdmin("a"))
        let net = try ServerJSON.decode(NetworkInfo.self, Data(#"{"interfaces":[{"name":"lo","kind":"loopback","state":"UP"},{"name":"e0","primary":true,"state":"UP","speed_mbps":1000,"rx_bytes":7}],"dns_editable":true}"#.utf8))
        XCTAssertEqual(net.main?.name, "e0")
        XCTAssertEqual(net.main?.speedMbps, 1000)
        let sec = try ServerJSON.decode(SecState.self, Data(#"{"ssh":{"installed":true,"permit_root_login":"yes","password_auth":"yes"},"fail2ban":{"installed":false},"auto_updates":true,"failures":{"by_day":[1,2],"top_ips":[]}}"#.utf8))
        XCTAssertEqual(SecChecks.list(sec).filter { $0.tone == .crit || $0.tone == .warn }.map(\.label), ["sec.chk.root", "sec.chk.password", "sec.chk.f2b"])
        XCTAssertTrue(String(decoding: try ServerJSON.encode(HostUserAdd(name: "x", gecos: "", shell: "/bin/bash", home: "", groups: [], sudo: "none", password: "p")), as: UTF8.self).contains("\"ssh_key\""))
    }

    func testTheStreamsOfDockerTakeOnlySafeNames() {
        XCTAssertEqual(ServerStream.dockerUpdate(containers: ["web", "db"], project: false).query?.last?.value, "web,db")
        XCTAssertEqual(ServerStream.dockerUpdate(containers: ["web"], project: true).query?.map(\.name), ["kind", "container", "project"])
        XCTAssertNil(ServerStream.dockerUpdate(containers: ["a&b=1"], project: false).query)
        XCTAssertNil(ServerStream.dockerPull(image: "nginx; rm").query)
    }
}
