package webproxy

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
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
	return startWith(t, address, backendAddr, TLSPolicy{})
}

func startWith(t *testing.T, address string, backendAddr string, policy TLSPolicy) *Instance {
	i, err := Start(address, func(ctx context.Context) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, "tcp", backendAddr)
	}, policy)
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
	if cc := r.Header.Values("Set-Cookie"); r.Header.Get("Location") != "http://"+i.Addr()+"/home" || len(cc) != 1 || cc[0] != i.cp+"lang=en; Path=/" {
		t.Fatalf("redirect %q, cookies %q: the page gets the cookie it may read, without the domain and Secure, and not the HttpOnly one", r.Header.Get("Location"), r.Header.Values("Set-Cookie"))
	}
	get(t, c, "http://"+i.Addr()+"/app", map[string]string{"Cookie": i.cp + "page=own; page2=foreign; lgr_1=x", "Origin": "http://" + i.Addr()})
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
	i, err := Start("http://10.0.0.5:8080/", func(context.Context) (net.Conn, error) { return nil, &net.OpError{Op: "dial"} }, TLSPolicy{})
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

func TestProxyBasicAuthForm(t *testing.T) {
	be := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != "admin" || p != "s3cret" {
			w.Header().Set("WWW-Authenticate", `Basic realm="Switch <1>"`)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, "Unauthorized")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<body>inside "+r.URL.Path) //nolint:gosec // a test handler
	}))
	t.Cleanup(be.Close)
	addr := strings.TrimPrefix(be.URL, "http://")
	i := start(t, "http://"+addr+"/", addr)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get(t, c, i.URL(false), nil) // the cookie of the gate
	frame := map[string]string{"Sec-Fetch-Dest": "iframe", "Accept-Language": "ru-RU,ru"}

	// a page asks for a name: the form stands in its place (in the language of the view), with the realm and without the challenge
	r, body := get(t, c, "http://"+i.Addr()+"/dir/page?a=1", frame)
	if r.Header.Get("WWW-Authenticate") != "" || !strings.Contains(body, `action="`+authPath+`"`) || !strings.Contains(body, "Нужен вход") || !strings.Contains(body, "Switch &lt;1&gt;") || !strings.Contains(body, `value="/dir/page?a=1"`) {
		t.Fatalf("the form: %d %q %q", r.StatusCode, r.Header.Get("WWW-Authenticate"), body)
	}
	if strings.Contains(body, `class="bad"`) {
		t.Fatalf("no complaint at the first ask: %q", body)
	}
	// the script of the login form is on the page: the key of the vault fills this form like the others
	if !strings.Contains(body, string(scriptEl)) || !strings.Contains(body, `type="password"`) || !strings.Contains(body, `type="submit"`) {
		t.Fatalf("the form must be one the script finds: %q", body)
	}
	post := func(user, pass, next string) *http.Response {
		req, _ := http.NewRequest("POST", "http://"+i.Addr()+authPath, strings.NewReader(url.Values{"user": {user}, "pass": {pass}, "next": {next}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp
	}
	// a wrong password: the form again, with the complaint, and nothing is kept
	if resp := post("admin", "bad", "/dir/page?a=1"); resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/dir/page?a=1" {
		t.Fatalf("the form is answered by %d %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	if _, body = get(t, c, "http://"+i.Addr()+"/dir/page?a=1", frame); !strings.Contains(body, `class="bad"`) {
		t.Fatalf("the complaint: %q", body)
	}
	// the right one: every request of the resource carries it (the page, and what the page asks for)
	post("admin", "s3cret", "/dir/page?a=1")
	if r, body = get(t, c, "http://"+i.Addr()+"/dir/page?a=1", frame); r.StatusCode != 200 || !strings.Contains(body, "inside /dir/page") {
		t.Fatalf("after the sign-in: %d %q", r.StatusCode, body)
	}
	if r, _ = get(t, c, "http://"+i.Addr()+"/img.png", nil); r.StatusCode != 200 {
		t.Fatalf("a sub-request: %d", r.StatusCode)
	}
	// the redirect after the form never leaves this address
	if resp := post("admin", "s3cret", "//evil.example/x"); resp.Header.Get("Location") != "/" {
		t.Fatalf("a foreign next: %q", resp.Header.Get("Location"))
	}
	// the form is behind the gate
	resp, err := (&http.Client{}).Post("http://"+i.Addr()+authPath, "application/x-www-form-urlencoded", strings.NewReader("user=a&pass=b"))
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("the form without the cookie: %v %v", resp, err)
	}
	_ = resp.Body.Close()
}

func TestIsDocument(t *testing.T) {
	h := func(kv ...string) *http.Request {
		r, _ := http.NewRequest("GET", "http://x/", nil)
		for ; len(kv) >= 2; kv = kv[2:] {
			r.Header.Set(kv[0], kv[1])
		}
		return r
	}
	for name, c := range map[string]struct {
		r    *http.Request
		want bool
	}{
		"iframe":                    {h("Sec-Fetch-Dest", "iframe"), true},
		"document":                  {h("Sec-Fetch-Dest", "document"), true},
		"frame":                     {h("Sec-Fetch-Dest", "frame"), true},
		"script":                    {h("Sec-Fetch-Dest", "script", "Accept", "text/html"), false},
		"no headers, asks for html": {h("Accept", "text/html,application/xhtml+xml,*/*;q=0.8"), true},
		"no headers, an xhr":        {h("Accept", "application/json"), false},
		"no headers at all":         {h(), false},
	} {
		if got := isDocument(c.r); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestProxyMovedToAnotherScheme(t *testing.T) {
	be := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/same":
			http.Redirect(w, r, "http://"+r.Host+"/home", http.StatusFound) //nolint:gosec // a test handler
		case "/other-host":
			http.Redirect(w, r, "https://elsewhere.example/", http.StatusFound)
		default:
			http.Redirect(w, r, "https://"+strings.Split(r.Host, ":")[0]+"/", http.StatusFound) //nolint:gosec // a test handler
		}
	}))
	t.Cleanup(be.Close)
	addr := strings.TrimPrefix(be.URL, "http://")
	i := start(t, "http://"+addr+"/", addr)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get(t, c, i.URL(false), nil)
	frame := map[string]string{"Sec-Fetch-Dest": "iframe", "Accept-Language": "ru"}
	host := strings.Split(addr, ":")[0]
	// http that goes to https of the same host: a note with the address, not a redirect that would go round
	r, body := get(t, c, "http://"+i.Addr()+"/", frame)
	if r.StatusCode != 200 || r.Header.Get("Location") != "" || !strings.Contains(body, "<b>https://"+host+"/</b>") || !strings.Contains(body, "другому адресу") {
		t.Fatalf("the note: %d %q %q", r.StatusCode, r.Header.Get("Location"), body)
	}
	// the same address stays a redirect to this proxy, another host stays where it is, a request of a script is not touched
	if r, _ = get(t, c, "http://"+i.Addr()+"/same", frame); r.StatusCode != http.StatusFound || r.Header.Get("Location") != "http://"+i.Addr()+"/home" {
		t.Fatalf("the same address: %d %q", r.StatusCode, r.Header.Get("Location"))
	}
	if r, _ = get(t, c, "http://"+i.Addr()+"/other-host", frame); r.StatusCode != http.StatusFound || r.Header.Get("Location") != "https://elsewhere.example/" {
		t.Fatalf("another host: %d %q", r.StatusCode, r.Header.Get("Location"))
	}
	if r, _ = get(t, c, "http://"+i.Addr()+"/", map[string]string{"Sec-Fetch-Dest": "empty"}); r.StatusCode != http.StatusFound {
		t.Fatalf("a request of a script: %d", r.StatusCode)
	}
}

