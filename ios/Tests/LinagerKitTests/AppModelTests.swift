import Foundation
import Testing
@testable import LinagerKit

/// A server that does what the test tells it to.
actor FakeAPI: LinagerAPI {
    var meResult: Result<SessionInfo, LinagerError> = .success(SessionInfo(csrf: "c1", login: "admin"))
    var needsCode = false
    var loginError: LinagerError?
    /// What the sign-in answers (nil: a plain session).
    var loginSession: SessionInfo?
    var dashboardResult: Result<[ServerCard], LinagerError> = .success([])
    var foldersResult: [Folder] = []
    var flags: [String: AgentFlag] = [:]
    private(set) var dashboardCalls = 0
    private(set) var flagsCalls = 0
    private(set) var loggedOut = false
    private(set) var deleted: [String] = []
    private(set) var tokenNow: String? = "tok"
    private var liveContinuation: AsyncThrowingStream<LiveEvent, Error>.Continuation?

    func set(loginSession: SessionInfo? = nil) { self.loginSession = loginSession }

    func set(me: Result<SessionInfo, LinagerError>? = nil, needsCode: Bool? = nil, loginError: LinagerError?? = nil,
             dashboard: Result<[ServerCard], LinagerError>? = nil, folders: [Folder]? = nil, flags: [String: AgentFlag]? = nil) {
        if let me { meResult = me }
        if let needsCode { self.needsCode = needsCode }
        if let loginError { self.loginError = loginError }
        if let dashboard { dashboardResult = dashboard }
        if let folders { foldersResult = folders }
        if let flags { self.flags = flags }
    }

    func login(login: String, password: String, totp: String?) async throws -> SessionInfo {
        if let loginError { throw loginError }
        if needsCode && (totp ?? "").isEmpty { throw LinagerError.totpRequired }
        if needsCode && totp != "123456" { throw LinagerError.invalidCredentials }
        tokenNow = "tok-new"
        return loginSession ?? SessionInfo(csrf: "c2", login: login)
    }

    func me() async throws -> SessionInfo { try meResult.get() }

    func dashboard() async throws -> [ServerCard] {
        dashboardCalls += 1
        return try dashboardResult.get()
    }

    func folders() async throws -> [Folder] { foldersResult }
    var favs: [Favorite] = []
    var webs: [WebResource] = []
    func set(favorites: [Favorite], web: [WebResource]) { favs = favorites; webs = web }
    func favorites() async -> [Favorite] { favs }
    func webResources() async -> [WebResource] { webs }
    func setFavorite(serverID: String, mode: String, on: Bool) async throws {}
    func setWebFavorite(resourceID: Int64, on: Bool) async throws {}
    var keyboardOnServer = KeyboardDoc.empty
    var keyboardRefuses = false
    func keyboard() async throws -> KeyboardDoc { keyboardOnServer }
    func setKeyboard(_ doc: KeyboardDoc) async throws -> KeyboardDoc {
        if keyboardRefuses { throw LinagerError.unreachable("refused") }
        keyboardOnServer = doc
        return doc
    }
    func set(keyboard: KeyboardDoc, refuses: Bool = false) { keyboardOnServer = keyboard; keyboardRefuses = refuses }
    func agentFlags() async -> [String: AgentFlag] {
        flagsCalls += 1
        return flags
    }

    func logout() async {
        loggedOut = true
        tokenNow = nil
    }

    func credentials() async -> Credentials { Credentials(token: tokenNow, csrf: tokenNow == nil ? nil : "c2") }

    func live() async -> AsyncThrowingStream<LiveEvent, Error> {
        AsyncThrowingStream { self.liveContinuation = $0 }
    }

    func openTerminal(serverID: String, cols: Int, rows: Int, user: String?) async throws -> TerminalConnection { throw LinagerError.agentOffline }
    func openAssistant(serverID: String, session: String, resume: String) async throws -> AssistantConnection { throw LinagerError.agentOffline }
    func openDesktop(serverID: String, params: RdpParams, engine: RdpEngine) async throws -> RdpConnection { throw LinagerError.agentOffline }
    func serverDetail(serverID: String) async throws -> ServerDetail { throw LinagerError.agentOffline }
    func history(serverID: String, period: HistoryPeriod) async throws -> History { throw LinagerError.agentOffline }
    func files(serverID: String, path: String) async throws -> FileList { throw LinagerError.agentOffline }
    func downloadFile(serverID: String, path: String) async throws -> URL { throw LinagerError.agentOffline }
    func fileContent(serverID: String, path: String) async throws -> FileContent { throw LinagerError.agentOffline }
    func saveFile(serverID: String, path: String, content: String, mtime: Int64) async throws -> Int64 { throw LinagerError.agentOffline }
    func createFile(serverID: String, path: String) async throws { throw LinagerError.agentOffline }
    func createFolder(serverID: String, path: String) async throws { throw LinagerError.agentOffline }
    func deleteEntry(serverID: String, path: String) async throws { throw LinagerError.agentOffline }
    func renameEntry(serverID: String, path: String, name: String) async throws { throw LinagerError.agentOffline }
    func transferEntry(serverID: String, path: String, to dir: String, move: Bool, mode: TransferMode) async throws { throw LinagerError.agentOffline }
    func compressEntries(serverID: String, dir: String, names: [String], name: String, progress: @escaping @Sendable (Double) -> Void) async throws -> ArchiveResult { throw LinagerError.agentOffline }
    func extractArchive(serverID: String, path: String, into: ExtractInto, mode: ExtractMode, progress: @escaping @Sendable (Double) -> Void) async throws -> ArchiveResult { throw LinagerError.agentOffline }
    func stat(serverID: String, path: String) async throws -> FileStat { throw LinagerError.agentOffline }
    func setPermissions(serverID: String, path: String, mode: String, recursive: Bool) async throws { throw LinagerError.agentOffline }
    func setOwner(serverID: String, path: String, owner: String, group: String, recursive: Bool) async throws { throw LinagerError.agentOffline }
    func uploadFile(serverID: String, to path: String, from file: URL, progress: @escaping @Sendable (Double) -> Void) async throws { throw LinagerError.agentOffline }
    func assistantDropDirs(serverID: String, session: String) async throws -> AssistDropDirs { throw LinagerError.agentOffline }
    func assistantDrop(serverID: String, session: String, folder: AssistDropFolder, batch: String, name: String, from file: URL, progress: @escaping @Sendable (Double) -> Void) async throws -> AssistDropAnswer { throw LinagerError.agentOffline }
    func terminalDropDir(serverID: String, mark: String) async throws -> TermDropDir { throw LinagerError.agentOffline }
    func terminalDrop(serverID: String, mark: String, batch: String, name: String, from file: URL, progress: @escaping @Sendable (Double) -> Void) async throws -> AssistDropAnswer { throw LinagerError.agentOffline }
    func services(serverID: String) async throws -> [ServiceUnit] { throw LinagerError.agentOffline }
    func serviceAction(serverID: String, unit: String, action: ServiceAction, confirm: Bool) async throws { throw LinagerError.agentOffline }
    func processes(serverID: String, sort: ProcessSort, count: Int) async throws -> ProcessList { throw LinagerError.agentOffline }
    func killProcess(serverID: String, pid: Int, signal: String) async throws { throw LinagerError.agentOffline }
    func apt(serverID: String) async throws -> AptList { throw LinagerError.agentOffline }
    func docker(serverID: String) async throws -> DockerInfo { throw LinagerError.agentOffline }
    func dockerAction(serverID: String, containerID: String, action: DockerAction) async throws { throw LinagerError.agentOffline }
    func disk(serverID: String) async throws -> DiskState { throw LinagerError.agentOffline }
    func diskClean(serverID: String, kind: String) async throws -> DiskCleanResult { throw LinagerError.agentOffline }
    func reboot(serverID: String) async throws { throw LinagerError.agentOffline }
    func deleteServer(serverID: String, name: String, uninstall: Bool) async throws { deleted.append(name) }
    func winUpdates(serverID: String) async throws -> WinUpdateList { throw LinagerError.agentOffline }
    func macUpdates(serverID: String, force: Bool) async throws -> MacUpdateList { MacUpdateList() }
    func openStream(serverID: String, stream: ServerStream) async throws -> TerminalConnection { throw LinagerError.agentOffline }
    func assistantSettings(serverID: String) async throws -> AssistSettings { AssistSettings() }
    func setAssistantSettings(serverID: String, _ settings: AssistSettings) async throws {}
    func assistantSettings() async throws -> AssistSettings { throw LinagerError.agentOffline }
    func setAssistantSettings(_ settings: AssistSettings) async throws {}
    func snippets() async throws -> [Snippet] { [] }
    func snippetRan(id: Int64, serverID: String) async {}
    func terminalUsers(serverID: String) async -> [String] { [] }

    /// The stream of the live events is open (events sent before are lost).
    var liveUp: Bool { liveContinuation != nil }

    func emit(_ name: String) { liveContinuation?.yield(LiveEvent(name: name)) }
    func breakStream() { liveContinuation?.finish(throwing: LinagerError.unreachable("gone")); liveContinuation = nil }
}

