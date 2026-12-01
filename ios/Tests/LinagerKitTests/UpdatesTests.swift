import Foundation
import Testing
@testable import LinagerKit

@Suite("Updates of the server and of the agents")
struct UpdatesTests {
    private let sample = #"""
    {
      "channel": "stable",
      "server": {
        "current": "1.6.0", "available": "1.7.0", "checked_at": 1796000000, "check_error": "",
        "notes": ["One file of icons", "The iPhone application reads the list of uses"], "notes_version": "1.7.0",
        "db_migrations": {"applied": 34, "shipped": 34, "pending": 0}, "last_backup": 1795990000, "source": "github.com/bolgov0zero/linager",
        "can_update": true,
        "update_run": {"run_id": "r1", "state": "running", "from": "1.6.0", "to": "1.7.0", "started_at": 1796000100, "finished_at": 0,
          "steps": [{"id": "verify", "state": "done", "started_ms": 1, "finished_ms": 2}, {"id": "backup", "state": "running", "started_ms": 3}, {"id": "stop", "state": "pending"}]}
      },
      "cache": [{"version": "1.7.0", "size": 50503680, "downloaded_at": 1796000050, "verified": true, "downloaded": true}],
      "cache_prunable": 1,
      "agents": [
        {"id": "a", "name": "web-01", "os": "Debian 13", "address": "10.0.1.11", "version": "1.5.4", "status": "available", "online": true, "target": "1.6.0", "steps_total": 5},
        {"id": "b", "name": "alfa-erp", "os": "Windows Server 2019", "address": "172.16.4.10", "version": "1.5.4", "status": "available", "online": true, "manual": true, "steps_total": 5},
        {"id": "c", "name": "db-01", "os": "Debian 12", "address": "10.0.2.21", "version": "1.5.4", "status": "updating", "online": true, "step": 2, "steps_total": 5, "step_id": "verify", "message": "checking"},
        {"id": "d", "name": "nas", "os": "Debian 12", "address": "192.168.1.20", "version": "1.5.2", "status": "available", "online": false, "steps_total": 5},
        {"id": "e", "name": "stage-ci", "os": "Ubuntu 26.04", "address": "10.0.5.11", "version": "1.5.4", "status": "failed", "online": true, "steps_total": 5, "message": "did not confirm",
          "steps": [{"id": "download", "state": "done"}, {"id": "confirm", "state": "failed", "detail": "no answer in 30 s"}]},
        {"id": "f", "name": "web-02", "os": "Debian 13", "address": "10.0.1.12", "version": "1.6.0", "status": "current", "online": true, "steps_total": 5}
      ],
      "rollout": {"state": "running", "mode": "first_then_rest", "stop_on_error": true, "version": "1.6.0"},
      "history": [{"id": 7, "ts": 1795000000, "kind": "agents", "from": "1.5.4", "to": "1.6.0", "status": "success", "detail": "8 of 8"}],
      "min_agent": "0.1.0", "agents_target": "1.6.0", "latest_known": "1.7.0"
    }
    """#

    private func info() throws -> UpdatesInfo { try JSONDecoder().decode(UpdatesInfo.self, from: Data(sample.utf8)) }

    @Test func theAnswerOfTheServerIsRead() throws {
        let i = try info()
        #expect(i.channel == "stable")
        #expect(i.server.current == "1.6.0" && i.server.available == "1.7.0" && i.server.hasNewer)
        #expect(i.server.notes.count == 2 && i.server.notesVersion == "1.7.0")
        #expect(i.server.migrations.pending == 0 && i.server.canUpdate)
        #expect(i.server.run.isRunning && i.server.run.steps.map(\.id) == ["verify", "backup", "stop"] && i.server.run.steps[1].state == "running")
        #expect(i.cache.first?.version == "1.7.0" && i.cache.first?.verified == true && i.cachePrunable == 1)
        #expect(i.agents.count == 6 && i.rollout?.state == "running" && i.rollout?.stopOnError == true)
        #expect(i.history.first?.kind == "agents" && i.history.first?.status == "success")
        #expect(i.agentsTarget == "1.6.0")
    }

    @Test func aMissingFieldIsNotAnError() throws {
        let i = try JSONDecoder().decode(UpdatesInfo.self, from: Data(#"{"server":{"current":"1.7.0"}}"#.utf8))
        #expect(i.server.current == "1.7.0" && !i.server.hasNewer && !i.server.run.isRunning && i.agents.isEmpty && i.rollout == nil)
    }

    @Test func theNewestServerHasNothingNewer() throws {
        let same = try JSONDecoder().decode(UpdatesInfo.self, from: Data(#"{"server":{"current":"1.7.0","available":"1.7.0"}}"#.utf8))
        #expect(!same.server.hasNewer)
        let none = try JSONDecoder().decode(UpdatesInfo.self, from: Data(#"{"server":{"current":"1.7.0","available":""}}"#.utf8))
        #expect(!none.server.hasNewer)
    }

    @Test func whichAgentsCanBeUpdated() throws {
        let i = try info()
        // offered and on the line: web-01, and stage-ci whose last update failed (it can be tried again); a Windows agent with its MSI, one that is
        // off the line, one that is busy and the current one are not
        #expect(i.agentsToUpdate.map(\.name) == ["web-01", "stage-ci"])
        #expect(i.agentsBusy.map(\.name) == ["db-01"])
        #expect(i.agentsWithProblems.map(\.name) == ["nas", "stage-ci"])
        #expect(i.agents.first { $0.name == "alfa-erp" }?.isWindows == true)
        #expect(i.agents.first { $0.name == "db-01" }?.progress == 0.4)
        #expect(i.isBusy) // the server is updating, the rollout goes on
    }

    @Test func theFiltersAndTheirCounts() throws {
        let i = try info()
        #expect(UpdateCounts(i) == UpdateCounts.make(all: 6, need: 3, problems: 2))
        func names(_ f: UpdateFilter) -> [String] { i.agents.filter(f.passes).map(\.name) }
        #expect(names(.all).count == 6)
        #expect(names(.need) == ["web-01", "db-01", "stage-ci"])
        #expect(names(.problems) == ["nas", "stage-ci"])
    }

    @Test func anIdleServerIsNotBusy() throws {
        let idle = UpdatesInfo(server: UpdateServer(current: "1.7.0"), agents: [UpdateAgent(id: "x", name: "x", status: "current")])
        #expect(!idle.isBusy)
        #expect(UpdatesInfo(server: UpdateServer(run: ServerUpdateRun(state: "failed"))).server.run.hasOutcome)
        #expect(!ServerUpdateRun(state: "running").hasOutcome)
    }

    @Test func theOrdersOfTheRolloutHaveTheWordsOfTheServer() {
        #expect(UpdateRolloutMode.allCases.map(\.rawValue) == ["first_then_rest", "one_by_one", "all"])
    }
}

private extension UpdateCounts {
    static func make(all: Int, need: Int, problems: Int) -> UpdateCounts {
        var c = UpdateCounts(UpdatesInfo())
        c.all = all; c.need = need; c.problems = problems
        return c
    }
}

@Suite("Version label")
struct VersionLabelTests {
    @Test func oneVInFront() {
        #expect("1.7.0".versionLabel == "v1.7.0")
        #expect("v1.7.0".versionLabel == "v1.7.0")
        #expect("V1.7.0-beta.2".versionLabel == "v1.7.0-beta.2")
        #expect("".versionLabel == "")
    }
}
