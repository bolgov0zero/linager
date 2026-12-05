package server_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/server"
	"github.com/bolgov0zero/linager/server/store"
)

type metricsSettings struct {
	store.MetricsSettings
	Tiers []struct {
		ID    string `json:"id"`
		Bytes int64  `json:"bytes"`
	} `json:"tiers"`
	Guard store.GuardState `json:"guard"`
}

// fill writes enough rows of a server into the partition of a rolled-up tier at ts for the partition to weigh something.
func fill(t *testing.T, db *store.Store, tier, serverID string, ts time.Time, cpu float32) {
	t.Helper()
	tr, _ := store.TierByName(tier)
	ctx := context.Background()
	if err := db.EnsurePartition(ctx, tr, ts); err != nil {
		t.Fatal(err)
	}
	_, err := db.Pool.Exec(ctx, `INSERT INTO `+tr.Table+` SELECT $1, $2::timestamptz + n * interval '1 millisecond', 1,
		$3,$3,$3,$3, 1,1,1,1, 1,1,1,1, 1,1,1,1, 1,1,1,1 FROM generate_series(1,1000) n ON CONFLICT DO NOTHING`, serverID, ts, cpu)
	if err != nil {
		t.Fatal(err)
	}
}

func partitionCount(t *testing.T, db *store.Store, tier string) int {
	t.Helper()
	tr, _ := store.TierByName(tier)
	p, err := db.Partitions(context.Background(), tr)
	if err != nil {
		t.Fatal(err)
	}
	return len(p)
}

func TestMetricsRetentionAndDiskGuard(t *testing.T) {
	base, db := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	ctx := context.Background()

	var got metricsSettings
	if c := admin.do("GET", "/api/metrics/settings", nil, &got); c != 200 || got.MetricsSettings != store.DefaultMetricsSettings() || len(got.Tiers) != 5 {
		t.Fatalf("the defaults: %d %+v", c, got)
	}
	std := map[string]any{"m1": 7, "m5": 90, "m15": 180, "h1": 360, "warn_pct": 15, "drop_oldest": true}
	with := func(k string, v any) map[string]any {
		m := map[string]any{"confirm": true}
		for key, val := range std {
			m[key] = val
		}
		m[k] = v
		return m
	}
	for _, bad := range []map[string]any{with("m1", 0), with("m1", 91), with("m5", 6), with("h1", 100), with("warn_pct", 5)} {
		if c := admin.do("PUT", "/api/metrics/settings", bad, nil); c != http.StatusUnprocessableEntity {
			t.Errorf("%v: %d, want 422", bad, c)
		}
	}

	var srv string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name, agent_pubkey) VALUES ('s', '\x01') RETURNING id::text`).Scan(&srv); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	noon := func(daysAgo int) time.Time {
		return now.Truncate(24*time.Hour).AddDate(0, 0, -daysAgo).Add(12 * time.Hour)
	}
	for d := 1; d <= 5; d++ {
		fill(t, db, "1m", srv, noon(d), 10)
	}
	fill(t, db, "5m", srv, noon(20), 50)

	// the dates a tier no longer holds are read from the coarser one
	var hist struct {
		Tier    string `json:"tier"`
		Points  []struct{ TS int64 }
		Periods []struct{ ID string } `json:"periods"`
	}
	if c := admin.do("GET", "/api/servers/"+srv+"/metrics?period=30d", nil, &hist); c != 200 || hist.Tier != "5m" {
		t.Fatalf("history: %d %+v", c, hist)
	}
	if c := admin.do("GET", "/api/servers/"+srv+"/metrics?period=7d", nil, &hist); c != 200 || hist.Tier != "1m" || len(hist.Periods) != 7 {
		t.Fatalf("history: %d %+v", c, hist)
	}

	// shorter retention deletes data, so it needs a word; then it applies at once
	short := map[string]any{"m1": 2, "m5": 14, "m15": 30, "h1": 90, "warn_pct": 15, "drop_oldest": true}
	if c := admin.do("PUT", "/api/metrics/settings", short, nil); c != http.StatusConflict {
		t.Fatalf("without a confirmation: %d", c)
	}
	before := partitionCount(t, db, "1m")
	short["confirm"] = true
	if c := admin.do("PUT", "/api/metrics/settings", short, &got); c != 200 || got.M1 != 2 {
		t.Fatalf("save: %d %+v", c, got)
	}
	if after := partitionCount(t, db, "1m"); after >= before {
		t.Fatalf("old partitions stay: %d, were %d", after, before)
	}
	if c := admin.do("GET", "/api/servers/"+srv+"/metrics?period=7d", nil, &hist); c != 200 || hist.Tier != "5m" || len(hist.Periods) != 5 {
		t.Fatalf("a shorter retention reads a coarser tier and hides what cannot be filled: %d %+v", c, hist)
	}
	// 90 days come from the hourly tier now
	if c := admin.do("GET", "/api/servers/"+srv+"/metrics?period=90d", nil, &hist); c != 200 || hist.Tier != "1h" {
		t.Fatalf("history: %d %+v", c, hist)
	}

	// the disk guard drops the oldest partitions, never the ones within the shortest retention, and keeps writing
	for d := 1; d <= 2; d++ {
		fill(t, db, "1m", srv, noon(d), 10)
	}
	var avail uint64 = 40 << 30 // 4 % of the disk
	var paused bool
	sched := &server.Scheduler{DB: db, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Disk:  func() (server.DiskUsage, bool) { return server.DiskUsage{Total: 1000 << 30, Avail: avail}, true },
		Pause: func(on bool) { paused = on }}
	sched.Guard(ctx, now)
	state := db.GuardState(ctx)
	if state.Last == nil || state.Last.Dropped[0].Tier != "1m" || state.Last.Bytes == 0 || paused {
		t.Fatalf("guard: %+v paused=%v", state.Last, paused)
	}
	tr, _ := store.TierByName("1m")
	parts, _ := db.Partitions(ctx, tr)
	for _, p := range parts {
		if p.End.Before(now.Add(-48*time.Hour)) && p.Bytes > 64<<10 {
			t.Errorf("an old partition stays: %s", p.Name)
		}
	}
	if has, _ := db.HasData(ctx, srv, tr, noon(1).Add(-time.Hour), now); !has {
		t.Fatal("yesterday is within the shortest retention and must stay")
	}
	avail = 100 << 20 // nothing left to drop and no room
	sched.Guard(ctx, now)
	if !paused || db.GuardState(ctx).PausedSince == 0 {
		t.Fatal("the last resort: the writing stops")
	}
	avail = 200 << 30
	sched.Guard(ctx, now)
	if paused || db.GuardState(ctx).PausedSince != 0 {
		t.Fatal("the writing is on again")
	}
	rows, err := db.AuditList(ctx, store.AuditFilter{Action: "metrics."})
	if err != nil || len(rows) < 4 {
		t.Fatalf("the journal: %d %v", len(rows), err)
	}
}