private let ep = Endpoint(host: "srv.example.com", port: 8443)
private let pin = "SHA256:pinned"
private let cardA = ServerCard(id: "a", name: "web-01", address: "10.0.0.1", online: true, sample: Sample(cpu: 10), folderId: nil)
private let cardB = ServerCard(id: "b", name: "db-01", address: "10.0.0.2", online: true, sample: Sample(cpu: 95), folderId: nil)

@MainActor
private struct Rig {
    let model: AppModel
    let api: FakeAPI
    let store: MemoryProfileStore
    let snaps: MemorySnapshotStore

    init(profile: Profile? = nil, liveDelay: Duration = .milliseconds(30), probe: @escaping @Sendable (Endpoint) async throws -> String = { _ in pin }) {
        api = FakeAPI()
        store = MemoryProfileStore(profile)
        snaps = MemorySnapshotStore()
        let fake = api
        model = AppModel(store: store, snapshots: snaps, makeClient: { _ in fake }, probe: probe,
                         now: { Date(timeIntervalSince1970: 1_000_000) }, liveDelay: liveDelay, retryDelay: .milliseconds(30), waitDelay: .milliseconds(20),
                         keyboardCache: UserDefaults(suiteName: "linager.tests." + UUID().uuidString) ?? .standard)
    }

