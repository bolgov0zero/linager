package server_test

import (
	"context"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bolgov0zero/linager/agent"
	"github.com/bolgov0zero/linager/internal/config"
	"github.com/bolgov0zero/linager/server"
	"github.com/bolgov0zero/linager/server/store"
)

type movedServer struct {
	api *apiClient
	db  *store.Store
	cfg *config.Server
}

// startServer brings up a whole server on a wiped database and signs its administrator in.
func startServer(t *testing.T, ctx context.Context, dsn string) movedServer {
	t.Helper()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close(ctx)
	dir := t.TempDir()
	cfg := &config.Server{DataDir: dir}
	cfg.Database.DSN = dsn
	cfg.App.Listen, cfg.Agents.Listen = freeAddr(t), freeAddr(t)
	cfg.Agents.Hosts = []string{"127.0.0.1"}
	cfg.Admin.CookieSecure = "never"
	if err := server.InitKeys(dir, cfg.Agents.Hosts); err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := server.CreateAdmin(ctx, db, "Admin", "a-long-test-password"); err != nil {
		t.Fatal(err)
	}
	runCtx, stop := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := server.Run(runCtx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil))); err != nil {
			t.Log("server:", err)
		}
	}()
	t.Cleanup(func() { stop(); <-done })
	waitFor(t, "server listening", func() bool {
		c, err := net.Dial("tcp", cfg.App.Listen)
		if err == nil {
			_ = c.Close()
		}
		return err == nil
	})
	jar, _ := cookiejar.New(nil)
	api := &apiClient{t: t, base: "https://" + cfg.App.Listen, hc: testClient(jar)}
	var lr struct{ CSRF string }
	if code := api.do("POST", "/api/login", map[string]string{"login": "admin", "password": "a-long-test-password"}, &lr); code != 200 {
		t.Fatalf("login: %d", code)
	}
	api.csrf = lr.CSRF
	return movedServer{api: api, db: db, cfg: cfg}
}

type moveJob struct {
	ID       string `json:"id"`
	State    string `json:"state"`
	Error    string `json:"error"`
	Progress int    `json:"progress"`
}

