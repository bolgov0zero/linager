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
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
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

// cookieScript is put into the pages before the script of the login: it keeps the cookies of the page apart from those of the other
// resources (cookies.js). Its prefix is the one of this proxy, put in when it is served.
//
//go:embed cookies.js
var cookieScript []byte

// scriptPath is where the proxy serves loginScript: on the address of the resource itself, so the policy of the page ('self') lets it run.
const scriptPath = "/__lgr/login.js"

// cookiePath is where the proxy serves cookieScript.
const cookiePath = "/__lgr/cookies.js"

// cookiePrefixMark is the place of the prefix in cookies.js.
const cookiePrefixMark = "__LGR_PREFIX__"

// maxInject is the biggest page the script is put into; a bigger one goes as it is.
const maxInject = 4 << 20

// gateParam is the query parameter of the first request: it carries the secret of the address and is taken off at once.
const gateParam = "__lgr"

// How the certificate of an https resource is judged: the modes of a resource on the server.
const (
	TLSOff    = "off"    // not at all
	TLSPin    = "pin"    // only the certificate with the fingerprint Pin
	TLSVerify = "verify" // a certificate valid for the name of the resource
)

// ErrCertChanged and ErrCertUntrusted are why the proxy refused to talk to a resource.
var (
	ErrCertChanged   = errors.New("the certificate of the resource is not the accepted one")
	ErrCertUntrusted = errors.New("the certificate of the resource is not valid")
)

// TLSPolicy is how the certificate of an https resource is judged (the mode and the fingerprint the server keeps for the resource).
type TLSPolicy struct {
	Mode string
	Pin  string // SHA256:<base64 without padding> of the certificate
}

// Pin is the fingerprint of a certificate, written as the server writes it.
func Pin(der []byte) string {
	h := sha256.Sum256(der)
	return "SHA256:" + strings.TrimRight(base64.StdEncoding.EncodeToString(h[:]), "=")
}

// Instance is the proxy of one resource.
type Instance struct {
	target *url.URL // the address of the resource as it was saved
	policy TLSPolicy
	dial   Dial
	ln     net.Listener
	srv    *http.Server
	secret string
	cookie string
	cp     string // the prefix of the cookies the page sees: names of cookies of another resource do not start with it
	jar    *cookiejar.Jar
	tr     *http.Transport

	mu      sync.Mutex
	last    string // the last page (path and query) that was loaded in a frame, for the button "Refresh"
	hasAuth bool   // the name and the password typed into the form of Basic authentication (kept here only, never written)
	user    string
	dg      *digest // the Digest challenge of the resource (nil: Basic)
	pass    string
}

