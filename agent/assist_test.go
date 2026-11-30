package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
)

// readUntil reads frames from c until one of the wanted type arrives (or the time is out).
func readUntil(t *testing.T, c net.Conn, typ byte) assist.Frame {
	t.Helper()
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		f, err := assist.ReadFrame(c)
		if err != nil {
			t.Fatalf("waiting for frame %d: %v", typ, err)
		}
		if f.Type == typ {
			return f
		}
	}
}

func waitFor(t *testing.T, what string, f func() bool) {
	t.Helper()
	for i := 0; i < 200; i++ {
		if f() {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("timed out: %s", what)
}

func startLoop(t *testing.T) (net.Conn, *fakeHost, chan error) {
	t.Helper()
	a, b := net.Pipe()
	h := newFakeHost()
	done := make(chan error, 1)
	go func() {
		done <- runAssistLoop(context.Background(), b, h, assist.Hello{Session: 1, User: "u"}, nil)
		_ = b.Close()
	}()
	t.Cleanup(func() { _ = a.Close() })
	return a, h, done
}

func TestAssistLoop(t *testing.T) {
	a, in, done := startLoop(t)

	var hello assist.Hello
	if err := json.Unmarshal(readUntil(t, a, assist.TypeHello).Data, &hello); err != nil {
		t.Fatal(err)
	}
	if hello.Width != 960 || hello.Height != 600 || hello.User != "u" || len(hello.Monitors) != 2 || hello.Monitor != 0 || !hello.Monitors[0].Primary {
		t.Fatalf("hello: %+v", hello)
	}
	tiles, err := assist.UnpackTiles(readUntil(t, a, assist.TypeTiles).Data)
	if err != nil || len(tiles) < 5 {
		t.Fatalf("the first picture covers the whole screen: %d tiles, %v", len(tiles), err)
	}

	// input reaches the host and shows on the next picture
	if err := assist.WriteJSON(a, assist.TypeInput, assist.Input{T: assist.InMove, X: 400, Y: 300}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the pointer moved", func() bool { x, y, _, _ := in.state(); return x == 400 && y == 300 })
	if err := assist.WriteJSON(a, assist.TypeInput, assist.Input{T: assist.InKey, Sc: 30, Down: true}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the key counted", func() bool { _, _, k, _ := in.state(); return k == 1 })

	// bad input and bad settings are ignored, good settings are taken
	_ = assist.WriteFrame(a, assist.TypeInput, []byte(`{"t":"zzz"}`))
	_ = assist.WriteFrame(a, assist.TypeSettings, []byte(`{"colors":"nope","fps":15,"mbit":4}`))
	if err := assist.WriteJSON(a, assist.TypeSettings, assist.Settings{Colors: assist.ColorsGray, FPS: 30, NoLimit: true, Mbit: 4}); err != nil {
		t.Fatal(err)
	}
	var st assist.Stats
	if err := json.Unmarshal(readUntil(t, a, assist.TypeStats).Data, &st); err != nil || st.Desktop != "default" {
		t.Fatalf("stats: %+v %v", st, err)
	}

	// an end frame stops the loop
	if err := assist.WriteJSON(a, assist.TypeEnd, assist.End{Reason: "bye"}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("loop: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the loop did not stop")
	}
}

// The choice of a display gives a new hello with the new size and a whole new picture; the pointer is in the pixels of
// the picture that is shown.
func TestAssistLoopMonitorsClipboardAndDesktop(t *testing.T) {
	a, host, _ := startLoop(t)
	readUntil(t, a, assist.TypeHello)
	readUntil(t, a, assist.TypeTiles)

	if err := assist.WriteJSON(a, assist.TypeMonitor, assist.MonitorSel{I: 1}); err != nil {
		t.Fatal(err)
	}
	var hello assist.Hello
	for hello.Monitor != 1 {
		if err := json.Unmarshal(readUntil(t, a, assist.TypeHello).Data, &hello); err != nil {
			t.Fatal(err)
		}
	}
	if hello.Width != 640 || hello.Height != 480 {
		t.Fatalf("the second display: %+v", hello)
	}
	if tl, _ := assist.UnpackTiles(readUntil(t, a, assist.TypeTiles).Data); len(tl) < 5 {
		t.Fatalf("a whole picture after the change: %d tiles", len(tl))
	}
	_ = assist.WriteJSON(a, assist.TypeInput, assist.Input{T: assist.InMove, X: 10, Y: 20})
	waitFor(t, "the pointer in desktop pixels", func() bool { x, y, _, _ := host.state(); return x == 970 && y == 20 })
	_ = assist.WriteJSON(a, assist.TypeMonitor, assist.MonitorSel{I: 9}) // a display that is not there changes nothing

	// the clipboard goes both ways
	if err := assist.WriteJSON(a, assist.TypeClipSet, assist.Clip{Text: "привет\nмир"}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "clipboard set", func() bool { s, _ := host.ClipboardGet(); return s == "привет\nмир" })
	if err := assist.WriteFrame(a, assist.TypeClipGet, nil); err != nil {
		t.Fatal(err)
	}
	var clip assist.Clip
	if err := json.Unmarshal(readUntil(t, a, assist.TypeClip).Data, &clip); err != nil || clip.Text != "привет\nмир" {
		t.Fatalf("clipboard back: %+v %v", clip, err)
	}

	// Ctrl+Alt+Del on the fake host locks the screen, and the stats say so at once
	_ = assist.WriteJSON(a, assist.TypeInput, assist.Input{T: assist.InCAD})
	for {
		var st assist.Stats
		if err := json.Unmarshal(readUntil(t, a, assist.TypeStats).Data, &st); err != nil {
			t.Fatal(err)
		}
		if st.Desktop == "winlogon" {
			break
		}
	}

	// the pointer is not in the picture unless the settings ask for it (the pipe has no buffer: the frames are read meanwhile)
	go func() {
		for {
			if _, err := assist.ReadFrame(a); err != nil {
				return
			}
		}
	}()
	_ = assist.WriteJSON(a, assist.TypeSettings, assist.Settings{Colors: assist.Colors24, FPS: 15, NoLimit: true, Mbit: 4, ShowCursor: true})
	waitFor(t, "the pointer is shown", func() bool { host.mu.Lock(); defer host.mu.Unlock(); return host.showCursor })
}

type fakeHelper struct {
	done chan struct{}
	err  error
	once sync.Once
}

func (h *fakeHelper) Done() <-chan struct{} { return h.done }
func (h *fakeHelper) Err() error            { return h.err }
func (h *fakeHelper) Kill()                 { h.once.Do(func() { close(h.done) }) }

// A helper that calls back with the wrong token first and then with the right one: only the second is served. Ctrl+Alt+Del
// is taken out on the way up and handed to the service, the rest reaches the helper.
func TestAssistRelay(t *testing.T) {
	var host *fakeHost
	launch := func(ctx context.Context, session, addr, token string) (assistHelper, error) {
		h := &fakeHelper{done: make(chan struct{})}
		host = newFakeHost()
		go func() {
			if bad, err := net.Dial("tcp", addr); err == nil { // an intruder
				_, _ = bad.Write(bytes.Repeat([]byte("x"), len(token)))
				_ = bad.Close()
			}
			c, err := net.Dial("tcp", addr)
			if err != nil {
				return
			}
			_, _ = c.Write([]byte(token))
			_ = runAssistLoop(ctx, c, host, assist.Hello{Session: 1}, nil)
			_ = c.Close()
			h.Kill()
		}()
		return h, nil
	}
	inCh := make(chan []byte, 16)
	var mu sync.Mutex
	var re assist.Reassembler
	var got []assist.Frame
	sio := &StreamIO{In: inCh, Out: func(b []byte) error {
		mu.Lock()
		defer mu.Unlock()
		fs, err := re.Push(b)
		got = append(got, fs...)
		return err
	}}
	var sas atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- runAssistRelay(ctx, sio, "console", launch, func() error { sas.Add(1); return nil })
	}()

	has := func(typ byte) bool {
		mu.Lock()
		defer mu.Unlock()
		for _, f := range got {
			if f.Type == typ {
				return true
			}
		}
		return false
	}
	waitFor(t, "hello through the relay", func() bool { return has(assist.TypeHello) })
	waitFor(t, "tiles through the relay", func() bool { return has(assist.TypeTiles) })
	var buf bytes.Buffer
	_ = assist.WriteJSON(&buf, assist.TypeInput, assist.Input{T: assist.InMove, X: 77, Y: 88})
	_ = assist.WriteJSON(&buf, assist.TypeInput, assist.Input{T: assist.InCAD})
	b := buf.Bytes()
	inCh <- b[:7] // the chunks of the stream do not follow the frames
	inCh <- b[7:]
	waitFor(t, "input through the relay", func() bool { x, y, _, _ := host.state(); return x == 77 && y == 88 })
	waitFor(t, "Ctrl+Alt+Del goes to the service", func() bool { return sas.Load() == 1 })
	if _, _, _, locked := host.state(); locked {
		t.Fatal("Ctrl+Alt+Del must not reach the helper")
	}

	close(inCh) // the stream ends
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("relay: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the relay did not end with the stream")
	}
	cancel()
}

func TestAssistRelayHelperFailures(t *testing.T) {
	sio := &StreamIO{In: make(chan []byte), Out: func([]byte) error { return nil }}
	// the launcher fails
	boom := errors.New("no such session")
	if err := runAssistRelay(context.Background(), sio, "9", func(context.Context, string, string, string) (assistHelper, error) { return nil, boom }, nil); !errors.Is(err, boom) {
		t.Fatalf("a failed launch: %v", err)
	}
	// the helper dies before it calls back
	err := runAssistRelay(context.Background(), sio, "console", func(context.Context, string, string, string) (assistHelper, error) {
		h := &fakeHelper{done: make(chan struct{}), err: errors.New("exit code 3")}
		h.Kill()
		return h, nil
	}, nil)
	if err == nil || !bytes.Contains([]byte(err.Error()), []byte("exit code 3")) {
		t.Fatalf("a helper that stops: %v", err)
	}
	// the helper never calls back
	old := assistConnectTimeout
	assistConnectTimeout = 200 * time.Millisecond
	defer func() { assistConnectTimeout = old }()
	err = runAssistRelay(context.Background(), sio, "console", func(context.Context, string, string, string) (assistHelper, error) {
		return &fakeHelper{done: make(chan struct{})}, nil
	}, nil)
	if err == nil {
		t.Fatal("a silent helper must time out")
	}
}

// A hidden tab pauses the pictures; going on sends what changed meanwhile.
func TestAssistLoopPause(t *testing.T) {
	a, host, _ := startLoop(t)
	readUntil(t, a, assist.TypeHello)
	readUntil(t, a, assist.TypeTiles)
	if err := assist.WriteJSON(a, assist.TypePause, assist.Pause{On: true}); err != nil {
		t.Fatal(err)
	}
	// frames that were already on the way are read; then nothing but the pointer must change the picture
	deadline := time.Now().Add(700 * time.Millisecond)
	for time.Now().Before(deadline) {
		_ = a.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
		_, _ = assist.ReadFrame(a)
	}
	_ = a.SetReadDeadline(time.Now().Add(600 * time.Millisecond))
	if f, err := assist.ReadFrame(a); err == nil && f.Type == assist.TypeTiles {
		t.Fatal("pictures must stop while the tab is hidden")
	}
	_ = assist.WriteJSON(a, assist.TypeInput, assist.Input{T: assist.InKey, Sc: 30, Down: true})
	waitFor(t, "input still works while paused", func() bool { _, _, k, _ := host.state(); return k == 1 })
	if err := assist.WriteJSON(a, assist.TypePause, assist.Pause{On: false}); err != nil {
		t.Fatal(err)
	}
	readUntil(t, a, assist.TypeTiles)
}

// reconnectHost is a computer whose picture cannot be read any more because another way of reading it suits it now.
type reconnectHost struct{ *fakeHost }

func (reconnectHost) Grab() ([]byte, int, int, error) {
	return nil, 0, 0, &reconnectError{Reason: "the desktop is open"}
}

func TestAssistLoopAsksTheBrowserToConnectAgain(t *testing.T) {
	a, b := net.Pipe()
	defer func() { _ = a.Close() }()
	done := make(chan error, 1)
	go func() {
		done <- runAssistLoop(context.Background(), b, reconnectHost{newFakeHost()}, assist.Hello{User: "u"}, nil)
		_ = b.Close()
	}()
	var end assist.End
	if err := json.Unmarshal(readUntil(t, a, assist.TypeEnd).Data, &end); err != nil {
		t.Fatal(err)
	}
	if !end.Reconnect || end.Reason != "the desktop is open" {
		t.Errorf("the end frame asks for a new connection: %+v", end)
	}
	if err := <-done; err == nil {
		t.Error("the loop ends with the reason")
	}
	// an ordinary failure does not ask for it
	if e := endFor(errors.New("boom")); e.Reconnect || e.Reason != "cannot read the screen: boom" {
		t.Errorf("%+v", e)
	}
}

// A text for the sign-in or UAC screen is typed only while the screen is the secure desktop; the helper says what happened.
func TestAssistLoopTypesOnlyOnTheSecureDesktop(t *testing.T) {
	a, host, _ := startLoop(t)
	readUntil(t, a, assist.TypeHello)
	readUntil(t, a, assist.TypeTiles)
	typed := func() assist.Typed {
		var r assist.Typed
		if err := json.Unmarshal(readUntil(t, a, assist.TypeTyped).Data, &r); err != nil {
			t.Fatal(err)
		}
		return r
	}

	// the usual desktop: refused, nothing typed
	if err := assist.WriteJSON(a, assist.TypeType, assist.Typing{Text: "secret", After: "enter", Label: "Home"}); err != nil {
		t.Fatal(err)
	}
	if r := typed(); r.OK || r.Reason != "desktop" {
		t.Fatalf("on the usual desktop: %+v", r)
	}

	// Ctrl+Alt+Del of the fake host locks the screen: the secure desktop
	_ = assist.WriteJSON(a, assist.TypeInput, assist.Input{T: assist.InCAD})
	waitFor(t, "locked", func() bool { _, _, _, l := host.state(); return l })

	// a login with Tab, then a password with Enter
	_ = assist.WriteJSON(a, assist.TypeType, assist.Typing{Text: "CORP\\ann", After: "tab"})
	if r := typed(); !r.OK {
		t.Fatalf("login: %+v", r)
	}
	_ = assist.WriteJSON(a, assist.TypeType, assist.Typing{Text: "пароль ✓", After: "enter"})
	if r := typed(); !r.OK {
		t.Fatalf("password: %+v", r)
	}
	host.mu.Lock()
	got := append([]string(nil), host.typed...)
	host.mu.Unlock()
	if len(got) != 2 || got[0] != "CORP\\ann|tab" || got[1] != "пароль ✓|enter" {
		t.Fatalf("typed: %q", got)
	}

	// a frame that does not parse is dropped without an answer: the next good one is still served
	_ = assist.WriteJSON(a, assist.TypeType, assist.Typing{Text: "bad\x07", After: "enter"})
	_ = assist.WriteJSON(a, assist.TypeType, assist.Typing{Text: "x", After: "space"})
	_ = assist.WriteJSON(a, assist.TypeType, assist.Typing{Text: "last"})
	if r := typed(); !r.OK {
		t.Fatalf("last: %+v", r)
	}
	host.mu.Lock()
	n := len(host.typed)
	host.mu.Unlock()
	if n != 3 {
		t.Fatalf("only the good frames are typed, got %d", n)
	}
}

// The panel tells the helper who is connected; the host shows it, and takes it away when the session of the helper ends.
func TestAssistLoopShowsTheNotice(t *testing.T) {
	a, host, done := startLoop(t)
	readUntil(t, a, assist.TypeHello)
	want := assist.Notice{Operators: []assist.NoticeOp{{Name: "Anna Petrova"}, {Name: "Boris", Watch: true}}}
	if err := assist.WriteJSON(a, assist.TypeNotice, want); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the notice reached the host", func() bool {
		host.mu.Lock()
		defer host.mu.Unlock()
		return len(host.notices) == 1
	})
	host.mu.Lock()
	got := host.notices[0]
	host.mu.Unlock()
	if len(got.Operators) != 2 || got.Operators[0].Name != "Anna Petrova" || !got.Operators[1].Watch {
		t.Fatalf("the notice: %+v", got)
	}
	if err := assist.WriteJSON(a, assist.TypeNotice, assist.Notice{}); err != nil { // nobody is left to name
		t.Fatal(err)
	}
	waitFor(t, "an empty notice", func() bool {
		host.mu.Lock()
		defer host.mu.Unlock()
		return len(host.notices) == 2 && len(host.notices[1].Operators) == 0
	})
	// a payload that does not parse is ignored, and the end of the session takes the notice away once more
	_ = a.Close()
	select {
	case err := <-done:
		_ = err // the pipe was closed under the loop: an error is what it ends with
	case <-time.After(3 * time.Second):
		t.Fatal("the loop did not end")
	}
	host.mu.Lock()
	n := len(host.notices)
	last := host.notices[n-1]
	host.mu.Unlock()
	if n != 3 || len(last.Operators) != 0 {
		t.Fatalf("the end of the loop clears the notice: %d %+v", n, last)
	}
}

