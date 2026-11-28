package webproxy

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// backend is the resource: it says what it saw and sets what a proxy must mend.
func backend(t *testing.T) (*httptest.Server, *[]string) {
	var hosts []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hosts = append(hosts, r.Host+"|"+r.Header.Get("Origin")+"|"+r.Header.Get("Cookie"))
		switch r.URL.Path {
		case "/login":
			http.SetCookie(w, &http.Cookie{Name: "sid", Value: "abc", Path: "/", HttpOnly: true})                       //nolint:gosec // a test handler
			http.SetCookie(w, &http.Cookie{Name: "lang", Value: "en", Path: "/", Domain: "example.test", Secure: true}) //nolint:gosec // a test handler
			http.Redirect(w, r, "http://"+r.Host+"/home", http.StatusFound)                                             //nolint:gosec // a test handler
		case "/other":
			http.Redirect(w, r, "https://elsewhere.example/x", http.StatusFound)
		case "/login-page":
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "<!doctype html><HEAD lang=en><title>x</title></HEAD><body>"+r.Header.Get("Accept-Encoding")+"</body>") //nolint:gosec // a test handler
		case "/data.json":
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"a":1}`)
		default:
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; upgrade-insecure-requests; img-src *")
			w.Header().Set("Content-Type", "text/html")
			_, _ = io.WriteString(w, "page "+r.URL.RequestURI()) //nolint:gosec // a test handler
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &hosts
}

func start(t *testing.T, address string, backendAddr string) *Instance {
	i, err := Start(address, func(ctx context.Context) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "tcp", backendAddr)
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(i.Close)
	return i
}

func get(t *testing.T, c *http.Client, u string, hdr map[string]string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("GET", u, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestProxyGateAndMending(t *testing.T) {
	be, seen := backend(t)
	addr := strings.TrimPrefix(be.URL, "http://")
	i := start(t, "http://"+addr+"/app?x=1", addr)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	// no secret, no cookie: nothing reaches the resource
	if r, _ := get(t, c, "http://"+i.Addr()+"/app", nil); r.StatusCode != http.StatusForbidden {
		t.Fatalf("without the secret: %d", r.StatusCode)
	}
	if r, _ := get(t, c, "http://"+i.Addr()+"/?"+gateParam+"=wrong", nil); r.StatusCode != http.StatusForbidden {
		t.Fatalf("a wrong secret: %d", r.StatusCode)
	}
	if len(*seen) != 0 {
		t.Fatalf("the resource was reached: %v", *seen)
	}
	// the address of a frame: the secret becomes a cookie and goes away from the address
	r, _ := get(t, c, i.URL(false), nil)
	if r.StatusCode != http.StatusFound || r.Header.Get("Location") != "/app?x=1" {
		t.Fatalf("the first request: %d %q", r.StatusCode, r.Header.Get("Location"))
	}
	// a path with two slashes must not become a redirect to another site
	if r, _ := get(t, c, "http://"+i.Addr()+"//evil.example/x?"+gateParam+"="+i.secret, nil); r.Header.Get("Location") != "/evil.example/x" {
		t.Fatalf("a protocol-relative redirect: %q", r.Header.Get("Location"))
	}
	// a name that points to the loopback address is not let in (DNS rebinding)
	req, _ := http.NewRequest("GET", "http://"+i.Addr()+"/app", nil)
	req.Host = "evil.example"
	if resp, err := c.Do(req); err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a foreign Host: %v %v", resp, err)
	}
	// the page: the Host of the resource, no frame ban, no upgrade of the requests
	r, body := get(t, c, "http://"+i.Addr()+"/app?x=1", map[string]string{"Sec-Fetch-Dest": "iframe"})
	if r.StatusCode != 200 || body != string(scriptEl)+"page /app?x=1" {
		t.Fatalf("page: %d %q", r.StatusCode, body)
	}
	if r.Header.Get("X-Frame-Options") != "" {
		t.Fatal("X-Frame-Options must be taken off")
	}
	if csp := r.Header.Get("Content-Security-Policy"); strings.Contains(csp, "frame-ancestors") || strings.Contains(csp, "upgrade-insecure") || !strings.Contains(csp, "default-src 'self'") || !strings.Contains(csp, "img-src *") {
		t.Fatalf("the rest of the policy stays: %q", csp)
	}
	if got := (*seen)[0]; strings.Split(got, "|")[0] != addr {
		t.Fatalf("the Host of the resource: %q", got)
	}
	// a redirect to the resource itself comes back here; a cookie of the resource stays in the proxy
	r, _ = get(t, c, "http://"+i.Addr()+"/login", nil)
	if cc := r.Header.Values("Set-Cookie"); r.Header.Get("Location") != "http://"+i.Addr()+"/home" || len(cc) != 1 || cc[0] != "lang=en; Path=/" {
		t.Fatalf("redirect %q, cookies %q: the page gets the cookie it may read, without the domain and Secure, and not the HttpOnly one", r.Header.Get("Location"), r.Header.Values("Set-Cookie"))
	}
	get(t, c, "http://"+i.Addr()+"/app", map[string]string{"Cookie": "page=own", "Origin": "http://" + i.Addr()})
	last := (*seen)[len(*seen)-1]
	if parts := strings.Split(last, "|"); parts[1] != "http://"+addr || parts[2] != "page=own; lang=en; sid=abc" {
		t.Fatalf("origin and cookie of the request: %q", last)
	}
	// somewhere else stays somewhere else
	if r, _ = get(t, c, "http://"+i.Addr()+"/other", nil); r.Header.Get("Location") != "https://elsewhere.example/x" {
		t.Fatalf("a foreign redirect: %q", r.Header.Get("Location"))
	}
	// the button "Refresh" opens the last page that was loaded in a frame
	if u := i.URL(true); !strings.Contains(u, "/app?x=1&"+gateParam+"=") {
		t.Fatalf("reload address: %s", u)
	}
	if u := i.URL(false); !strings.HasPrefix(u, "http://"+i.Addr()+"/app?x=1&"+gateParam+"=") {
		t.Fatalf("address: %s", u)
	}
}

func TestProxyTunnelRefused(t *testing.T) {
	i, err := Start("http://10.0.0.5:8080/", func(context.Context) (net.Conn, error) { return nil, &net.OpError{Op: "dial"} })
	if err != nil {
		t.Fatal(err)
	}
	defer i.Close()
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	get(t, c, i.URL(false), nil)
	if r, body := get(t, c, "http://"+i.Addr()+"/", nil); r.StatusCode != http.StatusBadGateway || !strings.Contains(body, "502") {
		t.Fatalf("an unreachable resource: %d %q", r.StatusCode, body)
	}
}

// A page of the resource gets the script of the login form (the button of the key needs it); what is not a page is left alone.
func TestProxyInjectsTheLoginScript(t *testing.T) {
	be, _ := backend(t)
	addr := strings.TrimPrefix(be.URL, "http://")
	i := start(t, "http://"+addr+"/", addr)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar}
	get(t, c, i.URL(false), nil)
	base := "http://" + i.Addr()

	// a page: the script after <head>, the length is right, and the page was asked for unpacked
	r, body := get(t, c, base+"/login-page", map[string]string{"Sec-Fetch-Dest": "iframe", "Accept-Encoding": "gzip"})
	want := "<!doctype html><HEAD lang=en>" + string(scriptEl) + "<title>x</title></HEAD><body></body>"
	if body != want || r.Header.Get("Content-Length") != strconv.Itoa(len(want)) {
		t.Fatalf("a page: %q (%s)", body, r.Header.Get("Content-Length"))
	}
	// a request of the page itself (a script, a picture, a call) and a document that is not HTML stay as they are
	if _, body := get(t, c, base+"/login-page", map[string]string{"Accept-Encoding": "gzip"}); strings.Contains(body, "__lgr") || !strings.Contains(body, "gzip") {
		t.Fatalf("a subresource must stay as it is and keep what it asked for: %q", body)
	}
	if _, body := get(t, c, base+"/data.json", map[string]string{"Sec-Fetch-Dest": "document"}); body != `{"a":1}` {
		t.Fatalf("not HTML: %q", body)
	}
	// the script itself: served to the frame, refused to anyone without the secret
	if r, body := get(t, c, base+scriptPath, nil); r.StatusCode != 200 || !strings.Contains(body, "lgr") || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/javascript") {
		t.Fatalf("the script: %d %q", r.StatusCode, r.Header.Get("Content-Type"))
	}
	if r, _ := get(t, &http.Client{}, base+scriptPath, nil); r.StatusCode != http.StatusForbidden {
		t.Fatalf("the script without the cookie: %d", r.StatusCode)
	}
}
