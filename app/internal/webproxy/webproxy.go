// Package webproxy shows a web resource that only a server can reach. Every resource opened gets a loopback address of its own
// with a small reverse proxy behind it: the bytes of every connection go through a tunnel to the resource (the Linager server and
// the agent of the server carry them), and the proxy only mends what a page cannot do from another address: it puts the Host of
// the resource on the request, turns its redirects back to the loopback address, keeps its cookies (the page never sees them,
// like the cookies of the panel) and takes off the headers that forbid a page to be shown in a frame. The bodies are not touched.
package webproxy

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	_ "embed"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bolgov0zero/linager/app/internal/remote"
)

// Dial opens one tunnel to the resource.
type Dial func(ctx context.Context) (net.Conn, error)

// loginScript is put into the pages: it finds the form of a login and fills it when the application asks (loginform.js).
//
//go:embed loginform.js
var loginScript []byte

// scriptPath is where the proxy serves loginScript: on the address of the resource itself, so the policy of the page ('self') lets it run.
const scriptPath = "/__lgr/login.js"

// maxInject is the biggest page the script is put into; a bigger one goes as it is.
const maxInject = 4 << 20

// gateParam is the query parameter of the first request: it carries the secret of the address and is taken off at once.
const gateParam = "__lgr"

// Instance is the proxy of one resource.
type Instance struct {
	target *url.URL // the address of the resource as it was saved
	dial   Dial
	ln     net.Listener
	srv    *http.Server
	secret string
	cookie string
	jar    *cookiejar.Jar
	tr     *http.Transport

	mu      sync.Mutex
	last    string // the last page (path and query) that was loaded in a frame, for the button "Refresh"
	hasAuth bool   // the name and the password typed into the form of Basic authentication (kept here only, never written)
	user    string
	dg      *digest // the Digest challenge of the resource (nil: Basic)
	pass    string
}

// Start listens on a free loopback port and serves the resource at address through dial.
func Start(address string, dial Dial) (*Instance, error) {
	t, err := url.Parse(address)
	if err != nil || (t.Scheme != "http" && t.Scheme != "https") || t.Host == "" {
		return nil, errors.New("bad address")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		_ = ln.Close()
		return nil, err
	}
	jar, _ := cookiejar.New(nil)
	i := &Instance{target: t, dial: dial, ln: ln, secret: hex.EncodeToString(b), jar: jar}
	i.cookie = "lgr_" + portOf(ln.Addr())
	i.tr = &http.Transport{
		DialContext:         func(ctx context.Context, _, _ string) (net.Conn, error) { return dial(ctx) },
		DialTLSContext:      i.dialTLS,
		MaxConnsPerHost:     6, // as a browser: a small web server of a device does not take more
		IdleConnTimeout:     30 * time.Second,
		DisableCompression:  true, // the page asks for what it understands, and gets it as it is
		ForceAttemptHTTP2:   false,
		TLSHandshakeTimeout: 15 * time.Second,
	}
	rp := &httputil.ReverseProxy{Rewrite: i.rewrite, ModifyResponse: i.modify, Transport: i.tr, FlushInterval: -1, ErrorHandler: i.fail}
	i.srv = &http.Server{Handler: i.gate(rp), ReadHeaderTimeout: 15 * time.Second}
	go func() { _ = i.srv.Serve(ln) }()
	return i, nil
}

func portOf(a net.Addr) string {
	_, p, _ := net.SplitHostPort(a.String())
	return p
}

// dialTLS runs TLS over a tunnel. A resource is an internal interface (a router, Grafana) that mostly has a certificate of its own,
// so the certificate is not verified: the tunnel is what carries the trust.
func (i *Instance) dialTLS(ctx context.Context, _, _ string) (net.Conn, error) {
	c, err := i.dial(ctx)
	if err != nil {
		return nil, err
	}
	tc := tls.Client(c, &tls.Config{ServerName: i.target.Hostname(), InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}) //nolint:gosec // see above
	if err := tc.HandshakeContext(ctx); err != nil {
		_ = c.Close()
		return nil, err
	}
	return tc, nil
}

// Addr is the loopback address (host:port).
func (i *Instance) Addr() string { return i.ln.Addr().String() }

// URL is what a frame opens: the page of the resource, or with reload the page that was loaded last. The address carries the
// secret, which the first request turns into a cookie.
func (i *Instance) URL(reload bool) string {
	p := i.target.RequestURI()
	if reload {
		i.mu.Lock()
		if i.last != "" {
			p = i.last
		}
		i.mu.Unlock()
	}
	return i.withSecret(p)
}

