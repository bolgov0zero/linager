import Foundation
import Observation

/// What is certain about a certificate that changed: the pinned one and the one the server shows now.
public struct PinProblem: Equatable, Sendable {
    public let pinned: String
    public let seen: String?
}

/// A server whose certificate has been read and waits for the person to confirm it.
public struct PendingTrust: Equatable, Sendable, Identifiable {
    public let endpoint: Endpoint
    public let fingerprint: String
    public var id: String { endpoint.display + fingerprint }
}

/// A server of the phone as the list of the servers shows it.
public struct ServerEntry: Identifiable, Equatable, Sendable {
    public let id: String
    /// The name the server gave itself, else its host.
    public let title: String
    /// "host:port".
    public let address: String
    /// No session: the sign-in is needed to open it.
    public let needsLogin: Bool
    /// The server that is open now.
    public let isCurrent: Bool
    public let login: String?
}

/// What the person is told after a change of the servers; the screen words it (it is shown when the main screen is there).
public enum ServerNotice: Equatable, Sendable {
    /// A server was opened (chosen, or added and signed in to).
    case opened(String)
    /// The address that was typed is a server that is already there: it was opened.
    case exists(String)
    /// A server was forgotten; `opened` is the one the application moved to (nil: the forgotten one was not open).
    case forgotten(String, opened: String?)
    case signedOut(String)
}

/// The state of the whole application: which screen, what the server said last, what to show when it does not answer. The
/// screens only read it and call its methods.
@MainActor
@Observable
public final class AppModel {
    public enum Screen: Equatable, Sendable {
        case launching, connect, login, waiting, dashboard
    }

    // MARK: what the screens read

    public private(set) var screen: Screen = .launching
    public private(set) var endpoint: Endpoint?
    public private(set) var fingerprint: String?
    public private(set) var session: SessionInfo?

    // connect
    public private(set) var probing = false
    public private(set) var connectError: LinagerError?
    public private(set) var pending: PendingTrust?

    // login
    public private(set) var signingIn = false
    public private(set) var needsCode = false
    public private(set) var loginError: LinagerError?
    public private(set) var rememberedLogin: String?

    // waiting for the approval of this device
    /// The server cannot be asked while the device waits (the screen says so; it asks again by itself).
    public private(set) var waitingOffline = false

    // dashboard
    public private(set) var cards: [ServerCard] = []
    public private(set) var folders: [Folder] = []
    public private(set) var agentFlags: [String: AgentFlag] = [:]
    /// The records of the console that were marked, and the web resources of this account (both are extras: a server that does not have them leaves them empty).
    public private(set) var favorites: [Favorite] = []
    public private(set) var webResources: [WebResource] = []
    /// The computers of Quick Support that are connected now, by name.
    public private(set) var quickSupport: [QSComputer] = []
    /// The computers of Quick Support the person has looked at in the console: the mark blinks for the others.
    public private(set) var quickSupportSeen: Set<String> = []

    /// A computer connected since the list was last on the screen.
    public var quickSupportUnseen: Bool { quickSupport.contains { !quickSupportSeen.contains($0.id) } }

    /// The list of Quick Support is on the screen now.
    public func markQuickSupportSeen() {
        if quickSupportUnseen { quickSupportSeen = Set(quickSupport.map(\.id)) }
    }
    /// The extra keyboard of the account: what the server keeps, or its last copy while the server is out of reach.
    public private(set) var keyboard: KeyboardDoc = .empty
    private var keyboardLoaded = false
    /// Where the last copy of the keyboard is kept (the defaults of the phone; a test brings its own).
    private let keyboardCache: UserDefaults
    /// True until the first answer (or the first failure) of the dashboard.
    public private(set) var loading = false
    /// The lists have been read from the server since the sign-in: an empty one is really empty.
    public private(set) var listsRead = false
    /// The server cannot be reached: what is shown comes from the last answer.
    public private(set) var offline = false
    /// When the data on the screen was received.
    public private(set) var updatedAt: Date?
    public private(set) var pinProblem: PinProblem?

    // the servers of the phone
    /// Every server the phone knows, in the order they were added.
    public private(set) var servers: [ServerEntry] = []
    /// The change of the servers the person has not been told of yet.
    public var notice: ServerNotice?

    // MARK: dependencies

    private let store: ProfileStore
    private let snapshots: SnapshotStore
    private let makeClient: @Sendable (Profile) -> any LinagerAPI
    private let probe: @Sendable (Endpoint) async throws -> String
    private let now: @Sendable () -> Date
    /// How long to wait after a live event before the dashboard is asked again (a server sends one per server every few seconds).
    private let liveDelay: Duration
    private let retryDelay: Duration
    /// How often a device that waits for the approval asks whether it was approved.
    private let waitDelay: Duration
    private let deviceTokens: any DeviceTokenStore

    /// How often the flags of the agents are asked for again (the desktop application asks every 30 seconds too).
    private let flagsEvery: Duration
    private var flagsAt: ContinuousClock.Instant?

