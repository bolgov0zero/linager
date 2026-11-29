package agent

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/internal/protocol"
)

func hostPort(t *testing.T, addr string) (string, int) {
	t.Helper()
	h, p, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(p)
	return h, n
}

// The stream carries the bytes both ways to the address of the resource.
func TestProxyStreamCarriesBytes(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = c.Close() }()
		buf := make([]byte, 64)
		n, _ := c.Read(buf)
		_, _ = c.Write([]byte("echo:" + string(buf[:n])))
	}()
	host, port := hostPort(t, ln.Addr().String())
	raw, _ := json.Marshal(protocol.ProxyOpen{Host: host, Port: port})
	in := make(chan []byte, 4)
	out := make(chan []byte, 4)
	sio := &StreamIO{In: in, Out: func(b []byte) error { out <- b; return nil }}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- proxyStream(ctx, raw, sio) }()
	in <- []byte("hi")
	select {
	case b := <-out:
		if string(b) != "echo:hi" {
			t.Fatalf("got %q", b)
		}
	case <-ctx.Done():
		t.Fatal("no answer")
	}
	if err := <-done; err != nil {
		t.Fatalf("the resource closed the connection: %v", err)
	}
}

// With a list, an address that is not in it is refused before anything is dialled; without a list everything goes.
func TestProxyAllowList(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	host, port := hostPort(t, ln.Addr().String())
	sio := &StreamIO{In: make(chan []byte), Out: func([]byte) error { return nil }}
	raw, _ := json.Marshal(protocol.ProxyOpen{Host: host, Port: port, Allow: []string{"10.1.2.3:80", "192.168.0.0/16"}})
	if err := proxyStream(context.Background(), raw, sio); err == nil || err.Error() != protocol.ErrProxyDenied {
		t.Fatalf("an address outside the list must be refused: %v", err)
	}
	raw, _ = json.Marshal(protocol.ProxyOpen{Host: host, Port: port, Allow: []string{"127.0.0.0/8"}})
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	go func() { c, _ := ln.Accept(); _ = c.Close() }()
	if err := proxyStream(ctx, raw, sio); err != nil {
		t.Fatalf("an address of an allowed network: %v", err)
	}
}

func TestProxyCheck(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/moved":
			http.Redirect(w, r, "/elsewhere", http.StatusFound)
		case "/down":
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	defer ok.Close()
	run := func(path string, allow []string) (protocol.ProxyCheckResult, error) {
		raw, _ := json.Marshal(protocol.ProxyCheck{URL: ok.URL + path, Allow: allow})
		v, err := proxyCheck(context.Background(), raw, false)
		if err != nil {
			return protocol.ProxyCheckResult{}, err
		}
		return v.(protocol.ProxyCheckResult), nil
	}
	if r, err := run("/", nil); err != nil || r.Code != 200 {
		t.Fatalf("200: %+v %v", r, err)
	}
	if r, err := run("/moved", nil); err != nil || r.Code != 302 {
		t.Fatalf("a redirect is an answer: %+v %v", r, err)
	}
	if r, err := run("/down", nil); err != nil || r.Code != 503 || !strings.Contains(r.Status, "Service Unavailable") {
		t.Fatalf("503: %+v %v", r, err)
	}
	if _, err := run("/", []string{"10.9.9.9"}); err == nil || err.Error() != protocol.ErrProxyDenied {
		t.Fatalf("denied: %v", err)
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := ln.Addr().String()
	_ = ln.Close()
	raw, _ := json.Marshal(protocol.ProxyCheck{URL: "http://" + addr + "/"})
	if _, err := proxyCheck(context.Background(), raw, false); err == nil || err.Error() != "connection refused" {
		t.Fatalf("nothing listens: %v", err)
	}
}

// The words of Windows (Winsock) for the same things are told in the same few words as those of Linux.
func TestShortNetErrorUnderstandsWindows(t *testing.T) {
	for in, want := range map[string]string{
		"dial tcp 10.0.0.5:80: connectex: No connection could be made because the target machine actively refused it.": "connection refused",
		"dial tcp 10.0.0.5:80: connectex: A socket operation was attempted to an unreachable host.":                    "no route to host",
		"dial tcp 10.0.0.5:80: connectex: A socket operation was attempted to an unreachable network.":                 "network is unreachable",
		"read tcp 1.1.1.1:2->10.0.0.5:80: wsarecv: An existing connection was forcibly closed by the remote host.":     "connection reset",
		"dial tcp: lookup nope.example: no such host":                                                                  "no such host",
		"dial tcp 10.0.0.5:80: connection refused":                                                                     "connection refused",
		"something else": "unreachable",
	} {
		if got := shortNetError(errors.New(in)); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// The certificate of an https address is read by the check and judged by the mode of the resource: "pin" lets in only the accepted
// fingerprint, "verify" refuses a self-signed one, "off" and no mode let in any, and the answer says what certificate was shown.
func TestProxyCheckJudgesTheCertificate(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv.Close()
	pin := protocol.CertPin(srv.Certificate().Raw)
	run := func(mode, p string) (protocol.ProxyCheckResult, error) {
		raw, _ := json.Marshal(protocol.ProxyCheck{URL: srv.URL + "/", TLSMode: mode, TLSPin: p})
		v, err := proxyCheck(context.Background(), raw, false)
		if err != nil {
			return protocol.ProxyCheckResult{}, err
		}
		return v.(protocol.ProxyCheckResult), nil
	}
	for _, mode := range []string{"", protocol.TLSOff} {
		r, err := run(mode, "")
		if err != nil || r.Code != 200 || r.Cert == nil || r.Cert.Pin != pin || r.Cert.Valid {
			t.Fatalf("mode %q reads the certificate and lets it in (a self-signed one is not valid): %+v %v", mode, r, err)
		}
	}
	if r, err := run(protocol.TLSPin, pin); err != nil || r.Code != 200 {
		t.Fatalf("the accepted certificate: %+v %v", r, err)
	}
	if _, err := run(protocol.TLSPin, "SHA256:"+strings.Repeat("A", 43)); err == nil || err.Error() != protocol.ErrCertChanged {
		t.Fatalf("another certificate: %v", err)
	}
	if _, err := run(protocol.TLSPin, ""); err == nil || err.Error() != protocol.ErrCertChanged {
		t.Fatalf("a pinned resource with no fingerprint accepts nothing: %v", err)
	}
	if _, err := run(protocol.TLSVerify, ""); err == nil || err.Error() != protocol.ErrCertUntrusted {
		t.Fatalf("a self-signed certificate under verify: %v", err)
	}
}
