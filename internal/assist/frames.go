// Package assist is the wire format of the Assistant: the view and control of a Windows session (the console or
// another user's remote desktop session) in the panel. The helper process in the session produces frames, the panel
// forwards them to the browser, the browser sends input back. Everything here is plain Go, so it is tested on every
// platform; the capture and the input are in the Windows part of the agent.
//
// On the agent stream and on the pipe to the helper a frame is: 4 bytes of length (big endian, the type byte and the
// payload), 1 byte of type, the payload. On the WebSocket to the browser one message is one frame without the length:
// the type byte and the payload.
package assist

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Frame types. Frames up to 15 go from the helper to the browser, from 16 on the other way.
const (
	TypeHello    byte = 1  // JSON Hello: the screen size, sent first and after every change of it
	TypeTiles    byte = 2  // packed tiles of changed JPEG pictures, see PackTiles
	TypeStats    byte = 3  // JSON Stats, about once a second
	TypeEnd      byte = 4  // JSON End: the helper stops and says why
	TypeClip     byte = 5  // JSON Clip: the text of the clipboard of the computer, the answer to TypeClipGet
	TypeWaking   byte = 6  // JSON Waking: the screen of the computer is off and is being woken, or it is awake again
	TypeTyped    byte = 7  // JSON Typed: the answer to TypeType (it was typed, or why it was refused)
	TypePeers    byte = 8  // JSON Peers: who else has this session open (made by the panel, never by the agent)
	TypeConsent  byte = 9  // JSON Consent: a Quick Support computer asks its person to allow the connection, or was answered
	TypeBeat     byte = 10 // no payload, from the panel: it is still there (Quick Support, so that a silent loss of the network is noticed)
	TypeReply    byte = 11 // JSON Reply: what became of a message to the person at the computer
	TypeVideo    byte = 12 // a picture of the VP9 stream, see PackVideo
	TypeMark     byte = 13 // JSON Mark: the number of the picture that was just sent, the viewer answers with TypeAck
	TypeCursor   byte = 14 // JSON Cursor: the shape of the pointer of the computer
	TypeAudio    byte = 15 // a block of the sound of the computer, see PackAudio
	TypeInput    byte = 16 // JSON Input: mouse and keys, from the browser
	TypeSettings byte = 17 // JSON Settings, from the panel
	TypeClipSet  byte = 18 // JSON Clip: put this text on the clipboard of the computer
	TypeClipGet  byte = 19 // no payload: send the text of the clipboard of the computer
	TypeMonitor  byte = 20 // JSON MonitorSel: show this monitor
	TypePause    byte = 21 // JSON Pause: stop sending pictures (the tab is hidden) or go on
	TypeType     byte = 22 // JSON Typing: type this text on the sign-in or the UAC screen (Windows only)
	TypeNotice   byte = 23 // JSON Notice, from the panel: who is connected, for the notice on the computer (Windows only)
	TypeMessage  byte = 24 // JSON Message: show this to the person at the computer (Windows only)
	TypeAck      byte = 25 // JSON Ack: the viewer has shown the pictures up to a number
	TypeLock     byte = 26 // JSON Lock: block (or free) the keyboard and the mouse of the computer itself (Windows only)
	TypeAudioCtl byte = 27 // JSON AudioCtl: send the sound of the computer (or stop) (Windows only)
)

// MaxFrame is the largest frame accepted: a full 4K screen in poor JPEG is far below it.
const MaxFrame = 16 << 20

// ErrFrameTooBig is returned for a length that is zero or above MaxFrame.
var ErrFrameTooBig = errors.New("assist: bad frame length")

// Frame is one message.
type Frame struct {
	Type byte
	Data []byte
}

// AppendFrame appends the stream form of a frame to b.
func AppendFrame(b []byte, typ byte, data []byte) []byte {
	var h [5]byte
	binary.BigEndian.PutUint32(h[:4], uint32(len(data)+1)) //nolint:gosec // frames are far below 4 GiB
	h[4] = typ
	b = append(b, h[:]...)
	return append(b, data...)
}

// WriteFrame writes one frame to w in a single Write, so frames from one writer never interleave.
func WriteFrame(w io.Writer, typ byte, data []byte) error {
	if len(data)+1 > MaxFrame {
		return ErrFrameTooBig
	}
	_, err := w.Write(AppendFrame(make([]byte, 0, len(data)+5), typ, data))
	return err
}

// WriteJSON writes a frame whose payload is the JSON form of v.
func WriteJSON(w io.Writer, typ byte, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return WriteFrame(w, typ, b)
}

// ReadFrame reads one frame from a byte stream.
func ReadFrame(r io.Reader) (Frame, error) {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return Frame{}, err
	}
	n := binary.BigEndian.Uint32(h[:])
	if n == 0 || n > MaxFrame {
		return Frame{}, ErrFrameTooBig
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return Frame{}, err
	}
	return Frame{Type: buf[0], Data: buf[1:]}, nil
}