    private var client: (any LinagerAPI)?
    /// Grows with every change of the server that is open: an answer of an earlier one is thrown away.
    private var epoch = 0
    private var refreshEpoch = -1
    /// The server that was open when "add a server" began: the way back leads to it.
    private var previousID: String?
    private var liveTask: Task<Void, Never>?
    private var refreshTask: Task<Void, Never>?
    private var waitTask: Task<Void, Never>?

    public init(store: ProfileStore = KeychainProfileStore(),
                snapshots: SnapshotStore = FileSnapshotStore(),
                deviceTokens: any DeviceTokenStore = KeychainDeviceTokenStore(),
                clientInfo: ClientInfo = .current,
                makeClient: (@Sendable (Profile) -> any LinagerAPI)? = nil,
                probe: @escaping @Sendable (Endpoint) async throws -> String = { try await Probe.fingerprint(of: $0) },
                now: @escaping @Sendable () -> Date = Date.init,
                liveDelay: Duration = .seconds(1),
                retryDelay: Duration = .seconds(3),
                waitDelay: Duration = .seconds(3),
                flagsEvery: Duration = .seconds(30),
                keyboardCache: UserDefaults = .standard) {
        self.keyboardCache = keyboardCache
        self.flagsEvery = flagsEvery
        self.store = store
        self.snapshots = snapshots
        self.deviceTokens = deviceTokens
        self.waitDelay = waitDelay
        // every request of the client carries the device: this phone's secret token for this server, and what it says about itself
        self.makeClient = makeClient ?? { profile in
            LinagerClient(endpoint: profile.endpoint, fingerprint: profile.fingerprint, credentials: profile.credentials,
                          device: DeviceIdentity(token: deviceTokens.token(for: profile.endpoint), info: clientInfo),
                          moved: { fingerprint in
                              // the server replaced its certificate: the new one is pinned from now on
                              guard var p = store.load(), p.endpoint == profile.endpoint else { return }
                              p.fingerprint = fingerprint
                              store.save(p)
                          })
        }
        self.probe = probe
        self.now = now
        self.liveDelay = liveDelay
        self.retryDelay = retryDelay
    }

    // MARK: start

    /// The first thing at the launch: the saved server and session, or the connect screen.
    public func launch() async {
        if store.load() == nil, let first = store.all().first { store.select(first.id) }
        guard let profile = store.load() else {
            reloadServers()
            screen = .connect
            return
        }
        await open(profile)
    }

    /// Opens a server whose profile is the open one of the store: the sign-in when it has no session, else the dashboard.
    private func open(_ profile: Profile) async {
        adopt(profile)
        guard profile.token != nil else {
            screen = .login
            return
        }
        if let snap = snapshots.load(for: profile.endpoint) {
            cards = snap.cards
            folders = snap.folders
            updatedAt = snap.savedAt
        }
        screen = .dashboard
        loading = cards.isEmpty
        guard let client else { return }
        let mine = epoch
        do {
            let info = try await client.me()
            guard mine == epoch else { return }
            session = info
            persist(from: client)
            if info.isWaiting {
                loading = false
                becomeWaiting()
                return
            }
            await refresh()
        } catch let e as LinagerError {
            guard mine == epoch else { return }
            loading = false
            switch e {
            case .unauthorized: endSession()
            default: handle(e)
            }
        } catch {
            if mine == epoch { loading = false }
        }
    }

    private func adopt(_ profile: Profile) {
        endpoint = profile.endpoint
        fingerprint = profile.fingerprint
        rememberedLogin = profile.login
        client = makeClient(profile)
        epoch += 1
        reloadServers()
    }

    /// Reads the servers of the store again, for the lists that show them.
    private func reloadServers() {
        let open = endpoint.map { "\($0.host):\($0.port)" }
        servers = store.all().map { p in
            ServerEntry(id: p.id, title: p.title, address: p.endpoint.display, needsLogin: p.token == nil, isCurrent: p.id == open, login: p.login)
        }
    }

    // MARK: connect

    /// Reads the certificate of the server and asks the person to confirm it.
    public func connect(address: String, port: String) async {
        connectError = nil
        guard let ep = Endpoint.parse(address: address, port: port) else {
            connectError = .unreachable("bad address")
            return
        }
        if let known = store.all().first(where: { $0.endpoint == ep }) {
            // the same address is the same server: it is opened, not added twice
            await switchServer(to: known.id, notice: .exists(known.title))
            return
        }
        probing = true
        defer { probing = false }
        do {
            let fp = try await probe(ep)
            pending = PendingTrust(endpoint: ep, fingerprint: fp)
        } catch let e as LinagerError {
            connectError = e
        } catch {
            connectError = .unreachable(error.localizedDescription)
        }
    }

    public func cancelTrust() { pending = nil }

    /// The person compared the fingerprint and trusts it: it is pinned and the sign-in follows.
    public func trust() {
        guard let p = pending else { return }
        pending = nil
        let profile = Profile(endpoint: p.endpoint, fingerprint: p.fingerprint)
        store.save(profile)
        adopt(profile)
        resetState()
        screen = .login
    }

    // MARK: sign-in