    /// The persisting of the session runs in a task of its own.
    func settle() async { try? await Task.sleep(for: .milliseconds(80)) }
}

@MainActor
@Suite("AppModel")
struct AppModelTests {
    @Test func firstLaunchAsksForTheServer() async {
        let r = Rig()
        #expect(r.model.screen == .launching)
        await r.model.launch()
        #expect(r.model.screen == .connect)
    }

    @Test func connectingShowsTheFingerprintAndTrustPinsIt() async {
        let r = Rig()
        await r.model.launch()
        await r.model.connect(address: "srv.example.com", port: "8443")
        #expect(r.model.pending == PendingTrust(endpoint: ep, fingerprint: pin))
        #expect(r.store.load() == nil) // nothing is kept before the person confirms
        r.model.trust()
        #expect(r.model.screen == .login)
        #expect(r.store.load()?.fingerprint == pin)
        #expect(r.store.load()?.endpoint == ep)
        #expect(r.model.pending == nil)
    }

    @Test func cancellingTheTrustKeepsNothing() async {
        let r = Rig()
        await r.model.launch()
        await r.model.connect(address: "srv.example.com", port: "8443")
        r.model.cancelTrust()
        #expect(r.model.pending == nil)
        #expect(r.store.load() == nil)
        #expect(r.model.screen == .connect)
    }

    @Test func aBadAddressAndAnUnreachableServerAreReported() async {
        let r = Rig(probe: { _ in throw LinagerError.unreachable("refused") })
        await r.model.launch()
        await r.model.connect(address: "", port: "8443")
        #expect(r.model.connectError == .unreachable("bad address"))
        await r.model.connect(address: "srv.example.com", port: "8443")
        #expect(r.model.connectError == .unreachable("refused"))
        #expect(r.model.pending == nil)
        #expect(!r.model.probing)
    }