func TestPathOfAPageForANewTab(t *testing.T) {
	for p, ok := range map[string]bool{"/": true, "/a/b?c=d&e=f": true, "/%E2%82%AC": true, "": false, "a/b": false, "//evil.example/x": false, `/a\b`: false, "/a\nb": false, "/a\x7fb": false, "/" + strings.Repeat("a", 2100): false} {
		if ValidPath(p) != ok {
			t.Errorf("%q: %v", p, !ok)
		}
	}
	be, _ := backend(t)
	addr := strings.TrimPrefix(be.URL, "http://")
	i := start(t, "http://"+addr+"/app?x=1", addr)
	u, ok := i.URLAt("/other/page?y=2")
	if !ok || !strings.HasPrefix(u, "http://"+i.Addr()+"/other/page?y=2&"+gateParam+"=") {
		t.Fatalf("the address of the new tab: %q %v", u, ok)
	}
	if _, ok := i.URLAt("//evil.example/"); ok {
		t.Fatal("a protocol-relative path is not a page of the resource")
	}
	// the script that stands in every page asks the application for a new tab instead of opening a window that has no way to the resource
	js := string(loginScript)
	for _, want := range []string{"lgr: 'open'", "closest('a[href]')", "window.open = function", "userActivation", "'_blank'", "path: path"} {
		if !strings.Contains(js, want) {
			t.Errorf("loginform.js lacks %s", want)
		}
	}
}

