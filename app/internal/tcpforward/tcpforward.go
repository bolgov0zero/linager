// Package tcpforward opens a TCP resource: a port of this computer (loopback only) whose every connection goes through a tunnel to the
// address of the resource (the Linager server and the agent of a device carry it). It counts what goes through, for the tab of the resource.
package tcpforward

import (
	"context"
	"errors"
	"io"
	"net"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

// Dial opens one tunnel to the resource.
type Dial func(ctx context.Context) (net.Conn, error)

// IdleAfter is how long a port stays open with no connection at all.
const IdleAfter = time.Hour

// maxConns is the limit of the server for one resource; a connection over it is refused here at once.
const maxConns = 40

// Conn is one connection of a program of this computer.
type Conn struct {
	From     string `json:"from"`
	Since    int64  `json:"since"` // unix seconds
	Sent     int64  `json:"sent"`
	Received int64  `json:"received"`
}

// Stats is what the tab of the resource shows.
type Stats struct {
	Port     int    `json:"port"`
	Wanted   int    `json:"wanted"` // the port that was asked for (0: any)
	Opened   int64  `json:"opened"` // unix seconds
	Total    int    `json:"total"`  // connections since the port was opened
	Sent     int64  `json:"sent"`
	Received int64  `json:"received"`
	Conns    []Conn `json:"conns"`
	// Failure is why the last connection did not reach the target: "tunnel" with Status (the refusal of the server) or "target" with
	// Reason (what the agent said). It is cleared by a connection that gets an answer.
	Failure string `json:"failure"`
	Status  int    `json:"status"`
	Reason  string `json:"reason"`
	Closed  string `json:"closed"` // "idle": the port was closed after an hour without connections
}

// StatusError is a refusal of the server that carries its HTTP status.
type StatusError interface{ TunnelStatus() int }

type live struct {
	from           string
	since          time.Time
	sent, received atomic.Int64
	close          func()
}

// Instance is one open port.
type Instance struct {
	dial   Dial
	ln     net.Listener
	port   int
	wanted int
	opened time.Time
	ctx    context.Context
	cancel context.CancelFunc

	sent, received atomic.Int64

	mu      sync.Mutex
	conns   map[*live]bool
	total   int
	idle    *time.Timer
	idleFor time.Duration
	failure string
	status  int
	reason  string
	closed  string
}

// Start listens on 127.0.0.1: on the wanted port when it can be had, else on a free one.
func Start(wanted int, dial Dial) (*Instance, error) { return start(wanted, dial, IdleAfter) }

func start(wanted int, dial Dial, idleFor time.Duration) (*Instance, error) {
	var ln net.Listener
	var err error
	if wanted > 0 {
		ln, err = net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(wanted)))
	}
	if ln == nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		return nil, err
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		_ = ln.Close()
		return nil, errors.New("not a TCP listener")
	}
	i := &Instance{dial: dial, ln: ln, port: addr.Port, wanted: wanted, opened: time.Now(), conns: map[*live]bool{}, idleFor: idleFor}
	i.ctx, i.cancel = context.WithCancel(context.Background())
	i.idle = time.AfterFunc(idleFor, i.expire)
	go i.accept()
	return i, nil
}

// Port is the port that is listened on.
func (i *Instance) Port() int { return i.port }

func (i *Instance) accept() {
	for {
		c, err := i.ln.Accept()
		if err != nil {
			return
		}
		go i.serve(c)
	}
}

func (i *Instance) serve(c net.Conn) {
	defer func() { _ = c.Close() }()
	ctx, cancel := context.WithCancel(i.ctx)
	defer cancel()
	l := &live{from: c.RemoteAddr().String(), since: time.Now(), close: func() { cancel(); _ = c.Close() }}
	i.mu.Lock()
	if i.closed != "" || len(i.conns) >= maxConns {
		i.mu.Unlock()
		return
	}
	i.conns[l] = true
	i.total++
	i.idle.Stop()
	i.mu.Unlock()
	defer func() {
		i.mu.Lock()
		delete(i.conns, l)
		if len(i.conns) == 0 && i.closed == "" && i.ctx.Err() == nil {
			i.idle.Reset(i.idleFor)
		}
		i.mu.Unlock()
	}()

	dctx, dcancel := context.WithTimeout(ctx, 20*time.Second)
	up, err := i.dial(dctx)
	dcancel()
	if err != nil {
		status := 0
		var se StatusError
		if errors.As(err, &se) {
			status = se.TunnelStatus()
		}
		i.fail("tunnel", status, "")
		return
	}
	defer func() { _ = up.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = c.Close(); _ = up.Close() })
	defer stop()

	done := make(chan struct{}, 2)
	go func() { // this computer -> the resource
		_, _ = io.Copy(counter{up, &l.sent, &i.sent, nil}, c)
		done <- struct{}{}
	}()
	go func() { // the resource -> this computer
		_, err := io.Copy(counter{c, &l.received, &i.received, func() { i.fail("", 0, "") }}, up)
		var ce websocket.CloseError
		if errors.As(err, &ce) && ce.Code == websocket.StatusInternalError {
			i.fail("target", 0, ce.Reason)
		}
		done <- struct{}{}
	}()
	<-done // either side ended: the connection is over
}

// counter writes to w and adds what was written to the counts of the connection and of the port.
type counter struct {
	w     io.Writer
	conn  *atomic.Int64
	all   *atomic.Int64
	first func() // called when data arrives (nil: nothing)
}

func (c counter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	if n > 0 {
		if c.first != nil && c.conn.Load() == 0 {
			c.first()
		}
		c.conn.Add(int64(n))
		c.all.Add(int64(n))
	}
	return n, err
}

func (i *Instance) fail(kind string, status int, reason string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.failure, i.status, i.reason = kind, status, reason
}

func (i *Instance) expire() {
	i.mu.Lock()
	if len(i.conns) > 0 {
		i.mu.Unlock()
		return
	}
	i.closed = "idle"
	i.mu.Unlock()
	i.Close()
}

// Stats returns the figures of now, the oldest connection first.
func (i *Instance) Stats() Stats {
	i.mu.Lock()
	defer i.mu.Unlock()
	s := Stats{Port: i.port, Wanted: i.wanted, Opened: i.opened.Unix(), Total: i.total, Sent: i.sent.Load(), Received: i.received.Load(), Conns: []Conn{},
		Failure: i.failure, Status: i.status, Reason: i.reason, Closed: i.closed}
	for l := range i.conns {
		s.Conns = append(s.Conns, Conn{From: l.from, Since: l.since.Unix(), Sent: l.sent.Load(), Received: l.received.Load()})
	}
	sort.Slice(s.Conns, func(a, b int) bool {
		if s.Conns[a].Since != s.Conns[b].Since {
			return s.Conns[a].Since < s.Conns[b].Since
		}
		return s.Conns[a].From < s.Conns[b].From
	})
	return s
}

// Close stops listening and ends every connection.
func (i *Instance) Close() {
	i.cancel()
	_ = i.ln.Close()
	i.mu.Lock()
	defer i.mu.Unlock()
	i.idle.Stop()
	for l := range i.conns {
		l.close()
	}
}
