package server_test

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/bolgov0zero/linager/agent"
	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/qsfile"
	"github.com/bolgov0zero/linager/server"
)

// qsPerson stands in for the window of the program: it answers the questions as it is told.
type qsPerson struct {
	mu    sync.Mutex
	allow bool
	asked []agent.QSOperator
	now   *agent.QSOperator
}

func (p *qsPerson) Status(string) {}
func (p *qsPerson) Ask(_ context.Context, op agent.QSOperator) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.asked = append(p.asked, op)
	return p.allow
}
func (p *qsPerson) Session(op *agent.QSOperator) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.now = op
}
func (p *qsPerson) questions() int             { p.mu.Lock(); defer p.mu.Unlock(); return len(p.asked) }
func (p *qsPerson) current() *agent.QSOperator { p.mu.Lock(); defer p.mu.Unlock(); return p.now }
func (p *qsPerson) set(allow bool)             { p.mu.Lock(); p.allow = allow; p.mu.Unlock() }

type qsRow struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	User      string `json:"user"`
	Elevated  bool   `json:"elevated"`
	Switching bool   `json:"switching"`
	Busy      string `json:"busy"`
	Tags      []struct {
		Name string `json:"name"`
	} `json:"tags"`
}

func qsList(c *apiClient) []qsRow {
	var out struct {
		Computers []qsRow `json:"computers"`
	}
	c.do("GET", "/api/quicksupport/computers", nil, &out)
	return out.Computers
}

// openQS opens the Assistant of a computer and returns the socket with the first frames: "waiting", then "granted" or the end.
func openQS(t *testing.T, c *apiClient, id string) (*websocket.Conn, []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	h := http.Header{}
	u := c.base + "/api/servers/" + id + "/assistant?session=console"
	req, _ := http.NewRequest("GET", u, nil)
	for _, ck := range c.hc.Jar.Cookies(req.URL) {
		h.Add("Cookie", ck.String())
	}
	h.Set("Origin", c.base)
	ws, _, err := websocket.Dial(ctx, "wss"+strings.TrimPrefix(u, "https"), &websocket.DialOptions{HTTPClient: &http.Client{Transport: c.hc.Transport}, HTTPHeader: h})
	if err != nil {
		t.Fatalf("open the Assistant: %v", err)
	}
	var seen []string
	for {
		_, b, err := ws.Read(ctx)
		if err != nil {
			return ws, seen
		}
		switch b[0] {
		case assist.TypeConsent:
			var m assist.Consent
			_ = json.Unmarshal(b[1:], &m)
			seen = append(seen, m.State)
			if m.State == assist.ConsentGranted {
				return ws, seen
			}
		case assist.TypeEnd:
			var m assist.End
			_ = json.Unmarshal(b[1:], &m)
			return ws, append(seen, m.Reason)
		}
	}
}