    public func signIn(login: String, password: String, code: String?) async {
        guard let client else { return }
        loginError = nil
        signingIn = true
        defer { signingIn = false }
        let typed = login.trimmingCharacters(in: .whitespacesAndNewlines)
        let cleanCode = code?.trimmingCharacters(in: .whitespacesAndNewlines)
        do {
            let info = try await client.login(login: typed, password: password, totp: (cleanCode?.isEmpty ?? true) ? nil : cleanCode)
            session = info
            needsCode = false
            rememberedLogin = info.login
            persist(from: client, login: info.login)
            if info.isWaiting {
                // signed in, but an administrator has not approved this device: it may only wait and sign out
                becomeWaiting()
                return
            }
            previousID = nil
            if servers.count > 1, let title = store.load()?.title { notice = .opened(title) }
            screen = .dashboard
            loading = true
            await refresh()
        } catch LinagerError.totpRequired {
            needsCode = true
        } catch let e as LinagerError {
            if case .pinMismatch(let seen) = e { pinProblem = PinProblem(pinned: fingerprint ?? "", seen: seen) }
            loginError = e
        } catch {
            loginError = .unreachable(error.localizedDescription)
        }
    }

    /// Back from the second step to the password.
    public func restartLogin() {
        needsCode = false
        loginError = nil
    }

    // MARK: dashboard

    /// Asks the server for the dashboard. Several callers at once share one request.
    public func refresh() async {
        if let t = refreshTask, refreshEpoch == epoch {
            await t.value
            return
        }
        let t = Task { [weak self] in
            guard let self else { return }
            await self.load()
        }
        refreshTask = t
        refreshEpoch = epoch
        let mine = epoch
        await t.value
        if refreshEpoch == mine { refreshTask = nil }
    }

    private func load() async {
        guard let client, let endpoint else { return }
        let mine = epoch
        do {
            // the flags of the agents (an update is available) change rarely and only an administrator may ask for them: they are asked for
            // now and then, not with every live event
            let askFlags = flagsDue()
            async let c = client.dashboard()
            async let f = client.folders()
            async let a: [String: AgentFlag]? = askFlags ? await client.agentFlags() : nil
            async let fav = client.favorites()
            async let web = client.webResources()
            async let qs = client.quickSupport()
            let (newCards, newFolders, flags) = try await (c, f, a)
            // the person moved to another server meanwhile: this answer is of the one they left
            guard mine == epoch else { return }
            cards = newCards
            folders = newFolders
            let (favs, webs, qsList) = await (fav, web, qs)
            guard mine == epoch else { return }
            favorites = favs
            webResources = webs
            quickSupport = qsList
            // one that left and comes back is new again
            quickSupportSeen.formIntersection(quickSupport.map(\.id))
            if !keyboardLoaded {
                keyboardLoaded = true
                Task { await self.loadKeyboard() }
            }
            if let flags {
                agentFlags = flags
                flagsAt = ContinuousClock.now
            }
            offline = false
            pinProblem = nil
            loading = false
            listsRead = true
            let stamp = now()
            updatedAt = stamp
            snapshots.save(DashboardSnapshot(endpoint: endpoint, savedAt: stamp, cards: newCards, folders: newFolders))
            persist(from: client)
        } catch let e as LinagerError {
            guard mine == epoch else { return }
            loading = false
            handle(e)
        } catch {
            guard mine == epoch else { return }
            loading = false
            offline = true
        }
    }

    private func flagsDue() -> Bool {
        guard session?.role == "admin" else { return false }
        guard let at = flagsAt else { return true }
        return ContinuousClock.now - at >= flagsEvery
    }

    private func handle(_ e: LinagerError) {
        switch e {
        case .unreachable, .server, .badResponse, .rateLimited: offline = true
        case .pinMismatch(let seen):
            // the stream and the refreshes would only try again and again against a certificate that is not trusted
            offline = true
            stopLive()
            let problem = PinProblem(pinned: fingerprint ?? "", seen: seen)
            if problem != dismissedPin { pinProblem = problem }
        case .unauthorized: endSession()
        case .approvalPending: becomeWaiting()
        case .deviceDenied: endSession(.deviceDenied)
        case .deviceRequired: endSession(.deviceRequired)
        case .accessDenied: offline = true
        case .invalidCredentials, .totpRequired, .twoFactorSetupRequired, .noPermission, .agentOffline,
             .fileChanged, .exists, .confirmRequired, .tooLarge, .notText, .notFound: break
        }
    }

    /// The server no longer knows the session: the sign-in again, on the same server. `notice` is why, when the sign-in screen should say it
    /// (an administrator refused or removed this device).
    private func endSession(_ notice: LinagerError? = nil) {
        stopLive()
        stopWaiting()
        flagsAt = nil
        if var p = store.load() {
            p.token = nil
            p.csrf = nil
            store.save(p)
            adopt(p)
        }
        session = nil
        listsRead = false
        keyboardLoaded = false
        screen = .login
        loginError = notice
    }

    // MARK: waiting for the approval of the device

    private func becomeWaiting() {
        guard screen != .waiting else { return }
        stopLive()
        screen = .waiting
        startWaiting()
    }