func TestNoticeWords(t *testing.T) {
	if noticeStrings("ru").Title != "К вам подключены" || noticeStrings("en").Title != "Connected to you" || noticeStrings("de").Title != "Connected to you" {
		t.Fatal("the words follow the language, English for the rest")
	}
	if noticeLang(0x0419) != "ru" || noticeLang(0x0409) != "en" || noticeLang(0x0819) != "ru" {
		t.Fatal("0x19 is Russian, whatever the region")
	}
	start := time.Date(2026, 11, 30, 14, 32, 0, 0, time.Local)
	for _, tc := range []struct {
		lang string
		min  int
		want string
	}{{"ru", 0, "с 14:32 · только что"}, {"ru", 12, "с 14:32 · 12 мин"}, {"en", 0, "since 14:32 · just now"}, {"en", 75, "since 14:32 · 75 min"}} {
		if got := noticeSince(tc.lang, start, start.Add(time.Duration(tc.min)*time.Minute+10*time.Second)); got != tc.want {
			t.Errorf("%s %d: %q, want %q", tc.lang, tc.min, got, tc.want)
		}
	}
	if got := noticeNames([]assist.NoticeOp{{Name: "A"}, {Name: "B"}}); got != "A, B" {
		t.Fatalf("names: %q", got)
	}
}

