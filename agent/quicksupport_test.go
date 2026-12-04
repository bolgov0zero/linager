package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
)

type testQSUI struct {
	mu    sync.Mutex
	allow bool
	asks  int
	now   *QSOperator

	filesOK  bool
	fileAsks int
	hold     chan struct{} // the question about the files stays on the screen until it is closed
}

func (u *testQSUI) Status(string) {}
func (u *testQSUI) Ask(context.Context, QSOperator) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.asks++
	return u.allow
}
func (u *testQSUI) AskFiles(context.Context, QSOperator) bool {
	u.mu.Lock()
	hold, ok := u.hold, u.filesOK
	u.fileAsks++
	u.mu.Unlock()
	if hold != nil {
		<-hold
	}
	return ok
}
func (u *testQSUI) fileCount() int         { u.mu.Lock(); defer u.mu.Unlock(); return u.fileAsks }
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
		sctx, leave, err := g.enter(ctx, QSOperator{ID: id, Name: "a"}, "", func() {})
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
	if _, _, err := g.enter(ctx, QSOperator{ID: 2}, "", func() {}); !errors.Is(err, errBusy) {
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
	if _, _, err := g.enter(ctx, QSOperator{ID: 1}, "", func() {}); err == nil {
		t.Fatal("a refusal must refuse")
	}
	// the commands and the streams of the registry follow the yes
	g.o.Cmds = map[string]CmdFunc{"processes.list": func(context.Context, json.RawMessage, bool) (any, error) { return "ok", nil }}
	reg := g.registry()
	if _, err := reg.cmds["processes.list"](ctx, nil, false); !errors.Is(err, errNotAllowed) {
		t.Fatalf("a command without a yes: %v", err)
	}
	ui.allow = true
	_, leave = enter(3)
	if _, err := reg.cmds["processes.list"](ctx, nil, false); err != nil {
		t.Fatalf("a command with a yes: %v", err)
	}
	g.drop() // the person presses "Disconnect"
	leave()
	if _, err := reg.cmds["processes.list"](ctx, nil, false); !errors.Is(err, errNotAllowed) {
		t.Fatalf("a command after the end: %v", err)
	}
}