    /// Asks "who am I" every few seconds (the one thing a device that waits may ask) until the answer says the device is approved.
    private func startWaiting() {
        waitTask?.cancel()
        waitTask = Task { [weak self] in
            while !Task.isCancelled {
                guard let self, let client = self.client else { return }
                do {
                    let info = try await client.me()
                    if Task.isCancelled { return }
                    self.waitingOffline = false
                    if !info.isWaiting {
                        self.session = info
                        self.persist(from: client)
                        self.waitTask = nil
                        self.screen = .dashboard
                        self.loading = true
                        await self.refresh()
                        return
                    }
                } catch LinagerError.deviceDenied {
                    if !Task.isCancelled { self.endSession(.deviceDenied) }
                    return
                } catch LinagerError.unauthorized {
                    // an administrator removed the device (and with it the session)
                    if !Task.isCancelled { self.endSession(.unauthorized) }
                    return
                } catch {
                    if Task.isCancelled { return }
                    self.waitingOffline = true
                }
                try? await Task.sleep(for: self.waitDelay)
            }
        }
    }

    private func stopWaiting() {
        waitTask?.cancel()
        waitTask = nil
        waitingOffline = false
    }

    // MARK: live

    /// The stream of live events, while the dashboard is on the screen: every event asks for the dashboard again, after a short
    /// pause so that the many events of a busy server make one request. A broken stream is opened again after a pause.
    public func startLive() {
        guard liveTask == nil, screen == .dashboard else { return }
        liveTask = Task { [weak self] in
            while !Task.isCancelled {
                guard let self, let client = self.client else { return }
                await self.readSession() // the rights may have changed while the stream was not open
                await self.refresh() // catches up after a pause or a broken stream
                do {
                    for try await event in await client.live() {
                        // an administrator changed the role or the access of this account
                        if event.name == "access" { await self.readSession() }
                        self.liveEvent()
                    }
                } catch let e as LinagerError {
                    if !Task.isCancelled { self.handle(e) }
                } catch {
                    if !Task.isCancelled { self.offline = true }
                }
                if Task.isCancelled { return }
                try? await Task.sleep(for: self.retryDelay)
            }
        }
    }

    /// Asks who is signed in again, so that what is offered follows the rights without a restart. A failure is left to the next call.
    private func readSession() async {
        guard let client, session != nil, let info = try? await client.me(), !info.isWaiting, info != session else { return }
        session = info
    }

    private var liveScheduled = false

    private func liveEvent() {
        guard !liveScheduled else { return }
        liveScheduled = true
        let delay = liveDelay
        Task { [weak self] in
            try? await Task.sleep(for: delay)
            guard let self else { return }
            self.liveScheduled = false
            await self.refresh()
        }
    }

    public func stopLive() {
        liveTask?.cancel()
        liveTask = nil
    }

    // MARK: terminal

    /// Whether the account may open a terminal (an administrator, or an operator who was given that module).
    public var canUseTerminal: Bool { session?.canUseTerminal ?? false }

    /// Opens a shell on a server. A session that has ended or a certificate that changed is dealt with here, as for every other call.
    public func openTerminal(serverID: String, cols: Int, rows: Int, user: String? = nil) async throws -> TerminalConnection {
        guard let client else { throw LinagerError.unauthorized }
        do {
            return try await client.openTerminal(serverID: serverID, cols: cols, rows: rows, user: user)
        } catch let e as LinagerError {
            switch e {
            case .unauthorized, .pinMismatch, .approvalPending, .deviceDenied: handle(e)
            default: break
            }
            throw e
        }
    }

    /// Whether the account may open the Assistant (an administrator, or an operator who was given that module).
    public var canUseAssistant: Bool { session?.canUseAssistant ?? false }

    /// The right "Quick Support" (an administrator has it).
    public var canUseQuickSupport: Bool { session?.can(UserAccess.quickSupportModule) ?? false }

    public func openAssistant(serverID: String, session: String = "console", resume: String = "") async throws -> AssistantConnection {
        guard let client else { throw LinagerError.unauthorized }
        do {
            return try await client.openAssistant(serverID: serverID, session: session, resume: resume)
        } catch let e as LinagerError {
            switch e {
            case .unauthorized, .pinMismatch, .approvalPending, .deviceDenied: handle(e)
            default: break
            }
            throw e
        }
    }

    /// Whether the account may open the remote desktop (an administrator, or an operator who was given that module).
    public var canUseDesktop: Bool { session?.canUseDesktop ?? false }

    /// The Devices section and the pages of the devices.
    public var hasDevices: Bool { session?.hasDevices ?? true }

    public func openDesktop(serverID: String, params: RdpParams, engine: RdpEngine) async throws -> RdpConnection {
        guard let client else { throw LinagerError.unauthorized }
        do {
            return try await client.openDesktop(serverID: serverID, params: params, engine: engine)
        } catch let e as LinagerError {
            switch e {
            case .unauthorized, .pinMismatch, .approvalPending, .deviceDenied: handle(e)
            default: break
            }
            throw e
        }
    }

    // MARK: the page of a server

    /// Runs a call of the page of a server: a session that has ended or a certificate that changed is handled like anywhere else.
    func page<T>(_ call: (any LinagerAPI) async throws -> T) async throws -> T {
        guard let client else { throw LinagerError.unauthorized }
        do {
            return try await call(client)
        } catch let e as LinagerError {
            switch e {
            case .unauthorized, .pinMismatch, .approvalPending, .deviceDenied: handle(e)
            default: break
            }
            throw e
        }
    }

