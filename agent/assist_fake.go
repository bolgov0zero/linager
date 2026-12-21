package agent

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
)

// fakeHost is a drawn computer for the simulator and the tests: two displays (960x600 and 640x480 next to it), a window,
// a clock that grows during a minute, a square that moves by itself, the pointer of the viewer, a clipboard, and a
// lock screen that Ctrl+Alt+Del switches on and off.
type fakeHost struct {
	mu         sync.Mutex
	full, out  []byte // the whole desktop and the part that is shown
	sel        int    // the display shown, -1 for all
	px, py     int    // the pointer, in pixels of the whole desktop
	keys       int
	locked     bool
	clip       string
	showCursor bool
	quiet      bool            // the wallpaper and the effects are switched off
	typed      []string        // what TypeText was asked to type, "text|after"
	notices    []assist.Notice // what ShowNotice was told, in order
	messages   []assist.Message
	lock       bool          // the keyboard and the mouse of the drawn computer are blocked
	lockCalls  int           // how many times SetLock was called
	audioStop  chan struct{} // closed to end the drawn sound; nil while there is none
}

const (
	fakeW, fakeH = 1600, 600
	fakeM1X      = 960
)

var fakeMonitors = []assist.Monitor{{X: 0, Y: 0, W: 960, H: 600, Primary: true}, {X: fakeM1X, Y: 0, W: 640, H: 480}}

func newFakeHost() *fakeHost {
	h := &fakeHost{full: make([]byte, fakeW*fakeH*4), px: 300, py: 200}
	return h
}

func fakeRect(p []byte, w, x, y, rw, rh int, b, g, r byte) {
	for yy := y; yy < y+rh; yy++ {
		for xx := x; xx < x+rw; xx++ {
			i := (yy*w + xx) * 4
			p[i], p[i+1], p[i+2], p[i+3] = b, g, r, 255
		}
	}
}

// area is the rectangle of the desktop that is shown.
func (f *fakeHost) area() assist.Monitor {
	if f.sel >= 0 && f.sel < len(fakeMonitors) {
		return fakeMonitors[f.sel]
	}
	return assist.Monitor{W: fakeW, H: fakeH}
}

// Grab draws the picture of this moment.
func (f *fakeHost) Grab() ([]byte, int, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := f.full
	for y := 0; y < fakeH; y++ {
		for x := 0; x < fakeW; x++ {
			i := (y*fakeW + x) * 4
			if x >= fakeM1X && y < 480 { // the second display
				p[i], p[i+1], p[i+2], p[i+3] = byte(60+y/10), 90, byte(150+x/20), 255
			} else if x < 960 { // the first display
				p[i], p[i+1], p[i+2], p[i+3] = byte(120+y/6), byte(70+x/12), byte(30+x/20), 255
			} else { // outside every display
				p[i], p[i+1], p[i+2], p[i+3] = 0, 0, 0, 255
			}
		}
	}
	if f.locked {
		fakeRect(p, fakeW, 0, 0, fakeW, fakeH, 58, 27, 14)
		fakeRect(p, fakeW, 380, 220, 200, 60, 255, 255, 255) // the clock of the lock screen
	} else {
		fakeRect(p, fakeW, 60, 50, 520, 330, 244, 244, 244) // a window
		fakeRect(p, fakeW, 60, 50, 520, 24, 217, 85, 43)    // its title bar
		for r := 0; r < 8; r++ {
			fakeRect(p, fakeW, 80, 100+r*34, 480, 1, 200, 200, 200)
		}
		fakeRect(p, fakeW, 0, 568, 960, 32, 39, 24, 16) // the taskbar
		fakeRect(p, fakeW, 8, 574, 20, 20, 255, 140, 79)
		fakeRect(p, fakeW, fakeM1X+40, 40, 300, 200, 244, 244, 244) // a window on the second display
		now := time.Now()
		fakeRect(p, fakeW, 90, 110, 6*now.Second()+4, 18, 217, 85, 43) // the clock: a bar that grows during a minute
		t := float64(now.UnixMilli()%4000) / 4000
		fakeRect(p, fakeW, 100+int(t*400), 250, 40, 40, 80, 200, 80) // a square that moves
		fakeRect(p, fakeW, 600, 60, 3*f.keys%300+3, 12, 40, 40, 220) // grows with every key press
	}
	if f.showCursor {
		fakeRect(p, fakeW, min(f.px, fakeW-10), min(f.py, fakeH-10), 10, 10, 255, 255, 255)
	}
	a := f.area()
	if cap(f.out) < a.W*a.H*4 {
		f.out = make([]byte, a.W*a.H*4)
	}
	f.out = f.out[:a.W*a.H*4]
	for y := 0; y < a.H; y++ {
		copy(f.out[y*a.W*4:(y+1)*a.W*4], p[((a.Y+y)*fakeW+a.X)*4:((a.Y+y)*fakeW+a.X+a.W)*4])
	}
	return f.out, a.W, a.H, nil
}

// Do keeps the pointer and counts key presses; Ctrl+Alt+Del switches the lock screen.
func (f *fakeHost) Do(in assist.Input) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	a := f.area()
	switch in.T {
	case assist.InMove, assist.InBtn:
		f.px, f.py = a.X+min(in.X, a.W-1), a.Y+min(in.Y, a.H-1)
	case assist.InKey:
		if in.Down {
			f.keys++
		}
	case assist.InCAD:
		f.locked = !f.locked
	}
	return nil
}

func (f *fakeHost) Monitors() ([]assist.Monitor, int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return fakeMonitors, f.sel
}

