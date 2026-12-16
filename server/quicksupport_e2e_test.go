package server_test

import (
	"context"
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

	files      bool // the answer about the terminal and the files
	filesAsked int
}

func (p *qsPerson) Status(string) {}
func (p *qsPerson) Ask(_ context.Context, op agent.QSOperator) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.asked = append(p.asked, op)
	return p.allow
}
func (p *qsPerson) AskFiles(context.Context, agent.QSOperator) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.filesAsked++
	return p.files
}
func (p *qsPerson) fileQuestions() int  { p.mu.Lock(); defer p.mu.Unlock(); return p.filesAsked }
func (p *qsPerson) setFiles(allow bool) { p.mu.Lock(); p.files = allow; p.mu.Unlock() }
func (p *qsPerson) Session(op *agent.QSOperator) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.now = op
}
func (p *qsPerson) questions() int             { p.mu.Lock(); defer p.mu.Unlock(); return len(p.asked) }
func (p *qsPerson) current() *agent.QSOperator { p.mu.Lock(); defer p.mu.Unlock(); return p.now }
func (p *qsPerson) set(allow bool)             { p.mu.Lock(); p.allow = allow; p.mu.Unlock() }

type qsRow struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	User          string `json:"user"`
	FilesTerminal bool   `json:"files_terminal"`
	Busy          string `json:"busy"`
	Tags          []struct {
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
func openQS(t *testing.T, c *apiClient, id string, resume ...string) (*websocket.Conn, []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	h := http.Header{}
	u := c.base + "/api/servers/" + id + "/assistant?session=console"
	if len(resume) > 0 {
		u += "&resume=" + resume[0]
	}
	req, _ := http.NewRequest("GET", u, nil)
	for _, ck := range c.hc.Jar.Cookies(req.URL) {
		h.Add("Cookie", ck.String())
	}
	h.Set("Origin", c.base)
	ws, _, err := websocket.Dial(ctx, "wss"+strings.TrimPrefix(u, "https"), &websocket.DialOptions{HTTPClient: &http.Client{Transport: c.hc.Transport}, HTTPHeader: h})
	if err != nil {
		t.Fatalf("open the Assistant: %v", err)
	}
	ws.SetReadLimit(16 << 20) // a viewer takes a whole picture in one message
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
	const window = 1500 * time.Millisecond
	server.SetQuickSupportDropWindow(window)
	t.Cleanup(func() { server.SetQuickSupportDropWindow(0) })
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
		ran <- agent.RunQS(ctx, agent.QSOptions{Config: cfg, Version: "1.2.3", User: `PC\ivan`, FilesTerminal: true, UI: person,
			Disconnect: disconnect, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), PingEvery: 100 * time.Millisecond, Grace: 400 * time.Millisecond,
			AskPause: 50 * time.Millisecond,
			Streams:  map[string]agent.StreamFunc{"assistant": agent.FakeAssistStream()},
			Cmds: map[string]agent.CmdFunc{"files.list": func(context.Context, json.RawMessage, bool) (any, error) {
				return map[string]any{"entries": []any{}, "path": "/"}, nil
			}},
		})
	}()
	waitFor(t, "the computer in the list", func() bool { return len(qsList(admin)) == 1 })
	pc := qsList(admin)[0]
	if !pc.FilesTerminal || pc.User != `PC\ivan` || len(pc.Tags) != 1 || pc.Tags[0].Name != "Client A" {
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
	// the first yes is not enough for the files: they are asked for once more
	access := "/api/servers/" + pc.ID + "/qs/access"
	var got struct {
		Allowed bool `json:"allowed"`
	}
	if c := helper.do("GET", files, nil, nil); c != 403 || person.fileQuestions() != 0 {
		t.Errorf("the files before the second yes: %d", c)
	}
	if c := admin.do("POST", access, map[string]any{}, nil); c != 403 {
		t.Errorf("another person asks for the files: %d, want 403", c)
	}
	waitFor(t, "the answer to the question about the files", func() bool { return helper.do("POST", access, map[string]any{}, &got) == 200 })
	if got.Allowed || person.fileQuestions() != 1 || helper.do("GET", files, nil, nil) != 403 {
		t.Fatalf("a refusal of the files: %+v, %d questions", got, person.fileQuestions())
	}
	person.setFiles(true)
	time.Sleep(80 * time.Millisecond)
	if c := helper.do("POST", access, map[string]any{}, &got); c != 200 || !got.Allowed {
		t.Fatalf("a yes to the files: %d %+v", c, got)
	}
	if c := helper.do("GET", files, nil, nil); c != 200 {
		t.Fatalf("the files after the second yes: %d", c)
	}
	if c := helper.do("POST", access, map[string]any{}, &got); c != 200 || !got.Allowed || person.fileQuestions() != 2 {
		t.Errorf("one yes is enough: %d %+v, %d questions", c, got, person.fileQuestions())
	}
	if c := helper.do("GET", "/api/servers/"+pc.ID+"/assistant/sessions", nil, nil); c != http.StatusNotFound {
		t.Errorf("the sessions of Windows are listed: %d", c)
	}
	if c := helper.do("POST", "/api/servers/"+pc.ID+"/services/spooler/stop", map[string]any{"confirm": true}, nil); c != http.StatusNotFound {
		t.Errorf("a service is stopped: %d", c)
	}
	if c := admin.do("GET", files, nil, nil); c != 403 {
		t.Errorf("another person reaches the files: %d, want 403", c)
	}
	if l := qsList(admin); len(l) != 1 || l[0].Busy != "helper" {
		t.Errorf("who is connected: %+v", l)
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
	waitFor(t, "files of the administrator", func() bool {
		return admin.do("POST", access, map[string]any{}, &got) == 200 && got.Allowed && admin.do("GET", files, nil, nil) == 200
	})
	if person.fileQuestions() != 3 {
		t.Errorf("another operator is asked about the files anew: %d questions", person.fileQuestions())
	}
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

	// without the switch there is no terminal and no files, whatever is asked
	stop()
	if err := <-ran; err != nil {
		t.Fatalf("the program that was closed: %v", err)
	}
	waitFor(t, "the first program gone", func() bool { return len(qsList(admin)) == 0 })
	ctx, stop = context.WithCancel(context.Background())
	defer stop()
	quiet := slog.New(slog.NewTextHandler(io.Discard, nil))
	go func() {
		ran <- agent.RunQS(ctx, agent.QSOptions{Config: cfg, UI: person, Log: quiet, PingEvery: 100 * time.Millisecond,
			Streams: map[string]agent.StreamFunc{"assistant": agent.FakeAssistStream()}})
	}()
	waitFor(t, "the program without the switch", func() bool { l := qsList(admin); return len(l) == 1 && !l[0].FilesTerminal })
	plain := qsList(admin)[0]
	person.set(true)
	ws3, seen := openQS(t, admin, plain.ID)
	if len(seen) != 2 || seen[1] != assist.ConsentGranted {
		t.Fatalf("the connection: %v", seen)
	}
	var plainDetail struct {
		Modules []string `json:"modules"`
	}
	admin.do("GET", "/api/servers/"+plain.ID, nil, &plainDetail)
	if strings.Join(plainDetail.Modules, ",") != "assistant,processes,services" {
		t.Errorf("the modules without the switch: %v", plainDetail.Modules)
	}
	asked := person.fileQuestions()
	for _, call := range [][2]string{{"POST", "/api/servers/" + plain.ID + "/qs/access"}, {"GET", "/api/servers/" + plain.ID + "/files?path=%2F"},
		{"GET", "/api/servers/" + plain.ID + "/stream?kind=terminal"}} {
		var body any
		if call[0] == "POST" {
			body = map[string]any{}
		}
		if c := admin.do(call[0], call[1], body, nil); c != http.StatusForbidden {
			t.Errorf("%s %s without the switch: %d, want 403", call[0], call[1], c)
		}
	}
	if person.fileQuestions() != asked {
		t.Error("the person was asked about files that are switched off")
	}
	// the Assistant goes to another window: the yes stays, and the new one opens without a question
	questions := person.questions()
	_ = ws3.Close(4032, "")
	time.Sleep(300 * time.Millisecond)
	if person.current() == nil {
		t.Fatal("moving to another window ended the connection")
	}
	ws4, seen := openQS(t, admin, plain.ID, "window-two-aaaa")
	if len(seen) != 1 || seen[0] != assist.ConsentGranted || person.questions() != questions {
		t.Fatalf("the moved Assistant was asked about: %v, %d new questions", seen, person.questions()-questions)
	}
	// the operator closes it: the panel goes at once (the grace of this program is 30 seconds), and the next one is asked about
	_ = ws4.Close(websocket.StatusNormalClosure, "")
	waitFor(t, "the connection ended with the Assistant", func() bool { return person.current() == nil })
	if c := admin.do("GET", "/api/servers/"+plain.ID+"/processes", nil, nil); c != http.StatusForbidden {
		t.Errorf("the task manager after the Assistant was closed: %d, want 403", c)
	}
	ws5, seen := openQS(t, admin, plain.ID, "window-three-aaa")
	if len(seen) != 2 || person.questions() != questions+1 {
		t.Fatalf("opening again asks again: %v", seen)
	}
	// lost (no close at all): the same window comes back without a question
	_ = ws5.CloseNow()
	time.Sleep(300 * time.Millisecond)
	if person.current() == nil {
		t.Fatal("a lost connection ended at once")
	}
	ws6, seen := openQS(t, admin, plain.ID, "window-three-aaa")
	if len(seen) != 1 || person.questions() != questions+1 {
		t.Fatalf("the lost window was asked about: %v", seen)
	}
	// it may come back before the server has noticed that it was lost: it takes its own place
	drain := func(ws *websocket.Conn) {
		go func() {
			for {
				if _, _, err := ws.Read(context.Background()); err != nil {
					return
				}
			}
		}()
	}
	drain(ws6)
	ws7, seen := openQS(t, admin, plain.ID, "window-three-aaa")
	if len(seen) != 1 || seen[0] != assist.ConsentGranted || person.questions() != questions+1 {
		t.Fatalf("the window that came back first: %v", seen)
	}
	// another window of the same operator is asked about, even within the window of time
	_ = ws7.CloseNow()
	time.Sleep(300 * time.Millisecond)
	ws8, seen := openQS(t, admin, plain.ID, "window-four-aaaa")
	if len(seen) != 2 || person.questions() != questions+2 {
		t.Fatalf("another window was not asked about: %v", seen)
	}
	// and a window that does not come back is let go
	started := time.Now()
	_ = ws8.CloseNow()
	waitFor(t, "the lost connection let go", func() bool { return person.current() == nil })
	if d := time.Since(started); d < window/2 {
		t.Errorf("let go after %v, before the time to come back", d)
	}
	// watching is not offered on these computers
	if c := admin.do("GET", "/api/servers/"+plain.ID+"/assistant?session=console&mode=watch", nil, nil); c != 404 {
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
	// the log of the file: one entry for a run, closed, with the address; only for an administrator; it goes with the file
	var history struct {
		Entries []struct {
			Host, User, Address string
			Live                bool
			Seconds             int64
		} `json:"entries"`
	}
	waitFor(t, "the entries closed", func() bool {
		if admin.do("GET", path+"/log", nil, &history) != 200 || len(history.Entries) != 2 {
			return false
		}
		return !history.Entries[0].Live && !history.Entries[1].Live
	})
	if e := history.Entries[1]; e.User != `PC\ivan` || e.Address != "127.0.0.1" || e.Host == "" {
		t.Errorf("the entry: %+v", e)
	}
	if c := clients["helper"].do("GET", path+"/log", nil, nil); c != 403 {
		t.Errorf("an operator reads the log: %d", c)
	}
	// a short break of one run stays one entry; a long one is a new entry
	again := func() int64 {
		id, err := db.QSConnected(context.Background(), file.ID, "one-run", "PC", `PC\anna`, "192.0.2.7")
		if err != nil {
			t.Fatal(err)
		}
		if err := db.QSDisconnected(context.Background(), id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	first := again()
	if second := again(); second != first {
		t.Errorf("a short break made a new entry: %d %d", first, second)
	}
	if _, err := db.Pool.Exec(context.Background(), `UPDATE qs_connections SET ended_at=now()-interval '1 hour', seen_at=now()-interval '1 hour' WHERE id=$1`, first); err != nil {
		t.Fatal(err)
	}
	if third := again(); third == first {
		t.Error("an hour later it is a new entry")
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
	var left2 int
	if err := db.Pool.QueryRow(context.Background(), `SELECT count(*) FROM qs_connections`).Scan(&left2); err != nil || left2 != 0 {
		t.Errorf("the log of a deleted file stays: %d %v", left2, err)
	}
	for _, action := range []string{"quicksupport.file.delete", "quicksupport.access", "quicksupport.file.create", "quicksupport.file.download", "quicksupport.file.revoke", "quicksupport.connect", "quicksupport.disconnect"} {
		var n int
		if err := db.Pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action=$1`, action).Scan(&n); err != nil || n == 0 {
			t.Errorf("the journal has no %s: %v", action, err)
		}
	}
}