// Reassembler cuts frames out of chunks of a stream that do not follow frame boundaries.
type Reassembler struct{ buf []byte }

// Push adds a chunk and returns the frames it completed.
func (r *Reassembler) Push(chunk []byte) ([]Frame, error) {
	r.buf = append(r.buf, chunk...)
	var out []Frame
	for len(r.buf) >= 4 {
		n := binary.BigEndian.Uint32(r.buf[:4])
		if n == 0 || n > MaxFrame {
			return out, ErrFrameTooBig
		}
		if uint64(len(r.buf)) < 4+uint64(n) {
			break
		}
		body := r.buf[4 : 4+n]
		out = append(out, Frame{Type: body[0], Data: append([]byte(nil), body[1:]...)})
		r.buf = r.buf[4+n:]
	}
	if len(r.buf) == 0 {
		r.buf = nil // do not hold the memory of a large frame
	}
	return out, nil
}

// Monitor is one display of the computer, in the pixels of the whole desktop.
type Monitor struct {
	X       int  `json:"x"`
	Y       int  `json:"y"`
	W       int  `json:"w"`
	H       int  `json:"h"`
	Primary bool `json:"primary,omitempty"`
}

// Hello tells the browser what it will see: the size of the picture, the displays and which one is shown.
type Hello struct {
	Width    int       `json:"w"`
	Height   int       `json:"h"`
	Session  int       `json:"session"`
	User     string    `json:"user,omitempty"`
	Monitors []Monitor `json:"monitors,omitempty"` // the primary one first
	Monitor  int       `json:"monitor"`            // the index shown, -1 for all of them as one picture
	Platform string    `json:"platform,omitempty"` // "linux" or "mac" (the buttons that are Windows keys are not offered), empty for Windows
	// NoInput: the picture can be watched, but the computer does not let the mouse and the keys be pressed (a Mac whose
	// Accessibility permission is not given).
	NoInput bool `json:"no_input,omitempty"`
	// Pointer: nothing can be controlled, but a click marks the place on the screen for the person there to tap (a phone of
	// Quick Support without control).
	Pointer bool `json:"pointer,omitempty"`
	// Messages: a message can be shown to the person at the computer.
	Messages bool `json:"messages,omitempty"`
	// VP9: the computer can send the picture as a VP9 stream.
	VP9 bool `json:"vp9,omitempty"`
	// Effects: the wallpaper and the effects of the computer can be switched off.
	Effects bool `json:"effects,omitempty"`
	// Lock: the keyboard and the mouse of the computer itself can be blocked (TypeLock).
	Lock bool `json:"lock,omitempty"`
	// Audio: the sound of the computer can be sent (TypeAudioCtl, TypeAudio).
	Audio bool `json:"audio,omitempty"`
}

// Stats is what the helper measured in the last second.
type Stats struct {
	FPS     float64 `json:"fps"`
	Kbps    int     `json:"kbps"`
	Quality int     `json:"q"`
	Desktop string  `json:"desktop,omitempty"` // "default", or "winlogon" while the screen is locked, a sign-in or a UAC prompt is shown
	Codec   string  `json:"codec,omitempty"`   // the way the picture is carried now: "tiles" or "vp9"
}

// Peers names the other operators that have the same session open now.
type Peers struct {
	Others []string `json:"others"`
	// Locked: the keyboard and the mouse of the computer are blocked by one of the operators (TypeLock); LockedBy is its name.
	Locked   bool   `json:"locked,omitempty"`
	LockedBy string `json:"locked_by,omitempty"`
}

// Consent is where the question a Quick Support computer asks its person stands: "waiting" or "granted". A refusal ends the stream
// with the reason ReasonDenied.
type Consent struct {
	State string `json:"state"`
}

// The states of Consent and the reasons a Quick Support computer ends a stream with.
const (
	ConsentWaiting = "waiting"
	ConsentGranted = "granted"

	ReasonDenied       = "qs_denied"       // the person did not allow the connection
	ReasonDisconnected = "qs_disconnected" // the person ended the connection
	ReasonRevoked      = "qs_revoked"      // the file of the computer was revoked
)

// NoticeOp is one operator in the notice that the computer shows to the person at it.
type NoticeOp struct {
	Name  string `json:"name"`
	Watch bool   `json:"watch,omitempty"` // only watches
}

// Notice is who is connected to the session now, among the people whose account asks for a notice; the computer shows it to the
// person at it. An empty list takes the notice away. The panel sends it to every helper of the session whenever the list changes.
type Notice struct {
	Operators []NoticeOp `json:"operators"`
	// Locked: an operator has blocked the keyboard and the mouse of the computer; the notice says so and is shown even with no operator in it.
	Locked bool `json:"locked,omitempty"`
}

// Limits of a notice: it is drawn in a small window.
const (
	MaxNoticeOps  = 8
	MaxNoticeName = 64
)