func TestQuickSupport(t *testing.T) {
	server.SetQuickSupportProgram(func() ([]byte, error) { return []byte("MZ-program"), nil })
	t.Cleanup(func() { server.SetQuickSupportProgram(nil) })
	base, db := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")

	// the tags are Quick Support's own
	var tag, other struct {
		ID int64 `json:"id"`
	}
	if c := admin.do("POST", "/api/quicksupport/tags", map[string]any{"name": "Client A", "color": "blue"}, &tag); c != 200 {
		t.Fatalf("tag: %d", c)
	}
	if c := admin.do("POST", "/api/quicksupport/tags", map[string]any{"name": "Client B"}, &other); c != 200 {
		t.Fatalf("second tag: %d", c)
	}
	var serverTags struct {
		Tags []any `json:"tags"`
	}
	if admin.do("GET", "/api/tags", nil, &serverTags); len(serverTags.Tags) != 0 {
		t.Fatalf("a Quick Support tag is not a tag of the servers: %v", serverTags.Tags)
	}
	var file struct {
		ID     int64  `json:"id"`
		Server string `json:"server"`
	}
	if c := admin.do("POST", "/api/quicksupport/files", map[string]any{"label": "Help desk", "tags": []int64{tag.ID}, "address": "local"}, &file); c != 200 {
		t.Fatalf("file: %d", c)
	}
	for login, body := range map[string]map[string]any{
		"helper":    {"role": "operator", "modules": []string{"quicksupport"}, "qs_tags": []int64{tag.ID}},
		"elsewhere": {"role": "operator", "modules": []string{"quicksupport"}, "qs_tags": []int64{other.ID}},
		"assistant": {"role": "operator", "modules": []string{"assistant", "files", "terminal"}, "qs_tags": []int64{tag.ID}},
		"viewer":    {"role": "auditor"},
	} {
		body["login"], body["password"] = login, "operator-long-password"
		if c := admin.do("POST", "/api/users", body, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
	}
	clients := map[string]*apiClient{}
	for _, l := range []string{"helper", "elsewhere", "assistant", "viewer"} {
		clients[l] = mustLogin(t, base, l, "operator-long-password")
	}
	// only an administrator issues, lists, downloads and revokes
	for _, path := range []string{"/api/quicksupport/files", "/api/quicksupport/tags", "/api/quicksupport/files/" + strconv.FormatInt(file.ID, 10) + "/download"} {
		if c := clients["helper"].do("GET", path, nil, nil); c != 403 {
			t.Errorf("an operator reads %s: %d", path, c)
		}
	}

	// the download is the program of the release with the connection after it
	req, _ := http.NewRequest("GET", base+"/api/quicksupport/files/"+strconv.FormatInt(file.ID, 10)+"/download", nil)
	resp, err := admin.hc.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("download: %v %v", err, resp)
	}
	exe, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	cfg, err := qsfile.From(strings.NewReader(string(exe)), int64(len(exe)))
	if err != nil || cfg.Server != file.Server || !strings.HasPrefix(string(exe), "MZ-program") {
		t.Fatalf("the downloaded program: %+v %v", cfg, err)
	}
	// the local address of a test machine may not be reachable: the listener is on every address, so loopback does
	_, port, _ := net.SplitHostPort(cfg.Server)
	cfg.Server = net.JoinHostPort("127.0.0.1", port)

	person := &qsPerson{}
	disconnect := make(chan struct{}, 1)
	ran := make(chan error, 1)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() {
		ran <- agent.RunQS(ctx, agent.QSOptions{Config: cfg, Version: "1.2.3", User: `PC\ivan`, Elevated: true, UI: person,
			Disconnect: disconnect, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), PingEvery: 100 * time.Millisecond, Grace: 400 * time.Millisecond,
			Streams: map[string]agent.StreamFunc{"assistant": agent.FakeAssistStream()},
			Cmds: map[string]agent.CmdFunc{"files.list": func(context.Context, json.RawMessage, bool) (any, error) {
				return map[string]any{"entries": []any{}, "path": "/"}, nil
			}},
		})
	}()
	waitFor(t, "the computer in the list", func() bool { return len(qsList(admin)) == 1 })
	pc := qsList(admin)[0]
	if !pc.Elevated || pc.User != `PC\ivan` || len(pc.Tags) != 1 || pc.Tags[0].Name != "Client A" {
		t.Fatalf("the row: %+v", pc)
	}
	// who sees it: the right "quicksupport" and the tag
	for login, want := range map[string]int{"helper": 1, "elsewhere": 0, "assistant": 0, "viewer": 0} {
		if got := len(qsList(clients[login])); got != want {
			t.Errorf("%s sees %d computers, want %d", login, got, want)
		}
	}
	// it is not a server
	var servers []any
	if admin.do("GET", "/api/servers", nil, &servers); len(servers) != 0 {
		t.Errorf("a Quick Support computer is listed as a server: %v", servers)
	}
	var detail struct {
		QuickSupport bool   `json:"quick_support"`
		OS           string `json:"os"`
		Online       bool   `json:"online"`
	}
	if c := admin.do("GET", "/api/servers/"+pc.ID, nil, &detail); c != 200 || !detail.QuickSupport || !detail.Online {
		t.Errorf("the record of the computer: %d %+v", c, detail)
	}
	if c := clients["elsewhere"].do("GET", "/api/servers/"+pc.ID, nil, nil); c != 404 {
		t.Errorf("the record for another tag: %d", c)
	}
	for _, p := range []string{"/metrics", "/tags", "/network", "/security"} {
		if c := admin.do("GET", "/api/servers/"+pc.ID+p, nil, nil); c != http.StatusNotFound {
			t.Errorf("the route %q of a server answers for a Quick Support computer: %d", p, c)
		}
	}
	if c := admin.do("POST", "/api/servers/"+pc.ID+"/reboot", map[string]any{"confirm": true}, nil); c != http.StatusNotFound {
		t.Errorf("reboot: %d", c)
	}
	files := "/api/servers/" + pc.ID + "/files?path=" + "%2F"
	helper := clients["helper"]
	if c := helper.do("GET", files, nil, nil); c != 403 {
		t.Errorf("the files before the Assistant: %d, want 403", c)
	}
	if c := clients["elsewhere"].do("GET", files, nil, nil); c != 404 {
		t.Errorf("the files for another tag: %d, want 404", c)
	}

	// refused: nothing opens, and the files stay closed
	ws, seen := openQS(t, helper, pc.ID)
	_ = ws.CloseNow()
	if len(seen) != 2 || seen[0] != assist.ConsentWaiting || seen[1] != assist.ReasonDenied {
		t.Fatalf("a refusal: %v", seen)
	}
	if c := helper.do("GET", files, nil, nil); c != 403 {
		t.Errorf("the files after a refusal: %d, want 403", c)
	}

	// allowed: the files work for the operator who was allowed, and for nobody else
	person.set(true)
	ws, seen = openQS(t, helper, pc.ID)
	if len(seen) != 2 || seen[1] != assist.ConsentGranted {
		t.Fatalf("a yes: %v", seen)
	}
	go func() { // keep reading, as the application does
		for {
			if _, _, err := ws.Read(context.Background()); err != nil {
				return
			}
		}
	}()
	waitFor(t, "files", func() bool { return helper.do("GET", files, nil, nil) == 200 })
	if c := admin.do("GET", files, nil, nil); c != 403 {
		t.Errorf("another person reaches the files: %d, want 403", c)
	}
	if got := qsList(admin); len(got) != 1 || got[0].Busy != "helper" {
		t.Errorf("who is connected: %+v", got)
	}

	// the right is taken away: the session ends at once
	if c := admin.do("PUT", "/api/users/"+userID(t, admin, "helper")+"/access", map[string]any{"role": "operator", "modules": []string{}}, nil); c != 200 {
		t.Fatalf("access: %d", c)
	}
	waitFor(t, "the computer gone for the operator", func() bool { return helper.do("GET", files, nil, nil) == 404 })

	// the computer lets the yes of the operator go when the stream is closed and the grace is over
	waitFor(t, "the yes gone", func() bool { return person.current() == nil })

	// the person ends the connection
	ws2, seen := openQS(t, admin, pc.ID)
	if len(seen) != 2 || seen[1] != assist.ConsentGranted { // another person is asked about anew
		t.Fatalf("the administrator: %v", seen)
	}
	end := make(chan string, 1)
	go func() {
		for {
			_, b, err := ws2.Read(context.Background())
			if err != nil {
				end <- err.Error()
				return
			}
			if b[0] == assist.TypeEnd {
				end <- string(b[1:])
				return
			}
		}
	}()
	waitFor(t, "files of the administrator", func() bool { return admin.do("GET", files, nil, nil) == 200 })
	disconnect <- struct{}{}
	select {
	case got := <-end:
		if !strings.Contains(got, assist.ReasonDisconnected) {
			t.Errorf("the end: %s", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the Assistant stayed open")
	}
	waitFor(t, "files closed", func() bool { return admin.do("GET", files, nil, nil) == 403 })

	// the person gives full access: the record stays while the program is replaced, and the new copy is the same computer
	stop()
	if err := <-ran; err != nil {
		t.Fatalf("the program that was closed: %v", err)
	}
	waitFor(t, "the first program gone", func() bool { return len(qsList(admin)) == 0 })
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop = context.WithCancel(context.Background())
	defer stop()
	elevate := make(chan struct{})
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	handed := make(chan error, 1)
	go func() {
		handed <- agent.RunQS(ctx, agent.QSOptions{Config: cfg, Key: key, Elevate: elevate, UI: person, Log: quiet, PingEvery: 100 * time.Millisecond})
	}()
	waitFor(t, "the limited program", func() bool { l := qsList(admin); return len(l) == 1 && !l[0].Elevated })
	limited := qsList(admin)[0]
	close(elevate)
	if err := <-handed; !errors.Is(err, agent.ErrQSHandover) {
		t.Fatalf("the program that hands over: %v", err)
	}
	waitFor(t, "switching", func() bool { l := qsList(admin); return len(l) == 1 && l[0].Switching && l[0].ID == limited.ID })
	asked := person.questions()
	var meUser struct {
		ID int64 `json:"id"`
	}
	admin.do("GET", "/api/me", nil, &meUser)
	go func() {
		ran <- agent.RunQS(ctx, agent.QSOptions{Config: cfg, Key: key, Elevated: true, UI: person, Log: quiet, PingEvery: 100 * time.Millisecond,
			Approved: &agent.QSOperator{ID: meUser.ID, Name: "admin"}, Streams: map[string]agent.StreamFunc{"assistant": agent.FakeAssistStream()}})
	}()
	waitFor(t, "the elevated program", func() bool {
		l := qsList(admin)
		return len(l) == 1 && l[0].Elevated && !l[0].Switching && l[0].ID == limited.ID
	})
	person.set(false)
	ws3, seen := openQS(t, admin, limited.ID)
	if len(seen) != 1 || seen[0] != assist.ConsentGranted || person.questions() != asked {
		t.Fatalf("the operator who was allowed is not asked about again: %v, %d new questions", seen, person.questions()-asked)
	}
	_ = ws3.CloseNow()
	// watching is not offered on these computers
	if c := admin.do("GET", "/api/servers/"+limited.ID+"/assistant?session=console&mode=watch", nil, nil); c != 404 {
		t.Errorf("watching a Quick Support computer: %d, want 404", c)
	}

	// revoked: the computer is gone at once, the program ends, and the file connects no more
	path := "/api/quicksupport/files/" + strconv.FormatInt(file.ID, 10)
	if c := admin.do("DELETE", path, map[string]any{"confirm": true}, nil); c != 409 {
		t.Errorf("a file that is not revoked is deleted: %d", c)
	}
	if c := admin.do("POST", path+"/revoke", map[string]any{}, nil); c != 409 {
		t.Errorf("a revocation without confirmation: %d", c)
	}
	if c := admin.do("POST", path+"/revoke", map[string]any{"confirm": true}, nil); c != 200 {
		t.Fatalf("revoke: %d", c)
	}
	if got := qsList(admin); len(got) != 0 {
		t.Fatalf("still listed: %+v", got)
	}
	select {
	case err := <-ran:
		if !errors.Is(err, agent.ErrRevoked) {
			t.Errorf("the program ended with %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the program did not end")
	}
	if err := agent.RunQS(ctx, agent.QSOptions{Config: cfg, UI: person, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}); !errors.Is(err, agent.ErrRevoked) {
		t.Errorf("a revoked file connects: %v", err)
	}
	req, _ = http.NewRequest("GET", base+path+"/download", nil)
	if resp, err := admin.hc.Do(req); err != nil || resp.StatusCode != 409 {
		t.Errorf("a revoked file is downloaded: %v", err)
	}
	// deleted: out of the list, and the secret stays useless
	if c := clients["helper"].do("DELETE", path, map[string]any{"confirm": true}, nil); c != 403 {
		t.Errorf("an operator deletes a file: %d", c)
	}
	if c := admin.do("DELETE", path, map[string]any{}, nil); c != 409 {
		t.Errorf("a deletion without confirmation: %d", c)
	}
	if c := admin.do("DELETE", path, map[string]any{"confirm": true}, nil); c != 200 {
		t.Fatalf("delete: %d", c)
	}
	var left struct {
		Files []any `json:"files"`
	}
	if admin.do("GET", "/api/quicksupport/files", nil, &left); len(left.Files) != 0 {
		t.Errorf("the deleted file is listed: %v", left.Files)
	}
	if err := agent.RunQS(context.Background(), agent.QSOptions{Config: cfg, UI: person, Log: quiet}); !errors.Is(err, agent.ErrRevoked) {
		t.Errorf("a deleted file connects: %v", err)
	}
	for _, action := range []string{"quicksupport.file.delete", "quicksupport.elevate", "quicksupport.file.create", "quicksupport.file.download", "quicksupport.file.revoke", "quicksupport.connect", "quicksupport.disconnect"} {
		var n int
		if err := db.Pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action=$1`, action).Scan(&n); err != nil || n == 0 {
			t.Errorf("the journal has no %s: %v", action, err)
		}
	}
}