    public func serverDetail(serverID: String) async throws -> ServerDetail { try await page { try await $0.serverDetail(serverID: serverID) } }
    public func history(serverID: String, period: HistoryPeriod) async throws -> History { try await page { try await $0.history(serverID: serverID, period: period) } }
    public func files(serverID: String, path: String) async throws -> FileList { try await page { try await $0.files(serverID: serverID, path: path) } }
    public func downloadFile(serverID: String, path: String) async throws -> URL { try await page { try await $0.downloadFile(serverID: serverID, path: path) } }
    public func fileContent(serverID: String, path: String) async throws -> FileContent { try await page { try await $0.fileContent(serverID: serverID, path: path) } }
    public func saveFile(serverID: String, path: String, content: String, mtime: Int64) async throws -> Int64 { try await page { try await $0.saveFile(serverID: serverID, path: path, content: content, mtime: mtime) } }
    public func createFile(serverID: String, path: String) async throws { try await page { try await $0.createFile(serverID: serverID, path: path) } }
    public func createFolder(serverID: String, path: String) async throws { try await page { try await $0.createFolder(serverID: serverID, path: path) } }
    public func deleteEntry(serverID: String, path: String) async throws { try await page { try await $0.deleteEntry(serverID: serverID, path: path) } }
    public func renameEntry(serverID: String, path: String, name: String) async throws { try await page { try await $0.renameEntry(serverID: serverID, path: path, name: name) } }
    public func transferEntry(serverID: String, path: String, to dir: String, move: Bool, mode: TransferMode) async throws { try await page { try await $0.transferEntry(serverID: serverID, path: path, to: dir, move: move, mode: mode) } }
    public func compressEntries(serverID: String, dir: String, names: [String], name: String, progress: @escaping @Sendable (Double) -> Void) async throws -> ArchiveResult { try await page { try await $0.compressEntries(serverID: serverID, dir: dir, names: names, name: name, progress: progress) } }
    public func extractArchive(serverID: String, path: String, into: ExtractInto, mode: ExtractMode, progress: @escaping @Sendable (Double) -> Void) async throws -> ArchiveResult { try await page { try await $0.extractArchive(serverID: serverID, path: path, into: into, mode: mode, progress: progress) } }
    public func stat(serverID: String, path: String) async throws -> FileStat { try await page { try await $0.stat(serverID: serverID, path: path) } }
    public func setPermissions(serverID: String, path: String, mode: String, recursive: Bool) async throws { try await page { try await $0.setPermissions(serverID: serverID, path: path, mode: mode, recursive: recursive) } }
    public func setOwner(serverID: String, path: String, owner: String, group: String, recursive: Bool) async throws { try await page { try await $0.setOwner(serverID: serverID, path: path, owner: owner, group: group, recursive: recursive) } }
    public func uploadFile(serverID: String, to path: String, from file: URL, progress: @escaping @Sendable (Double) -> Void) async throws { try await page { try await $0.uploadFile(serverID: serverID, to: path, from: file, progress: progress) } }

    public func assistantDropDirs(serverID: String, session: String) async throws -> AssistDropDirs { try await page { try await $0.assistantDropDirs(serverID: serverID, session: session) } }
    public func assistantDrop(serverID: String, session: String, folder: AssistDropFolder, batch: String, name: String, from file: URL, progress: @escaping @Sendable (Double) -> Void) async throws -> AssistDropAnswer {
        try await page { try await $0.assistantDrop(serverID: serverID, session: session, folder: folder, batch: batch, name: name, from: file, progress: progress) }
    }

    public func terminalDropDir(serverID: String, mark: String) async throws -> TermDropDir { try await page { try await $0.terminalDropDir(serverID: serverID, mark: mark) } }
    public func terminalDrop(serverID: String, mark: String, batch: String, name: String, from file: URL, progress: @escaping @Sendable (Double) -> Void) async throws -> AssistDropAnswer {
        try await page { try await $0.terminalDrop(serverID: serverID, mark: mark, batch: batch, name: name, from: file, progress: progress) }
    }

