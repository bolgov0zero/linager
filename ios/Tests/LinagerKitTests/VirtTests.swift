import XCTest
@testable import LinagerKit

final class VirtTests: XCTestCase {
    func testActionsFollowTheState() {
        XCTAssertEqual(VirtAction.offered(hyperV: false, state: "running", container: false), [.shutdown, .reboot, .stop, .reset])
        XCTAssertEqual(VirtAction.offered(hyperV: false, state: "running", container: true), [.shutdown, .reboot, .stop])
        XCTAssertEqual(VirtAction.offered(hyperV: true, state: "running", container: false), [.shutdown, .reboot, .pause, .save, .stop, .reset])
        XCTAssertEqual(VirtAction.offered(hyperV: false, state: "paused", container: false), [.resume, .stop])
        XCTAssertEqual(VirtAction.offered(hyperV: false, state: "template", container: false), [])
        XCTAssertEqual(VirtAction.allCases.filter(\.needsAsk), [.shutdown, .reboot, .stop, .reset])
    }

    func testListAndNames() throws {
        let json = #"{"platform":"proxmox","version":"8.3","nodes":[{"name":"pve1","online":true,"cpu":23,"cores":8,"mem":1,"max_mem":2}],"machines":[{"id":"101","name":"gitlab","kind":"vm","node":"pve1","state":"running","cpu":3,"cores":4,"mem":3,"max_mem":4,"disk":5,"uptime":6,"task":{"action":"shutdown","since":1}}]}"#
        let list = try ServerJSON.decode(VirtList.self, Data(json.utf8))
        XCTAssertTrue(list.machines[0].isBusy)
        XCTAssertEqual(list.machines[0].memoryPercent, 75)
        // a server that is no hypervisor answers with next to nothing
        let none = try ServerJSON.decode(VirtList.self, Data(#"{"available":false,"nodes":[],"machines":[]}"#.utf8))
        XCTAssertEqual(none.available, false)

        XCTAssertEqual(VirtRules.nameError(hyperV: false, snapshots: [], name: "1 bad"), "virt.snap.err.chars")
        XCTAssertEqual(VirtRules.nameError(hyperV: false, snapshots: [], name: "current"), "virt.snap.err.taken")
        XCTAssertNil(VirtRules.nameError(hyperV: true, snapshots: [], name: "before Windows update"))
        XCTAssertFalse(VirtRules.canKeepMemory(hyperV: false, container: true, state: "running"))
    }

    func testHealthAnswerAndLimits() throws {
        let json = #"{"updated":1,"level":"warn","issues":[{"key":"disk","level":"warn","subject":"database","value":12,"limit":15}],"host":{"cpu":1,"cores":4,"load1":0.5,"mem_used":1,"mem_total":2,"mem_pct":50},"process":{"version":"1","uptime":1,"cpu":1,"rss":1,"goroutines":1,"files":1,"files_max":2},"database":{"version":"16","size":10,"grow_day":null,"metrics":4,"audit":2,"connections":1,"max_connections":100,"longest_query":0.1,"writing":true},"pools":[{"name":"linager-agents","used":1,"max":10,"waits_hour":0,"waits_day":2}],"disks":null,"agents":{"online":1,"total":2},"windows":1,"thresholds":{"disk_free":15,"memory":90,"cpu":85,"cpu_minutes":10,"pool_waits":5,"problems":true,"audit":true},"history":{"step":30,"ts":[1],"cpu":[1],"mem":[2]}}"#
        let h = try ServerJSON.decode(ServerHealth.self, Data(json.utf8))
        XCTAssertEqual(h.database.other, 4)
        XCTAssertEqual(h.pools[0].short, "agents")
        XCTAssertEqual(h.pools[0].waitsDay, 2)
        XCTAssertTrue(h.thresholds.isValid)
        var bad = h.thresholds
        bad.diskFree = 90
        XCTAssertFalse(bad.isValid)
        XCTAssertTrue(String(data: try ServerJSON.encode(h.thresholds), encoding: .utf8)!.contains("\"cpu_minutes\""))
    }
}
