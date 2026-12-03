package agent

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type testQSUI struct {
	mu    sync.Mutex
	allow bool
	asks  int
	now   *QSOperator
}

func (u *testQSUI) Status(string) {}
func (u *testQSUI) Ask(context.Context, QSOperator) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.asks++
	return u.allow
}
func (u *testQSUI) Session(op *QSOperator) { u.mu.Lock(); u.now = op; u.mu.Unlock() }
func (u *testQSUI) count() int             { u.mu.Lock(); defer u.mu.Unlock(); return u.asks }

// What the person allowed: nothing before a yes; a yes to one operator is not a yes to another; the yes outlives a short gap
// and then ends.
func TestQSGate(t *testing.T) {
	ui := &testQSUI{allow: true}
	g := &qsGate{o: QSOptions{UI: ui, AskTimeout: time.Second, Grace: 80 * time.Millisecond}}
	ctx := context.Background()
	enter := func(id int64) (context.Context, func()) {
		t.Helper()
		sctx, leave, err := g.enter(ctx, QSOperator{ID: id, Name: "a"}, func() {})
		if err != nil {
			t.Fatal(err)
		}
		return sctx, leave
	}
	if g.allowedCtx() != nil {
		t.Fatal("allowed before any question")
	}
	sctx, leave := enter(1)
	if ui.count() != 1 || g.allowedCtx() == nil {
		t.Fatalf("after the yes: %d questions", ui.count())
	}
	if _, _, err := g.enter(ctx, QSOperator{ID: 2}, func() {}); !errors.Is(err, errBusy) {
		t.Fatalf("a second operator: %v", err)
	}
	leave()
	_, leave = enter(1) // a reconnect within the grace: no question
	if ui.count() != 1 {
		t.Fatalf("a reconnect asked again")
	}
	leave()
	select {
	case <-sctx.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("the yes did not run out")
	}
	if g.allowedCtx() != nil {
		t.Fatal("allowed after the grace")
	}
	ui.allow = false
	if _, _, err := g.enter(ctx, QSOperator{ID: 1}, func() {}); err == nil {
		t.Fatal("a refusal must refuse")
	}
	// the commands and the streams of the registry follow the yes
	g.o.Cmds = map[string]CmdFunc{"files.list": func(context.Context, json.RawMessage, bool) (any, error) { return "ok", nil }}
	reg := g.registry()
	if _, err := reg.cmds["files.list"](ctx, nil, false); !errors.Is(err, errNotAllowed) {
		t.Fatalf("a command without a yes: %v", err)
	}
	ui.allow = true
	_, leave = enter(3)
	if _, err := reg.cmds["files.list"](ctx, nil, false); err != nil {
		t.Fatalf("a command with a yes: %v", err)
	}
	g.drop() // the person presses "Disconnect"
	leave()
	if _, err := reg.cmds["files.list"](ctx, nil, false); !errors.Is(err, errNotAllowed) {
		t.Fatalf("a command after the end: %v", err)
	}
}

// The talk between the window and the service: the token is checked, a question gets its answer.
func TestQSWindowTalk(t *testing.T) {
	a, b := net.Pipe()
	defer func() { _ = a.Close(); _ = b.Close() }()
	service := &qsRemoteUI{wire: qsWire{w: a}, asked: map[int]chan bool{}}
	go func() {
		s := qsLines(a)
		for s.Scan() {
			var m qsMsg
			_ = json.Unmarshal(s.Bytes(), &m)
			if m.T == "answer" {
				service.mu.Lock()
				ch := service.asked[m.ID]
				service.mu.Unlock()
				if ch != nil {
					ch <- m.OK
				}
			}
		}
	}()
	ui := &testQSUI{allow: true}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = RelayQSWindow(ctx, b, "secret", ui, nil) }()
	// the greeting goes first, as in ServeQSOverPipe: the pipe hands it over before anything else is written
	if err := service.wire.send(qsMsg{T: "hello", Token: "secret"}); err != nil {
		t.Fatal(err)
	}
	actx, done := context.WithTimeout(ctx, 2*time.Second)
	defer done()
	if !service.Ask(actx, QSOperator{ID: 1, Name: "a"}) {
		t.Fatal("the yes did not arrive")
	}
	c, d := net.Pipe()
	defer func() { _ = c.Close(); _ = d.Close() }()
	go func() { _ = (&qsWire{w: c}).send(qsMsg{T: "hello", Token: "other"}) }()
	if err := RelayQSWindow(ctx, d, "secret", ui, nil); !errors.Is(err, ErrQSToken) {
		t.Fatalf("a wrong token: %v", err)
	}
}

// A copy of the program with more rights takes over the yes of the operator who was connected, and of nobody else.
func TestQSSeededYes(t *testing.T) {
	ui := &testQSUI{allow: false}
	g := &qsGate{o: QSOptions{UI: ui, AskTimeout: time.Second, Grace: time.Second}}
	g.seed(QSOperator{ID: 5, Name: "a"}, time.Second)
	_, leave, err := g.enter(context.Background(), QSOperator{ID: 5, Name: "a"}, func() {})
	if err != nil || ui.count() != 0 {
		t.Fatalf("the same operator: %v, %d questions", err, ui.count())
	}
	leave()
	if _, _, err := g.enter(context.Background(), QSOperator{ID: 6, Name: "b"}, func() {}); err == nil || ui.count() != 1 {
		t.Fatalf("another operator must be asked about: %v, %d questions", err, ui.count())
	}
	late := &qsGate{o: QSOptions{UI: ui}}
	late.seed(QSOperator{ID: 5}, 20*time.Millisecond)
	time.Sleep(80 * time.Millisecond)
	if late.allowedCtx() != nil {
		t.Fatal("a yes that nobody used must run out")
	}
}

// Quick Support must not touch the rights of folders that are not its own: OpenLog closes the whole folder of a log, and the
// temporary folder of a person was taken from them this way. Checked on every system, so that it cannot come back unseen.
func TestQSDoesNotUseOpenLog(t *testing.T) {
	files, err := filepath.Glob("quicksupport*_windows.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no files: %v", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f) //nolint:gosec // the sources of the package
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "OpenLog(path") || strings.Contains(string(b), "= OpenLog(") || strings.Contains(string(b), ":= OpenLog(") {
			t.Errorf("%s uses OpenLog", f)
		}
	}
}
