// Package remote is the connection of the application to a Linager server: the TLS connection pinned to the
// fingerprint of the server certificate, the session cookie kept on this side (the web view never sees it) and the
// proxy the web view talks to.
package remote

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Fingerprint is "SHA256:<base64>" of the DER bytes of a certificate, the same form the server and the installer show.
func Fingerprint(der []byte) string {
	h := sha256.Sum256(der)
	return "SHA256:" + strings.TrimRight(base64.StdEncoding.EncodeToString(h[:]), "=")
}

// ErrPin means the server presented another certificate than the one that was pinned.
var ErrPin = errors.New("the server certificate does not match the pinned fingerprint")

// Probe connects to host:port and returns the fingerprint of the certificate the server presents. Nothing is sent
// over the connection: this is the "trust on first use" step the person confirms by comparing the fingerprint with
// the one the server shows (installer, Settings, Connection).
func Probe(ctx context.Context, addr string) (string, error) {
	d := tls.Dialer{NetDialer: &net.Dialer{Timeout: 8 * time.Second}, Config: &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true}} //nolint:gosec // only reads the certificate, the person confirms it
	c, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return "", err
	}
	defer func() { _ = c.Close() }()
	cs := c.(*tls.Conn).ConnectionState()
	if len(cs.PeerCertificates) == 0 {
		return "", errors.New("the server presented no certificate")
	}
	return Fingerprint(identityOf(cs.PeerCertificates[0].Raw)), nil
}

// PinnedTLS is a TLS client configuration that accepts one certificate only, the one with this fingerprint, or the one
// the server replaced it with (signed by it). There is no chain to verify: the pin is the trust. The check runs on every
// connection, resumed ones included.
func PinnedTLS(fp string) *tls.Config {
	return pinnedTLS(&pin{fp: fp})
}

// pin is the fingerprint a session trusts; it moves when the server replaces its certificate.
type pin struct {
	mu    sync.Mutex
	fp    string
	moved func(fp string)
}

func pinnedTLS(p *pin) *tls.Config {
	return &tls.Config{
		MinVersion:         tls.VersionTLS13,
		InsecureSkipVerify: true, //nolint:gosec // replaced by the pin in VerifyConnection
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return ErrPin
			}
			p.mu.Lock()
			now, ok := acceptServer(cs.PeerCertificates[0].Raw, p.fp)
			changed := ok && now != p.fp
			if changed {
				p.fp = now
			}
			moved := p.moved
			p.mu.Unlock()
			if !ok {
				return ErrPin
			}
			if changed && moved != nil {
				moved(now)
			}
			return nil
		},
	}
}

// OnPin sets what is called with the new fingerprint when the server replaced its certificate, so that the application
// keeps it.
func (s *Session) OnPin(f func(fp string)) {
	s.pin.mu.Lock()
	defer s.pin.mu.Unlock()
	s.pin.moved = f
}

// SessionCookie is the name of the cookie of the panel session.
const SessionCookie = "linager_session"

// Target is a server the application is connected to.
type Target struct {
	Addr        string // host:port of the application port
	Fingerprint string // pinned certificate
}

// Session is one connection to a server. It keeps the cookies of the panel, so the sign-in lives here and never
// reaches the web view.
type Session struct {
	T Target
	// OnSession is called when the server sets (value != "") or clears (value == "") the session cookie, so the
	// application can keep it for the next start.
	OnSession func(value string)
	pin       *pin
	jar       *cookiejar.Jar
	tr        *http.Transport
	rt        http.RoundTripper // tr with the headers of the device
	dev       deviceHeaders
	proxy     *httputil.ReverseProxy
	mu        sync.Mutex
	closed    bool
}

