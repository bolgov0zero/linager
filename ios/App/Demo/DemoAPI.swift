#if DEBUG
import Foundation
import LinagerKit

// A server for the screens, in a debug build only: `LINAGER_DEMO=1` in the environment of the launch (the simulator: `SIMCTL_CHILD_LINAGER_DEMO=1`)
// opens the application already signed in to this one, with the data of the mockup (docs/design/ios/index.html). It exists to look at the screens
// and to try the gestures; nothing of it is in a release build.

private func decode<T: Decodable>(_ json: String) -> T {
    // swiftlint:disable:next force_try
    try! JSONDecoder().decode(T.self, from: Data(json.utf8))
}

actor DemoAPI: LinagerAPI {
    private let now = Int64(Date().timeIntervalSince1970)
    private var favs: [Favorite] = [
        Favorite(serverId: "web-01", mode: "term"), Favorite(serverId: "web-02", mode: "term"), Favorite(serverId: "db-01", mode: "term"),
        Favorite(serverId: "pi-gate", mode: "term"), Favorite(serverId: "alfa-rdp", mode: "rdp"), Favorite(serverId: "alfa-rdp", mode: "asst"),
    ]
    private var webs: [WebResource] = [
        WebResource(id: 1, name: "Grafana", icon: "chart-line", address: "grafana.prod.local", serverId: "web-01", serverName: "web-01", folderId: 2, favorite: true, state: "ok", ms: 84),
        WebResource(id: 2, name: "Gitea", icon: "git-branch", address: "git.stage.local:3000", serverId: "stage-app", serverName: "stage-app", folderId: 4, state: "ok", ms: 112),
        WebResource(id: 3, name: "Jenkins", icon: "workflow", address: "ci.stage.local:8080", serverId: "stage-ci", serverName: "stage-ci", folderId: 4, state: "warn", ms: 1840),
        WebResource(id: 4, name: "Роутер", icon: "router", address: "192.168.1.1", serverId: "pi-gate", serverName: "pi-gate", folderId: 5, favorite: true, state: "ok", ms: 12),
        WebResource(id: 5, name: "NAS", icon: "hard-drive", address: "nas.home:5000", serverId: "nas", serverName: "nas", folderId: 5, online: false, state: "off"),
        WebResource(id: 6, name: "ERP Альфа", icon: "building-2", address: "erp.alfa.example", serverId: "alfa-erp", serverName: "alfa-erp", folderId: 7, state: "ok", ms: 230),
    ]

    private func card(_ id: String, _ name: String, _ os: String, _ folder: Int64, cpu: Double, mem: Double, disk: Double = 48, rx: Double = 1_200_000, tx: Double = 400_000,
                      online: Bool = true, failed: Int = 0, reboot: Bool = false, updates: Int = 0, images: Int = 0, gui: Bool = false) -> ServerCard {
        ServerCard(id: id, name: name, address: "10.0.\(abs(id.hashValue) % 9).\(abs(name.hashValue) % 200 + 10)", os: os, agentVersion: "1.6.0-beta.6", online: online,
                   lastSeenAt: online ? Date() : Date().addingTimeInterval(-10_800),
                   sample: online ? Sample(ts: now, cpu: cpu, memPct: mem, diskPct: disk, rxBps: rx, txBps: tx, uptime: 3_500_000, failedServices: failed, rebootRequired: reboot, updates: updates, securityUpdates: updates > 5 ? 2 : 0, imageUpdates: images, gui: gui) : nil,
                   spark: (0..<30).map { 20 + Double(($0 * 7) % 25) }, folderId: folder, tags: [])
    }

    func login(login: String, password: String, totp: String?) async throws -> SessionInfo { SessionInfo(csrf: "demo", login: login) }
    func me() async throws -> SessionInfo { SessionInfo(csrf: "demo", login: "admin", role: "admin") }

    func dashboard() async throws -> [ServerCard] {
        [
            card("web-01", "web-01", "Debian GNU/Linux 13 (trixie)", 2, cpu: 34, mem: 61),
            card("web-02", "web-02", "Debian GNU/Linux 13 (trixie)", 2, cpu: 28, mem: 57, rx: 900_000, tx: 300_000, updates: 3),
            card("web-03", "web-03", "Ubuntu 24.04.1 LTS", 2, cpu: 93, mem: 78, rx: 4_800_000, tx: 2_100_000, failed: 2),
            card("db-01", "db-01", "Debian GNU/Linux 12 (bookworm)", 3, cpu: 41, mem: 84, disk: 91, rx: 600_000, tx: 200_000, updates: 14, images: 6),
            card("db-02", "db-02", "Debian GNU/Linux 12 (bookworm)", 3, cpu: 22, mem: 66, reboot: true),
            card("stage-app", "stage-app", "Ubuntu 22.04.5 LTS", 4, cpu: 12, mem: 38, images: 2),
            card("stage-ci", "stage-ci", "Ubuntu 26.04 LTS", 4, cpu: 57, mem: 72, updates: 12, images: 2),
            card("pi-gate", "pi-gate", "Debian GNU/Linux 12 (bookworm)", 5, cpu: 9, mem: 31),
            card("nas", "nas", "Debian GNU/Linux 12 (bookworm)", 5, cpu: 0, mem: 0, online: false),
            card("alfa-erp", "alfa-erp", "Windows Server 2019 Standard", 7, cpu: 46, mem: 69),
            card("alfa-rdp", "alfa-rdp", "Windows 11 Pro", 7, cpu: 18, mem: 44),
            card("beta-api", "beta-api", "Ubuntu 24.04.1 LTS", 8, cpu: 0, mem: 0, online: false),
            card("beta-db", "beta-db", "Debian GNU/Linux 12 (bookworm)", 8, cpu: 15, mem: 52, updates: 8),
        ]
    }

    func folders() async throws -> [Folder] {
        [Folder(id: 1, name: "Production"), Folder(id: 2, name: "Веб-кластер", parentId: 1), Folder(id: 3, name: "Базы данных", parentId: 1), Folder(id: 4, name: "Staging"),
         Folder(id: 5, name: "Дом"), Folder(id: 6, name: "Клиенты"), Folder(id: 7, name: "Альфа", parentId: 6), Folder(id: 8, name: "Бета", parentId: 6)]
    }

    func agentFlags() async -> [String: AgentFlag] { ["pi-gate": .available, "alfa-erp": .unsupported] }
    func logout() async {}
    func live() async -> AsyncThrowingStream<LiveEvent, Error> { AsyncThrowingStream { _ in } }
    func credentials() async -> Credentials { Credentials(token: "demo", csrf: "demo") }

    func favorites() async -> [Favorite] { favs }
    func setFavorite(serverID: String, mode: String, on: Bool) async throws {
        favs.removeAll { $0.serverId == serverID && $0.mode == mode }
        if on { favs.append(Favorite(serverId: serverID, mode: mode)) }
    }
    func webResources() async -> [WebResource] { webs }
    func setWebFavorite(resourceID: Int64, on: Bool) async throws {
        if let i = webs.firstIndex(where: { $0.id == resourceID }) { webs[i].favorite = on }
    }

    // MARK: the pages of a server

    func serverDetail(serverID: String) async throws -> ServerDetail {
        let c = try await dashboard().first { $0.id == serverID } ?? { throw LinagerError.notFound }()
        let s = c.sample
        return decode("""
        {"id":"\(c.id)","name":"\(c.name)","hostname":"\(c.name).local","address":"\(c.address)","os":"\(c.os)","agent_version":"1.6.0-beta.6","online":\(c.online),
         "system":{"hostname":"\(c.name)","os":"\(c.os)","kernel":"6.12.8","arch":"amd64","cpu_model":"Intel Xeon E-2288G","cpu_cores":8,"mem_total":17179869184},
         "sample":{"cpu":\(s?.cpu ?? 0),"mem_used":\(Int64((s?.memPct ?? 0) * 171_798_691)),"mem_total":17179869184,"mem_pct":\(s?.memPct ?? 0),"swap_used":104857600,"swap_total":2147483648,
                   "disks":[{"mount":"/","total":85899345920,"used":\(Int64((s?.diskPct ?? 0) * 858_993_459)),"pct":\(s?.diskPct ?? 0)}],"disk_pct":\(s?.diskPct ?? 0),
                   "rx_bps":\(s?.rxBps ?? 0),"tx_bps":\(s?.txBps ?? 0),"load":[0.34,0.41,0.38],"uptime":3500000,"procs":212,"failed_services":\(s?.failedServices ?? 0),
                   "reboot_required":\(s?.rebootRequired ?? false),"updates":\(s?.updates ?? 0),"security_updates":\(s?.securityUpdates ?? 0),"image_updates":\(s?.imageUpdates ?? 0)},
         "spark":[],"modules":[],"tag_items":[{"id":1,"name":"prod","color":"emerald"}],"note":"Основной веб-узел.\\n\\n- nginx + app\\n- бэкап в 03:00"}
        """)
    }

    func history(serverID: String, period: HistoryPeriod) async throws -> History {
        let n = period == .hour ? 30 : 48
        let step: Int64 = period == .hour ? 120 : period == .day ? 1800 : 7200
        let pts = (0..<n).map { i -> String in
            let t = now - Int64(n - i) * step
            let w = sin(Double(i) / 4) * 12
            return "{\"ts\":\(t),\"cpu_avg\":\(40 + w),\"cpu_max\":\(55 + w),\"mem_avg\":\(60 + w / 3),\"mem_max\":65,\"disk_avg\":48,\"rx_avg\":\(1_200_000 + w * 40_000),\"tx_avg\":\(400_000 + w * 10_000)}"
        }.joined(separator: ",")
        return decode("""
        {"period":"\(period.rawValue)","points":[\(pts)],"stats":{"cpu":{"min":18,"avg":41,"p95":70,"max":78},"mem":{"min":55,"avg":61,"p95":66,"max":68},"disk":{"min":48,"avg":48,"p95":48,"max":48},"rx":{"min":200000,"avg":1200000,"p95":2400000,"max":3100000},"tx":{"min":50000,"avg":400000,"p95":900000,"max":1200000}},
         "events":[{"ts":\(now - 86400),"kind":"reboot","message":"reboot"},{"ts":\(now - 40000),"kind":"service_failed","message":"2 failed"},{"ts":\(now - 20000),"kind":"online","message":"online"}]}
        """)
    }

    func files(serverID: String, path: String) async throws -> FileList {
        func e(_ n: String, _ t: String, _ size: Int) -> String { "{\"name\":\"\(n)\",\"type\":\"\(t)\",\"size\":\(size),\"mode_str\":\"rwxr-xr-x\",\"owner\":\"root\",\"group\":\"root\",\"mtime\":\(now - 3600 * Int64(size % 90 + 1))}" }
        let items = path == "/" ? [e("etc", "dir", 0), e("home", "dir", 0), e("var", "dir", 0), e("opt", "dir", 0), e("README.md", "file", 1200)]
            : [e("html", "dir", 0), e("releases", "dir", 0), e("deploy.sh", "file", 2100), e("nginx.conf", "file", 4300), e("app.log", "file", 982_000)]
        return decode("{\"path\":\"\(path)\",\"entries\":[\(items.joined(separator: ","))]}")
    }

    func downloadFile(serverID: String, path: String) async throws -> URL { throw LinagerError.notFound }
    func fileContent(serverID: String, path: String) async throws -> FileContent {
        decode("{\"path\":\"\(path)\",\"content\":\"server {\\n    listen 80;\\n    server_name example.com;\\n}\\n\",\"size\":60,\"mtime\":\(now),\"mode\":\"0644\"}")
    }
    func saveFile(serverID: String, path: String, content: String, mtime: Int64) async throws -> Int64 { now }
    func createFile(serverID: String, path: String) async throws {}
    func createFolder(serverID: String, path: String) async throws {}
    func deleteEntry(serverID: String, path: String) async throws {}
    func renameEntry(serverID: String, path: String, name: String) async throws {}
    func transferEntry(serverID: String, path: String, to dir: String, move: Bool, mode: TransferMode) async throws {}
    func stat(serverID: String, path: String) async throws -> FileStat {
        decode("{\"name\":\"nginx.conf\",\"path\":\"\(path)\",\"type\":\"file\",\"size\":4300,\"mode\":\"0644\",\"mode_str\":\"-rw-r--r--\",\"owner\":\"root\",\"group\":\"root\",\"mtime\":\(now),\"protected\":false}")
    }
    func setPermissions(serverID: String, path: String, mode: String, recursive: Bool) async throws {}
    func setOwner(serverID: String, path: String, owner: String, group: String, recursive: Bool) async throws {}
    func uploadFile(serverID: String, to path: String, from file: URL, progress: @escaping @Sendable (Double) -> Void) async throws {}

    func services(serverID: String) async throws -> [ServiceUnit] {
        decode("""
        [{"name":"nginx.service","description":"Веб-сервер","active":"active","sub":"running","enabled":"enabled"},
         {"name":"postgresql.service","description":"База данных","active":"active","sub":"running","enabled":"enabled"},
         {"name":"redis-server.service","description":"Кеш","active":"active","sub":"running","enabled":"enabled"},
         {"name":"cron.service","description":"Планировщик","active":"active","sub":"running","enabled":"enabled"},
         {"name":"fail2ban.service","description":"Защита SSH","active":"inactive","sub":"dead","enabled":"disabled"},
         {"name":"app-worker.service","description":"Очередь задач","active":"failed","sub":"failed","enabled":"enabled"},
         {"name":"linager-agent.service","description":"Агент Linager","active":"active","sub":"running","enabled":"enabled"}]
        """)
    }
    func serviceAction(serverID: String, unit: String, action: ServiceAction, confirm: Bool) async throws {}

    func processes(serverID: String, sort: ProcessSort, count: Int) async throws -> ProcessList {
        decode("""
        {"total":212,"processes":[{"pid":312,"user":"www-data","cpu":34.2,"mem_pct":3.1,"rss":524288000,"state":"S","cmd":"/usr/sbin/nginx -g daemon on;"},
         {"pid":884,"user":"postgres","cpu":21.0,"mem_pct":9.4,"rss":1610612736,"state":"S","cmd":"postgres: main: writer"},
         {"pid":1290,"user":"deploy","cpu":12.5,"mem_pct":4.0,"rss":680000000,"state":"S","cmd":"node /srv/app/server.js"},
         {"pid":640,"user":"root","cpu":3.1,"mem_pct":0.4,"rss":60000000,"state":"S","cmd":"/usr/local/bin/linager-agent"},
         {"pid":901,"user":"redis","cpu":1.9,"mem_pct":0.8,"rss":130000000,"state":"S","cmd":"/usr/bin/redis-server 127.0.0.1:6379"}]}
        """)
    }
    func killProcess(serverID: String, pid: Int, signal: String) async throws {}

    func apt(serverID: String) async throws -> AptList {
        decode("""
        {"packages":[{"name":"openssl","current":"3.0.15","candidate":"3.0.16","security":true},{"name":"libc6","current":"2.36-9","candidate":"2.36-10"},
                     {"name":"nginx","current":"1.26.1","candidate":"1.26.2"},{"name":"tzdata","current":"2024a","candidate":"2024b","reboot":false}],
         "reboot_required":false,"last_check":\(now - 7200),"busy":false}
        """)
    }
    func docker(serverID: String) async throws -> DockerInfo {
        decode("""
        {"available":true,"containers":[{"id":"c1","name":"app-api","image":"registry/app:2.14","state":"running","status":"Up 3 days","ports":["8080->80"],"cpu":4.2,"mem_used":210000000,"mem_limit":0,"upd":"new"},
         {"id":"c2","name":"app-worker","image":"registry/app:2.14","state":"running","status":"Up 3 days","ports":[],"cpu":1.1,"mem_used":98000000,"mem_limit":0,"upd":"current"},
         {"id":"c3","name":"pg-backup","image":"postgres:16","state":"exited","status":"Exited (0) 2 hours ago","ports":[],"cpu":0,"mem_used":0,"mem_limit":0,"upd":"current"}],
         "images":[{"id":"i1","repo_tags":["registry/app:2.14"],"size":420000000,"used":true},{"id":"i2","repo_tags":["postgres:16"],"size":380000000,"used":true},{"id":"i3","repo_tags":["traefik:v3.0"],"size":160000000,"used":false}]}
        """)
    }
    func dockerAction(serverID: String, containerID: String, action: DockerAction) async throws {}
    func disk(serverID: String) async throws -> DiskState {
        decode("""
        {"filesystems":[{"mount":"/","device":"/dev/vda1","fs":"ext4","total":85899345920,"used":41231686041,"avail":44667659879,"pct":48,"days_left":0,"per_day":0},
                        {"mount":"/var","device":"/dev/vdb","fs":"xfs","total":107374182400,"used":78000000000,"avail":29374182400,"pct":73,"days_left":9,"per_day":2000000000}],
         "cleanup":[{"kind":"journal","size":900000000,"frees":800000000},{"kind":"apt","size":300000000,"frees":300000000},{"kind":"docker-images","size":5000000000,"frees":3200000000}]}
        """)
    }
    func diskClean(serverID: String, kind: String) async throws -> DiskCleanResult { DiskCleanResult(freed: 800_000_000) }
    func reboot(serverID: String) async throws {}
    func deleteServer(serverID: String, name: String, uninstall: Bool) async throws {}
    func winUpdates(serverID: String) async throws -> WinUpdateList { WinUpdateList() }
    func openStream(serverID: String, stream: ServerStream) async throws -> TerminalConnection { throw LinagerError.agentOffline }

    func openTerminal(serverID: String, cols: Int, rows: Int, user: String?) async throws -> TerminalConnection { throw LinagerError.agentOffline }
    func openAssistant(serverID: String, session: String) async throws -> AssistantConnection { throw LinagerError.agentOffline }
    func openDesktop(serverID: String, params: RdpParams, engine: RdpEngine) async throws -> RdpConnection { throw LinagerError.agentOffline }
    func assistantSettings(serverID: String) async throws -> AssistSettings { throw LinagerError.agentOffline }
    func setAssistantSettings(serverID: String, _ settings: AssistSettings) async throws {}
    private var snips: [Snippet] = [
        Snippet(id: 1, name: "Перезапуск nginx", command: "sudo systemctl restart nginx"), Snippet(id: 2, name: "Свободное место", command: "df -h"),
        Snippet(id: 3, name: "Ошибки за час", command: "journalctl -p err --since \"1 hour ago\" --no-pager"), Snippet(id: 4, name: "Обновить пакеты", command: "sudo apt update && sudo apt upgrade -y"),
    ]
    func snippets() async throws -> [Snippet] { snips }
    func snippetCreate(name: String, command: String) async throws -> Snippet {
        let s = Snippet(id: (snips.map(\.id).max() ?? 0) + 1, name: name, command: command)
        snips.append(s)
        return s
    }
    func snippetUpdate(id: Int64, name: String, command: String) async throws {
        if let i = snips.firstIndex(where: { $0.id == id }) { snips[i] = Snippet(id: id, name: name, command: command) }
    }
    func snippetDelete(id: Int64) async throws { snips.removeAll { $0.id == id } }
    func snippetsOrder(ids: [Int64]) async throws { snips = ids.compactMap { id in snips.first { $0.id == id } } }
    func snippetRan(id: Int64, serverID: String) async {}
    func terminalUsers(serverID: String) async -> [String] { ["root", "deploy", "www-data"] }

    // the administration: users, access to the server, devices
    private var people: [UserRow] = [
        UserRow(id: 1, login: "admin", name: "Игорь Админов", role: "admin", totpEnabled: true, createdAt: "2025-10-12T09:00:00Z", current: true),
        UserRow(id: 2, login: "o.smirnova", name: "Ольга Смирнова", role: "admin", totpEnabled: true, createdAt: "2025-11-03T09:00:00Z"),
        UserRow(id: 3, login: "p.orlov", name: "Павел Орлов", notify: true, role: "operator", totpEnabled: true, createdAt: "2025-11-18T09:00:00Z",
                access: UserAccess(servers: ["web-01", "web-02"], groups: [4], tags: [], modules: ["terminal", "services", "processes", "logs", "files"], web: [1, 2])),
        UserRow(id: 4, login: "a.lebedeva", name: "Анна Лебедева", role: "operator", createdAt: "2025-11-21T09:00:00Z", access: UserAccess(groups: [7], modules: ["desktop", "assistant", "files"], web: [6])),
        UserRow(id: 5, login: "m.weber", name: "Мария Вебер", role: "auditor", totpEnabled: true, createdAt: "2025-11-24T09:00:00Z", access: UserAccess(groups: [2, 5])),
        UserRow(id: 6, login: "i.petrov", name: "Иван Петров", disabled: true, role: "operator", totpEnabled: true, createdAt: "2025-10-02T09:00:00Z", access: UserAccess(servers: ["db-01"], modules: ["logs"])),
    ]
    func users() async throws -> [UserRow] { people }
    func userCreate(login: String, name: String, password: String, role: UserRole, access: UserAccess, notify: Bool) async throws {
        people.append(UserRow(id: (people.map(\.id).max() ?? 0) + 1, login: login, name: name, notify: notify, role: role.rawValue, createdAt: ISO8601DateFormatter().string(from: Date()), access: role == .admin ? nil : access))
    }
    private func change(_ id: Int64, _ f: (inout UserRow) -> Void) { if let i = people.firstIndex(where: { $0.id == id }) { f(&people[i]) } }
    func userNotify(id: Int64, enabled: Bool) async throws { change(id) { $0.notify = enabled } }
    func userDisable(id: Int64, disabled: Bool) async throws { change(id) { $0.disabled = disabled } }
    func userRename(id: Int64, name: String) async throws { change(id) { $0.name = name } }
    func userAccess(id: Int64, role: UserRole, access: UserAccess) async throws { change(id) { $0.role = role.rawValue; $0.access = role == .admin ? nil : access } }
    func userDelete(id: Int64) async throws { people.removeAll { $0.id == id } }
    func userSetPassword(id: Int64, password: String) async throws {}
    func userReset2fa(id: Int64) async throws { change(id) { $0.totpEnabled = false } }
    func tags() async throws -> [TagItem] { [TagItem(id: 1, name: "prod", color: "red"), TagItem(id: 2, name: "stage", color: "amber"), TagItem(id: 3, name: "backup", color: "blue")] }

    private var access = AppAccessState(
        config: AppAccessConfig(mode: .white, white: [AccessRule(cidr: "203.0.113.7", note: "Домашний адрес"), AccessRule(cidr: "198.51.100.0/24", note: "Офис"), AccessRule(cidr: "home.example.duckdns.org", note: "Дом, DDNS"), AccessRule(cidr: "10.0.0.0/8", note: "Частная сеть")],
                                black: [AccessRule(cidr: "192.0.2.44", note: "Сканер портов")]),
        you: AccessVerdict(ip: "203.0.113.7", allowed: true, reason: "in_white"), denied24h: 3,
        hosts: ["home.example.duckdns.org": AccessHost(ips: ["203.0.113.7"], checkedAt: Int64(Date().timeIntervalSince1970) - 180)])
    func appAccess() async throws -> AppAccessState { access }
    func appAccessSave(_ config: AppAccessConfig) async throws -> AppAccessState {
        access.config = config
        return access
    }
    func appAccessCheck(_ config: AppAccessConfig, testIP: String) async throws -> AppAccessCheck {
        let mine = "203.0.113.7"
        func verdict(_ ip: String) -> AccessVerdict {
            let hit = config.rules.contains { $0.cidr == ip || ($0.cidr == "203.0.113.7" && ip == mine) || ($0.cidr.hasSuffix("/24") && ip.hasPrefix(String($0.cidr.dropLast(4)).split(separator: ".").prefix(3).joined(separator: ".") + ".")) || $0.cidr == "home.example.duckdns.org" && ip == mine }
            switch config.mode {
            case .off: return AccessVerdict(ip: ip, allowed: true, reason: "off")
            case .white: return AccessVerdict(ip: ip, allowed: hit, reason: hit ? "in_white" : "not_in_white")
            case .black: return AccessVerdict(ip: ip, allowed: !hit, reason: hit ? "in_black" : "not_in_black")
            }
        }
        var problems: [AccessProblem] = []
        let you = verdict(mine)
        if config.mode == .white && config.white.isEmpty { problems.append(AccessProblem(code: "white_empty")) }
        if !you.allowed && !(config.mode == .white && config.white.isEmpty) { problems.append(AccessProblem(code: "lockout", ip: mine, reason: you.reason)) }
        return AppAccessCheck(problems: problems, you: you, test: testIP.isEmpty ? nil : verdict(testIP), hosts: access.hosts)
    }
    func accessResolve(host: String) async throws -> AccessHost {
        if host.hasSuffix(".invalid") { return AccessHost() }
        return AccessHost(ips: ["198.51.100.20"], checkedAt: Int64(Date().timeIntervalSince1970))
    }
    func appAccessLog(filter: AccessLogFilter, before: Int64) async throws -> [AccessLogRow] {
        let t = now
        let all = [AccessLogRow(id: 9, ts: t - 300, clientIP: "203.0.113.7", event: "login.ok", login: "admin"), AccessLogRow(id: 8, ts: t - 2100, clientIP: "198.51.100.23", event: "login.ok", login: "p.orlov"),
                   AccessLogRow(id: 7, ts: t - 3000, clientIP: "192.0.2.44", event: "denied", reason: "not_in_white"), AccessLogRow(id: 6, ts: t - 3010, clientIP: "192.0.2.44", event: "denied", reason: "not_in_white"),
                   AccessLogRow(id: 5, ts: t - 7000, clientIP: "198.51.100.77", event: "login.fail", login: "admin"), AccessLogRow(id: 4, ts: t - 9000, clientIP: "203.0.113.7", event: "login.ok", login: "admin"),
                   AccessLogRow(id: 3, ts: t - 20000, clientIP: "192.0.2.91", event: "denied", reason: "not_in_white"), AccessLogRow(id: 2, ts: t - 86000, clientIP: "203.0.113.200", event: "login.fail", login: "root")]
        switch filter {
        case .all: return all
        case .denied: return all.filter { $0.event == "denied" }
        case .login: return all.filter { $0.event == "login.ok" }
        case .fail: return all.filter { $0.event == "login.fail" }
        }
    }

    private var deviceState = DevicesState(enabled: true, pending: 1, canEnable: true, devices: [
        DeviceRow(id: 1, userID: 1, user: "admin", platform: "ios", appVersion: "1.7.0", osVersion: "iOS 27.1", model: "iPhone 17 Pro", label: "iPhone Игоря", status: "approved", lastIP: "203.0.113.7", lastSeen: ISO8601DateFormatter().string(from: Date()), current: true),
        DeviceRow(id: 2, userID: 1, user: "admin", platform: "macos", appVersion: "1.7.0", osVersion: "macOS 27", model: "MacBook Pro", status: "approved", lastIP: "203.0.113.7", lastSeen: ISO8601DateFormatter().string(from: Date().addingTimeInterval(-700))),
        DeviceRow(id: 3, userID: 3, user: "p.orlov", platform: "ios", appVersion: "1.7.0", osVersion: "iOS 26.4", model: "iPhone 16", status: "approved", lastIP: "198.51.100.23", lastSeen: ISO8601DateFormatter().string(from: Date().addingTimeInterval(-86400))),
        DeviceRow(id: 4, userID: 2, user: "o.smirnova", platform: "windows", appVersion: "1.6.0", osVersion: "Windows 11", model: "Офис", status: "approved", lastIP: "198.51.100.77", lastSeen: ISO8601DateFormatter().string(from: Date().addingTimeInterval(-259200))),
        DeviceRow(id: 5, userID: 4, user: "a.lebedeva", platform: "ios", appVersion: "1.7.0", osVersion: "iOS 26.2", model: "iPhone 15", status: "pending", lastIP: "192.0.2.58", lastSeen: ISO8601DateFormatter().string(from: Date().addingTimeInterval(-120))),
        DeviceRow(id: 6, userID: 6, user: "i.petrov", platform: "ios", appVersion: "1.6.0", osVersion: "iPadOS 26.0", model: "iPad Air", status: "denied", lastIP: "192.0.2.91", lastSeen: ISO8601DateFormatter().string(from: Date().addingTimeInterval(-2_000_000))),
    ])
    private func devs(_ f: (inout [DeviceRow]) -> Void) -> DevicesState {
        f(&deviceState.devices)
        deviceState.pending = deviceState.waiting.count
        return deviceState
    }
    func devices() async throws -> DevicesState { devs { _ in } }
    func devicesGate(enabled: Bool, keepSessions: Bool) async throws -> DevicesState {
        deviceState.enabled = enabled
        return devs { list in if enabled && !keepSessions { for i in list.indices where !list[i].current && list[i].status == "approved" { list[i].status = "pending" } } }
    }
    private func setStatus(_ id: Int64, _ s: String) { _ = devs { list in if let i = list.firstIndex(where: { $0.id == id }) { list[i].status = s } } }
    func deviceApprove(id: Int64) async throws { setStatus(id, "approved") }
    func deviceDeny(id: Int64) async throws { setStatus(id, "denied") }
    func deviceRemove(id: Int64) async throws { _ = devs { $0.removeAll { $0.id == id } } }
    func deviceLabel(id: Int64, label: String) async throws { _ = devs { list in if let i = list.firstIndex(where: { $0.id == id }) { list[i].label = label } } }

    // the updates of the server and of the agents: a server that waits for 1.8.0, agents behind it, one that failed
    private var channel = "stable"
    func updates() async throws -> UpdatesInfo { demoUpdates() }
    func updatesCheck() async throws -> UpdatesInfo { demoUpdates() }
    func updatesChannel(_ channel: String) async throws -> UpdatesInfo { self.channel = channel; return demoUpdates() }
    func updatesPrefetch(version: String) async throws -> UpdatesInfo { demoUpdates() }
    func updatesPrune() async throws -> UpdatesInfo { demoUpdates() }
    func updatesServer(version: String) async throws {}
    func updatesAgents(serverIDs: [String]?, mode: UpdateRolloutMode, stopOnError: Bool) async throws -> UpdatesInfo { demoUpdates() }

    private func demoUpdates() -> UpdatesInfo {
        func agent(_ id: String, _ name: String, _ os: String, _ ver: String, _ status: String, online: Bool = true, message: String = "", manual: Bool = false) -> String {
            "{\"id\":\"\(id)\",\"name\":\"\(name)\",\"os\":\"\(os)\",\"version\":\"\(ver)\",\"status\":\"\(status)\",\"online\":\(online),\"message\":\"\(message)\",\"manual\":\(manual),\"target\":\"1.7.0\"}"
        }
        let agents = [
            agent("web-01", "web-01", "Debian 13", "1.6.0", "available"), agent("web-02", "web-02", "Debian 12", "1.6.0", "available"),
            agent("db-01", "db-01", "Ubuntu 24.04", "1.6.0", "failed", message: "The new version did not confirm itself"),
            agent("pi-gate", "pi-gate", "Debian 12", "1.7.0", "current"), agent("nas", "nas", "Debian 12", "1.6.0", "available", online: false),
            agent("alfa-rdp", "alfa-rdp", "Windows Server 2022", "1.6.0", "available", manual: true),
        ].joined(separator: ",")
        return decode("""
        {"channel":"\(channel)","agents_target":"1.7.0","cache_prunable":1,
         "server":{"current":"1.7.0","available":"1.8.0","checked_at":\(now - 1800),"notes":["Updates of the server and of the agents on the phone","The faster list of the servers"],"notes_version":"1.8.0","db_migrations":{"applied":41,"shipped":42,"pending":1},"can_update":true,"update_run":{"state":"idle"}},
         "cache":[{"version":"1.7.0","size":18400000,"downloaded_at":\(now - 86400 * 9),"verified":true,"downloaded":true},{"version":"1.6.0","size":17900000,"downloaded_at":\(now - 86400 * 40),"verified":true,"downloaded":true}],
         "agents":[\(agents)],
         "history":[{"id":3,"ts":\(now - 86400 * 9),"kind":"server","from":"1.6.0","to":"1.7.0","status":"success","detail":"verify ok\\nbackup ok\\nreplace ok\\nstart ok"},{"id":2,"ts":\(now - 86400 * 9),"kind":"agents","from":"1.6.0","to":"1.7.0","status":"success","detail":"pi-gate"}]}
        """)
    }
}

extension AppModel {
    /// The state of the application signed in to the demo server.
    static func demo() -> AppModel {
        let profile = Profile(endpoint: Endpoint(host: "ops.example.net", port: 8443), fingerprint: "SHA256:9F2AC1B7demo", login: "admin", token: "demo", csrf: "demo")
        return AppModel(store: MemoryProfileStore(profile), snapshots: MemorySnapshotStore(), makeClient: { _ in DemoAPI() })
    }
}
#endif