func (i *Instance) withSecret(p string) string {
	sep := "?"
	if strings.Contains(p, "?") {
		sep = "&"
	}
	return "http://" + i.Addr() + p + sep + gateParam + "=" + i.secret
}

// maxPath is the longest path of a page (the server keeps addresses no longer than 2048 bytes).
const maxPath = 2048

// ValidPath tells a path and a query of a page of the resource ("/a/b?c=d") from anything else: it starts with one slash, has no
// control characters or backslashes (which a browser reads as slashes) and is not longer than an address may be.
func ValidPath(p string) bool {
	if p == "" || len(p) > maxPath || p[0] != '/' || strings.HasPrefix(p, "//") || strings.Contains(p, "\\") {
		return false
	}
	for _, r := range p {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

// URLAt is what a frame opens for a page of the resource at path (a link that wanted a new tab); false when the path is not valid.
func (i *Instance) URLAt(path string) (string, bool) {
	if !ValidPath(path) {
		return "", false
	}
	return i.withSecret(path), true
}

// Close stops the proxy and the connections.
func (i *Instance) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = i.srv.Shutdown(ctx)
	_ = i.srv.Close()
	i.tr.CloseIdleConnections()
}

// gate lets in only a request to the loopback address itself (a name that points here, as in a DNS rebinding, is refused) that
// carries the secret: the first one in the address, the next ones in the cookie.
func (i *Instance) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != i.Addr() {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if s := r.URL.Query().Get(gateParam); s != "" {
			if subtle.ConstantTimeCompare([]byte(s), []byte(i.secret)) != 1 {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			http.SetCookie(w, &http.Cookie{Name: i.cookie, Value: i.secret, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode}) //nolint:gosec // a loopback address over plain http: the cookie cannot be Secure
			q := r.URL.Query()
			q.Del(gateParam)
			u := *r.URL
			u.RawQuery = q.Encode()
			// one slash at the start: a path like //host would be a redirect to another site
			http.Redirect(w, r, "/"+strings.TrimLeft(u.RequestURI(), "/"), http.StatusFound) //nolint:gosec // a relative address on this very listener
			return
		}
		c, err := r.Cookie(i.cookie)
		if err != nil || subtle.ConstantTimeCompare([]byte(c.Value), []byte(i.secret)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Path == authPath {
			i.takeAuth(w, r)
			return
		}
		if r.URL.Path == scriptPath {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(loginScript)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isDocument tells a request of a page (a document or a frame) from the requests a page makes. A web view that sends no Sec-Fetch
// headers is told by what the request asks for: a page asks for HTML and navigates.
func isDocument(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Dest") {
	case "document", "iframe", "frame":
		return true
	case "":
		return r.Header.Get("Sec-Fetch-Mode") != "cors" && strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Header.Get("Accept"))), "text/html")
	}
	return false
}

var (
	headTag  = regexp.MustCompile(`(?i)<head(\s[^>]*)?>`)
	scriptEl = []byte(`<script src="` + scriptPath + `"></script>`)
)

// inject puts the script into a page: after the tag <head>, or at the very start when there is none.
func inject(page []byte) []byte {
	at := 0
	if m := headTag.FindIndex(page); m != nil {
		at = m[1]
	}
	out := make([]byte, 0, len(page)+len(scriptEl))
	out = append(out, page[:at]...)
	out = append(out, scriptEl...)
	return append(out, page[at:]...)
}

func (i *Instance) local() string { return "http://" + i.Addr() }

// rewrite points the request at the resource: its Host, its cookies, its origin. What names the loopback address does not go on.
func (i *Instance) rewrite(pr *httputil.ProxyRequest) {
	pr.Out.URL.Scheme = i.target.Scheme
	pr.Out.URL.Host = i.target.Host
	pr.Out.Host = i.target.Host
	origin := i.target.Scheme + "://" + i.target.Host
	// the cookies of the resource: the ones its pages set themselves (a script of an old device does) and the ones it set in its answers,
	// which stay here; the secret of this address is not passed on
	seen := map[string]*http.Cookie{}
	var names []string
	for _, c := range append(pr.In.Cookies(), i.jar.Cookies(pr.Out.URL)...) {
		if strings.HasPrefix(c.Name, "lgr_") {
			continue
		}
		if seen[c.Name] == nil {
			names = append(names, c.Name)
		}
		seen[c.Name] = c
	}
	pr.Out.Header.Del("Cookie")
	for _, n := range names {
		pr.Out.AddCookie(seen[n])
	}
	if o := pr.Out.Header.Get("Origin"); o != "" {
		pr.Out.Header.Set("Origin", origin)
	}
	if ref := pr.Out.Header.Get("Referer"); ref != "" {
		pr.Out.Header.Set("Referer", origin+strings.TrimPrefix(ref, i.local()))
	}
	pr.Out.Header.Del("X-Forwarded-For")
	i.authorize(pr.Out)
	if isDocument(pr.In) { // a page that will get the script must come unpacked
		pr.Out.Header.Del("Accept-Encoding")
	}
}

var (
	frameAncestors = regexp.MustCompile(`(?i)(^|;)\s*(frame-ancestors|upgrade-insecure-requests|block-all-mixed-content)\b[^;]*`)
	headCSP        = []string{"Content-Security-Policy", "Content-Security-Policy-Report-Only"}
)

// modify turns the answer back to the loopback address: cookies stay here, a page may be shown in a frame, a redirect to the
// resource comes back to this address.
func (i *Instance) modify(resp *http.Response) error {
	cs := resp.Cookies()
	if len(cs) > 0 {
		i.jar.SetCookies(resp.Request.URL, cs)
	}
	resp.Header.Del("Set-Cookie")
	// a cookie that scripts may read (not HttpOnly) is also given to the page: the pages of old devices read their own cookies. The
	// others stay here, out of reach of the page.
	for _, c := range cs {
		if !c.HttpOnly {
			c.Domain, c.Secure, c.SameSite = "", false, 0
			resp.Header.Add("Set-Cookie", c.String())
		}
	}
	resp.Header.Del("X-Frame-Options")
	resp.Header.Del("Strict-Transport-Security")
	for _, h := range headCSP {
		vals := resp.Header.Values(h)
		if len(vals) == 0 {
			continue
		}
		resp.Header.Del(h)
		for _, v := range vals {
			if v = strings.Trim(frameAncestors.ReplaceAllString(v, "$1"), "; "); v != "" {
				resp.Header.Add(h, v)
			}
		}
	}
	if isDocument(resp.Request) {
		if to, ok := i.movedTo(resp); ok {
			i.showMoved(resp, to)
			return nil
		}
	}
	if loc := resp.Header.Get("Location"); loc != "" {
		if u, err := url.Parse(loc); err == nil && u.IsAbs() && strings.EqualFold(u.Host, i.target.Host) {
			resp.Header.Set("Location", i.local()+u.RequestURI())
		}
	}
	if resp.StatusCode == http.StatusUnauthorized {
		if kind, _, dg, stale := challenge(resp.Header); kind != "" {
			i.noteChallenge(kind, dg)
			if stale && i.retryStale(resp) {
				return i.modify(resp) // the answer to the signed request goes the same way
			}
			if isDocument(resp.Request) {
				i.askAuth(resp)
				return nil
			}
		}
	}
	if isDocument(resp.Request) && resp.StatusCode == http.StatusOK && strings.HasPrefix(strings.ToLower(resp.Header.Get("Content-Type")), "text/html") {
		i.mu.Lock()
		i.last = resp.Request.URL.RequestURI()
		i.mu.Unlock()
		return injectBody(resp)
	}
	return nil
}

// injectBody puts the script of the login form into a page of the resource. The page is changed in nothing else; a packed or a very
// big one is left alone (the button of the key then stays grey).
func injectBody(resp *http.Response) error {
	if resp.Header.Get("Content-Encoding") != "" || resp.Header.Get("Content-Range") != "" {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxInject+1))
	if err != nil {
		return err
	}
	if len(b) > maxInject {
		resp.Body = struct {
			io.Reader
			io.Closer
		}{io.MultiReader(bytes.NewReader(b), resp.Body), resp.Body}
		return nil
	}
	_ = resp.Body.Close()
	b = inject(b)
	resp.Body = io.NopCloser(bytes.NewReader(b))
	resp.ContentLength = int64(len(b))
	resp.Header.Set("Content-Length", strconv.Itoa(len(b)))
	resp.Header.Del("Content-MD5")
	resp.Header.Del("Etag") // the page is not the one that tag names any more
	return nil
}

// fail answers when the resource cannot be reached: a short page that says why.
func (i *Instance) fail(w http.ResponseWriter, _ *http.Request, err error) {
	msg := "The resource did not answer."
	var te *remote.TunnelError
	if errors.As(err, &te) {
		msg = fmt.Sprintf("The connection to the resource was refused (%d).", te.Status)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusBadGateway)
	_, _ = fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><body style="font:14px system-ui;margin:2rem;color:#555"><h3>502</h3><p>%s</p>`, html.EscapeString(msg))
}