    public func services(serverID: String) async throws -> [ServiceUnit] { try await page { try await $0.services(serverID: serverID) } }
    public func serviceAction(serverID: String, unit: String, action: ServiceAction, confirm: Bool) async throws { try await page { try await $0.serviceAction(serverID: serverID, unit: unit, action: action, confirm: confirm) } }
    public func processes(serverID: String, sort: ProcessSort, count: Int = 40) async throws -> ProcessList { try await page { try await $0.processes(serverID: serverID, sort: sort, count: count) } }
    public func killProcess(serverID: String, pid: Int, signal: String) async throws { try await page { try await $0.killProcess(serverID: serverID, pid: pid, signal: signal) } }
    public func apt(serverID: String) async throws -> AptList { try await page { try await $0.apt(serverID: serverID) } }
    public func docker(serverID: String) async throws -> DockerInfo { try await page { try await $0.docker(serverID: serverID) } }
    public func dockerAction(serverID: String, containerID: String, action: DockerAction) async throws { try await page { try await $0.dockerAction(serverID: serverID, containerID: containerID, action: action) } }
    public func disk(serverID: String) async throws -> DiskState { try await page { try await $0.disk(serverID: serverID) } }
    public func diskClean(serverID: String, kind: String) async throws -> DiskCleanResult { try await page { try await $0.diskClean(serverID: serverID, kind: kind) } }
    public func reboot(serverID: String) async throws { try await page { try await $0.reboot(serverID: serverID) } }
    /// Removes the server; the dashboard is asked again at once (the server is gone from it).
    public func deleteServer(serverID: String, name: String, uninstall: Bool) async throws {
        try await page { try await $0.deleteServer(serverID: serverID, name: name, uninstall: uninstall) }
        await refresh()
    }
    public func winUpdates(serverID: String) async throws -> WinUpdateList { try await page { try await $0.winUpdates(serverID: serverID) } }
    public func macUpdates(serverID: String, force: Bool) async throws -> MacUpdateList { try await page { try await $0.macUpdates(serverID: serverID, force: force) } }
    public func openStream(serverID: String, stream: ServerStream) async throws -> TerminalConnection { try await page { try await $0.openStream(serverID: serverID, stream: stream) } }

    public func assistantSettings(serverID: String) async throws -> AssistSettings {
        guard let client else { throw LinagerError.unauthorized }
        return try await client.assistantSettings(serverID: serverID)
    }

    public func setAssistantSettings(serverID: String, _ settings: AssistSettings) async throws {
        guard let client else { throw LinagerError.unauthorized }
        try await client.setAssistantSettings(serverID: serverID, settings)
    }

    public func assistantSettings() async throws -> AssistSettings {
        guard let client else { throw LinagerError.unauthorized }
        return try await client.assistantSettings()
    }

    public func setAssistantSettings(_ settings: AssistSettings) async throws {
        guard let client else { throw LinagerError.unauthorized }
        try await client.setAssistantSettings(settings)
    }

    // MARK: the extra keyboard

    private var keyboardCacheKey: String { "kbd.\(endpoint.map { "\($0.host):\($0.port)" } ?? "").\(session?.login ?? rememberedLogin ?? "")" }

    /// Reads the keyboard of the account: the last copy at once (so the bar is right before the server answers, and without it), then the server's.
    public func loadKeyboard() async {
        if keyboard == .empty, let data = keyboardCache.data(forKey: keyboardCacheKey), let cached = try? JSONDecoder().decode(KeyboardDoc.self, from: data) {
            keyboard = cached
        }
        guard let client else { return }
        let mine = epoch
        if let fresh = try? await client.keyboard(), mine == epoch {
            keyboard = fresh
            cacheKeyboard()
        }
    }

    /// Keeps a changed keyboard: the screen shows it at once, the server is told; if the server refuses (or cannot be reached) the screen goes back.
    public func saveKeyboard(_ doc: KeyboardDoc) async throws {
        let before = keyboard
        keyboard = doc
        do {
            keyboard = try await page { try await $0.setKeyboard(doc) }
            cacheKeyboard()
        } catch {
            keyboard = before
            throw error
        }
    }

    private func cacheKeyboard() {
        if let data = try? JSONEncoder().encode(keyboard) { keyboardCache.set(data, forKey: keyboardCacheKey) }
    }

    /// Marks a server for a way to open it (or takes the mark off) and updates the list at once.
    public func setFavorite(serverID: String, mode: String, on: Bool) async throws {
        try await page { try await $0.setFavorite(serverID: serverID, mode: mode, on: on) }
        let f = Favorite(serverId: serverID, mode: mode)
        favorites.removeAll { $0 == f }
        if on { favorites.append(f) }
    }

    /// Marks a web resource (or takes the mark off) and updates the list at once.
    public func setWebFavorite(resourceID: Int64, on: Bool) async throws {
        try await page { try await $0.setWebFavorite(resourceID: resourceID, on: on) }
        if let i = webResources.firstIndex(where: { $0.id == resourceID }) { webResources[i].favorite = on }
    }

    // MARK: updates of the server and of the agents

    public func updates() async throws -> UpdatesInfo { try await page { try await $0.updates() } }
    public func updatesCheck() async throws -> UpdatesInfo { try await page { try await $0.updatesCheck() } }
    public func updatesChannel(_ channel: String) async throws -> UpdatesInfo { try await page { try await $0.updatesChannel(channel) } }
    public func updatesPrefetch(version: String) async throws -> UpdatesInfo { try await page { try await $0.updatesPrefetch(version: version) } }
    public func updatesPrune() async throws -> UpdatesInfo { try await page { try await $0.updatesPrune() } }
    public func updatesServer(version: String) async throws { try await page { try await $0.updatesServer(version: version) } }
    public func updatesAgents(serverIDs: [String]?, mode: UpdateRolloutMode, stopOnError: Bool) async throws -> UpdatesInfo {
        try await page { try await $0.updatesAgents(serverIDs: serverIDs, mode: mode, stopOnError: stopOnError) }
    }

    // MARK: administration (users, snippets, access to the server, devices)