// readFilesFrames reads frames until a FilesDone, collecting the pieces of files that came before it.
func readFilesDone(t *testing.T, a net.Conn) (assist.FilesDone, map[uint32][]byte) {
	t.Helper()
	pieces := map[uint32][]byte{}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		_ = a.SetReadDeadline(time.Now().Add(2 * time.Second))
		f, err := assist.ReadFrame(a)
		if err != nil {
			t.Fatalf("waiting for the end of a batch: %v", err)
		}
		switch f.Type {
		case assist.TypeFileData:
			i, d, err := assist.ParseChunk(f.Data)
			if err != nil {
				t.Fatal(err)
			}
			pieces[i] = append(pieces[i], d...)
		case assist.TypeFilesDone:
			var d assist.FilesDone
			if err := json.Unmarshal(f.Data, &d); err != nil {
				t.Fatal(err)
			}
			return d, pieces
		}
	}
	t.Fatal("no end of the batch")
	return assist.FilesDone{}, nil
}

// Files pasted by the operator are written whole under the folder of the computer and put on its clipboard; a batch that is not whole is not.
func TestAssistLoopPastesFilesOntoTheClipboard(t *testing.T) {
	a, host, _ := startLoop(t)
	readUntil(t, a, assist.TypeHello)
	items := []assist.FileItem{{Path: "docs", Dir: true}, {Path: "docs/a.txt", Size: 5}, {Path: "b.bin", Size: 3}}
	if err := assist.WriteJSON(a, assist.TypeFilesBegin, assist.FilesBegin{ID: "up1", Items: items}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		i uint32
		d string
	}{{1, "he"}, {1, "llo"}, {2, "xyz"}} {
		if err := assist.WriteFrame(a, assist.TypeFileChunk, assist.AppendChunk(nil, c.i, []byte(c.d))); err != nil {
			t.Fatal(err)
		}
	}
	if err := assist.WriteJSON(a, assist.TypeFilesEnd, assist.FilesRef{ID: "up1"}); err != nil {
		t.Fatal(err)
	}
	d, _ := readFilesDone(t, a)
	if !d.OK || !d.Up || d.ID != "up1" || d.Names != 2 {
		t.Fatalf("done: %+v", d)
	}
	got, _ := host.ClipboardFiles()
	if len(got) != 2 {
		t.Fatalf("the clipboard: %v", got)
	}
	var a1, b1 []byte
	for _, p := range got {
		switch filepath.Base(p) {
		case "docs":
			a1, _ = os.ReadFile(filepath.Join(p, "a.txt")) //nolint:gosec // a file of the test in its temp folder
		case "b.bin":
			b1, _ = os.ReadFile(p) //nolint:gosec // a file of the test in its temp folder
		}
	}
	if string(a1) != "hello" || string(b1) != "xyz" {
		t.Fatalf("the files: %q %q", a1, b1)
	}

	// a batch that is short of a file is not put on the clipboard (the clipboard keeps what it had)
	_ = assist.WriteJSON(a, assist.TypeFilesBegin, assist.FilesBegin{ID: "up2", Items: []assist.FileItem{{Path: "c.txt", Size: 4}}})
	_ = assist.WriteFrame(a, assist.TypeFileChunk, assist.AppendChunk(nil, 0, []byte("ab")))
	_ = assist.WriteJSON(a, assist.TypeFilesEnd, assist.FilesRef{ID: "up2"})
	if d, _ := readFilesDone(t, a); d.OK || !strings.Contains(d.Reason, "not whole") {
		t.Fatalf("a short file: %+v", d)
	}
	// a file longer than announced stops the batch
	_ = assist.WriteJSON(a, assist.TypeFilesBegin, assist.FilesBegin{ID: "up3", Items: []assist.FileItem{{Path: "d.txt", Size: 2}}})
	_ = assist.WriteFrame(a, assist.TypeFileChunk, assist.AppendChunk(nil, 0, []byte("abc")))
	if d, _ := readFilesDone(t, a); d.OK || !strings.Contains(d.Reason, "longer") {
		t.Fatalf("a long file: %+v", d)
	}
	if after, _ := host.ClipboardFiles(); len(after) != 2 {
		t.Fatalf("the clipboard keeps what it had: %v", after)
	}
	// the end of a batch that was never announced
	_ = assist.WriteJSON(a, assist.TypeFilesEnd, assist.FilesRef{ID: "ghost"})
	if d, _ := readFilesDone(t, a); d.OK {
		t.Fatalf("no such batch: %+v", d)
	}
}

