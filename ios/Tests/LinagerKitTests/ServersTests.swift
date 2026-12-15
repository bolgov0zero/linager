import Foundation
import Testing
@testable import LinagerKit

private let epA = Endpoint(host: "office.example.net", port: 9443)
private let epB = Endpoint(host: "home.example.net", port: 9443)
private let epC = Endpoint(host: "alfa.example.org", port: 9443)
private let pinA = "SHA256:aaa"
private let pinB = "SHA256:bbb"
private let pinC = "SHA256:ccc"
private let cardOffice = ServerCard(id: "o1", name: "web-01", address: "10.0.0.1", online: true, sample: Sample(cpu: 10), folderId: nil)
private let cardHome = ServerCard(id: "h1", name: "nas-home", address: "192.168.1.5", online: true, sample: Sample(cpu: 3), folderId: nil)

private func profile(_ ep: Endpoint, _ pin: String, token: String? = "tok", login: String? = "admin", name: String? = nil) -> Profile {
    Profile(endpoint: ep, fingerprint: pin, login: login, token: token, csrf: token == nil ? nil : "c", name: name)
}

/// The phone with several servers: every address has a server of its own that answers for it.
@MainActor
private struct Rig {
    let model: AppModel
    let store: MemoryProfileStore
    let snaps = MemorySnapshotStore()
    let tokens = MemoryDeviceTokenStore()
    let apis: [String: FakeAPI]

    init(_ profiles: [Profile], current: String? = nil) {
        var fakes: [String: FakeAPI] = [:]
        for p in profiles { fakes[p.id] = FakeAPI() }
        apis = fakes
        store = MemoryProfileStore(book: ProfileBook(current: current ?? profiles.first?.id, list: profiles))
        let by = fakes
        model = AppModel(store: store, snapshots: snaps, deviceTokens: tokens, makeClient: { by[$0.id] ?? FakeAPI() },
                         probe: { _ in pinC }, now: { Date(timeIntervalSince1970: 1_000_000) }, liveDelay: .milliseconds(30),
                         retryDelay: .milliseconds(30), waitDelay: .milliseconds(20),
                         keyboardCache: UserDefaults(suiteName: "linager.tests." + UUID().uuidString) ?? .standard)
    }

    func settle() async { try? await Task.sleep(for: .milliseconds(120)) }
}

@MainActor
@Suite("Several servers")
struct ServersTests {
    // MARK: the book of the servers

    @Test func aBookKeepsTheOrderAndOpensWhatWasSavedLast() {
        var book = ProfileBook()
        book.save(profile(epA, pinA))
        book.save(profile(epB, pinB))
        #expect(book.list.map(\.id) == ["office.example.net:9443", "home.example.net:9443"])
        #expect(book.open?.endpoint == epB)
        book.select("office.example.net:9443")
        #expect(book.open?.endpoint == epA)
        book.save(profile(epB, pinB, token: nil)) // a known server is replaced in its place and opened
        #expect(book.list.count == 2)
        #expect(book.open?.token == nil)
    }

    @Test func updatingKeepsTheOpenServerAndRemovingTheOpenOneOpensNone() {
        var book = ProfileBook(current: "office.example.net:9443", list: [profile(epA, pinA), profile(epB, pinB)])
        book.update(profile(epB, pinB, token: nil))
        #expect(book.current == "office.example.net:9443")
        #expect(book.list[1].token == nil)
        book.remove("office.example.net:9443")
        #expect(book.current == nil)
        #expect(book.list.count == 1)
    }

    @Test func aProfileIsNamedByTheServerOrByItsHost() {
        #expect(profile(epA, pinA, name: "Офис").title == "Офис")
        #expect(profile(epA, pinA, name: "  ").title == "office.example.net")
        #expect(profile(epA, pinA).title == "office.example.net")
    }