    public func users() async throws -> [UserRow] { try await page { try await $0.users() } }
    public func userCreate(login: String, name: String, password: String, role: UserRole, access: UserAccess, notify: Bool) async throws {
        try await page { try await $0.userCreate(login: login, name: name, password: password, role: role, access: access, notify: notify) }
    }
    public func userNotify(id: Int64, enabled: Bool) async throws { try await page { try await $0.userNotify(id: id, enabled: enabled) } }
    public func userDisable(id: Int64, disabled: Bool) async throws { try await page { try await $0.userDisable(id: id, disabled: disabled) } }
    public func userRename(id: Int64, name: String) async throws { try await page { try await $0.userRename(id: id, name: name) } }
    public func userAccess(id: Int64, role: UserRole, access: UserAccess) async throws { try await page { try await $0.userAccess(id: id, role: role, access: access) } }
    public func userDelete(id: Int64) async throws { try await page { try await $0.userDelete(id: id) } }
    public func userSetPassword(id: Int64, password: String) async throws { try await page { try await $0.userSetPassword(id: id, password: password) } }
    public func userReset2fa(id: Int64) async throws { try await page { try await $0.userReset2fa(id: id) } }
    public func tags() async throws -> [TagItem] { try await page { try await $0.tags() } }
    public func qsTags() async throws -> [TagItem] { try await page { try await $0.qsTags() } }
    public func snippetCreate(name: String, command: String) async throws -> Snippet { try await page { try await $0.snippetCreate(name: name, command: command) } }
    public func snippetUpdate(id: Int64, name: String, command: String) async throws { try await page { try await $0.snippetUpdate(id: id, name: name, command: command) } }
    public func snippetDelete(id: Int64) async throws { try await page { try await $0.snippetDelete(id: id) } }
    public func snippetsOrder(ids: [Int64]) async throws { try await page { try await $0.snippetsOrder(ids: ids) } }
    public func appAccess() async throws -> AppAccessState { try await page { try await $0.appAccess() } }
    public func appAccessSave(_ config: AppAccessConfig) async throws -> AppAccessState { try await page { try await $0.appAccessSave(config) } }
    public func appAccessCheck(_ config: AppAccessConfig, testIP: String = "") async throws -> AppAccessCheck { try await page { try await $0.appAccessCheck(config, testIP: testIP) } }
    public func accessResolve(host: String) async throws -> AccessHost { try await page { try await $0.accessResolve(host: host) } }
    public func appAccessLog(filter: AccessLogFilter, before: Int64 = 0) async throws -> [AccessLogRow] { try await page { try await $0.appAccessLog(filter: filter, before: before) } }
    public func audit(_ query: AuditQuery) async throws -> AuditPage { try await page { try await $0.audit(query) } }
    public func devices() async throws -> DevicesState { try await page { try await $0.devices() } }
    public func devicesGate(enabled: Bool, keepSessions: Bool) async throws -> DevicesState { try await page { try await $0.devicesGate(enabled: enabled, keepSessions: keepSessions) } }
    public func deviceApprove(id: Int64) async throws { try await page { try await $0.deviceApprove(id: id) } }
    public func deviceDeny(id: Int64) async throws { try await page { try await $0.deviceDeny(id: id) } }
    public func deviceRemove(id: Int64) async throws { try await page { try await $0.deviceRemove(id: id) } }
    public func deviceLabel(id: Int64, label: String) async throws { try await page { try await $0.deviceLabel(id: id, label: label) } }

    /// The tunnel to a web resource: the audit journal is told, then the connection is opened.
    public func openWebTunnel(resourceID: Int64) async throws -> ByteTunnel {
        try await page { try await $0.openWebTunnel(resourceID: resourceID) }
    }

    public func webOpened(resourceID: Int64) async { await client?.webOpened(resourceID: resourceID) }

    public func snippets() async throws -> [Snippet] {
        guard let client else { throw LinagerError.unauthorized }
        return try await client.snippets()
    }

    public func snippetRan(id: Int64, serverID: String) async { await client?.snippetRan(id: id, serverID: serverID) }

    public func terminalUsers(serverID: String) async -> [String] { await client?.terminalUsers(serverID: serverID) ?? [] }

    // MARK: leaving

    /// Ends the session on the server and on the phone, and keeps the server: the sign-in follows.
    public func signOut() async {
        stopLive()
        stopWaiting()
        let was = endpoint
        await client?.logout()
        endSession()
        quickSupport = []
        quickSupportSeen = []
        cards = []
        folders = []
        if let was { snapshots.clear(for: was) }
    }

    /// Ends the session on a server that is not open (the server is told, the session on the phone goes), and keeps the server.
    /// For the open one it is the sign-out of the screen: the sign-in follows.
    public func signOutServer(_ id: String) async {
        guard let profile = store.all().first(where: { $0.id == id }) else { return }
        if profile.id == currentID {
            await signOut()
            return
        }
        await makeClient(profile).logout()
        var p = profile
        p.token = nil
        p.csrf = nil
        store.update(p)
        snapshots.clear(for: p.endpoint)
        reloadServers()
        notice = .signedOut(p.title)
    }