// A page of another loopback address (another resource that is open in the application) sends the cookie of this address along with the
// requests it makes: such a request must not reach the resource, whatever the cookie says.
func TestProxyRefusesRequestsOfAnotherPage(t *testing.T) {
	be, seen := backend(t)
	addr := strings.TrimPrefix(be.URL, "http://")
	i := start(t, "http://"+addr+"/app?x=1", addr)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get(t, c, i.URL(false), map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "iframe"}) // the frame opens: the cookie is set
	other := "http://127.0.0.1:9999"
	do := func(method string, hdr map[string]string) int {
		t.Helper()
		req, _ := http.NewRequest(method, "http://"+i.Addr()+"/login", strings.NewReader("a=1"))
		for k, v := range hdr {
			req.Header.Set(k, v)
		}
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	for name, c := range map[string]struct {
		method string
		hdr    map[string]string
		pass   bool
	}{
		"a form of another page":              {"POST", map[string]string{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "document", "Origin": other}, false},
		"a script of another page":            {"POST", map[string]string{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "no-cors", "Sec-Fetch-Dest": "empty", "Origin": other}, false},
		"a GET that another page fires":       {"GET", map[string]string{"Sec-Fetch-Site": "same-site", "Sec-Fetch-Mode": "no-cors", "Sec-Fetch-Dest": "image"}, false},
		"a cross-site request":                {"POST", map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty"}, false},
		"a web view without Sec-Fetch, other": {"POST", map[string]string{"Origin": other}, false},
		"a web view without Sec-Fetch, null":  {"POST", map[string]string{"Origin": "null"}, false},
		"the page itself":                     {"POST", map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "cors", "Sec-Fetch-Dest": "empty", "Origin": "http://" + i.Addr()}, true},
		"a form of the page itself":           {"POST", map[string]string{"Sec-Fetch-Site": "same-origin", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "iframe"}, true},
		"the application opens the frame":     {"GET", map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "iframe"}, true},
		"a web view without Sec-Fetch, own":   {"POST", map[string]string{"Origin": "http://" + i.Addr()}, true},
	} {
		before := len(*seen)
		code := do(c.method, c.hdr)
		reached := len(*seen) > before
		if c.pass && (code == http.StatusForbidden || !reached) || !c.pass && (code != http.StatusForbidden || reached) {
			t.Errorf("%s: status %d, reached the resource: %v, wanted it to pass: %v", name, code, reached, c.pass)
		}
	}
}