// NewSession builds a session for a target.
func NewSession(t Target) (*Session, error) {
	if _, _, err := net.SplitHostPort(t.Addr); err != nil {
		return nil, fmt.Errorf("address must be host:port: %w", err)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	s := &Session{T: t, jar: jar, pin: &pin{fp: t.Fingerprint}}
	s.tr = &http.Transport{
		TLSClientConfig:       pinnedTLS(s.pin),
		DialContext:           (&net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 0, // streams (SSE, terminals) have no header deadline
		IdleConnTimeout:       90 * time.Second,
		ForceAttemptHTTP2:     false, // WebSocket upgrades need HTTP/1.1
	}
	s.rt = &deviceTransport{base: s.tr, s: s}
	s.proxy = &httputil.ReverseProxy{
		Rewrite:        s.rewrite,
		ModifyResponse: s.modify,
		Transport:      s.rt,
		FlushInterval:  -1, // the live stream and the terminals must not wait for a full buffer
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			code, msg := http.StatusBadGateway, "unreachable"
			if errors.Is(err, ErrPin) {
				code, msg = http.StatusForbidden, "pin_mismatch"
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_, _ = fmt.Fprintf(w, `{"error":%q}`, msg)
		},
	}
	return s, nil
}

func (s *Session) upstream(path string) *url.URL {
	return &url.URL{Scheme: "https", Host: s.T.Addr, Path: path}
}

// rewrite points the request at the server. The cookies come from the jar, never from the web view, and nothing that
// would name the local origin goes upstream (the WebSocket origin check of the server compares Origin with Host).
func (s *Session) rewrite(pr *httputil.ProxyRequest) {
	pr.Out.URL.Scheme = "https"
	pr.Out.URL.Host = s.T.Addr
	pr.Out.URL.Path = pr.In.URL.Path
	if pr.In.URL.RawPath != "" {
		pr.Out.URL.RawPath = pr.In.URL.RawPath
	}
	pr.Out.Host = s.T.Addr
	pr.Out.Header.Del("Cookie")
	for _, c := range s.jar.Cookies(pr.Out.URL) {
		pr.Out.AddCookie(c)
	}
	if pr.Out.Header.Get("Origin") != "" {
		pr.Out.Header.Set("Origin", "https://"+s.T.Addr)
	}
	pr.Out.Header.Del("Referer")
	pr.Out.Header["X-Forwarded-For"] = nil // the proxy does not add the loopback address
}

// modify keeps the cookies the server sets and hides them from the web view.
func (s *Session) modify(resp *http.Response) error {
	if cs := resp.Cookies(); len(cs) > 0 {
		s.jar.SetCookies(resp.Request.URL, cs)
		resp.Header.Del("Set-Cookie")
		if s.OnSession != nil {
			for _, c := range cs {
				if c.Name == SessionCookie {
					if c.MaxAge < 0 || c.Value == "" {
						s.OnSession("")
					} else {
						s.OnSession(c.Value)
					}
				}
			}
		}
	}
	return nil
}

// Handler is the reverse proxy; the path of a request is the path on the server.
func (s *Session) Handler() http.Handler { return s.proxy }

// Client is an HTTP client with the pin and the cookies of this session, for calls the application itself makes.
func (s *Session) Client() *http.Client {
	return &http.Client{Transport: s.rt, Jar: s.jar, Timeout: 20 * time.Second}
}

// Fetch makes a GET of a path with its query on the server, with the pin and the cookies of this session and without a
// time limit (a download may be long); the caller closes the body.
func (s *Session) Fetch(ctx context.Context, pathQuery string) (*http.Response, error) {
	u, err := url.Parse(pathQuery)
	if err != nil {
		return nil, err
	}
	target := s.upstream(u.Path)
	target.RawQuery = u.RawQuery
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, err
	}
	return (&http.Client{Transport: s.rt, Jar: s.jar}).Do(req)
}

// Do makes a request to the server with the pin and the cookies of this session and without a time limit (a transfer may be
// long); body may be nil, size is its length (-1: not known) and the caller closes the body of the answer.
func (s *Session) Do(ctx context.Context, method, pathQuery string, body io.Reader, size int64, header http.Header) (*http.Response, error) {
	u, err := url.Parse(pathQuery)
	if err != nil {
		return nil, err
	}
	target := s.upstream(u.Path)
	target.RawQuery = u.RawQuery
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		return nil, err
	}
	for k, v := range header {
		req.Header[k] = v
	}
	if body != nil && size >= 0 {
		req.ContentLength = size
	}
	return (&http.Client{Transport: s.rt, Jar: s.jar}).Do(req)
}

