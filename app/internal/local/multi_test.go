package local

import (
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bolgov0zero/linager/app/internal/profiles"
	"github.com/bolgov0zero/linager/app/internal/remote"
)

// An upstream that says who it is: the sign-in sets a cookie with its own name, every answer tells the path and the cookie it got.
func echoUpstream(t *testing.T, name string) *httptest.Server {
	t.Helper()
	up := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/login" {
			http.SetCookie(w, &http.Cookie{Name: "linager_session", Value: "tok-" + name, Path: "/", Secure: true})
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"who":"` + name + `","path":"` + r.URL.Path + `","cookie":"` + r.Header.Get("Cookie") + `"}`))
	}))
	up.TLS = &tls.Config{MinVersion: tls.VersionTLS13}
	up.StartTLS()
	t.Cleanup(up.Close)
	return up
}

func newLocal(t *testing.T) *Server {
	t.Helper()
	store, err := profiles.Open(filepath.Join(t.TempDir(), "profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(Options{Profiles: store, Version: "test"})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = s.Serve() }()
	t.Cleanup(s.Close)
	return s
}

type multiState struct {
	Connected bool
	Profile   struct{ ID, Address string }
	Profiles  []struct {
		ID      string
		Open    bool
		Current bool
	}
}

func (m multiState) open(id string) bool {
	for _, p := range m.Profiles {
		if p.ID == id {
			return p.Open
		}
	}
	return false
}

func connectTo(t *testing.T, s *Server, up *httptest.Server, name string) (string, multiState) {
	t.Helper()
	var st multiState
	body := map[string]string{"address": strings.TrimPrefix(up.URL, "https://"), "fingerprint": remote.Fingerprint(up.Certificate().Raw), "name": name}
	if code := call(t, "POST", s.URL()+"app/connect", body, &st); code != 200 || !st.Connected {
		t.Fatalf("connect %s: %d %+v", name, code, st)
	}
	return st.Profile.ID, st
}

type echo struct{ Who, Path, Cookie string }

// Two servers are open at once: a call that names none goes to the one opened last, a call that names one (/s/<id>/api/...) goes to it,
// and what one server set (the cookie of the sign-in) is never sent to the other.
func TestTwoServersAreOpenTogether(t *testing.T) {
	s := newLocal(t)
	a, b := echoUpstream(t, "a"), echoUpstream(t, "b")
	idA, _ := connectTo(t, s, a, "office")
	idB, st := connectTo(t, s, b, "home")
	if idA == idB || !st.open(idA) || !st.open(idB) || st.Profile.ID != idB {
		t.Fatalf("both are open, the second is the current one: %+v", st)
	}
	for _, p := range st.Profiles {
		if p.Current != (p.ID == idB) {
			t.Fatalf("one current server: %+v", st.Profiles)
		}
	}

	var e echo
	if code := call(t, "GET", s.URL()+"api/dashboard", nil, &e); code != 200 || e.Who != "b" || e.Path != "/api/dashboard" {
		t.Fatalf("a call that names no server: %d %+v", code, e)
	}
	if code := call(t, "GET", s.URL()+"s/"+idA+"/api/dashboard", nil, &e); code != 200 || e.Who != "a" || e.Path != "/api/dashboard" {
		t.Fatalf("a call that names the first: %d %+v", code, e)
	}
	if code := call(t, "GET", s.URL()+"s/"+idB+"/api/servers", nil, &e); code != 200 || e.Who != "b" || e.Path != "/api/servers" {
		t.Fatalf("a call that names the second: %d %+v", code, e)
	}

	// sign in to both: each keeps its own cookie, and none of them gets the other's
	call(t, "POST", s.URL()+"s/"+idA+"/api/login", nil, nil)
	call(t, "POST", s.URL()+"s/"+idB+"/api/login", nil, nil)
	if code := call(t, "GET", s.URL()+"s/"+idA+"/api/me", nil, &e); code != 200 || e.Cookie != "linager_session=tok-a" {
		t.Fatalf("the cookie of the first: %d %+v", code, e)
	}
	if code := call(t, "GET", s.URL()+"s/"+idB+"/api/me", nil, &e); code != 200 || e.Cookie != "linager_session=tok-b" {
		t.Fatalf("the cookie of the second: %d %+v", code, e)
	}
	// the web view never gets a cookie, from either
	req, _ := http.NewRequest("POST", s.URL()+"s/"+idA+"/api/login", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.Header.Get("Set-Cookie") != "" {
		t.Fatal("the web view must not get the session cookie")
	}
	// only /api/ of a profile is reachable this way
	if code := call(t, "GET", s.URL()+"s/"+idA+"/app/state", nil, nil); code == 200 {
		t.Fatal("/s/<id>/ reaches the API of the server only")
	}
	// the keychain: a password of an open profile that is not the current one can be saved and read
	if code := call(t, "PUT", s.URL()+"app/secret", map[string]string{"profile": idA, "password": "pw-a"}, nil); code != 200 {
		t.Fatalf("save a secret of an open server: %d", code)
	}
	var sec struct{ Password string }
	if code := call(t, "GET", s.URL()+"app/secret?profile="+idA, nil, &sec); code != 200 || sec.Password != "pw-a" {
		t.Fatalf("read it: %d %+v", code, sec)
	}
}

// Closing one server leaves the other open; a call to the closed one says "not connected"; "disconnect" with no body closes the current one.
func TestOneServerCanBeClosedWhileTheOtherStays(t *testing.T) {
	s := newLocal(t)
	a, b := echoUpstream(t, "a"), echoUpstream(t, "b")
	idA, _ := connectTo(t, s, a, "office")
	idB, _ := connectTo(t, s, b, "home")

	var st multiState
	if code := call(t, "POST", s.URL()+"app/disconnect", map[string]string{"id": idA}, &st); code != 200 || st.open(idA) || !st.open(idB) || !st.Connected {
		t.Fatalf("close the first: %d %+v", code, st)
	}
	if code := call(t, "GET", s.URL()+"s/"+idA+"/api/me", nil, nil); code != http.StatusServiceUnavailable {
		t.Fatalf("the closed one: %d", code)
	}
	var e echo
	if code := call(t, "GET", s.URL()+"s/"+idB+"/api/me", nil, &e); code != 200 || e.Who != "b" {
		t.Fatalf("the other still answers: %d %+v", code, e)
	}
	if code := call(t, "POST", s.URL()+"app/use", map[string]string{"id": idA}, &st); code != 200 || !st.open(idA) || !st.open(idB) || st.Profile.ID != idA {
		t.Fatalf("open the first again, it becomes the current one: %d %+v", code, st)
	}
	// no body: the current one (the first) closes, the second stays
	if code := call(t, "POST", s.URL()+"app/disconnect", nil, &st); code != 200 || st.open(idA) || !st.open(idB) || st.Connected {
		t.Fatalf("close the current one: %d %+v", code, st)
	}
	if code := call(t, "GET", s.URL()+"api/me", nil, nil); code != http.StatusServiceUnavailable {
		t.Fatalf("no current server: %d", code)
	}
	// forgetting a server closes it too
	if code := call(t, "POST", s.URL()+"app/forget", map[string]string{"id": idB}, &st); code != 200 || st.open(idB) || len(st.Profiles) != 1 {
		t.Fatalf("forget: %d %+v", code, st)
	}
	if code := call(t, "GET", s.URL()+"s/"+idB+"/api/me", nil, nil); code != http.StatusServiceUnavailable {
		t.Fatalf("a forgotten server: %d", code)
	}
}

// A server that goes away does not touch the other one: its calls fail, opening it again says "unreachable", and the other keeps answering.
func TestALostServerDoesNotTouchTheOther(t *testing.T) {
	s := newLocal(t)
	a, b := echoUpstream(t, "a"), echoUpstream(t, "b")
	idA, _ := connectTo(t, s, a, "office")
	idB, _ := connectTo(t, s, b, "home")
	a.Close()

	if code := call(t, "GET", s.URL()+"s/"+idA+"/api/me", nil, nil); code == 200 {
		t.Fatal("a server that is gone cannot answer")
	}
	var e echo
	if code := call(t, "GET", s.URL()+"s/"+idB+"/api/me", nil, &e); code != 200 || e.Who != "b" {
		t.Fatalf("the other server: %d %+v", code, e)
	}
	// a server that is open stays open when it goes away (it may come back); closed and opened again, it says "unreachable"
	call(t, "POST", s.URL()+"app/disconnect", map[string]string{"id": idA}, nil)
	var er struct{ Error string }
	if code := call(t, "POST", s.URL()+"app/use", map[string]string{"id": idA}, &er); code != http.StatusBadGateway || er.Error != "unreachable" {
		t.Fatalf("open the lost one: %d %+v", code, er)
	}
	var st multiState
	if code := call(t, "GET", s.URL()+"app/state", nil, &st); code != 200 || !st.open(idB) || st.Profile.ID != idB {
		t.Fatalf("the failed attempt changed nothing for the other: %d %+v", code, st)
	}
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().(*net.TCPAddr).Port
}

// The same number of a resource on two servers is two resources: a port of this computer takes one of them, the second is refused with
// the server that holds it, and it gets the port once the first is closed. The ports of a server go with its connection.
func TestAPortOfThisComputerTakesOneServersResourceOnly(t *testing.T) {
	s := newLocal(t)
	a, b := echoUpstream(t, "a"), echoUpstream(t, "b")
	idA, _ := connectTo(t, s, a, "office")
	idB, _ := connectTo(t, s, b, "home")
	port := freePort(t)

	var st struct{ Port int }
	if code := call(t, "POST", s.URL()+"app/tcp/open", map[string]any{"server": idA, "id": 5, "port": port}, &st); code != 200 || st.Port != port {
		t.Fatalf("the first takes the port: %d %+v", code, st)
	}
	var er struct {
		Error  string
		Server string
		ID     int64
	}
	if code := call(t, "POST", s.URL()+"app/tcp/open", map[string]any{"server": idB, "id": 5, "port": port}, &er); code != http.StatusConflict || er.Error != "port_busy" || er.Server != idA || er.ID != 5 {
		t.Fatalf("the second wants the same port: %d %+v", code, er)
	}
	// the same resource of the same server finds its port again
	if code := call(t, "POST", s.URL()+"app/tcp/open", map[string]any{"server": idA, "id": 5, "port": port}, &st); code != 200 || st.Port != port {
		t.Fatalf("again: %d %+v", code, st)
	}
	// the figures are asked by server and number
	if code := call(t, "GET", s.URL()+"app/tcp/5?server="+idA, nil, &st); code != 200 || st.Port != port {
		t.Fatalf("figures: %d %+v", code, st)
	}
	if code := call(t, "GET", s.URL()+"app/tcp/5?server="+idB, nil, nil); code != http.StatusNotFound {
		t.Fatalf("the other server has no such port: %d", code)
	}
	// closing the connection of the first frees its port; the second can have it now
	call(t, "POST", s.URL()+"app/disconnect", map[string]string{"id": idA}, nil)
	if code := call(t, "POST", s.URL()+"app/tcp/open", map[string]any{"server": idB, "id": 5, "port": port}, &st); code != 200 || st.Port != port {
		t.Fatalf("the port is free: %d %+v", code, st)
	}
	if code := call(t, "POST", s.URL()+"app/tcp/open", map[string]any{"server": idA, "id": 5, "port": 0}, nil); code != http.StatusServiceUnavailable {
		t.Fatalf("a closed server opens no port: %d", code)
	}
}

// The proxies of web resources are kept by server and number; closing a server stops its proxies and no others.
func TestWebProxiesBelongToTheirServer(t *testing.T) {
	s := newLocal(t)
	a, b := echoUpstream(t, "a"), echoUpstream(t, "b")
	idA, _ := connectTo(t, s, a, "office")
	idB, _ := connectTo(t, s, b, "home")

	open := func(server string, id int) string {
		t.Helper()
		var u struct{ URL string }
		body := map[string]any{"server": server, "id": id, "address": "http://127.0.0.1:1/", "tab": "t1"}
		if code := call(t, "POST", s.URL()+"app/web/open", body, &u); code != 200 || u.URL == "" {
			t.Fatalf("web open %s/%d: %d %+v", server, id, code, u)
		}
		return u.URL
	}
	ua, ub := open(idA, 9), open(idB, 9)
	if ua == ub {
		t.Fatal("resource 9 of two servers is two proxies, on two addresses")
	}
	if open(idA, 9) != ua {
		t.Fatal("the same resource of the same server keeps its proxy")
	}
	s.web.mu.Lock()
	n := len(s.web.open)
	s.web.mu.Unlock()
	if n != 2 {
		t.Fatalf("proxies: %d, want 2", n)
	}
	call(t, "POST", s.URL()+"app/disconnect", map[string]string{"id": idA}, nil)
	s.web.mu.Lock()
	_, hasA := s.web.open[webKey{idA, 9}]
	_, hasB := s.web.open[webKey{idB, 9}]
	s.web.mu.Unlock()
	if hasA || !hasB {
		t.Fatalf("closing the first server stops its proxy only: first %v, second %v", hasA, hasB)
	}
	var er struct{ Error string }
	if code := call(t, "POST", s.URL()+"app/web/open", map[string]any{"server": idA, "id": 9, "address": "http://127.0.0.1:1/"}, &er); code != http.StatusServiceUnavailable || er.Error != "not_connected" {
		t.Fatalf("a proxy through a closed server: %d %+v", code, er)
	}
}

// A transfer needs the servers it names to be open.
func TestATransferNamesOpenServers(t *testing.T) {
	s := newLocal(t)
	a := echoUpstream(t, "a")
	idA, _ := connectTo(t, s, a, "office")
	dir := t.TempDir()
	start := func(server string) int {
		return call(t, "POST", s.URL()+"app/xfer", map[string]any{
			"from": map[string]string{"kind": "local"}, "from_dir": dir,
			"to": map[string]string{"kind": "server", "id": "m1", "server": server}, "to_dir": "/tmp", "names": []string{"x"}, "csrf": "c"}, nil)
	}
	if code := start("nobody"); code != http.StatusServiceUnavailable {
		t.Fatalf("a server that is not open: %d", code)
	}
	if code := start(idA); code != 200 {
		t.Fatalf("an open server: %d", code)
	}
}

// The prefs of the interface keep the keys of several servers (the key of a server has its id before it).
func TestPrefsHoldSeveralServers(t *testing.T) {
	dir := t.TempDir()
	p := profiles.OpenPrefs(filepath.Join(dir, "prefs.json"))
	in := map[string]string{}
	for i := 0; i < 8; i++ {
		id := strings.Repeat(strconv.Itoa(i), 16)
		for j := 0; j < 10; j++ {
			in[id+":linager.some.setting."+strconv.Itoa(j)] = "1"
		}
	}
	if err := p.Merge(in); err != nil {
		t.Fatalf("80 keys of 8 servers: %v", err)
	}
	if len(p.All()) != 80 {
		t.Fatalf("kept %d", len(p.All()))
	}
}

// A download names its server in its path like every call does, and is fetched from that server, not from the current one.
func TestADownloadNamesItsServer(t *testing.T) {
	store, err := profiles.Open(filepath.Join(t.TempDir(), "profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "saved.txt")
	s, err := New(Options{Profiles: store, Version: "test", SaveFile: func(string) (string, bool, error) { return dest, true, nil }})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = s.Serve() }()
	t.Cleanup(s.Close)
	a, b := echoUpstream(t, "a"), echoUpstream(t, "b")
	idA, _ := connectTo(t, s, a, "office")
	connectTo(t, s, b, "home") // the current one is the second

	path := "api/servers/abc-1/files/download?path=%2Fetc"
	if code := call(t, "POST", s.URL()+"app/download", map[string]string{"path": "s/" + idA + "/" + path, "name": "x"}, nil); code != 200 {
		t.Fatalf("download: %d", code)
	}
	if got, _ := os.ReadFile(dest); !strings.Contains(string(got), `"who":"a"`) {
		t.Fatalf("the file came from the wrong server: %s", got)
	}
	if code := call(t, "POST", s.URL()+"app/download", map[string]string{"path": "s/ffffffffffffffff/" + path, "name": "x"}, nil); code != http.StatusServiceUnavailable {
		t.Fatalf("a server that is not open: %d", code)
	}
	if code := call(t, "POST", s.URL()+"app/download", map[string]string{"path": "s/" + idA + "/api/users", "name": "x"}, nil); code != http.StatusBadRequest {
		t.Fatalf("only the paths of a download: %d", code)
	}
}

// The server says who it is; the same server found under another address is told, and merging keeps the old profile at the new address.
func TestAServerKnownUnderTwoAddressesIsMerged(t *testing.T) {
	s := newLocal(t)
	a, b := echoUpstream(t, "a"), echoUpstream(t, "b")
	idA, _ := connectTo(t, s, a, "office")
	var got struct {
		DuplicateOf string `json:"duplicate_of"`
		State       struct {
			Profiles []struct {
				ID         string
				ServerID   string `json:"server_id"`
				ServerName string `json:"server_name"`
			}
		}
	}
	id := map[string]string{"id": "srv-1", "name": "Office"}
	if code := call(t, "POST", s.URL()+"app/identity", id, &got); code != 200 || got.DuplicateOf != "" || got.State.Profiles[0].ServerName != "Office" {
		t.Fatalf("identity: %d %+v", code, got)
	}
	idB, _ := connectTo(t, s, b, "office-ddns")
	if code := call(t, "POST", s.URL()+"app/identity", id, &got); code != 200 || got.DuplicateOf != idA {
		t.Fatalf("the same server under another address: %d %+v", code, got)
	}
	// a background open does not change the current server, and does not make it the last used
	call(t, "POST", s.URL()+"app/disconnect", map[string]string{"id": idA}, nil)
	var st multiState
	if code := call(t, "POST", s.URL()+"app/use", map[string]any{"id": idA, "background": true}, &st); code != 200 || st.Profile.ID != idB || !st.open(idA) || !st.open(idB) {
		t.Fatalf("background: %d %+v", code, st)
	}
	var last struct{ Last string }
	if call(t, "GET", s.URL()+"app/state", nil, &last); last.Last != idB {
		t.Fatalf("the last used is still the second: %q", last.Last)
	}
	if code := call(t, "POST", s.URL()+"app/merge", map[string]string{"keep": idA, "drop": idB}, &st); code != 200 || len(st.Profiles) != 1 || st.Profile.ID != idA || st.Profile.Address != strings.TrimPrefix(b.URL, "https://") || !st.open(idA) {
		t.Fatalf("merge: %d %+v", code, st)
	}
	var e echo
	if code := call(t, "GET", s.URL()+"s/"+idA+"/api/me", nil, &e); code != 200 || e.Who != "b" {
		t.Fatalf("the old profile talks to the new address: %d %+v", code, e)
	}
	if code := call(t, "POST", s.URL()+"app/merge", map[string]string{"keep": idA, "drop": idB}, nil); code != http.StatusNotFound {
		t.Fatalf("merging what is gone: %d", code)
	}
}

// Opening a server that is open already does not close it: its sign-in and its connection go on, and it only becomes the current one.
func TestUseOfAnOpenServerKeepsItsConnection(t *testing.T) {
	s := newLocal(t)
	a, b := echoUpstream(t, "a"), echoUpstream(t, "b")
	idA, _ := connectTo(t, s, a, "office")
	connectTo(t, s, b, "home")
	call(t, "POST", s.URL()+"s/"+idA+"/api/login", nil, nil)
	before := s.connOf(idA)
	var st multiState
	if code := call(t, "POST", s.URL()+"app/use", map[string]string{"id": idA}, &st); code != 200 || st.Profile.ID != idA {
		t.Fatalf("use: %d %+v", code, st)
	}
	if s.connOf(idA) != before {
		t.Fatal("the connection was replaced: the sign-in would be lost")
	}
	var e echo
	if code := call(t, "GET", s.URL()+"s/"+idA+"/api/me", nil, &e); code != 200 || e.Cookie != "linager_session=tok-a" {
		t.Fatalf("the sign-in goes on: %d %+v", code, e)
	}
}

// The servers stand in the order the person gave them, whoever was used last; the order is kept.
func TestTheOrderOfTheServersIsKept(t *testing.T) {
	s := newLocal(t)
	a, b, c := echoUpstream(t, "a"), echoUpstream(t, "b"), echoUpstream(t, "c")
	idA, _ := connectTo(t, s, a, "one")
	idB, _ := connectTo(t, s, b, "two")
	idC, _ := connectTo(t, s, c, "three")
	var st struct {
		Last     string
		Profiles []struct{ ID string }
	}
	ids := func() []string {
		var out []string
		for _, p := range st.Profiles {
			out = append(out, p.ID)
		}
		return out
	}
	call(t, "GET", s.URL()+"app/state", nil, &st)
	if got := ids(); len(got) != 3 || got[0] != idA || got[1] != idB || got[2] != idC || st.Last != idC {
		t.Fatalf("in the order they were added, the last used apart: %v last %s", got, st.Last)
	}
	if code := call(t, "POST", s.URL()+"app/order", map[string]any{"ids": []string{idC, idA, "nobody"}}, &st); code != 200 {
		t.Fatalf("order: %d", code)
	}
	if got := ids(); got[0] != idC || got[1] != idA || got[2] != idB {
		t.Fatalf("the named first, the rest after them: %v", got)
	}
	call(t, "POST", s.URL()+"app/use", map[string]string{"id": idB}, &st)
	if got := ids(); got[0] != idC || got[2] != idB || st.Last != idB {
		t.Fatalf("using a server does not move it: %v last %s", got, st.Last)
	}
	if open := s.OpenProfiles(); len(open) != 3 || open[0] != idC {
		t.Fatalf("the open ones in the same order: %v", open)
	}
}
