package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/bolgov0zero/linager/agent"
	"github.com/bolgov0zero/linager/internal/config"
	"github.com/bolgov0zero/linager/internal/pki"
	"github.com/bolgov0zero/linager/server"
	"github.com/bolgov0zero/linager/server/store"
)

type certsView struct {
	Server struct {
		Generation  int    `json:"generation"`
		Fingerprint string `json:"fingerprint"`
	} `json:"server"`
	CA struct {
		Generation int  `json:"generation"`
		Previous   bool `json:"previous"`
	} `json:"ca"`
	Agents []struct {
		ID               string `json:"id"`
		Online           bool   `json:"online"`
		Ready            bool   `json:"ready"`
		CA               int    `json:"ca"`
		ServerGeneration int    `json:"server_generation"`
	} `json:"agents"`
}

// TestCertificates: a real agent follows a replaced server certificate, connected or away, and gets a certificate of a
// new CA.
func TestCertificates(t *testing.T) {
	dsn := os.Getenv("LINAGER_TEST_DSN")
	if dsn == "" {
		t.Skip("LINAGER_TEST_DSN is not set")
	}
	if !strings.Contains(dsn, "test") {
		t.Fatal("refusing to wipe a database whose DSN does not contain 'test'")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pc, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pc.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	_ = pc.Close(ctx)

	dir := t.TempDir()
	cfg := &config.Server{DataDir: dir}
	cfg.Database.DSN = dsn
	cfg.Agents.Listen, cfg.App.Listen = freeAddr(t), freeAddr(t)
	cfg.Agents.Hosts = []string{"127.0.0.1"}
	cfg.Admin.CookieSecure = "never"
	cfg.Admin.LoginRate = 1000
	if err := server.InitKeys(dir, cfg.Agents.Hosts); err != nil {
		t.Fatal(err)
	}
	keys, err := server.LoadKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	first := pki.Fingerprint(keys.DER())
	db, err := store.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := server.CreateAdmin(ctx, db, "admin", "a-long-test-password"); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_ = server.Run(ctx, cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
		close(done)
	}()
	defer func() { cancel(); <-done }()
	waitFor(t, "server", func() bool { return portOpen(cfg.App.Listen) })

	jar, _ := cookiejar.New(nil)
	api := &apiClient{t: t, base: "https://" + cfg.App.Listen, hc: testClient(jar)}
	var lr struct{ CSRF string }
	if code := api.do("POST", "/api/login", map[string]string{"login": "admin", "password": "a-long-test-password"}, &lr); code != 200 {
		t.Fatalf("login: %d", code)
	}
	api.csrf = lr.CSRF
	confirm := map[string]any{"confirm": true}

	pair := func(fp string) string {
		data := t.TempDir()
		shown := make(chan string, 1)
		result := make(chan error, 1)
		go func() {
			result <- agent.Enroll(ctx, agent.EnrollOptions{
				Server: cfg.Agents.Listen, Fingerprint: fp, DataDir: data, AgentVersion: "1.21.0", PollEvery: 100 * time.Millisecond,
				Show: func(k, _, _ string) { shown <- k },
			})
		}()
		var key string
		select {
		case key = <-shown:
		case err := <-result:
			t.Fatalf("enroll: %v", err)
		}
		var pending []struct {
			ID string `json:"id"`
		}
		waitFor(t, "pending enrollment", func() bool {
			api.do("GET", "/api/enrollments", nil, &pending)
			return len(pending) == 1
		})
		if code := api.do("POST", "/api/enrollments/"+pending[0].ID+"/approve", map[string]string{"key": key}, nil); code != 200 {
			t.Fatalf("approve: %d", code)
		}
		if err := <-result; err != nil {
			t.Fatalf("enroll: %v", err)
		}
		return data
	}
	start := func(data string) (stop func()) {
		actx, stopAgent := context.WithCancel(ctx)
		ended := make(chan struct{})
		go func() {
			_ = agent.Run(actx, agent.RunOptions{
				DataDir: data, AgentVersion: "1.21.0", Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
				PingEvery: 100 * time.Millisecond, SampleEvery: time.Second, Collector: fakeCollector{boot: time.Now().Unix()},
			})
			close(ended)
		}()
		return func() { stopAgent(); <-ended }
	}
	pinned := func(data string) string {
		b, err := os.ReadFile(filepath.Join(data, "state.json"))
		if err != nil {
			t.Fatal(err)
		}
		var st struct {
			FP string `json:"server_fp"`
		}
		if err := json.Unmarshal(b, &st); err != nil {
			t.Fatal(err)
		}
		return st.FP
	}
	view := func() certsView {
		var v certsView
		if code := api.do("GET", "/api/certificates", nil, &v); code != 200 {
			t.Fatalf("certificates: %d", code)
		}
		return v
	}

	data := pair(first)
	stop := start(data)
	waitFor(t, "agent online", func() bool { v := view(); return len(v.Agents) == 1 && v.Agents[0].Online })
	if v := view(); v.Server.Generation != 1 || v.Server.Fingerprint != first || v.CA.Generation != 1 || !v.Agents[0].Ready || v.Agents[0].CA != 1 || v.Agents[0].ServerGeneration != 1 {
		t.Fatalf("before: %+v", v)
	}

	// --- a replaced server certificate: the connected agent follows it ---
	if code := api.do("POST", "/api/certificates/server", map[string]any{}, nil); code != 400 {
		t.Fatalf("without a confirmation: %d", code)
	}
	var after certsView
	if code := api.do("POST", "/api/certificates/server", confirm, &after); code != 200 || after.Server.Generation != 2 || after.Server.Fingerprint == first {
		t.Fatalf("replace: %d %+v", code, after.Server)
	}
	// the application's connections are closed a moment later; a request that meets that is not the test
	time.Sleep(2 * time.Second)
	api.hc.CloseIdleConnections()
	waitFor(t, "agent on the new certificate", func() bool {
		v := view()
		return v.Agents[0].Online && v.Agents[0].ServerGeneration == 2 && pinned(data) == after.Server.Fingerprint
	})

	// --- away during a replacement: the agent follows when it comes back, over two steps ---
	stop()
	if code := api.do("POST", "/api/certificates/server", confirm, &after); code != 200 || after.Server.Generation != 3 {
		t.Fatalf("replace again: %d", code)
	}
	time.Sleep(2 * time.Second)
	api.hc.CloseIdleConnections()
	if code := api.do("POST", "/api/certificates/server", confirm, &after); code != 200 || after.Server.Generation != 4 {
		t.Fatalf("replace a third time: %d", code)
	}
	time.Sleep(2 * time.Second)
	api.hc.CloseIdleConnections()
	stop = start(data)
	waitFor(t, "agent back on the newest certificate", func() bool {
		v := view()
		return v.Agents[0].Online && v.Agents[0].ServerGeneration == 4 && pinned(data) == after.Server.Fingerprint
	})

	// a new agent pins what the server shows now
	second := pair(after.Server.Fingerprint)
	if pinned(second) != after.Server.Fingerprint {
		t.Fatal("a new agent pins the current certificate")
	}

	// --- a new CA: the connected agent gets a certificate of it at once, the one that is away when it connects ---
	if code := api.do("POST", "/api/certificates/ca", confirm, nil); code != 200 {
		t.Fatalf("new CA: %d", code)
	}
	if code := api.do("POST", "/api/certificates/ca", confirm, nil); code != 409 {
		t.Fatalf("a second CA while the first replaced one is trusted: %d", code)
	}
	waitFor(t, "agent with a certificate of the new CA", func() bool {
		for _, a := range view().Agents {
			if a.Online && a.CA == 2 {
				return true
			}
		}
		return false
	})
	stopSecond := start(second)
	defer stopSecond()
	waitFor(t, "both agents with certificates of the new CA", func() bool {
		v := view()
		return len(v.Agents) == 2 && v.Agents[0].Online && v.Agents[1].Online && v.Agents[0].CA == 2 && v.Agents[1].CA == 2
	})
	if code := api.do("DELETE", "/api/certificates/ca/previous", confirm, nil); code != 200 || view().CA.Previous {
		t.Fatalf("remove the previous CA: %d", code)
	}
	// without the old CA both connect with what they have now
	stop()
	stop = start(data)
	defer stop()
	waitFor(t, "agent connects without the old CA", func() bool {
		for _, a := range view().Agents {
			if !a.Online {
				return false
			}
		}
		return true
	})
	if code := api.do("POST", "/api/certificates/agents", map[string]any{}, nil); code != 200 {
		t.Fatalf("reissue: %d", code)
	}
}
