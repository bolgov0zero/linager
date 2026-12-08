package agent

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/qsfile"
)

// The Quick Support of a phone is two parts: the application, which draws the windows, takes the pictures of the screen and
// presses the keys as Android lets it, and this core, which the application starts as a process of its own. The core is the
// same program as on Windows (the connection, the questions to the person, the pictures cut into tiles); the two talk over the
// standard input and output of the core with the frames of the Assistant (length, type, payload), with types of their own.
// The application ends the core by closing its input.

// Frames from the application to the core.
const (
	BridgeAnswer     byte = 1 // JSON {"allow": bool}: the person answered the question
	BridgeDisconnect byte = 2 // the person ended the connection
	BridgeFrame      byte = 3 // the answer to BridgeGrab: width and height (4 bytes each, big endian), then RGBA rows
	BridgeSame       byte = 4 // the answer to BridgeGrab: the picture has not changed
)

// Frames from the core to the application.
const (
	BridgeStatus    byte = 64 // JSON {"state": "connecting" | "online" | "revoked" | "broken"}
	BridgeAsk       byte = 65 // JSON {"name": ...}: ask the person to allow this operator
	BridgeAskEnd    byte = 66 // the question is withdrawn
	BridgeSession   byte = 67 // JSON {"name": ...}: who is connected, "" nobody
	BridgeGrab      byte = 68 // JSON {"whole": bool}: send the picture of the screen; whole: even if it has not changed
	BridgeInput     byte = 69 // JSON assist.Input
	BridgeClipboard byte = 70 // JSON assist.Clip: put the text on the clipboard of the phone
)

// BridgeOptions configure the core.
type BridgeOptions struct {
	Config            qsfile.Config
	Version, Host, OS string
	Log               *slog.Logger
	// ViewOnly: the application cannot control the phone, a click of the helper only points at a place.
	ViewOnly bool
	// for the tests
	grabWait time.Duration
}

type bridgePicture struct {
	pix  []byte // BGRA
	w, h int
	same bool
}

type bridge struct {
	wmu    sync.Mutex
	out    io.Writer
	answer chan bool
	pict   chan bridgePicture
	log    *slog.Logger
}

func (b *bridge) send(typ byte, v any) {
	var data []byte
	if v != nil {
		data, _ = json.Marshal(v)
	}
	b.wmu.Lock()
	defer b.wmu.Unlock()
	if err := assist.WriteFrame(b.out, typ, data); err != nil {
		b.log.Warn("the application does not listen", "err", err)
	}
}

// Status, Ask, AskFiles and Session make the bridge the window of the program (QSUI).
func (b *bridge) Status(state string) { b.send(BridgeStatus, map[string]string{"state": state}) }

func (b *bridge) Ask(ctx context.Context, op QSOperator) bool {
	select { // an answer to an earlier question does not answer this one
	case <-b.answer:
	default:
	}
	b.send(BridgeAsk, map[string]string{"name": op.Name})
	select {
	case ok := <-b.answer:
		return ok
	case <-ctx.Done():
		b.send(BridgeAskEnd, nil)
		return false
	}
}

// AskFiles: a phone gives no terminal and no files.
func (b *bridge) AskFiles(context.Context, QSOperator) bool { return false }

func (b *bridge) Session(op *QSOperator) {
	name := ""
	if op != nil {
		name = op.Name
	}
	b.send(BridgeSession, map[string]string{"name": name})
}

// bridgeHost is the screen of the phone as the loop of the Assistant sees it.
type bridgeHost struct {
	b    *bridge
	mu   *sync.Mutex // one question for a picture at a time, over every open Assistant
	wait time.Duration
	last bridgePicture
}

func (h *bridgeHost) Grab() ([]byte, int, int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for {
		select { // an answer that came too late for an earlier question
		case <-h.b.pict:
		default:
		}
		h.b.send(BridgeGrab, map[string]bool{"whole": h.last.pix == nil})
		select {
		case p := <-h.b.pict:
			switch {
			case !p.same:
				h.last = p
			case h.last.pix == nil: // there is nothing the same could mean yet: ask again
				time.Sleep(50 * time.Millisecond)
				continue
			}
			return h.last.pix, h.last.w, h.last.h, nil
		case <-time.After(h.wait):
			return nil, 0, 0, errors.New("the phone gives no picture")
		}
	}
}