// URL is the address of a path on the server.
func (s *Session) URL(path string) string { return s.upstream(path).String() }

// Close drops idle connections.
func (s *Session) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		s.tr.CloseIdleConnections()
	}
}

// RestoreSession puts a session cookie kept from an earlier run into the jar.
func (s *Session) RestoreSession(value string) {
	if value == "" {
		return
	}
	u := s.upstream("/")
	s.jar.SetCookies(u, []*http.Cookie{{Name: SessionCookie, Value: value, Path: "/", Secure: true, HttpOnly: true}})
}

// deviceHeaders are what tells the server which installation this is (see server/devices.go).
type deviceHeaders struct {
	mu     sync.Mutex
	token  string // X-Linager-Device
	client string // X-Linager-Client: platform, version of the application and of the OS, model
}

// DeviceHeader and ClientHeader are the names of the headers of the device.
const (
	DeviceHeader = "X-Linager-Device"
	ClientHeader = "X-Linager-Client"
)

// SetDevice sets the token of the device and what the application says about itself; every request of the session carries them.
func (s *Session) SetDevice(token, client string) {
	s.dev.mu.Lock()
	s.dev.token, s.dev.client = token, client
	s.dev.mu.Unlock()
}

// deviceTransport puts the headers of the device on every request, whatever the web view sent: the web view never sees the token.
type deviceTransport struct {
	base http.RoundTripper
	s    *Session
}

func (d *deviceTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	d.s.dev.mu.Lock()
	tok, client := d.s.dev.token, d.s.dev.client
	d.s.dev.mu.Unlock()
	r2 := r.Clone(r.Context())
	r2.Header.Del(DeviceHeader)
	r2.Header.Del(ClientHeader)
	if tok != "" {
		r2.Header.Set(DeviceHeader, tok)
	}
	if client != "" {
		r2.Header.Set(ClientHeader, client)
	}
	return d.base.RoundTrip(r2)
}

// TunnelError is a refusal of the server to open a tunnel to a resource (the status of the answer): 409 the intermediary of the
// server is off, 503 the agent is offline, 404 the resource does not exist for this user, 429 too many connections.
type TunnelError struct{ Status int }

func (e *TunnelError) Error() string { return fmt.Sprintf("tunnel refused: %d", e.Status) }

// TunnelStatus is the status of the refusal (tcpforward asks for it).
func (e *TunnelError) TunnelStatus() int { return e.Status }

// Tunnel opens one connection to the address of a web resource through the server and its agent: a WebSocket of binary messages
// that reads and writes like a connection. The address is the one of the record of the resource, the server decides it.
func (s *Session) Tunnel(ctx context.Context, id int64) (net.Conn, error) {
	u := "wss://" + s.T.Addr + "/api/web/resources/" + strconv.FormatInt(id, 10) + "/tunnel"
	hc := &http.Client{Transport: s.rt, Jar: s.jar}
	c, resp, err := websocket.Dial(ctx, u, &websocket.DialOptions{HTTPClient: hc})
	if err != nil {
		if resp != nil && resp.StatusCode != http.StatusSwitchingProtocols {
			return nil, &TunnelError{Status: resp.StatusCode}
		}
		return nil, err
	}
	c.SetReadLimit(1 << 20)
	return websocket.NetConn(context.Background(), c, websocket.MessageBinary), nil
}
