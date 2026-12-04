package server_test

import (
	"context"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/server"
	"github.com/bolgov0zero/linager/server/store"
)

// The limits of connections are one set of numbers: only an administrator reads and changes them, the defaults are 4
// terminals, 1 remote desktop and 1 operator, and what is outside 1..4 is refused.
func TestConnectionLimitsSetting(t *testing.T) {
	base, db := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	type view struct {
		Terminal  int `json:"terminal"`
		Desktop   int `json:"desktop"`
		Assistant int `json:"assistant"`
		Max       int `json:"max"`
	}
	var got view
	if c := admin.do("GET", "/api/connection/limits", nil, &got); c != 200 || got != (view{4, 1, 1, 4}) {
		t.Fatalf("the defaults: %d %+v", c, got)
	}
	for _, bad := range []view{{0, 1, 1, 0}, {5, 1, 1, 0}, {1, 0, 1, 0}, {1, 1, 5, 0}} {
		body := map[string]any{"terminal": bad.Terminal, "desktop": bad.Desktop, "assistant": bad.Assistant}
		if c := admin.do("PUT", "/api/connection/limits", body, nil); c != http.StatusUnprocessableEntity {
			t.Errorf("%+v: %d, want 422", bad, c)
		}
	}
	if c := admin.do("PUT", "/api/connection/limits", map[string]any{"terminal": 2, "desktop": 3, "assistant": 4}, &got); c != 200 || got != (view{2, 3, 4, 4}) {
		t.Fatalf("save: %d %+v", c, got)
	}
	ctx := context.Background()
	if l := db.ConnectionLimits(ctx); l != (store.ConnectionLimits{Terminal: 2, Desktop: 3}) || db.AssistantOperators(ctx) != 4 {
		t.Fatalf("stored: %+v, %d", l, db.AssistantOperators(ctx))
	}
	if c := admin.do("POST", "/api/users", map[string]any{"login": "helper", "password": "operator-long-password", "role": "operator",
		"modules": []string{"terminal"}}, nil); c != 200 {
		t.Fatalf("create: %d", c)
	}
	op := mustLogin(t, base, "helper", "operator-long-password")
	if c := op.do("GET", "/api/connection/limits", nil, nil); c != 403 {
		t.Errorf("an operator reads them: %d, want 403", c)
	}
}

// The three pools are apart, name themselves to PostgreSQL, share what they know about partitions, and only the one of
// the agents does not wait for the disk.
func TestSiblingPools(t *testing.T) {
	_, db := startAccountsServer(t)
	ctx := context.Background()
	agents, err := db.Sibling(ctx, store.PoolOptions{Name: "linager-test-agents", Max: 2, Min: 1, AsyncCommit: true})
	if err != nil {
		t.Fatal(err)
	}
	defer agents.Close()
	var name, commit string
	if err := agents.Pool.QueryRow(ctx, `SELECT current_setting('application_name'), current_setting('synchronous_commit')`).Scan(&name, &commit); err != nil {
		t.Fatal(err)
	}
	if name != "linager-test-agents" || commit != "off" || agents.Pool.Config().MaxConns != 2 {
		t.Fatalf("agents pool: %q %q %d", name, commit, agents.Pool.Config().MaxConns)
	}
	var n int
	if err := db.Pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE application_name IN ('linager-admin','linager-agents','linager-maintenance')`).Scan(&n); err != nil || n < 3 {
		t.Fatalf("the running server names its pools: %d %v", n, err)
	}
	now := time.Now()
	if err := db.EnsureRange(ctx, store.Tiers[0], now, now); err != nil {
		t.Fatal(err)
	}
	if err := agents.EnsureRange(ctx, store.Tiers[0], now, now); err != nil {
		t.Fatal(err)
	}
}

// A roll-up writes a bucket again only when it got more samples; what came late is taken in and the result equals a
// roll-up made from scratch. Running it again writes nothing.
func TestAggregateLateSamples(t *testing.T) {
	_, db := startAccountsServer(t)
	ctx := context.Background()
	var id string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('a','a','10.0.0.3','\x02','Debian 13','1.13.0',1) RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	raw, min1 := store.Tiers[0], store.Tiers[1]
	start := time.Now().Add(-10 * time.Minute).Truncate(time.Minute)
	if err := db.EnsureRange(ctx, raw, start, start.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	put := func(sec int, cpu float32) {
		t.Helper()
		if err := db.InsertRaw(ctx, id, []store.RawPoint{{TS: start.Add(time.Duration(sec) * time.Second), CPU: cpu}}); err != nil {
			t.Fatal(err)
		}
	}
	roll := func() {
		t.Helper()
		if err := db.Aggregate(ctx, raw, min1, start, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	row := func() (samples int, avg float32, xmin string) {
		t.Helper()
		if err := db.Pool.QueryRow(ctx, `SELECT samples, cpu_avg, xmin::text FROM metrics_1m WHERE server_id=$1 AND ts=$2`, id, start).Scan(&samples, &avg, &xmin); err != nil {
			t.Fatal(err)
		}
		return
	}
	put(5, 10)
	roll()
	_, _, first := row()
	roll()
	if _, _, again := row(); again != first {
		t.Fatalf("an unchanged bucket was written again: %s -> %s", first, again)
	}
	put(10, 30) // came late
	roll()
	if n, avg, v := row(); n != 2 || avg != 20 || v == first {
		t.Fatalf("late sample: samples=%d avg=%v", n, avg)
	}
}

// The state of many servers may be asked for at once while samples come in.
func TestMetricsConcurrentLoad(t *testing.T) {
	_, db := startAccountsServer(t)
	ctx := context.Background()
	m := server.NewMetrics(db, server.NewLive(), nil)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 5 {
				m.Get(ctx, "00000000-0000-0000-0000-000000000001")
				m.SetIgnored(ctx, "00000000-0000-0000-0000-000000000001", []string{"x.service"})
				m.Forget("00000000-0000-0000-0000-000000000001")
			}
		}()
	}
	wg.Wait()
}