    @Test func favoritesAndWebResourcesComeWithTheDashboard() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, token: "tok", csrf: "c1"))
        await r.api.set(dashboard: .success([cardA]))
        await r.api.set(favorites: [Favorite(serverId: "a", mode: "term")], web: [WebResource(id: 7, name: "Grafana", address: "10.0.0.1:3000", serverId: "a")])
        await r.model.launch()
        await r.model.refresh()
        #expect(r.model.favorites == [Favorite(serverId: "a", mode: "term")])
        #expect(r.model.webResources.map(\.name) == ["Grafana"])
    }

    // MARK: the extra keyboard

    private var kbDoc: KeyboardDoc { KeyboardDoc(blocks: [KeyboardBlock(id: "u1", name: "Vim", keys: ["esc", ":", "/", "cc"])], slots: ["u1", "arr", "nav"]) }

    @Test func theKeyboardComesFromTheServerOnceTheDashboardIsLoaded() async throws {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, token: "tok", csrf: "c1"))
        await r.api.set(dashboard: .success([cardA]))
        await r.api.set(keyboard: kbDoc)
        await r.model.launch()
        await r.model.refresh()
        try await Task.sleep(for: .milliseconds(150))
        #expect(r.model.keyboard == kbDoc)
    }

    @Test func aChangeOfTheKeyboardIsShownAndKeptByTheServer() async throws {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, token: "tok", csrf: "c1"))
        await r.api.set(dashboard: .success([cardA]))
        await r.model.launch()
        try await r.model.saveKeyboard(kbDoc)
        #expect(r.model.keyboard == kbDoc)
        #expect(await r.api.keyboardOnServer == kbDoc)
    }

    @Test func aRefusedChangeOfTheKeyboardGoesBack() async throws {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, token: "tok", csrf: "c1"))
        await r.api.set(dashboard: .success([cardA]))
        await r.api.set(keyboard: .empty, refuses: true)
        await r.model.launch()
        await #expect(throws: LinagerError.self) { try await r.model.saveKeyboard(kbDoc) }
        #expect(r.model.keyboard == .empty)
    }

    @Test func aWebResourceIsMarkedAndUnmarkedAtOnce() async throws {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, token: "tok", csrf: "c1"))
        await r.api.set(dashboard: .success([cardA]))
        await r.api.set(favorites: [], web: [WebResource(id: 7, name: "Grafana", serverId: "a")])
        await r.model.launch()
        await r.model.refresh()
        try await r.model.setWebFavorite(resourceID: 7, on: true)
        #expect(r.model.webResources.first?.favorite == true)
        try await r.model.setWebFavorite(resourceID: 7, on: false)
        #expect(r.model.webResources.first?.favorite == false)
    }

    @Test func aMarkIsKeptAtOnceAndTakenOff() async throws {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, token: "tok", csrf: "c1"))
        await r.api.set(dashboard: .success([cardA]))
        await r.model.launch()
        try await r.model.setFavorite(serverID: "a", mode: "rdp", on: true)
        try await r.model.setFavorite(serverID: "a", mode: "rdp", on: true)
        #expect(r.model.favorites == [Favorite(serverId: "a", mode: "rdp")])
        try await r.model.setFavorite(serverID: "a", mode: "rdp", on: false)
        #expect(r.model.favorites.isEmpty)
    }

    @Test func signInShowsTheDashboardAndKeepsTheSession() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(dashboard: .success([cardA, cardB]), folders: [Folder(id: 1, name: "Офис")], flags: ["b": .available])
        await r.model.launch()
        #expect(r.model.screen == .login)
        await r.model.signIn(login: " admin ", password: "x", code: nil)
        #expect(r.model.screen == .dashboard)
        #expect(r.model.cards.map(\.id) == ["a", "b"])
        #expect(r.model.folders.count == 1)
        #expect(r.model.agentFlags == ["b": .available])
        #expect(r.model.session?.login == "admin")
        #expect(!r.model.offline)
        #expect(r.model.updatedAt == Date(timeIntervalSince1970: 1_000_000))
        await r.settle()
        #expect(r.store.load()?.token == "tok-new")
        #expect(r.store.load()?.login == "admin")
        #expect(r.snaps.load(for: ep)?.cards.count == 2)
    }

    @Test func theFlagsOfTheAgentsAreNotAskedForWithEveryRefresh() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(dashboard: .success([cardA, cardB]), flags: ["b": .available])
        await r.model.launch()
        await r.model.signIn(login: "admin", password: "x", code: nil)
        for _ in 0..<5 { await r.model.refresh() }
        #expect(await r.api.dashboardCalls == 6)
        #expect(await r.api.flagsCalls == 1)
        #expect(r.model.agentFlags == ["b": .available])
    }

    @Test func anOperatorNeverAsksForTheFlagsOfTheAgents() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(dashboard: .success([cardA]))
        await r.api.set(loginSession: SessionInfo(csrf: "c2", login: "ops", role: "operator"))
        await r.model.launch()
        await r.model.signIn(login: "ops", password: "x", code: nil)
        await r.model.refresh()
        #expect(r.model.screen == .dashboard)
        #expect(await r.api.flagsCalls == 0)
        #expect(r.model.agentFlags.isEmpty)
    }

    @Test func theSecondStepAsksForTheCodeAndAWrongCodeIsAnError() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(needsCode: true)
        await r.model.launch()
        await r.model.signIn(login: "admin", password: "x", code: nil)
        #expect(r.model.needsCode)
        #expect(r.model.screen == .login)
        #expect(r.model.loginError == nil)
        await r.model.signIn(login: "admin", password: "x", code: "000000")
        #expect(r.model.loginError == .invalidCredentials)
        #expect(r.model.needsCode)
        await r.model.signIn(login: "admin", password: "x", code: "123456")
        #expect(r.model.screen == .dashboard)
        #expect(!r.model.needsCode)
        r.model.restartLogin()
        #expect(r.model.loginError == nil)
    }

    @Test func aWrongPasswordStaysOnTheLoginScreen() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(loginError: .invalidCredentials)
        await r.model.launch()
        await r.model.signIn(login: "admin", password: "bad", code: nil)
        #expect(r.model.screen == .login)
        #expect(r.model.loginError == .invalidCredentials)
        #expect(!r.model.signingIn)
    }

    @Test func aSavedSessionOpensTheDashboardAtOnce() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        await r.api.set(dashboard: .success([cardA]))
        await r.model.launch()
        #expect(r.model.screen == .dashboard)
        #expect(r.model.cards.map(\.id) == ["a"])
        #expect(r.model.rememberedLogin == "admin")
        #expect(!r.model.loading)
    }

    @Test func anEndedSessionAsksForTheSignInAgainOnTheSameServer() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "old", csrf: "c"))
        await r.api.set(me: .failure(.unauthorized))
        await r.model.launch()
        #expect(r.model.screen == .login)
        #expect(r.store.load()?.token == nil)
        #expect(r.store.load()?.fingerprint == pin) // the pin stays
        #expect(r.model.rememberedLogin == "admin")
    }

    @Test func whenTheServerIsDownTheLastDashboardIsShownAsOffline() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        r.snaps.save(DashboardSnapshot(endpoint: ep, savedAt: Date(timeIntervalSince1970: 500), cards: [cardA, cardB], folders: []))
        await r.api.set(me: .failure(.unreachable("down")))
        await r.model.launch()
        #expect(r.model.screen == .dashboard)
        #expect(r.model.offline)
        #expect(r.model.cards.count == 2)
        #expect(r.model.updatedAt == Date(timeIntervalSince1970: 500))
    }

    @Test func aFailedRefreshKeepsTheCardsAndASuccessfulOneClearsTheFlag() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        await r.api.set(dashboard: .success([cardA]))
        await r.model.launch()
        await r.api.set(dashboard: .failure(.unreachable("down")))
        await r.model.refresh()
        #expect(r.model.offline)
        #expect(r.model.cards.map(\.id) == ["a"])
        await r.api.set(dashboard: .success([cardA, cardB]))
        await r.model.refresh()
        #expect(!r.model.offline)
        #expect(r.model.cards.count == 2)
    }

    @Test func aSessionThatEndsDuringARefreshSendsThePersonToTheSignIn() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        await r.api.set(dashboard: .success([cardA]))
        await r.model.launch()
        await r.api.set(dashboard: .failure(.unauthorized))
        await r.model.refresh()
        #expect(r.model.screen == .login)
        #expect(r.store.load()?.token == nil)
    }

    @Test func aChangedCertificateIsReportedAndCanBeAccepted() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        await r.api.set(dashboard: .success([cardA]))
        await r.model.launch()
        await r.api.set(dashboard: .failure(.pinMismatch(seen: "SHA256:new")))
        await r.model.refresh()
        #expect(r.model.pinProblem == PinProblem(pinned: pin, seen: "SHA256:new"))
        #expect(r.model.screen == .dashboard)
        #expect(r.store.load()?.fingerprint == pin) // nothing changes by itself
        await r.api.set(dashboard: .success([cardA, cardB]))
        r.model.acceptNewCertificate()
        #expect(r.store.load()?.fingerprint == "SHA256:new")
        #expect(r.model.pinProblem == nil)
        #expect(r.store.load()?.token == "tok") // the session stays
    }

    @Test func signOutKeepsTheServerAndForgettingErasesIt() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        await r.api.set(dashboard: .success([cardA]))
        await r.model.launch()
        await r.model.signOut()
        #expect(await r.api.loggedOut)
        #expect(r.model.screen == .login)
        #expect(r.model.cards.isEmpty)
        #expect(r.store.load()?.token == nil)
        #expect(r.store.load()?.fingerprint == pin)
        #expect(r.snaps.load(for: ep) == nil)

        await r.model.forgetServer()
        #expect(r.model.screen == .connect)
        #expect(r.store.load() == nil)
        #expect(r.model.endpoint == nil)
    }

    @Test func manyLiveEventsMakeOneRefresh() async throws {
        // the pause before the refresh is long, so that all the events come within it however busy the machine is
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"), liveDelay: .milliseconds(500))
        await r.api.set(dashboard: .success([cardA]))
        await r.model.launch()
        let before = await r.api.dashboardCalls
        r.model.startLive()
        // the first refresh and the stream are up (a busy machine may take long: wait for the stream itself, not for a fixed time)
        for _ in 0..<250 where !(await r.api.liveUp) { try await Task.sleep(for: .milliseconds(20)) }
        #expect(await r.api.liveUp)
        let afterStart = await r.api.dashboardCalls
        #expect(afterStart == before + 1)
        for _ in 0..<20 { await r.api.emit("metrics") }
        try await Task.sleep(for: .milliseconds(1500))
        // twenty events are one refresh; on a runner that is very slow the events may spread over two pauses, and that is two: never twenty
        let refreshes = await r.api.dashboardCalls - afterStart
        #expect((1...3).contains(refreshes), "\(refreshes) refreshes for 20 events")
        r.model.stopLive()
    }

    @Test func aBrokenStreamIsOpenedAgain() async throws {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        await r.api.set(dashboard: .success([cardA]))
        await r.model.launch()
        r.model.startLive()
        // wait for the things themselves, not for a fixed time: a busy machine (a runner of CI) may take long
        for _ in 0..<250 where !(await r.api.liveUp) { try await Task.sleep(for: .milliseconds(20)) }
        #expect(await r.api.liveUp)
        let before = await r.api.dashboardCalls
        await r.api.breakStream()
        #expect(!(await r.api.liveUp))
        // it comes back: the stream is open again and the dashboard is asked for again
        for _ in 0..<250 where !(await r.api.liveUp) { try await Task.sleep(for: .milliseconds(20)) }
        #expect(await r.api.liveUp)
        #expect(await r.api.dashboardCalls > before)
        r.model.stopLive()
    }
}