func (h *bridgeHost) Do(in assist.Input) error { h.b.send(BridgeInput, in); return nil }

func (h *bridgeHost) Monitors() ([]assist.Monitor, int) { return nil, 0 }
func (h *bridgeHost) SelectMonitor(int) error           { return errors.New("a phone has one screen") }

// ClipboardGet: Android lets only the application in front read the clipboard.
func (h *bridgeHost) ClipboardGet() (string, error) { return "", errTypeUnsupported }

func (h *bridgeHost) ClipboardSet(text string) error {
	h.b.send(BridgeClipboard, assist.Clip{Text: text})
	return nil
}

func (h *bridgeHost) Desktop() string               { return "default" }
func (h *bridgeHost) SetShowCursor(bool)            {}
func (h *bridgeHost) TypeText(string, string) error { return errTypeUnsupported }

// read takes the frames of the application until its output ends.
func (b *bridge) read(in io.Reader, disconnect chan<- struct{}) error {
	for {
		f, err := assist.ReadFrame(in)
		if err != nil {
			return err
		}
		switch f.Type {
		case BridgeAnswer:
			var a struct {
				Allow bool `json:"allow"`
			}
			if json.Unmarshal(f.Data, &a) == nil {
				select {
				case <-b.answer:
				default:
				}
				b.answer <- a.Allow
			}
		case BridgeDisconnect:
			select {
			case disconnect <- struct{}{}:
			default:
			}
		case BridgeSame:
			b.picture(bridgePicture{same: true})
		case BridgeFrame:
			p, ok := rgbaPicture(f.Data)
			if !ok {
				b.log.Warn("a bad picture from the application", "bytes", len(f.Data))
				continue
			}
			b.picture(p)
		}
	}
}

func (b *bridge) picture(p bridgePicture) {
	select {
	case <-b.pict:
	default:
	}
	b.pict <- p
}

// rgbaPicture reads a BridgeFrame and turns its pixels into the BGRA the encoder takes.
func rgbaPicture(data []byte) (bridgePicture, bool) {
	if len(data) < 8 {
		return bridgePicture{}, false
	}
	w, h := int(binary.BigEndian.Uint32(data)), int(binary.BigEndian.Uint32(data[4:]))
	pix := data[8:]
	if w <= 0 || h <= 0 || w > 8192 || h > 8192 || len(pix) != w*h*4 {
		return bridgePicture{}, false
	}
	for i := 0; i < len(pix); i += 4 {
		pix[i], pix[i+2] = pix[i+2], pix[i]
	}
	return bridgePicture{pix: pix, w: w, h: h}, true
}

// RunQSBridge is the core of the Quick Support of a phone: it runs until the application closes in, or the file is revoked.
func RunQSBridge(ctx context.Context, in io.Reader, out io.Writer, o BridgeOptions) error {
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
	if o.grabWait == 0 {
		o.grabWait = 5 * time.Second
	}
	b := &bridge{out: out, answer: make(chan bool, 1), pict: make(chan bridgePicture, 1), log: o.Log}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	disconnect := make(chan struct{}, 1)
	go func() {
		defer cancel()
		if err := b.read(in, disconnect); !errors.Is(err, io.EOF) {
			o.Log.Warn("the input of the application", "err", err)
		}
	}()
	var grab sync.Mutex
	streams := map[string]StreamFunc{
		"assistant": func(ctx context.Context, _ json.RawMessage, sio *StreamIO) error {
			host := &bridgeHost{b: b, mu: &grab, wait: o.grabWait}
			return runAssistLoop(ctx, &sioConn{sio: sio}, host, assist.Hello{Platform: "android", Pointer: o.ViewOnly}, o.Log)
		},
	}
	err := RunQS(ctx, QSOptions{Config: o.Config, Version: o.Version, Host: o.Host, OS: o.OS, UI: b, Disconnect: disconnect, Streams: streams, Log: o.Log})
	if errors.Is(err, ErrRevoked) {
		b.Status("revoked")
	}
	return err
}