// TestMoveDeviceToAnotherServer runs two servers and a real agent: a failed move leaves the agent where it was, a canceled
// one too, and a successful one carries the device with all that was set on it, the history included. It needs two
// throw-away databases: LINAGER_TEST_DSN and the same one with the name ending in "_b".
func TestMoveDeviceToAnotherServer(t *testing.T) {
	dsn := os.Getenv("LINAGER_TEST_DSN")
	if dsn == "" {
		t.Skip("LINAGER_TEST_DSN is not set")
	}
	u, err := url.Parse(dsn)
	if err != nil || !strings.Contains(u.Path, "test") {
		t.Fatal("LINAGER_TEST_DSN must be a URL of a database with 'test' in its name")
	}
	u2 := *u
	u2.Path += "_b"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if c, err := pgx.Connect(ctx, u2.String()); err != nil {
		t.Skipf("the second database %s is not there: %v", u2.Path, err)
	} else {
		_ = c.Close(ctx)
	}
	a := startServer(t, ctx, dsn)
	b := startServer(t, ctx, u2.String())

	// --- the agent is paired with A by an install link that approves it ---
	var link struct {
		Token string `json:"token"`
	}
	if c := a.api.do("POST", "/api/join-tokens", map[string]any{"ttl_seconds": 3600, "max_uses": 1, "auto_approve": true}, &link); c != 200 || link.Token == "" {
		t.Fatalf("join link: %d", c)
	}
	var connect struct {
		Fingerprint string `json:"fingerprint"`
	}
	a.api.do("GET", "/api/connect", nil, &connect)
	data := t.TempDir()
	if err := agent.Enroll(ctx, agent.EnrollOptions{Server: a.cfg.Agents.Listen, Fingerprint: connect.Fingerprint, DataDir: data, AgentVersion: "1.24.0",
		JoinToken: link.Token, PollEvery: 50 * time.Millisecond, Show: func(string, string, string) {}}); err != nil {
		t.Fatalf("enroll: %v", err)
	}
	var stopAgent context.CancelFunc
	var agentDone chan struct{}
	startAgent := func() {
		var actx context.Context
		actx, stopAgent = context.WithCancel(ctx) //nolint:gosec // canceled by halt
		agentDone = make(chan struct{})
		go func() {
			defer close(agentDone)
			_ = agent.Run(actx, agent.RunOptions{DataDir: data, AgentVersion: "1.24.0", Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
				PingEvery: 200 * time.Millisecond, SampleEvery: 500 * time.Millisecond, Collector: fakeCollector{boot: time.Now().Add(-time.Hour).Unix()}})
		}()
	}
	halt := func() { stopAgent(); <-agentDone }
	startAgent()
	defer func() { halt() }()

	type srvView struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Online bool   `json:"online"`
	}
	list := func(s movedServer) []srvView {
		var out []srvView
		s.api.do("GET", "/api/servers", nil, &out)
		return out
	}
	online := func(s movedServer) bool { l := list(s); return len(l) == 1 && l[0].Online }
	waitFor(t, "agent online on A", func() bool { return online(a) })
	id := list(a)[0].ID

	// --- what an administrator has set on the device ---
	var top, sub struct {
		ID int64 `json:"id"`
	}
	a.api.do("POST", "/api/groups", map[string]any{"name": "Office"}, &top)
	a.api.do("POST", "/api/groups", map[string]any{"name": "Warehouse", "parent_id": top.ID}, &sub)
	for path, body := range map[string]any{
		"/group": map[string]any{"group_id": sub.ID}, "/tags": map[string]any{"tags": []string{"prod", "db"}},
		"/note": map[string]any{"text": "keep me"}, "/proxy": map[string]any{"enabled": true, "allow": "127.0.0.1"},
	} {
		if c := a.api.do("PUT", "/api/servers/"+id+path, body, nil); c != 200 {
			t.Fatalf("set %s: %d", path, c)
		}
	}
	if _, err := a.db.CreateWebResource(ctx, &store.WebResource{ServerID: id, Name: "Grafana", Icon: "globe", Address: "http://127.0.0.1:3000", TLSMode: "off", Kind: "web"}); err != nil {
		t.Fatal(err)
	}
	if err := a.db.SetServiceIgnored(ctx, id, "noisy.service", true); err != nil {
		t.Fatal(err)
	}
	if err := a.db.SetTerminalAutorun(ctx, id, "uptime", true); err != nil {
		t.Fatal(err)
	}
	// more than one piece of the one-minute tier, and some of the hourly one
	const minutes = 9000
	start := time.Now().UTC().Truncate(time.Minute).Add(-minutes * time.Minute)
	for tier, n := range map[string]int{"1m": minutes, "1h": 100} {
		step := time.Minute
		if tier == "1h" {
			step = time.Hour
		}
		h := &store.HistoryRows{Tier: tier, Cols: make([][]float32, 20)}
		for i := range n {
			h.TS = append(h.TS, start.Add(time.Duration(i)*step))
			h.Samples = append(h.Samples, 12)
			for c := range h.Cols {
				h.Cols[c] = append(h.Cols[c], float32(c))
			}
		}
		if err := a.db.WriteHistory(ctx, id, h, time.Time{}); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.db.AddEvent(ctx, id, time.Now().Add(-time.Hour), "offline", "was away"); err != nil {
		t.Fatal(err)
	}

	// --- the go-between, as the application does it ---
	type manifest struct {
		Devices []struct {
			Block        string         `json:"block"`
			HistoryBytes int64          `json:"history_bytes"`
			Passport     store.Passport `json:"passport"`
		} `json:"devices"`
	}
	var man manifest
	if c := a.api.do("POST", "/api/migrations/manifest", map[string]any{"ids": []string{id}}, &man); c != 200 || len(man.Devices) != 1 {
		t.Fatalf("manifest: %d %+v", c, man)
	}
	if man.Devices[0].Block != "" || man.Devices[0].HistoryBytes == 0 {
		t.Fatalf("manifest: %+v", man.Devices[0])
	}
	want := man.Devices[0].Passport
	var target struct {
		Fingerprint string            `json:"fingerprint"`
		Addresses   map[string]string `json:"addresses"`
	}
	expect := func() {
		if c := b.api.do("POST", "/api/migrations/incoming", map[string]any{"devices": []store.Passport{want}}, &target); c != 200 {
			t.Fatalf("expect: %d", c)
		}
	}
	bAddr := b.cfg.Agents.Listen
	job := func() moveJob {
		var l []moveJob
		a.api.do("GET", "/api/migrations", nil, &l)
		if len(l) != 1 {
			return moveJob{}
		}
		return l[0]
	}
	start0 := func(address, fp string, history bool) {
		var out struct {
			Started []string          `json:"started"`
			Skipped map[string]string `json:"skipped"`
		}
		if c := a.api.do("POST", "/api/migrations", map[string]any{"target": "B", "address": address, "fingerprint": fp, "history": history, "ids": []string{id}}, &out); c != 200 || len(out.Started) != 1 {
			t.Fatalf("start: %d %+v", c, out)
		}
	}

	// --- a target nothing answers at: the device stays ---
	expect()
	start0(freeAddr(t), target.Fingerprint, false)
	waitFor(t, "the move fails", func() bool { return job().State == "failed" })
	if j := job(); j.Error != "address" {
		t.Fatalf("reason: %+v", j)
	}
	// --- a wrong certificate ---
	start0(bAddr, "SHA256:0000000000000000000000000000000000000000000", false)
	waitFor(t, "the pin fails", func() bool { j := job(); return j.State == "failed" && j.Error == "pin" })
	// --- a target that does not expect it ---
	if c := b.api.do("DELETE", "/api/migrations/incoming", map[string]any{"pubkeys": [][]byte{want.Pubkey}}, nil); c != 200 {
		t.Fatalf("drop: %d", c)
	}
	start0(bAddr, target.Fingerprint, false)
	waitFor(t, "B refuses", func() bool { j := job(); return j.State == "failed" && j.Error == "refused" })

	// --- canceled while the agent is away: nothing happens when it is back ---
	expect()
	halt()
	waitFor(t, "agent gone", func() bool { l := list(a); return len(l) == 1 && !l[0].Online })
	start0(bAddr, target.Fingerprint, false)
	if j := job(); j.State != "waiting" {
		t.Fatalf("a job for an agent that is away: %+v", j)
	}
	if c := a.api.do("DELETE", "/api/migrations/"+id, nil, nil); c != 200 {
		t.Fatalf("cancel: %d", c)
	}
	startAgent()
	waitFor(t, "agent back on A", func() bool { return online(a) })
	time.Sleep(time.Second)
	if !online(a) || len(list(b)) != 0 || job().State != "canceled" {
		t.Fatalf("a canceled move went on: %+v %+v", job(), list(b))
	}

	// --- the move, told to an agent that is away, with the history ---
	halt()
	start0(bAddr, target.Fingerprint, true)
	startAgent()
	waitFor(t, "the device on B", func() bool { return online(b) && len(list(a)) == 0 })
	waitFor(t, "the job done", func() bool { return job().State == "done" })
	newID := list(b)[0].ID
	if newID == id {
		t.Fatal("the target must give its own id")
	}
	got, err := b.db.PassportOf(ctx, newID)
	if err != nil {
		t.Fatal(err)
	}
	got.AgentVersion, got.Hostname, got.OS = want.AgentVersion, want.Hostname, want.OS
	got.NoteBy = want.NoteBy
	if !reflect.DeepEqual(*got, want) {
		t.Fatalf("the device changed on the way:\n got %+v\nwant %+v", *got, want)
	}
	for tier, n := range map[string]int64{"1m": minutes, "1h": 100} {
		tr, _ := store.TierByName(tier)
		c, err := b.db.HistoryCount(ctx, newID, tr)
		if err != nil || c < n { // B rolls up what the agent sends now as well
			t.Fatalf("history of %s: %d, want %s (%v)", tier, c, strconv.FormatInt(n, 10), err)
		}
	}
	ev, err := b.db.AllEvents(ctx, newID)
	if err != nil || !hasEvent(ev, "was away") {
		t.Fatalf("events: %+v %v", ev, err)
	}
	if c := a.api.do("POST", "/api/migrations", map[string]any{"target": "B", "address": bAddr, "fingerprint": target.Fingerprint, "ids": []string{id}}, nil); c != 200 {
		t.Fatalf("a move of a device that is gone: %d", c)
	}
	var state struct {
		Here [][]byte `json:"here"`
	}
	if c := b.api.do("POST", "/api/migrations/incoming/check", map[string]any{"devices": []map[string]any{{"pubkey": want.Pubkey}}}, &state); c != 200 || len(state.Here) != 1 {
		t.Fatalf("check: %d %+v", c, state)
	}
	if c := a.api.do("DELETE", "/api/migrations?finished=1", nil, nil); c != http.StatusOK || job().ID != "" {
		t.Fatalf("forget the finished: %d %+v", c, job())
	}
}

func hasEvent(ev []store.HistoryEvent, msg string) bool {
	for _, e := range ev {
		if e.Message == msg {
			return true
		}
	}
	return false
}