@MainActor
@Suite("AppModel, rights that change")
struct AppModelRightsTests {
    @Test func theEventOfAccessAsksWhoIsSignedInAgain() async throws {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "ops", token: "tok", csrf: "c"))
        await r.api.set(me: .success(SessionInfo(csrf: "c", login: "ops", role: "operator", modules: ["terminal"])), dashboard: .success([cardA]))
        await r.model.launch()
        r.model.startLive()
        for _ in 0..<250 where !(await r.api.liveUp) { try await Task.sleep(for: .milliseconds(20)) }
        #expect(r.model.session?.can("files") == false && r.model.listsRead)
        await r.api.set(me: .success(SessionInfo(csrf: "c", login: "ops", role: "operator", modules: ["terminal", "files"], devices: false)))
        await r.api.emit("access")
        for _ in 0..<250 where r.model.session?.can("files") != true { try await Task.sleep(for: .milliseconds(20)) }
        #expect(r.model.session?.can("files") == true && !r.model.hasDevices)
        r.model.stopLive()
    }
}

// MARK: a device that waits for the approval

private let waitingInfo = SessionInfo(csrf: "c2", login: "admin", device: DeviceState(confirm: true, id: 7, status: "pending"))
private let approvedInfo = SessionInfo(csrf: "c2", login: "admin", device: DeviceState(confirm: true, id: 7, status: "approved"))

