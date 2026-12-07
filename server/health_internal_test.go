package server

import (
	"slices"
	"testing"
	"time"
)

func TestHealthEvaluate(t *testing.T) {
	th := DefaultHealthThresholds()
	v := &HealthView{
		Host:     healthHost{MemPct: 96},
		Database: healthDatabase{Writing: true},
		// the database and the data folder are on one disk: one issue
		Disks: []healthDisk{{Key: "database", Total: 100, Free: 12}, {Key: "data", Total: 100, Free: 12}, {Key: "backups", Total: 200, Free: 150}},
		Pools: []healthPool{{Name: "linager-agents", WaitsHour: 6}, {Name: "linager-admin", WaitsHour: 5}},
	}
	got := evaluate(th, v, false)
	if len(got) != 3 || got[0].Key != "memory" || got[0].Level != "crit" {
		t.Fatalf("memory is critical and comes first, then the disk and one pool: %+v", got)
	}
	if got[1].Key != "disk" || got[1].Subject != "database" || got[1].Level != "warn" || got[2].Subject != "linager-agents" {
		t.Fatalf("unexpected issues: %+v", got)
	}
	if levelOfIssues(got) != "crit" || levelOfIssues(nil) != "ok" {
		t.Fatal("wrong level")
	}
}

func TestHealthCPUHistoryAndGrowth(t *testing.T) {
	now := time.Unix(1_800_000_000, 0)
	var ring []healthSample
	for i := 120; i >= 0; i-- {
		ring = append(ring, healthSample{at: now.Add(-time.Duration(i) * healthEvery), cpu: 90, mem: 50, size: int64(1000 + (120 - i)), disk: 40})
	}
	if !cpuAbove(ring, now, 85, 10) {
		t.Fatal("ten minutes over the limit are an issue")
	}
	if cpuAbove(ring[len(ring)-5:], now, 85, 10) {
		t.Fatal("two minutes of history are not ten")
	}
	ring[len(ring)-3].cpu = 10
	if cpuAbove(ring, now, 85, 10) {
		t.Fatal("one sample under the limit breaks the time")
	}
	h := history(ring, now, time.Hour, 5*time.Minute)
	if h.Step != 300 || len(h.TS) < 12 || len(h.TS) > 13 || h.CPUMax[len(h.CPUMax)-1] != 90 || slices.Min(h.CPU) >= 90 {
		t.Fatalf("unexpected history: %+v", h)
	}
	g := growthPerDay(ring)
	if g == nil || *g != 120*24 {
		t.Fatalf("120 bytes in an hour are %d a day: %v", 120*24, g)
	}
	if growthPerDay(ring[100:]) != nil {
		t.Fatal("less than an hour says nothing about a day")
	}
}
