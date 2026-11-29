package webproxy

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestDigestResponseMatchesTheRFC(t *testing.T) {
	// the example of RFC 2617 (3.5), which RFC 7616 keeps for MD5
	d := &digest{realm: "testrealm@host.com", nonce: "dcd98b7102dd2f0e8b11d0f600bfb0c093", algorithm: "MD5", qop: true}
	if got := d.response("Mufasa", "Circle Of Life", "GET", "/dir/index.html", "00000001", "0a4f113b"); got != "6629fae49393a05397450978507c4ef1" {
		t.Fatalf("the response: %s", got)
	}
	// the example of RFC 7616 (3.9.1), SHA-256
	s := &digest{realm: "http-auth@example.org", nonce: "7ypf/xlj9XXwfDPEoM4URrv/xwf94BcCAzFZH4GiTo0v", algorithm: "SHA-256", qop: true}
	if got := s.response("Mufasa", "Circle of Life", "GET", "/dir/index.html", "00000001", "f2/wE4q74E6zIJEtWaHKaf5wv/H5QzzpXusqGemxURZJ"); got != "753927fa0e85d155564e2e272a28d1802ca10daf4496794697cf8db5856cb6c1" {
		t.Fatalf("the response of SHA-256: %s", got)
	}
}

func TestChallengeParsing(t *testing.T) {
	h := http.Header{}
	h.Add("WWW-Authenticate", `Digest realm="Restricted Area", nonce="2XHk/F5hBgA=a1fd, 0638", algorithm=MD5, domain="/", qop="auth"`)
	kind, realm, dg, stale := challenge(h)
	if kind != "digest" || realm != "Restricted Area" || dg.nonce != "2XHk/F5hBgA=a1fd, 0638" || !dg.qop || dg.algorithm != "MD5" || stale {
		t.Fatalf("%q %q %+v %v", kind, realm, dg, stale)
	}
	h = http.Header{}
	h.Add("WWW-Authenticate", `Digest realm="x", nonce="n", qop="auth-int"`)
	h.Add("WWW-Authenticate", `Basic realm="b"`)
	if kind, realm, _, _ = challenge(h); kind != "basic" || realm != "b" {
		t.Fatalf("a Digest we cannot sign leaves Basic: %q %q", kind, realm)
	}
	h = http.Header{}
	h.Add("WWW-Authenticate", `Negotiate`)
	if kind, _, _, _ = challenge(h); kind != "" {
		t.Fatalf("Negotiate is not ours: %q", kind)
	}
	h = http.Header{}
	h.Add("WWW-Authenticate", `Digest realm="x", nonce="n2", algorithm=SHA-256, qop="auth", stale=true, opaque="o"`)
	if kind, _, dg, stale = challenge(h); kind != "digest" || !stale || dg.opaque != "o" || dg.algorithm != "SHA-256" {
		t.Fatalf("%q %+v %v", kind, dg, stale)
	}
}

// A resource with Digest sign-in, like Apache with mod_auth_digest: it checks the signature of every request, and the nonce
// runs out after `life` requests (stale=true).
func TestProxyDigestSignIn(t *testing.T) {
	var mu sync.Mutex
	nonce, served, life := "nonce-1", 0, 100
	gen := 1
	be := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		ask := func(stale bool) {
			s := ""
			if stale {
				s = ", stale=true"
			}
			w.Header().Set("WWW-Authenticate", `Digest realm="Restricted Area", nonce="`+nonce+`", algorithm=MD5, qop="auth"`+s)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, "Unauthorized")
		}
		p := authParams(strings.TrimPrefix(r.Header.Get("Authorization"), "Digest "))
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Digest ") {
			ask(false)
			return
		}
		d := &digest{realm: "Restricted Area", nonce: nonce, algorithm: "MD5", qop: true}
		if p["nonce"] != nonce || p["uri"] != r.URL.RequestURI() || p["response"] != d.response(p["username"], "pw", r.Method, p["uri"], p["nc"], p["cnonce"]) || p["username"] != "admin" {
			ask(p["nonce"] != nonce && p["username"] == "admin")
			return
		}
		if served++; served > life { // the nonce runs out
			gen++
			nonce, served = "nonce-"+strconv.Itoa(gen), 0
			ask(true)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<body>inside "+r.URL.RequestURI()) //nolint:gosec // a test handler
	}))
	t.Cleanup(be.Close)
	addr := strings.TrimPrefix(be.URL, "http://")
	i := start(t, "http://"+addr+"/", addr)
	jar, _ := cookiejar.New(nil)
	c := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	get(t, c, i.URL(false), nil)
	frame := map[string]string{"Sec-Fetch-Dest": "iframe"}
	post := func(user, pass string) {
		req, _ := http.NewRequest("POST", "http://"+i.Addr()+authPath, strings.NewReader(url.Values{"user": {user}, "pass": {pass}, "next": {"/admin?x=1"}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp, err := c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
	}
	// the page asks: the form of the proxy (the web view could not answer a Digest challenge)
	if r, body := get(t, c, "http://"+i.Addr()+"/admin?x=1", frame); r.Header.Get("WWW-Authenticate") != "" || !strings.Contains(body, authPath) {
		t.Fatalf("the form: %q", body)
	}
	// a wrong password: the form again, with the complaint
	post("admin", "bad")
	if _, body := get(t, c, "http://"+i.Addr()+"/admin?x=1", frame); !strings.Contains(body, `class="bad"`) {
		t.Fatalf("the complaint: %q", body)
	}
	// the right one: the page opens, and so does what the page asks for (a new nonce count for each)
	get(t, c, "http://"+i.Addr()+"/admin?x=1", frame) // takes the challenge again: nothing is kept after a wrong password
	post("admin", "pw")
	for _, p := range []string{"/admin?x=1", "/style.css?v=2", "/img.png"} {
		if r, body := get(t, c, "http://"+i.Addr()+p, frame); r.StatusCode != 200 || !strings.Contains(body, "inside "+p) {
			t.Fatalf("%s: %d %q", p, r.StatusCode, body)
		}
	}
	// the nonce runs out: the proxy signs again with the new one, and nobody is asked
	mu.Lock()
	served, life = 0, 1
	mu.Unlock()
	for n := 0; n < 4; n++ {
		if r, body := get(t, c, "http://"+i.Addr()+"/admin", frame); r.StatusCode != 200 || !strings.Contains(body, "inside /admin") {
			t.Fatalf("after a stale nonce (%d): %d %q", n, r.StatusCode, body)
		}
	}
}