// ParseNotice reads and checks the payload of a notice; names are cut to their limit and a list longer than the limit is cut.
func ParseNotice(b []byte) (Notice, error) {
	var n Notice
	if len(b) > 4096 {
		return n, errors.New("notice is too long")
	}
	if err := json.Unmarshal(b, &n); err != nil {
		return n, err
	}
	if len(n.Operators) > MaxNoticeOps {
		n.Operators = n.Operators[:MaxNoticeOps]
	}
	for i := range n.Operators {
		if r := []rune(n.Operators[i].Name); len(r) > MaxNoticeName {
			n.Operators[i].Name = string(r[:MaxNoticeName])
		}
	}
	return n, nil
}

// End is the reason the helper stops.
type End struct {
	Reason string `json:"reason"`
	// Reconnect asks the browser to connect again: the helper ended because another way of reading the screen suits the
	// computer now (the desktop opened after the sign-in, the screen was locked, the person signed out).
	Reconnect bool `json:"reconnect,omitempty"`
}

// Waking tells the browser that the screen of the computer is off (it went dark by itself) and the helper is waking it:
// the browser shows a plain "connecting" stub until the picture comes. On=false says the screen is awake.
type Waking struct {
	On bool `json:"on"`
}

// Tile is a rectangle of the screen and its JPEG picture.
type Tile struct {
	X, Y, W, H int
	Data       []byte
}

// PackTiles is the payload of a TypeTiles frame: a 16-bit count, then per tile x, y, w, h (16 bits each), the length of
// the picture (32 bits) and the picture. The numbers are big endian.
func PackTiles(ts []Tile) []byte {
	size := 2
	for _, t := range ts {
		size += 12 + len(t.Data)
	}
	b := make([]byte, 2, size)
	binary.BigEndian.PutUint16(b, uint16(len(ts))) //nolint:gosec // a frame holds far fewer tiles than 65535
	for _, t := range ts {
		var h [12]byte
		binary.BigEndian.PutUint16(h[0:], uint16(t.X)) //nolint:gosec // the screen is below 65536 pixels
		binary.BigEndian.PutUint16(h[2:], uint16(t.Y)) //nolint:gosec // same
		binary.BigEndian.PutUint16(h[4:], uint16(t.W)) //nolint:gosec // same
		binary.BigEndian.PutUint16(h[6:], uint16(t.H)) //nolint:gosec // same
		binary.BigEndian.PutUint32(h[8:], uint32(len(t.Data)))
		b = append(b, h[:]...)
		b = append(b, t.Data...)
	}
	return b
}

// UnpackTiles is the reverse of PackTiles; the pictures are copied.
func UnpackTiles(b []byte) ([]Tile, error) {
	if len(b) < 2 {
		return nil, errors.New("assist: short tiles")
	}
	n := int(binary.BigEndian.Uint16(b))
	b = b[2:]
	out := make([]Tile, 0, n)
	for i := 0; i < n; i++ {
		if len(b) < 12 {
			return nil, fmt.Errorf("assist: tile %d is cut", i)
		}
		t := Tile{X: int(binary.BigEndian.Uint16(b[0:])), Y: int(binary.BigEndian.Uint16(b[2:])),
			W: int(binary.BigEndian.Uint16(b[4:])), H: int(binary.BigEndian.Uint16(b[6:]))}
		l := binary.BigEndian.Uint32(b[8:])
		b = b[12:]
		if uint64(l) > uint64(len(b)) {
			return nil, fmt.Errorf("assist: tile %d picture is cut", i)
		}
		t.Data = append([]byte(nil), b[:l]...)
		b = b[l:]
		out = append(out, t)
	}
	if len(b) != 0 {
		return nil, errors.New("assist: bytes after the last tile")
	}
	return out, nil
}

// videoHead is the length of the head of a TypeVideo payload: flags, width and height.
const videoHead = 5

// PackVideo is the payload of a TypeVideo frame: one byte of flags (bit 0: a key frame), the width and the height
// (16 bits each, big endian) and the VP9 frame.
func PackVideo(w, h int, key bool, data []byte) []byte {
	b := make([]byte, videoHead, videoHead+len(data))
	if key {
		b[0] = 1
	}
	binary.BigEndian.PutUint16(b[1:], uint16(w)) //nolint:gosec // the screen is below 65536 pixels
	binary.BigEndian.PutUint16(b[3:], uint16(h)) //nolint:gosec // same
	return append(b, data...)
}

// UnpackVideo is the reverse of PackVideo; data is a part of b.
func UnpackVideo(b []byte) (w, h int, key bool, data []byte, err error) {
	if len(b) <= videoHead {
		return 0, 0, false, nil, errors.New("assist: short video frame")
	}
	return int(binary.BigEndian.Uint16(b[1:])), int(binary.BigEndian.Uint16(b[3:])), b[0]&1 != 0, b[videoHead:], nil
}