// The terminal and the files: not there without the switch of the person, and with it only after a second yes, one for both.
func TestQSFilesAccess(t *testing.T) {
	ui := &testQSUI{allow: true}
	ok := func(context.Context, json.RawMessage, bool) (any, error) { return "ok", nil }
	stream := func(context.Context, json.RawMessage, *StreamIO) error { return nil }
	o := QSOptions{UI: ui, AskTimeout: time.Second, Grace: time.Second, AskPause: 50 * time.Millisecond,
		Cmds: map[string]CmdFunc{"files.list": ok, "processes.list": ok}, Streams: map[string]StreamFunc{"terminal": stream, "files.zip": stream}}
	ctx := context.Background()

	off := &qsGate{o: o}
	reg := off.registry()
	if reg.cmds["files.list"] != nil || reg.streams["terminal"] != nil || reg.streams["files.zip"] != nil || reg.cmds[qsAccessCmd] != nil {
		t.Fatal("the terminal and the files are there without the switch")
	}
	if reg.cmds["processes.list"] == nil {
		t.Fatal("the task manager does not depend on the switch")
	}

	o.FilesTerminal = true
	g := &qsGate{o: o}
	reg = g.registry()
	ask := func(id int) (bool, error) {
		res, err := reg.cmds[qsAccessCmd](ctx, json.RawMessage(`{"operator":{"id":`+strconv.Itoa(id)+`,"name":"a"}}`), false)
		if err != nil {
			return false, err
		}
		return res.(map[string]bool)["allowed"], nil
	}
	if _, err := ask(1); !errors.Is(err, errNotAllowed) || ui.fileCount() != 0 {
		t.Fatalf("asked before the connection: %v", err)
	}
	_, leave, err := g.enter(ctx, QSOperator{ID: 1, Name: "a"}, "", func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer leave()
	if _, err := reg.cmds["files.list"](ctx, nil, false); !errors.Is(err, errFilesOff) {
		t.Fatalf("files after the first yes only: %v", err)
	}
	if err := reg.streams["terminal"](ctx, nil, &StreamIO{}); !errors.Is(err, errFilesOff) {
		t.Fatalf("a terminal after the first yes only: %v", err)
	}
	if _, err := ask(2); !errors.Is(err, errNotAllowed) {
		t.Fatalf("another operator asks: %v", err)
	}
	if yes, err := ask(1); err != nil || yes {
		t.Fatalf("a refusal: %v %v", yes, err)
	}
	ui.filesOK = true
	if yes, _ := ask(1); yes || ui.fileCount() != 1 {
		t.Fatalf("asking again at once must be refused without a question: %v, %d", yes, ui.fileCount())
	}
	time.Sleep(80 * time.Millisecond)
	if yes, err := ask(1); err != nil || !yes {
		t.Fatalf("a yes: %v %v", yes, err)
	}
	if _, err := reg.cmds["files.list"](ctx, nil, false); err != nil {
		t.Fatalf("files after both: %v", err)
	}
	if err := reg.streams["terminal"](ctx, nil, &StreamIO{}); err != nil {
		t.Fatalf("a terminal after both: %v", err)
	}
	if yes, _ := ask(1); !yes || ui.fileCount() != 2 {
		t.Fatalf("one yes is enough for the whole session: %d questions", ui.fileCount())
	}
	g.drop()
	if _, err := reg.cmds["files.list"](ctx, nil, false); !errors.Is(err, errFilesOff) {
		t.Fatalf("files after the end: %v", err)
	}
}

// While the question about the files is on the screen the operator cannot press anything: only releases pass.
func TestQSInputWhileAsking(t *testing.T) {
	g := &qsGate{}
	src := make(chan []byte)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := g.guardInput(ctx, src)
	frame := func(in assist.Input) []byte {
		b, _ := json.Marshal(in)
		return assist.AppendFrame(nil, assist.TypeInput, b)
	}
	var got []assist.Input
	done := make(chan struct{})
	go func() {
		defer close(done)
		var re assist.Reassembler
		for b := range out {
			frames, _ := re.Push(b)
			for _, f := range frames {
				in, _ := assist.ParseInput(f.Data)
				got = append(got, in)
			}
		}
	}()
	src <- frame(assist.Input{T: assist.InMove, X: 1})
	time.Sleep(20 * time.Millisecond)
	g.filesAsking.Store(true)
	for _, in := range []assist.Input{
		{T: assist.InMove, X: 2}, {T: assist.InBtn, Down: true}, {T: assist.InKey, Sc: 28, Down: true},
		{T: assist.InWheel, DY: 1}, {T: assist.InCAD}, {T: assist.InBtn}, {T: assist.InKey, Sc: 29},
	} {
		src <- frame(in)
	}
	time.Sleep(20 * time.Millisecond)
	g.filesAsking.Store(false)
	src <- frame(assist.Input{T: assist.InBtn, Down: true})
	close(src)
	<-done
	want := []assist.Input{{T: assist.InMove, X: 1}, {T: assist.InBtn}, {T: assist.InKey, Sc: 29}, {T: assist.InBtn, Down: true}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("passed: %+v", got)
	}
}

// The operator closed the Assistant: the yes ends at once, with no grace, unless a newer Assistant holds it already.
func TestQSRelease(t *testing.T) {
	ui := &testQSUI{allow: true}
	g := &qsGate{o: QSOptions{UI: ui, AskTimeout: time.Second, Grace: time.Minute}}
	ctx := context.Background()
	sctx, leave, err := g.enter(ctx, QSOperator{ID: 1, Name: "a"}, "", func() {})
	if err != nil {
		t.Fatal(err)
	}
	g.conn = "second"
	release := g.registry().cmds[qsReleaseCmd]
	for _, params := range []string{`{"operator":{"id":1},"conn":"first"}`, `{"operator":{"id":2},"conn":"second"}`} {
		if _, err := release(ctx, json.RawMessage(params), false); err != nil || g.allowedCtx() == nil {
			t.Fatalf("%s ended the yes: %v", params, err)
		}
	}
	if _, err := release(ctx, json.RawMessage(`{"operator":{"id":1},"conn":"second"}`), false); err != nil {
		t.Fatal(err)
	}
	if g.allowedCtx() != nil || sctx.Err() == nil {
		t.Fatal("the yes stayed")
	}
	leave()
	ui.mu.Lock()
	defer ui.mu.Unlock()
	if ui.now != nil {
		t.Fatal("the panel stayed")
	}
}

// The operator was lost: for the seconds the server names only the same window comes back without a question. Moved: the next
// window of the operator does.
func TestQSResume(t *testing.T) {
	ui := &testQSUI{allow: true}
	g := &qsGate{o: QSOptions{UI: ui, AskTimeout: time.Second, Grace: time.Minute}}
	ctx := context.Background()
	release := g.registry().cmds[qsReleaseCmd]
	op := QSOperator{ID: 1, Name: "a"}
	open := func(resume string) func() {
		t.Helper()
		_, leave, err := g.enter(ctx, op, resume, func() {})
		if err != nil {
			t.Fatal(err)
		}
		g.conn = "c"
		return leave
	}
	lose := func(leave func(), afterMS int, moved bool) {
		t.Helper()
		params := `{"operator":{"id":1},"conn":"c","after_ms":` + strconv.Itoa(afterMS) + `,"moved":` + strconv.FormatBool(moved) + `}`
		if _, err := release(ctx, json.RawMessage(params), false); err != nil {
			t.Fatal(err)
		}
		leave()
	}
	lose(open("one"), 200, false)
	leave := open("one") // the same window, in time
	if ui.count() != 1 {
		t.Fatalf("the same window was asked about: %d", ui.count())
	}
	lose(leave, 200, false)
	leave = open("two") // another window of the same operator
	if ui.count() != 2 {
		t.Fatalf("another window was not asked about: %d", ui.count())
	}
	lose(leave, 200, true)
	leave = open("three") // the window the Assistant was moved to
	if ui.count() != 2 {
		t.Fatalf("the moved Assistant was asked about: %d", ui.count())
	}
	lose(leave, 50, false)
	time.Sleep(150 * time.Millisecond)
	if g.allowedCtx() != nil {
		t.Fatal("the yes outlived the window")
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
