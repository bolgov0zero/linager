package tcpforward

import (
	"context"
	"io"
	"net"
	"strconv"
	"testing"
	"time"
)

type refused struct{}

func (refused) Error() string     { return "refused" }
func (refused) TunnelStatus() int { return 503 }

func echo(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() { defer func() { _ = c.Close() }(); _, _ = io.Copy(c, c) }()
		}
	}()
	return ln.Addr().String()
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(3 * time.Second); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal(what)
		}
	}
}

// The port carries the bytes both ways and counts them; a busy port is replaced by a free one; closing ends the connections.
func TestForward(t *testing.T) {
	to := echo(t)
	dial := func(ctx context.Context) (net.Conn, error) { return (&net.Dialer{}).DialContext(ctx, "tcp", to) }
	i, err := Start(0, dial)
	if err != nil {
		t.Fatal(err)
	}
	defer i.Close()
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(i.Port()))
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close() }()
	if _, err := c.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 4)
	if _, err := io.ReadFull(c, b); err != nil || string(b) != "ping" {
		t.Fatalf("%q %v", b, err)
	}
	eventually(t, "the counts", func() bool {
		s := i.Stats()
		return s.Sent == 4 && s.Received == 4 && s.Total == 1 && len(s.Conns) == 1 && s.Conns[0].Sent == 4
	})
	second, err := Start(i.Port(), dial)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if s := second.Stats(); s.Port == i.Port() || s.Wanted != i.Port() {
		t.Fatalf("a busy port is replaced by a free one: %+v", s)
	}
	i.Close()
	if _, err := c.Read(b); err == nil {
		t.Fatal("closing ends the connections")
	}
	if _, err := net.Dial("tcp", addr); err == nil {
		t.Fatal("nobody listens after closing")
	}
}

// A refusal of the server is told with its status, and a port with no connections closes by itself.
func TestRefusalAndIdle(t *testing.T) {
	i, err := start(0, func(context.Context) (net.Conn, error) { return nil, refused{} }, 300*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	defer i.Close()
	c, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(i.Port())))
	if err != nil {
		t.Fatal(err)
	}
	_, _ = c.Read(make([]byte, 1))
	_ = c.Close()
	if s := i.Stats(); s.Failure != "tunnel" || s.Status != 503 {
		t.Fatalf("%+v", s)
	}
	eventually(t, "idle", func() bool { return i.Stats().Closed == "idle" })
}