    @Test func theNameOfTheServerComesFromTheAnswerOfMe() throws {
        let json = #"{"csrf":"c","login":"admin","role":"admin","server":{"id":"abc","name":"Офис"}}"#
        let info = try JSONDecoder().decode(SessionInfo.self, from: Data(json.utf8))
        #expect(info.serverName == "Офис")
        #expect(info.serverID == "abc")
        let old = try JSONDecoder().decode(SessionInfo.self, from: Data(#"{"csrf":"c","login":"admin"}"#.utf8))
        #expect(old.serverName == nil)
    }

    @Test func snapshotsAreKeptForEveryServerAndErasedOneByOne() {
        let s = MemorySnapshotStore()
        s.save(DashboardSnapshot(endpoint: epA, savedAt: Date(), cards: [cardOffice], folders: []))
        s.save(DashboardSnapshot(endpoint: epB, savedAt: Date(), cards: [cardHome], folders: []))
        #expect(s.load(for: epA)?.cards.first?.id == "o1")
        #expect(s.load(for: epB)?.cards.first?.id == "h1")
        s.clear(for: epA)
        #expect(s.load(for: epA) == nil)
        #expect(s.load(for: epB) != nil)
    }

    @Test func theFileOfSnapshotsReadsTheOldFileOfOne() throws {
        let url = FileManager.default.temporaryDirectory.appendingPathComponent("snap-" + UUID().uuidString + ".json")
        defer { try? FileManager.default.removeItem(at: url) }
        let old = DashboardSnapshot(endpoint: epA, savedAt: Date(timeIntervalSince1970: 5), cards: [cardOffice], folders: [])
        try JSONEncoder().encode(old).write(to: url)
        let store = FileSnapshotStore(url: url, options: [.atomic])
        #expect(store.load(for: epA)?.cards.first?.id == "o1")
        store.save(DashboardSnapshot(endpoint: epB, savedAt: Date(), cards: [cardHome], folders: []))
        #expect(store.load(for: epA) != nil)
        #expect(store.load(for: epB) != nil)
        store.clear(for: epA)
        #expect(store.load(for: epA) == nil)
        #expect(store.load(for: epB) != nil)
    }

    // MARK: the list the screens read

    @Test func theListSaysWhichServerIsOpenAndWhichNeedsASignIn() async {
        let r = Rig([profile(epA, pinA, name: "Офис"), profile(epB, pinB), profile(epC, pinC, token: nil, login: "ivan")])
        await r.model.launch()
        #expect(r.model.servers.map(\.title) == ["Офис", "home.example.net", "alfa.example.org"])
        #expect(r.model.servers.map(\.isCurrent) == [true, false, false])
        #expect(r.model.servers.map(\.needsLogin) == [false, false, true])
        #expect(r.model.servers[2].address == "alfa.example.org:9443")
        #expect(r.model.currentID == "office.example.net:9443")
    }

    @Test func theNameTheServerGaveItselfIsKept() async {
        let r = Rig([profile(epA, pinA)])
        await r.apis["office.example.net:9443"]!.set(me: .success(SessionInfo(csrf: "c1", login: "admin", serverName: "Офис", serverID: "abc")))
        await r.model.launch()
        await r.settle()
        #expect(r.store.load()?.name == "Офис")
        #expect(r.model.servers.first?.title == "Офис")
    }

    // MARK: switching

    @Test func switchingOpensTheOtherServerAndShowsItsOwnData() async {
        let r = Rig([profile(epA, pinA, name: "Офис"), profile(epB, pinB, name: "Дом")])
        await r.apis["office.example.net:9443"]!.set(dashboard: .success([cardOffice]))
        await r.apis["home.example.net:9443"]!.set(dashboard: .success([cardHome]))
        await r.model.launch()
        #expect(r.model.cards.map(\.id) == ["o1"])
        await r.model.switchServer(to: "home.example.net:9443")
        #expect(r.model.screen == .dashboard)
        #expect(r.model.cards.map(\.id) == ["h1"])
        #expect(r.model.currentID == "home.example.net:9443")
        #expect(r.store.load()?.endpoint == epB)
        #expect(r.model.notice == .opened("Дом"))
        #expect(r.model.servers.map(\.isCurrent) == [false, true])
    }

    @Test func aServerWithoutASessionOpensTheSignIn() async {
        let r = Rig([profile(epA, pinA), profile(epC, pinC, token: nil, login: "ivan")])
        await r.model.launch()
        await r.model.switchServer(to: "alfa.example.org:9443")
        #expect(r.model.screen == .login)
        #expect(r.model.rememberedLogin == "ivan")
        #expect(r.model.notice == nil)
        #expect(r.model.cards.isEmpty)
    }

    @Test func theSignInToAnotherServerSaysItIsOpen() async {
        let r = Rig([profile(epA, pinA, name: "Офис"), profile(epC, pinC, token: nil, login: "ivan", name: "Альфа")])
        await r.model.launch()
        await r.model.switchServer(to: "alfa.example.org:9443")
        await r.model.signIn(login: "ivan", password: "pw", code: nil)
        #expect(r.model.screen == .dashboard)
        #expect(r.model.notice == .opened("Альфа"))
    }

    @Test func theDataOfTheServerThatWasLeftDoesNotCome() async {
        let r = Rig([profile(epA, pinA), profile(epB, pinB)])
        await r.apis["office.example.net:9443"]!.set(dashboard: .success([cardOffice]))
        await r.apis["home.example.net:9443"]!.set(dashboard: .success([cardHome]))
        await r.model.launch()
        async let stale: Void = r.model.refresh()
        await r.model.switchServer(to: "home.example.net:9443")
        await stale
        await r.settle()
        #expect(r.model.cards.map(\.id) == ["h1"])
    }

    @Test func theLastDashboardOfAServerShowsAtOnceWhenItIsOpenedAgain() async {
        let r = Rig([profile(epA, pinA), profile(epB, pinB)])
        await r.apis["office.example.net:9443"]!.set(dashboard: .success([cardOffice]))
        await r.apis["home.example.net:9443"]!.set(dashboard: .success([cardHome]))
        await r.model.launch()
        await r.model.switchServer(to: "home.example.net:9443")
        await r.apis["office.example.net:9443"]!.set(dashboard: .failure(.unreachable("down")))
        await r.model.switchServer(to: "office.example.net:9443")
        #expect(r.model.cards.map(\.id) == ["o1"]) // from the snapshot, the server does not answer
        #expect(r.model.offline)
    }

    // MARK: adding

    @Test func addingAServerKeepsTheOthersAndGoesBackOnCancel() async {
        let r = Rig([profile(epA, pinA, name: "Офис")])
        await r.apis["office.example.net:9443"]!.set(dashboard: .success([cardOffice]))
        await r.model.launch()
        r.model.beginAddingServer()
        #expect(r.model.screen == .connect)
        #expect(r.model.canCancelConnect)
        await r.model.cancelAddingServer()
        #expect(r.model.screen == .dashboard)
        #expect(r.model.currentID == "office.example.net:9443")
        #expect(r.store.all().count == 1)
    }

    @Test func aNewServerIsPinnedAfterTheConfirmationAndAddedToTheList() async {
        let r = Rig([profile(epA, pinA, name: "Офис")])
        await r.model.launch()
        r.model.beginAddingServer()
        await r.model.connect(address: "alfa.example.org", port: "9443")
        #expect(r.model.pending?.fingerprint == pinC)
        #expect(r.store.all().count == 1) // nothing is kept before the person confirms
        r.model.trust()
        #expect(r.model.screen == .login)
        #expect(r.store.all().map(\.endpoint) == [epA, epC])
        #expect(r.model.currentID == "alfa.example.org:9443")
        #expect(r.model.servers.map(\.isCurrent) == [false, true])
    }

    @Test func theSameAddressIsNotAddedTwiceItIsOpened() async {
        let r = Rig([profile(epA, pinA, name: "Офис"), profile(epB, pinB, name: "Дом")])
        await r.apis["office.example.net:9443"]!.set(dashboard: .success([cardOffice]))
        await r.apis["home.example.net:9443"]!.set(dashboard: .success([cardHome]))
        await r.model.launch()
        r.model.beginAddingServer()
        await r.model.connect(address: "home.example.net", port: "9443")
        #expect(r.store.all().count == 2)
        #expect(r.model.screen == .dashboard)
        #expect(r.model.currentID == "home.example.net:9443")
        #expect(r.model.notice == .exists("Дом"))
        #expect(r.model.pending == nil)
    }

    @Test func backFromTheSignInOfANewServerDropsItAndReturnsToThePreviousOne() async {
        let r = Rig([profile(epA, pinA, name: "Офис")])
        await r.apis["office.example.net:9443"]!.set(dashboard: .success([cardOffice]))
        await r.model.launch()
        r.model.beginAddingServer()
        await r.model.connect(address: "alfa.example.org", port: "9443")
        r.model.trust()
        await r.model.leaveLogin()
        #expect(r.store.all().map(\.endpoint) == [epA])
        #expect(r.model.screen == .dashboard)
        #expect(r.model.currentID == "office.example.net:9443")
    }

    @Test func backFromTheSignInOfAKnownServerKeepsIt() async {
        let r = Rig([profile(epA, pinA, name: "Офис"), profile(epC, pinC, token: nil, login: "ivan")])
        await r.apis["office.example.net:9443"]!.set(dashboard: .success([cardOffice]))
        await r.model.launch()
        await r.model.switchServer(to: "alfa.example.org:9443")
        await r.model.leaveLogin()
        #expect(r.store.all().count == 2)
        #expect(r.model.currentID == "office.example.net:9443")
        #expect(r.model.screen == .dashboard)
    }

    // MARK: signing out and forgetting

    @Test func signingOutOfAServerThatIsNotOpenEndsItsSessionAndKeepsIt() async {
        let r = Rig([profile(epA, pinA, name: "Офис"), profile(epB, pinB, name: "Дом")])
        await r.model.launch()
        await r.model.signOutServer("home.example.net:9443")
        #expect(await r.apis["home.example.net:9443"]!.loggedOut)
        #expect(!(await r.apis["office.example.net:9443"]!.loggedOut))
        #expect(r.store.all().map(\.token) == ["tok", nil])
        #expect(r.model.servers.map(\.needsLogin) == [false, true])
        #expect(r.model.currentID == "office.example.net:9443")
        #expect(r.model.notice == .signedOut("Дом"))
    }

    @Test func forgettingAServerThatIsNotOpenErasesItsPinSessionAndDevice() async {
        let r = Rig([profile(epA, pinA, name: "Офис"), profile(epB, pinB, name: "Дом")])
        let device = r.tokens.token(for: epB)
        r.snaps.save(DashboardSnapshot(endpoint: epB, savedAt: Date(), cards: [cardHome], folders: []))
        await r.model.launch()
        await r.model.forgetServer("home.example.net:9443")
        #expect(r.store.all().map(\.endpoint) == [epA])
        #expect(r.snaps.load(for: epB) == nil)
        #expect(r.tokens.token(for: epB) != device) // a new device if it is added again
        #expect(await r.apis["home.example.net:9443"]!.loggedOut)
        #expect(r.model.currentID == "office.example.net:9443")
        #expect(r.model.screen == .dashboard)
        #expect(r.model.notice == .forgotten("Дом", opened: nil))
    }

    @Test func forgettingTheOpenServerMovesToAnotherOne() async {
        let r = Rig([profile(epA, pinA, name: "Офис"), profile(epB, pinB, name: "Дом")])
        await r.apis["home.example.net:9443"]!.set(dashboard: .success([cardHome]))
        await r.model.launch()
        await r.model.forgetServer()
        #expect(r.store.all().map(\.endpoint) == [epB])
        #expect(r.model.screen == .dashboard)
        #expect(r.model.currentID == "home.example.net:9443")
        #expect(r.model.cards.map(\.id) == ["h1"])
        #expect(r.model.notice == .forgotten("Офис", opened: "Дом"))
    }

    @Test func forgettingTheOpenServerPrefersOneThatHasASession() async {
        let r = Rig([profile(epA, pinA, name: "Офис"), profile(epC, pinC, token: nil, login: "ivan", name: "Альфа"), profile(epB, pinB, name: "Дом")])
        await r.apis["home.example.net:9443"]!.set(dashboard: .success([cardHome]))
        await r.model.launch()
        await r.model.forgetServer()
        #expect(r.model.currentID == "home.example.net:9443")
    }

    @Test func forgettingTheOnlyServerLeadsToTheConnectScreen() async {
        let r = Rig([profile(epA, pinA)])
        await r.model.launch()
        await r.model.forgetServer()
        #expect(r.store.all().isEmpty)
        #expect(r.model.screen == .connect)
        #expect(r.model.servers.isEmpty)
        #expect(!r.model.canCancelConnect)
        #expect(r.model.currentID == nil)
    }

    @Test func theOldProfileOfOneServerStillOpens() async {
        // a phone that was updated: one profile in the store, no name, no book yet
        let r = Rig([Profile(endpoint: epA, fingerprint: pinA, login: "admin", token: "tok", csrf: "c")])
        await r.apis["office.example.net:9443"]!.set(dashboard: .success([cardOffice]))
        await r.model.launch()
        #expect(r.model.screen == .dashboard)
        #expect(r.model.servers.map(\.title) == ["office.example.net"])
    }

    @Test func profilesWrittenByAnEarlierVersionDecode() throws {
        let old = #"{"endpoint":{"host":"srv.example.com","port":8443},"fingerprint":"SHA256:x","login":"admin","token":"t","csrf":"c"}"#
        let p = try JSONDecoder().decode(Profile.self, from: Data(old.utf8))
        #expect(p.name == nil)
        #expect(p.id == "srv.example.com:8443")
    }
}