// An https resource is judged by what the administrator chose for it: with "pin" only the certificate that was accepted gets the
// request, with "verify" a self-signed one does not, and with "off" any does.
func TestHTTPSCertificatePolicy(t *testing.T) {
	hits := 0
	be := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = io.WriteString(w, "secret page")
	}))
	t.Cleanup(be.Close)
	addr := strings.TrimPrefix(be.URL, "https://")
	right := Pin(be.Certificate().Raw)
	wrong := "SHA256:" + strings.Repeat("A", 43)
	frame := map[string]string{"Sec-Fetch-Dest": "iframe", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Site": "cross-site"}
	for name, c := range map[string]struct {
		policy TLSPolicy
		want   int
		hit    bool
	}{
		"off, any certificate":         {TLSPolicy{Mode: TLSOff}, 200, true},
		"no mode (an older client)":    {TLSPolicy{}, 200, true},
		"pin, the accepted one":        {TLSPolicy{Mode: TLSPin, Pin: right}, 200, true},
		"pin, another certificate":     {TLSPolicy{Mode: TLSPin, Pin: wrong}, 502, false},
		"verify, a self-signed one":    {TLSPolicy{Mode: TLSVerify}, 502, false},
		"pin, the accepted one, again": {TLSPolicy{Mode: TLSPin, Pin: right}, 200, true},
	} {
		hits = 0
		i := startWith(t, "https://"+addr+"/", addr, c.policy)
		jar, _ := cookiejar.New(nil)
		cl := &http.Client{Jar: jar}
		get(t, cl, i.URL(false), frame)
		r, body := get(t, cl, "http://"+i.Addr()+"/", frame)
		if r.StatusCode != c.want || (hits > 0) != c.hit {
			t.Errorf("%s: status %d, reached the resource %v, body %q", name, r.StatusCode, hits > 0, body)
		}
		if c.want == 502 && (strings.Contains(body, "secret") || !(strings.Contains(body, "certificate"))) {
			t.Errorf("%s: the page of the refusal: %q", name, body)
		}
	}
	if _, err := Start("https://x/", func(context.Context) (net.Conn, error) { return nil, net.ErrClosed }, TLSPolicy{Mode: TLSPin}); err == nil {
		t.Error("a pinned resource without a fingerprint must not start")
	}
	if _, err := Start("https://x/", func(context.Context) (net.Conn, error) { return nil, net.ErrClosed }, TLSPolicy{Mode: "maybe"}); err == nil {
		t.Error("an unknown mode must not start")
	}
}

// The secret of the address never goes to the resource, not even in the Referer of a page that was named by the address it was opened with.
func TestProxyDoesNotPassTheSecretInTheReferer(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Referer")
		_, _ = io.WriteString(w, "ok")
	}))
	t.Cleanup(srv.Close)
	addr := strings.TrimPrefix(srv.URL, "http://")
	i := start(t, "http://"+addr+"/app", addr)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get(t, c, i.URL(false), map[string]string{"Sec-Fetch-Site": "cross-site", "Sec-Fetch-Mode": "navigate", "Sec-Fetch-Dest": "iframe"})
	local := "http://" + i.Addr()
	for name, ref := range map[string]string{
		"the opened address":          local + "/app?x=1&" + gateParam + "=" + i.secret,
		"only the secret":             local + "/app?" + gateParam + "=" + i.secret,
		"the secret as a plain value": local + "/app?other=" + i.secret,
		"in the path":                 local + "/" + i.secret + "/page",
	} {
		got = ""
		get(t, c, local+"/page", map[string]string{"Referer": ref, "Sec-Fetch-Site": "same-origin"})
		if got == "" || strings.Contains(got, i.secret) || strings.Contains(got, gateParam) {
			t.Errorf("%s: the resource got the Referer %q", name, got)
		}
	}
	// what has no secret is kept, with the address of the resource
	got = ""
	get(t, c, local+"/page", map[string]string{"Referer": local + "/app?x=1", "Sec-Fetch-Site": "same-origin"})
	if got != "http://"+addr+"/app?x=1" {
		t.Errorf("a plain Referer: %q", got)
	}
}
