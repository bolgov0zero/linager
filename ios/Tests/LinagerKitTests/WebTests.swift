import Foundation
import Testing
@testable import LinagerKit

@Suite("Web resources")
struct WebTests {
    @Test func aResourceIsReadFromTheAnswerOfTheServer() throws {
        let json = #"""
        [{"id":3,"name":"Grafana","icon":"chart-line","address":"10.0.0.5:3000","server_id":"s1","server_name":"web-01","group_id":4,"online":true,"proxy_on":true,"favorite":true,"state":"ok","ms":84,"checked_at":"2026-11-30T10:00:00Z","access":[1,2]}]
        """#
        let list = try JSONDecoder().decode([WebResource].self, from: Data(json.utf8))
        #expect(list.count == 1)
        let r = list[0]
        #expect(r.id == 3 && r.name == "Grafana" && r.icon == "chart-line" && r.serverId == "s1" && r.serverName == "web-01")
        #expect(r.folderId == 4 && r.online && r.proxyOn && r.favorite && r.ms == 84 && r.reachable)
    }

    @Test func aMissingFieldGetsANeutralValue() throws {
        let r = try JSONDecoder().decode(WebResource.self, from: Data(#"{"id":9}"#.utf8))
        #expect(r.name == "" && r.icon == "globe" && r.folderId == nil && !r.online && !r.proxyOn && r.state == "unknown" && !r.reachable)
    }

    @Test func theDotOfAResourceFollowsTheLastCheck() {
        let level = { (state: String) in WebResource(id: 1, name: "a", state: state).level }
        #expect(level("ok") == .ok && level("warn") == .warn && level("crit") == .crit && level("off") == .off)
        #expect(level("unknown") == nil)
    }

    @Test func aFavoriteIsAServerAndAWayToOpenIt() throws {
        let f = try JSONDecoder().decode([Favorite].self, from: Data(#"[{"server_id":"s1","mode":"asst"}]"#.utf8))
        #expect(f == [Favorite(serverId: "s1", mode: "asst")])
        #expect(f[0].id == "s1:asst")
    }

    @Test func theAddressIsSplitIntoTheSchemeTheHostThePortAndThePath() {
        let a = WebTarget(address: "10.0.0.5:3000")
        #expect(a?.scheme == "http" && a?.host == "10.0.0.5" && a?.port == 3000 && a?.path == "/")
        let b = WebTarget(address: "https://git.local/admin?tab=1")
        #expect(b?.scheme == "https" && b?.host == "git.local" && b?.port == 443 && b?.path == "/admin?tab=1" && b?.isSecure == true)
        let c = WebTarget(address: "http://router/")
        #expect(c?.port == 80)
        #expect(WebTarget(address: "ftp://x") == nil)
        #expect(WebTarget(address: "") == nil)
    }
}

@Suite("Web request head")
struct WebHeadTests {
    private let target = WebTarget(address: "10.0.0.5:3000")!

    @Test func theEndOfAHeadIsFoundOnlyWhenItIsComplete() {
        #expect(WebHead.end(of: Data("GET / HTTP/1.1\r\nHost: x\r\n".utf8)) == nil)
        let full = Data("GET / HTTP/1.1\r\nHost: x\r\n\r\nBODY".utf8)
        #expect(WebHead.end(of: full) == 27)
    }

    @Test func theHostIsReplacedAndTheConnectionIsAskedToClose() {
        let head = Data("GET /a?b=1 HTTP/1.1\r\nHost: 127.0.0.1:50123\r\nConnection: keep-alive\r\nAccept: */*\r\n\r\n".utf8)
        let r = WebHead.rewrite(head, for: target)
        let text = String(decoding: r.data, as: UTF8.self)
        #expect(!r.upgrade)
        #expect(text.hasPrefix("GET /a?b=1 HTTP/1.1\r\n"))
        #expect(text.contains("Host: 10.0.0.5:3000\r\n"))
        #expect(!text.contains("127.0.0.1"))
        #expect(!text.lowercased().contains("keep-alive"))
        #expect(text.contains("Accept: */*\r\n"))
        #expect(text.hasSuffix("Connection: close\r\n\r\n"))
    }

    @Test func theDefaultPortIsNotWrittenInTheHost() {
        let r = WebHead.rewrite(Data("GET / HTTP/1.1\r\nHost: 127.0.0.1:9\r\n\r\n".utf8), for: WebTarget(address: "http://router/")!)
        #expect(String(decoding: r.data, as: UTF8.self).contains("Host: router\r\n"))
    }

    @Test func aMissingHostIsAdded() {
        let r = WebHead.rewrite(Data("GET / HTTP/1.0\r\n\r\n".utf8), for: target)
        #expect(String(decoding: r.data, as: UTF8.self).contains("Host: 10.0.0.5:3000\r\n"))
    }

    @Test func anUpgradeKeepsItsConnectionHeaders() {
        let head = Data("GET /live HTTP/1.1\r\nHost: 127.0.0.1:1\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n".utf8)
        let r = WebHead.rewrite(head, for: target)
        let text = String(decoding: r.data, as: UTF8.self)
        #expect(r.upgrade)
        #expect(text.contains("Connection: Upgrade\r\n"))
        #expect(text.contains("Upgrade: websocket\r\n"))
        #expect(!text.contains("Connection: close"))
    }

    @Test func theFingerprintIsWrittenLikeTheServerWritesIt() {
        #expect(CertPin.pin(of: Data()) == "SHA256:47DEQpj8HBSa+/TImW+5JCeuQeRkm5NMpJWZG3hSuFU")
    }

    @Test func theModeOfTheCertificateIsRead() throws {
        let r = try JSONDecoder().decode(WebResource.self, from: Data(#"{"id":1,"tls_mode":"pin","tls_pin":"SHA256:abc"}"#.utf8))
        #expect(r.tlsMode == "pin")
        #expect(r.tlsPin == "SHA256:abc")
        let old = try JSONDecoder().decode(WebResource.self, from: Data(#"{"id":2}"#.utf8))
        #expect(old.tlsMode == "off")
    }

    @Test func aCertificateIsReadFromItsDER() throws {
        let der = try #require(Data(base64Encoded: "MIICNDCCAdoCAQUwCgYIKoZIzj0EAwIwLDETMBEGA1UEAwwKcm91dGVyLmxhbjEVMBMGA1UECgwMTGluYWdlciBUZXN0MB4XDTI2MTIwMTA3MDE1N1oXDTM2MTEyODA3MDE1N1owLDETMBEGA1UEAwwKcm91dGVyLmxhbjEVMBMGA1UECgwMTGluYWdlciBUZXN0MIIBSzCCAQMGByqGSM49AgEwgfcCAQEwLAYHKoZIzj0BAQIhAP////8AAAABAAAAAAAAAAAAAAAA////////////////MFsEIP////8AAAABAAAAAAAAAAAAAAAA///////////////8BCBaxjXYqjqT57PrvVV2mIa8ZR0GsMxTsPY7zjw+J9JgSwMVAMSdNgiG5wSTamZ44ROdJreBn36QBEEEaxfR8uEsQkf4vOblY6RA8ncDfYEt6zOg9KE5RdiYwpZP40Li/hp/m47n60p8D54WK84zV2sxXs7LtkBoN79R9QIhAP////8AAAAA//////////+85vqtpxeehPO5ysL8YyVRAgEBA0IABKDV8ak9nCuOYlPFo6zadI4pctUc2n4b3gFmTfVXo41ZbUhy6rk4Y+fvrWqMrdH5nY6a7399FutHtL24VxslbucwCgYIKoZIzj0EAwIDSAAwRQIgfFa8hRaUpoGPNCHJarbbdoGBDcZBDhynjv7iIe+GtsgCIQD5Jc+aHnsUSmaP1RulS2mhpAGHxSPFFivBzqsOtQ1jyQ=="))
        let c = try #require(CertInfo(der: der))
        #expect(c.subject == "router.lan")
        #expect(c.issuer == "router.lan")
        #expect(c.selfSigned)
        #expect(c.pin == "SHA256:7tHSM4VgwfwSDsNH9cGI4d28Fqmd948NNXwmQb6RUiE")
        let end = try #require(c.notAfter)
        #expect(end.timeIntervalSince1970 == 2_111_468_517)
    }

    @Test func rubbishIsNotACertificate() {
        #expect(CertInfo(der: Data([1, 2, 3])) == nil)
    }

    @Test func theKeysOfAWebResourceAreSortedLikeOnTheDesktop() {
        let known = VaultKnown(servers: ["s1", "web:7"], groups: [])
        let mine = VaultEntry(id: "a", name: "Mine", type: .any, servers: [VaultRef(id: "web:7", name: "")], login: "u", web: true)
        let rdp = VaultEntry(id: "b", name: "Rdp", type: .rdp, login: "u")
        let uac = VaultEntry(id: "c", name: "Uac", type: .uac, login: "u")
        let elsewhere = VaultEntry(id: "d", name: "Else", type: .any, servers: [VaultRef(id: "s1", name: "")], login: "u")
        let s = VaultKeys.sections(forResource: 8, serverId: "s2", entries: [uac, rdp, elsewhere, mine], groupChain: [], known: known)
        #expect(s.here.isEmpty)
        #expect(s.all.map(\.id) == ["b"])
        #expect(s.other.map(\.id) == ["d", "a"] || s.other.map(\.id) == ["a", "d"])
        let t = VaultKeys.sections(forResource: 7, serverId: "s2", entries: [uac, rdp, elsewhere, mine], groupChain: [], known: known)
        #expect(t.here.map(\.id) == ["a"])
    }

    @Test func aWebKeyIsNotOfferedForTheDesktopOrAPrompt() {
        let known = VaultKnown(servers: ["s1"], groups: [])
        let web = VaultEntry(id: "w", name: "Web", type: .any, login: "u", web: true)
        let any = VaultEntry(id: "a", name: "Any", type: .any, login: "u")
        for use in [VaultType.rdp, .uac] {
            let s = VaultKeys.sections([web, any], serverId: "s1", groupChain: [], known: known, use: use)
            #expect(s.fitting.map(\.id) == ["a"])
        }
    }

    @Test func onlyWhatCanBeTextIsEditable() {
        func entry(_ name: String, _ size: Int64 = 100, kind: FileEntry.Kind = .file) -> FileEntry { FileEntry(name: name, kind: kind, size: size) }
        #expect(entry("nginx.conf").isEditable)
        #expect(entry("Makefile").isEditable)
        #expect(entry(".bashrc").isEditable)
        #expect(entry("notes.unknown").isEditable)
        #expect(entry("logo.svg").isEditable)
        #expect(entry("backup.tar.gz").isEditable == false)
        #expect(entry("photo.JPG").isEditable == false)
        #expect(entry("app.bin").isEditable == false)
        #expect(entry("big.log", 2_000_000).isEditable == false)
        #expect(entry("etc", kind: .dir).isEditable == false)
    }
}