func (f *fakeHost) SelectMonitor(i int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if i < -1 || i >= len(fakeMonitors) {
		return errors.New("no such monitor")
	}
	f.sel = i
	return nil
}

func (f *fakeHost) ClipboardGet() (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.clip, nil
}

// TypeText records what was typed; it is refused unless the drawn screen is locked (the secure desktop).
func (f *fakeHost) TypeText(text, after string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.locked { // the drawn lock screen is the secure desktop
		return errTypeDesktop
	}
	f.typed = append(f.typed, text+"|"+after)
	return nil
}

func (f *fakeHost) ClipboardSet(text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.clip = text
	return nil
}

func (f *fakeHost) Desktop() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.locked {
		return "winlogon"
	}
	return "default"
}

func (f *fakeHost) SetShowCursor(show bool) {
	f.mu.Lock()
	f.showCursor = show
	f.mu.Unlock()
}

// state is what the tests look at: the pointer on the desktop, the key presses and the lock.
func (f *fakeHost) state() (x, y, keys int, locked bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.px, f.py, f.keys, f.locked
}

// fakeAssistStream is the Assistant of the simulator: the same loop as the real helper, over the stream directly.
func fakeAssistStream(log *slog.Logger) StreamFunc {
	return func(ctx context.Context, params json.RawMessage, sio *StreamIO) error {
		var p struct {
			Session string `json:"session"`
		}
		_ = json.Unmarshal(params, &p)
		id := 1
		if p.Session != "console" && p.Session != "" {
			id = 2
		}
		return runAssistLoop(ctx, &sioConn{sio: sio}, newFakeHost(), assist.Hello{Session: id, User: "i.petrova"}, log)
	}
}

// FakeAssistStream is the Assistant of a drawn desktop, for the tests of the panel and for the simulator.
func FakeAssistStream() StreamFunc { return fakeAssistStream(nil) }

// ShowNotice keeps what the panel told, so that the tests can read it.
func (f *fakeHost) ShowNotice(n assist.Notice) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notices = append(f.notices, n)
}

// fakeAnswerAfter is how long the drawn person reads a message before pressing "OK" or "Yes".
var fakeAnswerAfter = 1500 * time.Millisecond

// Cursor is a text pointer over the drawn window and the ordinary one elsewhere.
func (f *fakeHost) Cursor(last uint64) (assist.Cursor, uint64, bool) {
	f.mu.Lock()
	x, y := f.px, f.py
	f.mu.Unlock()
	mark := uint64(1)
	if x >= 60 && x < 580 && y >= 90 && y < 410 {
		mark = 2
	}
	if mark == last {
		return assist.Cursor{}, mark, false
	}
	if mark == 1 {
		return assist.Cursor{Default: true}, mark, true
	}
	const w, h = 16, 24
	black, white := make([]byte, w*h*4), make([]byte, w*h*4)
	for i := range white {
		white[i] = 0xff
	}
	for py := 2; py < h-2; py++ { // an I-beam that inverts what is under it
		for px := 3; px < 13; px++ {
			if px == 7 || px == 8 || py == 2 || py == h-3 {
				for c := 0; c < 3; c++ {
					black[(py*w+px)*4+c], white[(py*w+px)*4+c] = 0xff, 0
				}
			}
		}
	}
	png, err := assist.CursorPNG(black, white, w, h)
	if err != nil {
		return assist.Cursor{Default: true}, mark, true
	}
	return assist.Cursor{W: w, H: h, X: 7, Y: 11, PNG: png}, mark, true
}

// SetEffects records whether the wallpaper and the effects are switched off.
func (f *fakeHost) SetEffects(off bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.quiet = off
}

// ShowMessage keeps the message and answers it a moment later, as a person would.
func (f *fakeHost) ShowMessage(m assist.Message, answer func(string)) {
	f.mu.Lock()
	f.messages = append(f.messages, m)
	f.mu.Unlock()
	said := assist.AnswerOK
	if m.Kind == assist.MessageAsk {
		said = assist.AnswerYes
	}
	time.AfterFunc(fakeAnswerAfter, func() { answer(said) })
}

// SetLock records the state of the lock (the drawn computer has nobody sitting at it).
func (f *fakeHost) SetLock(on bool) {
	f.mu.Lock()
	f.lock = on
	f.lockCalls++
	f.mu.Unlock()
}

// StartAudio plays a tone in blocks of 40 ms until StopAudio, like the sound card of a computer that plays a note.
func (f *fakeHost) StartAudio(sink func(payload []byte)) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.audioStop != nil {
		return nil
	}
	stop := make(chan struct{})
	f.audioStop = stop
	go func() {
		enc := assist.NewAudioEncoder(assist.AudioRate, 1, false)
		raw := make([]byte, assist.AudioBlock*2)
		t := time.NewTicker(40 * time.Millisecond)
		defer t.Stop()
		n := 0
		for {
			select {
			case <-stop:
				return
			case <-t.C:
			}
			for i := 0; i < assist.AudioBlock; i++ {
				v := int16(9000 * math.Sin(2*math.Pi*440*float64(n)/assist.AudioRate)) //nolint:gosec // a drawn tone
				raw[2*i], raw[2*i+1] = byte(v), byte(v>>8)
				n++
			}
			for _, b := range enc.Write(raw) {
				sink(b)
			}
		}
	}()
	return nil
}

// StopAudio ends the drawn sound.
func (f *fakeHost) StopAudio() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.audioStop != nil {
		close(f.audioStop)
		f.audioStop = nil
	}
}
