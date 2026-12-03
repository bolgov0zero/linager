package agent

import (
	"bufio"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"sync"
)

// With the rights of an administrator the program is two processes: the window of the person, and a service (SYSTEM) that holds
// the connection, because only a service can show the lock screen and the questions of UAC to an operator. They talk over a
// connection of the loopback that the service opens to the window and proves with a token from a file only administrators read.
// The lines are JSON messages; this file is that talk, the same on every system so that it can be tested anywhere.

type qsMsg struct {
	T     string      `json:"t"` // hello, status, ask, askdone, session, revoked, answer, disconnect, quit
	Token string      `json:"token,omitempty"`
	ID    int         `json:"id,omitempty"`
	State string      `json:"state,omitempty"`
	Op    *QSOperator `json:"op,omitempty"`
	OK    bool        `json:"ok,omitempty"`
}

type qsWire struct {
	mu sync.Mutex
	w  io.Writer
}

func (q *qsWire) send(m qsMsg) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	_, err = q.w.Write(append(b, '\n'))
	return err
}

func qsLines(r io.Reader) *bufio.Scanner {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 4096), 64<<10)
	return s
}

// qsRemoteUI is the window as the service sees it.
type qsRemoteUI struct {
	wire qsWire

	mu    sync.Mutex
	next  int
	asked map[int]chan bool
}

func (u *qsRemoteUI) Status(state string) { _ = u.wire.send(qsMsg{T: "status", State: state}) }

func (u *qsRemoteUI) Session(op *QSOperator) { _ = u.wire.send(qsMsg{T: "session", Op: op}) }

func (u *qsRemoteUI) Ask(ctx context.Context, op QSOperator) bool {
	ch := make(chan bool, 1)
	u.mu.Lock()
	u.next++
	id := u.next
	u.asked[id] = ch
	u.mu.Unlock()
	defer func() {
		u.mu.Lock()
		delete(u.asked, id)
		u.mu.Unlock()
		_ = u.wire.send(qsMsg{T: "askdone", ID: id})
	}()
	if u.wire.send(qsMsg{T: "ask", ID: id, Op: &op}) != nil {
		return false
	}
	select {
	case ok := <-ch:
		return ok
	case <-ctx.Done():
		return false
	}
}

// ServeQSOverPipe runs the connection of Quick Support for a window at the other end of rw (the service side). o.UI and
// o.Disconnect are set here. It returns when the window asks to quit or goes away, or the file is revoked.
func ServeQSOverPipe(ctx context.Context, rw io.ReadWriter, token string, o QSOptions) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ui := &qsRemoteUI{wire: qsWire{w: rw}, asked: map[int]chan bool{}}
	if err := ui.wire.send(qsMsg{T: "hello", Token: token}); err != nil {
		return err
	}
	disconnect := make(chan struct{}, 1)
	o.UI, o.Disconnect = ui, disconnect
	go func() {
		defer cancel() // a window that is gone takes the connection with it
		s := qsLines(rw)
		for s.Scan() {
			var m qsMsg
			if json.Unmarshal(s.Bytes(), &m) != nil {
				continue
			}
			switch m.T {
			case "answer":
				ui.mu.Lock()
				ch := ui.asked[m.ID]
				ui.mu.Unlock()
				if ch != nil {
					select {
					case ch <- m.OK:
					default:
					}
				}
			case "disconnect":
				select {
				case disconnect <- struct{}{}:
				default:
				}
			case "quit":
				return
			}
		}
	}()
	err := RunQS(ctx, o)
	if errors.Is(err, ErrRevoked) {
		_ = ui.wire.send(qsMsg{T: "revoked"})
	}
	return err
}

// ErrQSToken is a caller of the window that does not know the token.
var ErrQSToken = errors.New("wrong token")

// RelayQSWindow is the window side: it checks the token of the service at the other end of rw and drives ui with what it says.
// disconnect carries the wish of the person to end the connection. It returns when the service goes away, ctx ends or the file
// is revoked (ErrRevoked); on the end of ctx it first asks the service to quit.
func RelayQSWindow(ctx context.Context, rw io.ReadWriteCloser, token string, ui QSUI, disconnect <-chan struct{}) error {
	s := qsLines(rw)
	if !s.Scan() {
		return io.ErrUnexpectedEOF
	}
	var hello qsMsg
	if json.Unmarshal(s.Bytes(), &hello) != nil || hello.T != "hello" || subtle.ConstantTimeCompare([]byte(hello.Token), []byte(token)) != 1 {
		return ErrQSToken
	}
	wire := &qsWire{w: rw}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case <-disconnect:
				_ = wire.send(qsMsg{T: "disconnect"})
			case <-ctx.Done():
				select {
				case <-done: // the service is gone already
				default:
					_ = wire.send(qsMsg{T: "quit"})
					_ = rw.Close()
				}
				return
			case <-done:
				return
			}
		}
	}()
	var mu sync.Mutex
	asks := map[int]context.CancelFunc{}
	for s.Scan() {
		var m qsMsg
		if json.Unmarshal(s.Bytes(), &m) != nil {
			continue
		}
		switch m.T {
		case "status":
			ui.Status(m.State)
		case "session":
			ui.Session(m.Op)
		case "revoked":
			return ErrRevoked
		case "ask":
			if m.Op == nil {
				continue
			}
			actx, acancel := context.WithCancel(ctx)
			mu.Lock()
			asks[m.ID] = acancel
			mu.Unlock()
			go func(id int, op QSOperator) {
				ok := ui.Ask(actx, op)
				_ = wire.send(qsMsg{T: "answer", ID: id, OK: ok})
			}(m.ID, *m.Op)
		case "askdone":
			mu.Lock()
			if c := asks[m.ID]; c != nil {
				c()
				delete(asks, m.ID)
			}
			mu.Unlock()
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return io.ErrUnexpectedEOF
}