@MainActor
@Suite("AppModel, a device that waits")
struct AppModelDeviceTests {
    private func waitUntil(_ what: @MainActor () -> Bool) async {
        for _ in 0..<100 where !what() { try? await Task.sleep(for: .milliseconds(20)) }
    }

    @Test func aSignInOfADeviceThatWaitsShowsTheWaitingScreenAndGoesOnWhenApproved() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(loginSession: waitingInfo)
        await r.api.set(me: .success(waitingInfo), dashboard: .success([cardA]))
        await r.model.launch()
        #expect(r.model.screen == .login)
        await r.model.signIn(login: "admin", password: "secret", code: nil)
        #expect(r.model.screen == .waiting)
        #expect(await r.api.dashboardCalls == 0) // nothing of the dashboard is asked for while it waits
        try? await Task.sleep(for: .milliseconds(80))
        #expect(r.model.screen == .waiting)
        // an administrator approves
        await r.api.set(me: .success(approvedInfo))
        await waitUntil { r.model.screen == .dashboard }
        #expect(r.model.screen == .dashboard)
        await waitUntil { r.model.cards.count == 1 }
        #expect(r.model.cards == [cardA])
        #expect(r.model.session?.isWaiting == false)
    }

    @Test func aRefusalSendsTheDeviceBackToTheSignInAndSaysWhy() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(loginSession: waitingInfo)
        await r.api.set(me: .success(waitingInfo))
        await r.model.launch()
        await r.model.signIn(login: "admin", password: "secret", code: nil)
        #expect(r.model.screen == .waiting)
        await r.api.set(me: .failure(.deviceDenied))
        await waitUntil { r.model.screen == .login }
        #expect(r.model.screen == .login)
        #expect(r.model.loginError == .deviceDenied)
        #expect(r.model.session == nil)
    }

    @Test func aRemovedDeviceIsSignedOut() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(loginSession: waitingInfo)
        await r.api.set(me: .success(waitingInfo))
        await r.model.launch()
        await r.model.signIn(login: "admin", password: "secret", code: nil)
        await r.api.set(me: .failure(.unauthorized))
        await waitUntil { r.model.screen == .login }
        #expect(r.model.screen == .login && r.model.loginError == .unauthorized)
        #expect(r.store.load()?.token == nil)
    }

    @Test func aBrokenConnectionWhileWaitingIsToldAndTriedAgain() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(loginSession: waitingInfo)
        await r.api.set(me: .success(waitingInfo))
        await r.model.launch()
        await r.model.signIn(login: "admin", password: "secret", code: nil)
        await r.api.set(me: .failure(.unreachable("gone")))
        await waitUntil { r.model.waitingOffline }
        #expect(r.model.waitingOffline && r.model.screen == .waiting)
        await r.api.set(me: .success(waitingInfo))
        await waitUntil { !r.model.waitingOffline }
        #expect(!r.model.waitingOffline && r.model.screen == .waiting)
    }

    @Test func signingOutWhileWaitingEndsTheWaiting() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(loginSession: waitingInfo)
        await r.api.set(me: .success(waitingInfo))
        await r.model.launch()
        await r.model.signIn(login: "admin", password: "secret", code: nil)
        await r.model.signOut()
        #expect(r.model.screen == .login)
        #expect(await r.api.loggedOut)
        // it does not come back to life: approved later changes nothing
        await r.api.set(me: .success(approvedInfo))
        try? await Task.sleep(for: .milliseconds(100))
        #expect(r.model.screen == .login)
    }

    @Test func aSavedSessionOfADeviceThatWaitsOpensTheWaitingScreen() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        await r.api.set(me: .success(waitingInfo))
        await r.model.launch()
        #expect(r.model.screen == .waiting)
        #expect(await r.api.dashboardCalls == 0)
    }

    @Test func theServerThatSaysApprovalPendingToTheDashboardPutsTheDeviceToWaiting() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        await r.api.set(me: .success(approvedInfo), dashboard: .failure(.approvalPending))
        await r.model.launch()
        #expect(r.model.screen == .waiting)
    }

    @Test func aRefusedDeviceFoundWhileTheDashboardIsOpenIsSignedOut() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin, login: "admin", token: "tok", csrf: "c"))
        await r.api.set(me: .success(approvedInfo), dashboard: .failure(.deviceDenied))
        await r.model.launch()
        #expect(r.model.screen == .login && r.model.loginError == .deviceDenied)
    }

    @Test func aRefusedDeviceIsToldSoAtTheSignIn() async {
        let r = Rig(profile: Profile(endpoint: ep, fingerprint: pin))
        await r.api.set(loginError: .deviceDenied)
        await r.model.launch()
        await r.model.signIn(login: "admin", password: "secret", code: nil)
        #expect(r.model.screen == .login && r.model.loginError == .deviceDenied)
    }
}