    /// Forgets the server: the pin, the session and the cached dashboard are erased. When it was the open one the application moves to another
    /// server (the one it came from, else one that has a session), or to the connect screen when there is none.
    public func forgetServer(_ id: String? = nil) async {
        let target = id ?? currentID
        guard let profile = store.all().first(where: { $0.id == target }) else {
            // nothing is known under this address: the connect screen is all that is left
            if store.all().isEmpty { screen = .connect }
            return
        }
        let wasOpen = profile.id == currentID
        if wasOpen {
            stopLive()
            stopWaiting()
            await client?.logout()
        } else {
            await makeClient(profile).logout()
        }
        // the device is forgotten with the server: if it is added again the server sees a new device
        deviceTokens.forget(profile.endpoint)
        snapshots.clear(for: profile.endpoint)
        store.remove(profile.id)
        if previousID == profile.id { previousID = nil }
        guard wasOpen else {
            reloadServers()
            notice = .forgotten(profile.title, opened: nil)
            return
        }
        client = nil
        endpoint = nil
        fingerprint = nil
        rememberedLogin = nil
        epoch += 1
        resetState()
        reloadServers()
        if let next = nextServer() {
            await switchServer(to: next.id, notice: .forgotten(profile.title, opened: next.title))
        } else {
            screen = .connect
        }
    }

    /// The server to go to when the open one is left: the one the person came from, else one that has a session, else the first.
    private func nextServer() -> Profile? {
        let list = store.all()
        return list.first { $0.id == previousID } ?? list.first { $0.token != nil } ?? list.first
    }

    // MARK: several servers

    /// The id of the server that is open.
    public var currentID: String? { endpoint.map { "\($0.host):\($0.port)" } }

    /// Opens a server of the phone: the sign-in when it has no session, else its dashboard. What belonged to the server that was open (the
    /// stream, the answers on the way, the connections) is let go.
    public func switchServer(to id: String, notice told: ServerNotice? = nil) async {
        guard let profile = store.all().first(where: { $0.id == id }) else { return }
        if profile.id == currentID && screen == .dashboard { return }
        stopLive()
        stopWaiting()
        refreshTask?.cancel()
        refreshTask = nil
        store.select(id)
        resetState()
        pending = nil
        previousID = nil
        // the picture of the start: the screen of the server that was open is taken away, its connections end with it
        screen = .launching
        if profile.token == nil { notice = nil } else { notice = told ?? .opened(profile.title) }
        await open(profile)
    }

    /// "Add a server": the connect screen over the servers the phone has; the way back leads to the open one.
    public func beginAddingServer() {
        previousID = currentID
        stopLive()
        stopWaiting()
        refreshTask?.cancel()
        refreshTask = nil
        pending = nil
        connectError = nil
        screen = .connect
    }

    /// The connect screen may be left: there is a server to go back to.
    public var canCancelConnect: Bool { !store.all().isEmpty }

    /// Back from the connect screen to the server that was open.
    public func cancelAddingServer() async {
        guard let target = previousID ?? store.load()?.id ?? store.all().first?.id else { return }
        pending = nil
        connectError = nil
        await switchServer(to: target, notice: nil)
    }

    /// Back from the sign-in screen when the phone has other servers: a server that was added a moment ago and never signed in is not kept,
    /// then the application goes back to the one it came from.
    public func leaveLogin() async {
        if let p = store.load(), p.login == nil, p.token == nil {
            deviceTokens.forget(p.endpoint)
            store.remove(p.id)
            client = nil
            endpoint = nil
            epoch += 1
            reloadServers()
        }
        guard let next = nextServer() else {
            resetState()
            screen = .connect
            return
        }
        await switchServer(to: next.id, notice: nil)
    }

    /// The server shows a new certificate and the person confirmed it (after comparing the fingerprints): it replaces the pinned one.
    public func acceptNewCertificate() {
        guard let p = pinProblem, let seen = p.seen, var profile = store.load() else { return }
        profile.fingerprint = seen
        store.save(profile)
        adopt(profile)
        pinProblem = nil
        dismissedPin = nil
        connectError = nil
        loginError = nil
        offline = false
        if screen == .dashboard {
            Task {
                await refresh()
                startLive()
            }
        }
    }

    /// "Not now": the same certificate is not announced again until the person acts or the server shows another one.
    public func dismissPinProblem() {
        dismissedPin = pinProblem
        pinProblem = nil
    }

    private var dismissedPin: PinProblem?

    // MARK: helpers

    private func persist(from client: any LinagerAPI, login: String? = nil) {
        Task {
            let c = await client.credentials()
            guard var p = store.load(), p.endpoint == endpoint else { return }
            p.token = c.token
            p.csrf = c.csrf
            if let login { p.login = login }
            if let name = session?.serverName, !name.isEmpty { p.name = name }
            store.save(p)
            reloadServers()
        }
    }

    private func resetState() {
        quickSupport = []
        quickSupportSeen = []
        cards = []
        folders = []
        agentFlags = [:]
        flagsAt = nil
        session = nil
        listsRead = false
        keyboard = .empty
        keyboardLoaded = false
        offline = false
        updatedAt = nil
        pinProblem = nil
        dismissedPin = nil
        loginError = nil
        needsCode = false
        connectError = nil
    }
}