// Start listens on a free loopback port and serves the resource at address through dial. An https resource is judged by policy.
func Start(address string, dial Dial, policy TLSPolicy) (*Instance, error) {
	t, err := url.Parse(address)
	if err != nil || (t.Scheme != "http" && t.Scheme != "https") || t.Host == "" {
		return nil, errors.New("bad address")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	b := make([]byte, 30) // 24 bytes of the secret, 6 of the prefix of the cookies (not a part of the secret)
	if _, err := rand.Read(b); err != nil {
		_ = ln.Close()
		return nil, err
	}
	jar, _ := cookiejar.New(nil)
	switch policy.Mode {
	case TLSPin:
		if policy.Pin == "" {
			_ = ln.Close()
			return nil, errors.New("a pinned resource needs its fingerprint")
		}
	case TLSVerify, TLSOff, "":
	default:
		_ = ln.Close()
		return nil, errors.New("unknown certificate mode")
	}
	i := &Instance{target: t, policy: policy, dial: dial, ln: ln, secret: hex.EncodeToString(b[:24]), jar: jar}
	i.cookie = "lgr_" + portOf(ln.Addr())
	i.cp = "lgrc" + hex.EncodeToString(b[24:]) + "_" // a prefix of its own for every start of a resource: a port that is used again is not the same resource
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

// tlsConfig is how the certificate of the resource is judged. A resource is mostly an internal interface (a router, Grafana) with a
// certificate of its own, so what the administrator chose for it decides: "pin" lets in only the certificate with the fingerprint that was
// accepted, "verify" a certificate that is valid for the name, and "off" (what resources did before the choice existed) any.
func (i *Instance) tlsConfig() *tls.Config {
	cfg := &tls.Config{ServerName: i.target.Hostname(), MinVersion: tls.VersionTLS12}
	switch i.policy.Mode {
	case TLSVerify:
		return cfg
	case TLSPin:
		pin := i.policy.Pin
		cfg.InsecureSkipVerify = true //nolint:gosec // the fingerprint is checked below, which is stricter than a chain
		cfg.VerifyConnection = func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 || subtle.ConstantTimeCompare([]byte(Pin(cs.PeerCertificates[0].Raw)), []byte(pin)) != 1 {
				return ErrCertChanged
			}
			return nil
		}
		return cfg
	}
	cfg.InsecureSkipVerify = true //nolint:gosec // the administrator chose not to check this resource
	return cfg
}

// dialTLS runs TLS over a tunnel.
func (i *Instance) dialTLS(ctx context.Context, _, _ string) (net.Conn, error) {
	c, err := i.dial(ctx)
	if err != nil {
		return nil, err
	}
	tc := tls.Client(c, i.tlsConfig())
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
		if !i.ownRequest(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Path == authPath {
			i.takeAuth(w, r)
			return
		}
		if r.URL.Path == cookiePath {
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(bytes.ReplaceAll(cookieScript, []byte(cookiePrefixMark), []byte(i.cp)))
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

// ownRequest tells a request that the page of this resource makes (or the application, when it opens the frame) from one that another
// page makes with the cookie of this address. A cookie does not tell the ports of a host apart, so a page of another loopback address
// (another resource that is open in the application) would send the cookie along with a request of its own: a form that posts to
// this proxy, a script that fires a request nobody reads the answer of. The resource would see a request of its own page, and the proxy
// even puts its own Origin on it. What passes: every request of this very origin, and a plain navigation (GET or HEAD) of a frame or
// a window, which is how the application opens the page and how a link of the page leads on. Where the web view sends no Sec-Fetch
// headers, a foreign Origin is refused, and a request that changes something must come from this origin.
func (i *Instance) ownRequest(r *http.Request) bool {
	safe := r.Method == http.MethodGet || r.Method == http.MethodHead
	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin", "none":
		return true
	case "":
		o := r.Header.Get("Origin")
		return o == "" || o == i.local()
	}
	if !safe || r.Header.Get("Sec-Fetch-Mode") != "navigate" {
		return false
	}
	switch r.Header.Get("Sec-Fetch-Dest") {
	case "document", "iframe", "frame":
		return true
	}
	return false
}

// noSecret takes the secret of the address out of a path and query (a Referer that names the page by the address that was opened, with
// the secret still on it, must not reach the resource: it would be the key to this proxy in the logs of the resource). The secret is
// removed by value as well as by name, wherever it stands, and a Referer that cannot be told apart from it is cut down to its path.
func (i *Instance) noSecret(p string) string {
	if !strings.Contains(p, gateParam) && !strings.Contains(p, i.secret) {
		return p
	}
	if u, err := url.Parse(p); err == nil {
		q := u.Query()
		q.Del(gateParam)
		u.RawQuery = q.Encode()
		p = u.String()
	}
	if strings.Contains(p, i.secret) { // the secret in another place (a path, a fragment, a name of another parameter)
		p = strings.ReplaceAll(p, i.secret, "")
	}
	return p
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
	scriptEl = []byte(`<script src="` + cookiePath + `"></script><script src="` + scriptPath + `"></script>`)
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
	// the cookies of the resource: the ones its pages set themselves (a script of an old device does; they carry the prefix of this proxy,
	// and only those are taken: a cookie without it was set by another resource or by nobody) and the ones it set in its answers, which
	// stay here; the secret of this address is not passed on
	seen := map[string]*http.Cookie{}
	var names []string
	own := pr.In.Cookies()
	for k := 0; k < len(own); k++ {
		if !strings.HasPrefix(own[k].Name, i.cp) {
			own = append(own[:k], own[k+1:]...)
			k--
			continue
		}
		own[k].Name = strings.TrimPrefix(own[k].Name, i.cp)
	}
	for _, c := range append(own, i.jar.Cookies(pr.Out.URL)...) {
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
		pr.Out.Header.Set("Referer", origin+i.noSecret(strings.TrimPrefix(ref, i.local())))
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
	// a cookie that scripts may read (not HttpOnly) is also given to the page: the pages of old devices read their own cookies. It goes
	// with the prefix of this proxy (the script of the page takes it off), so that another resource does not get it. The others stay
	// here, out of reach of the page.
	for _, c := range cs {
		if !c.HttpOnly {
			c.Name, c.Domain, c.Secure, c.SameSite = i.cp+c.Name, "", false, 0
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
func (i *Instance) fail(w http.ResponseWriter, r *http.Request, err error) {
	ru := strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Header.Get("Accept-Language"))), "ru")
	msg := "The resource did not answer."
	if ru {
		msg = "Ресурс не ответил."
	}
	var te *remote.TunnelError
	if errors.As(err, &te) {
		msg = fmt.Sprintf("The connection to the resource was refused (%d).", te.Status)
		if ru {
			msg = fmt.Sprintf("Соединение с ресурсом отклонено (%d).", te.Status)
		}
	}
	switch certProblem(err) {
	case ErrCertChanged:
		msg = "The certificate of the resource is not the one that was accepted for it. Nothing was sent. If the certificate was renewed on purpose, an administrator accepts the new one in the settings of the resource."
		if ru {
			msg = "Сертификат ресурса не тот, который для него приняли. Ничего не отправлено. Если сертификат обновили намеренно, администратор принимает новый в настройках ресурса."
		}
	case ErrCertUntrusted:
		msg = "The certificate of the resource is not valid for its name. Nothing was sent. An administrator can accept its fingerprint instead, in the settings of the resource."
		if ru {
			msg = "Сертификат ресурса недействителен для его имени. Ничего не отправлено. Администратор может принять его отпечаток в настройках ресурса."
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusBadGateway)
	_, _ = fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><body style="font:14px system-ui;margin:2rem;color:#555"><h3>502</h3><p>%s</p>`, html.EscapeString(msg))
}

// certProblem tells a refusal of the certificate of a resource from other errors: nil when it is none.
func certProblem(err error) error {
	var (
		unknown  x509.UnknownAuthorityError
		host     x509.HostnameError
		invalid  x509.CertificateInvalidError
		verified *tls.CertificateVerificationError
	)
	switch {
	case errors.Is(err, ErrCertChanged):
		return ErrCertChanged
	case errors.As(err, &unknown), errors.As(err, &host), errors.As(err, &invalid), errors.As(err, &verified), errors.Is(err, ErrCertUntrusted):
		return ErrCertUntrusted
	}
	return nil
}