// The operator copies files on the computer: after the keys of a copy the clipboard is read, the files are offered, and they are sent
// when asked for.
func TestAssistLoopOffersAndSendsCopiedFiles(t *testing.T) {
	a, host, _ := startLoop(t)
	readUntil(t, a, assist.TypeHello)
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "folder", "inner"), 0o700)
	big := strings.Repeat("0123456789", 20000) // 200 KB: several pieces
	_ = os.WriteFile(filepath.Join(root, "folder", "inner", "big.txt"), []byte(big), 0o600)
	_ = os.WriteFile(filepath.Join(root, "single.txt"), []byte("one"), 0o600)
	if err := host.SetClipboardFiles([]string{filepath.Join(root, "folder"), filepath.Join(root, "single.txt")}); err != nil {
		t.Fatal(err)
	}
	if err := assist.WriteFrame(a, assist.TypeClipGet, nil); err != nil {
		t.Fatal(err)
	}
	var offer assist.FilesOffer
	if err := json.Unmarshal(readUntil(t, a, assist.TypeFilesOffer).Data, &offer); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, it := range offer.Items {
		names = append(names, it.Path)
	}
	sort.Strings(names)
	if strings.Join(names, ",") != "folder,folder/inner,folder/inner/big.txt,single.txt" || offer.Total != int64(len(big))+3 || offer.ID == "" {
		t.Fatalf("the offer: %+v", offer)
	}
	if err := assist.WriteJSON(a, assist.TypeFilesGet, assist.FilesRef{ID: offer.ID}); err != nil {
		t.Fatal(err)
	}
	d, pieces := readFilesDone(t, a)
	if !d.OK || d.Up {
		t.Fatalf("done: %+v", d)
	}
	for i, it := range offer.Items {
		if it.Dir {
			continue
		}
		want := big
		if it.Path == "single.txt" {
			want = "one"
		}
		if string(pieces[uint32(i)]) != want {
			t.Fatalf("%s: %d bytes, want %d", it.Path, len(pieces[uint32(i)]), len(want))
		}
	}
	// a request for an offer that was not made is answered, not obeyed
	_ = assist.WriteJSON(a, assist.TypeFilesGet, assist.FilesRef{ID: "ghost"})
	if d, _ := readFilesDone(t, a); d.OK {
		t.Fatalf("no such offer: %+v", d)
	}
	// nothing on the clipboard: no offer follows a copy
	_ = host.SetClipboardFiles(nil)
	_ = assist.WriteFrame(a, assist.TypeClipGet, nil)
	readUntil(t, a, assist.TypeClip)
	_ = a.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
	for {
		f, err := assist.ReadFrame(a)
		if err != nil {
			break
		}
		if f.Type == assist.TypeFilesOffer {
			t.Fatal("an offer of nothing")
		}
	}
}
