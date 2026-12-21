package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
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
		done <- runAssistRelay(ctx, sio, "console", launch, func() error { sas.Add(1); return errors.New("refused") })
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
	// a Ctrl+Alt+Del that could not be sent does not end the session
	var after bytes.Buffer
	_ = assist.WriteJSON(&after, assist.TypeInput, assist.Input{T: assist.InMove, X: 11, Y: 22})
	inCh <- after.Bytes()
	waitFor(t, "input after a refused Ctrl+Alt+Del", func() bool { x, y, _, _ := host.state(); return x == 11 && y == 22 })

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

// A message to the person at the computer is shown and answered; on a locked screen it is not shown at all.
func TestAssistMessage(t *testing.T) {
	old := fakeAnswerAfter
	fakeAnswerAfter = 10 * time.Millisecond
	defer func() { fakeAnswerAfter = old }()
	a, h, _ := startLoop(t)
	reply := func() assist.Reply {
		t.Helper()
		r, err := assist.ParseReply(readUntil(t, a, assist.TypeReply).Data)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if err := assist.WriteJSON(a, assist.TypeMessage, assist.Message{ID: 1, Kind: assist.MessageAsk, Text: "Restart now?", From: "Anna"}); err != nil {
		t.Fatal(err)
	}
	if r := reply(); r.ID != 1 || r.State != assist.ReplyShown {
		t.Fatalf("%+v", r)
	}
	if r := reply(); r.State != assist.ReplyAnswered || r.Answer != assist.AnswerYes {
		t.Fatalf("%+v", r)
	}
	h.mu.Lock()
	h.locked = true
	h.mu.Unlock()
	if err := assist.WriteJSON(a, assist.TypeMessage, assist.Message{ID: 2, Kind: assist.MessageInfo, Text: "Hello"}); err != nil {
		t.Fatal(err)
	}
	if r := reply(); r.ID != 2 || r.State != assist.ReplyUnavailable {
		t.Fatalf("%+v", r)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.messages) != 1 || h.messages[0].From != "Anna" {
		t.Fatalf("%+v", h.messages)
	}
}

// The lock and the sound: asked for by frames, reported in the Hello, ended with the loop.
func TestAssistLoopLockAndAudio(t *testing.T) {
	a, host, done := startLoop(t)
	var hello assist.Hello
	if err := json.Unmarshal(readUntil(t, a, assist.TypeHello).Data, &hello); err != nil {
		t.Fatal(err)
	}
	if !hello.Lock || !hello.Audio {
		t.Fatalf("the host can block and play: %+v", hello)
	}
	if err := assist.WriteJSON(a, assist.TypeLock, assist.Lock{On: true}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the lock reached the host", func() bool {
		host.mu.Lock()
		defer host.mu.Unlock()
		return host.lock
	})
	// the state is sent again with every change of the session: the same value again changes nothing
	_ = assist.WriteJSON(a, assist.TypeLock, assist.Lock{On: true})
	// the sound is off until it is asked for, then blocks come
	if err := assist.WriteJSON(a, assist.TypeAudioCtl, assist.AudioCtl{On: true}); err != nil {
		t.Fatal(err)
	}
	f := readUntil(t, a, assist.TypeAudio)
	if s, rate, err := assist.UnpackAudio(f.Data); err != nil || rate != assist.AudioRate || len(s) != assist.AudioBlock {
		t.Fatalf("a block of sound: %v %d %d", err, rate, len(s))
	}
	if err := assist.WriteJSON(a, assist.TypeAudioCtl, assist.AudioCtl{On: false}); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the sound stopped", func() bool {
		host.mu.Lock()
		defer host.mu.Unlock()
		return host.audioStop == nil
	})
	// the end of the helper gives the keyboard and the mouse back
	_ = a.Close()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("the loop did not end")
	}
	host.mu.Lock()
	defer host.mu.Unlock()
	if host.lock {
		t.Fatal("the lock stayed after the helper ended")
	}
}
