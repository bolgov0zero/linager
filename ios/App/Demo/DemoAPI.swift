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
        WebResource(id: 1, name: "Grafana", address: "grafana.prod.local", serverId: "web-01", serverName: "web-01", folderId: 2, favorite: true, state: "ok", ms: 84),
        WebResource(id: 2, name: "Gitea", address: "git.stage.local:3000", serverId: "stage-app", serverName: "stage-app", folderId: 4, state: "ok", ms: 112),
        WebResource(id: 3, name: "Jenkins", address: "ci.stage.local:8080", serverId: "stage-ci", serverName: "stage-ci", folderId: 4, state: "warn", ms: 1840),
        WebResource(id: 4, name: "Роутер", address: "192.168.1.1", serverId: "pi-gate", serverName: "pi-gate", folderId: 5, favorite: true, state: "ok", ms: 12),
        WebResource(id: 5, name: "NAS", address: "nas.home:5000", serverId: "nas", serverName: "nas", folderId: 5, online: false, state: "off"),
        WebResource(id: 6, name: "ERP Альфа", address: "erp.alfa.example", serverId: "alfa-erp", serverName: "alfa-erp", folderId: 7, state: "ok", ms: 230),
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
    func snippets() async throws -> [Snippet] {
        [Snippet(id: 1, name: "Перезапуск nginx", command: "sudo systemctl restart nginx"), Snippet(id: 2, name: "Свободное место", command: "df -h"),
         Snippet(id: 3, name: "Ошибки за час", command: "journalctl -p err --since \"1 hour ago\" --no-pager"), Snippet(id: 4, name: "Обновить пакеты", command: "sudo apt update && sudo apt upgrade -y")]
    }
    func snippetRan(id: Int64, serverID: String) async {}
    func terminalUsers(serverID: String) async -> [String] { ["root", "deploy", "www-data"] }
}

extension AppModel {
    /// The state of the application signed in to the demo server.
    static func demo() -> AppModel {
        let profile = Profile(endpoint: Endpoint(host: "ops.example.net", port: 8443), fingerprint: "SHA256:9F2AC1B7demo", login: "admin", token: "demo", csrf: "demo")
        return AppModel(store: MemoryProfileStore(profile), snapshots: MemorySnapshotStore(), makeClient: { _ in DemoAPI() })
    }
}
#endif
