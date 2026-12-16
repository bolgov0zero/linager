package xfer

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// memFS is a side that lives in memory: folders end with a slash in the map.
type memFS struct {
	mu    sync.Mutex
	files map[string][]byte
	dirs  map[string]bool
	// slow makes every read stop on the gate, so that a test can cancel in the middle of a file
	gate chan struct{}
}

func newMem() *memFS { return &memFS{files: map[string][]byte{}, dirs: map[string]bool{"/": true}} }

func (m *memFS) put(p, body string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.files[p] = []byte(body)
	for d := filepath.ToSlash(filepath.Dir(p)); d != "/" && d != "."; d = filepath.ToSlash(filepath.Dir(d)) {
		m.dirs[d] = true
	}
}

func (m *memFS) Join(dir, name string) string {
	d := strings.TrimRight(dir, "/")
	if name == "" {
		if d == "" {
			return "/"
		}
		return d
	}
	return d + "/" + name
}

func (m *memFS) List(_ context.Context, dir string) ([]Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	d := strings.TrimRight(dir, "/")
	if dir != "/" && !m.dirs[d] {
		return nil, errors.New("no such folder")
	}
	var out []Entry
	for p, b := range m.files {
		if filepath.ToSlash(filepath.Dir(p)) == filepath.ToSlash(filepath.Clean("/"+d)) {
			out = append(out, Entry{Name: filepath.Base(p), Size: int64(len(b)), MTime: 100})
		}
	}
	for p := range m.dirs {
		if p != "/" && filepath.ToSlash(filepath.Dir(p)) == filepath.ToSlash(filepath.Clean("/"+d)) {
			out = append(out, Entry{Name: filepath.Base(p), Dir: true})
		}
	}
	return out, nil
}

func (m *memFS) Mkdir(_ context.Context, p string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dirs[p] = true
	return nil
}

func (m *memFS) Open(_ context.Context, p string) (io.ReadCloser, error) {
	m.mu.Lock()
	b, ok := m.files[p]
	m.mu.Unlock()
	if !ok {
		return nil, errors.New("no such file")
	}
	var r io.Reader = bytes.NewReader(b)
	if m.gate != nil {
		r = &gated{r: r, gate: m.gate}
	}
	return io.NopCloser(r), nil
}

// gated lets one chunk through and then waits for the gate.
type gated struct {
	r    io.Reader
	gate chan struct{}
	read bool
}

func (g *gated) Read(p []byte) (int, error) {
	if g.read {
		<-g.gate
	}
	g.read = true
	if len(p) > 4 {
		p = p[:4]
	}
	return g.r.Read(p)
}

func (m *memFS) Create(_ context.Context, p string, r io.Reader, _ int64) error {
	b, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.files[p] = b
	m.mu.Unlock()
	return nil
}

func (m *memFS) names() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for p, b := range m.files {
		out = append(out, p+"="+string(b))
	}
	sort.Strings(out)
	return out
}

func engineOf(a, b *memFS) *Engine {
	return New(Env{
		Local: a,
		Server: func(_, id, _ string) FS {
			if id == "b" {
				return b
			}
			return a
		},
	})
}

func req(names ...string) Request {
	return Request{From: Endpoint{Kind: "local"}, FromDir: "/src", To: Endpoint{Kind: "server", ID: "b"}, ToDir: "/dst", Names: names}
}

func TestCopiesFilesAndFolders(t *testing.T) {
	a, b := newMem(), newMem()
	a.put("/src/one.txt", "1")
	a.put("/src/dir/two.txt", "22")
	a.put("/src/dir/sub/three.txt", "333")
	b.dirs["/dst"] = true
	e := engineOf(a, b)
	s, err := e.Start(req("one.txt", "dir"))
	if err != nil {
		t.Fatal(err)
	}
	got := e.Wait(s.ID)
	if got.State != StateDone || got.Files != 3 || got.FilesDone != 3 || got.Total != 6 || got.Done != 6 {
		t.Fatalf("%+v", got)
	}
	want := []string{"/dst/dir/sub/three.txt=333", "/dst/dir/two.txt=22", "/dst/one.txt=1"}
	if g := b.names(); strings.Join(g, ",") != strings.Join(want, ",") {
		t.Fatalf("copied: %v", g)
	}
	if len(a.names()) != 3 {
		t.Fatalf("a copy leaves the source: %v", a.names())
	}
	if got.Title != "one.txt +1" {
		t.Fatalf("title: %q", got.Title)
	}
}

func TestAConflictAsksAndTheAnswerIsKept(t *testing.T) {
	a, b := newMem(), newMem()
	a.put("/src/a.txt", "new-a")
	a.put("/src/b.txt", "new-b")
	a.put("/src/c.txt", "new-c")
	b.put("/dst/a.txt", "old-a")
	b.put("/dst/b.txt", "old-b")
	b.put("/dst/c.txt", "old-c")
	e := engineOf(a, b)
	s, err := e.Start(req("a.txt", "b.txt", "c.txt"))
	if err != nil {
		t.Fatal(err)
	}
	wait := func(name string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			for _, x := range e.List() {
				if x.State == StateWaiting && x.Conflict != nil && x.Conflict.Name == name {
					if x.Conflict.Src.Size != 5 || x.Conflict.Dst.Size != 5 {
						t.Fatalf("both sides are described: %+v", x.Conflict)
					}
					return
				}
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("no question about %s", name)
	}
	wait("a.txt")
	if err := e.Resolve(s.ID, PolicyReplace, false); err != nil { // replace this one only
		t.Fatal(err)
	}
	wait("b.txt")
	if err := e.Resolve(s.ID, PolicySkip, true); err != nil { // skip this one and the rest
		t.Fatal(err)
	}
	got := e.Wait(s.ID)
	if got.State != StateDone || got.Skipped != 2 {
		t.Fatalf("%+v", got)
	}
	want := []string{"/dst/a.txt=new-a", "/dst/b.txt=old-b", "/dst/c.txt=old-c"}
	if g := b.names(); strings.Join(g, ",") != strings.Join(want, ",") {
		t.Fatalf("after the answers: %v", g)
	}
}

func TestPoliciesWithoutAsking(t *testing.T) {
	for _, tc := range []struct {
		policy string
		want   []string
	}{
		{PolicyReplace, []string{"/dst/f.txt=new"}},
		{PolicySkip, []string{"/dst/f.txt=old"}},
		{PolicyBoth, []string{"/dst/f (2).txt=new", "/dst/f.txt=old"}},
	} {
		a, b := newMem(), newMem()
		a.put("/src/f.txt", "new")
		b.put("/dst/f.txt", "old")
		e := engineOf(a, b)
		r := req("f.txt")
		r.Policy = tc.policy
		s, _ := e.Start(r)
		if got := e.Wait(s.ID); got.State != StateDone {
			t.Fatalf("%s: %+v", tc.policy, got)
		}
		if g := b.names(); strings.Join(g, ",") != strings.Join(tc.want, ",") {
			t.Errorf("%s: %v, want %v", tc.policy, g, tc.want)
		}
	}
}

func TestACancelStopsTheJob(t *testing.T) {
	a, b := newMem(), newMem()
	a.put("/src/big.bin", strings.Repeat("x", 4000))
	a.gate = make(chan struct{})
	e := engineOf(a, b)
	s, _ := e.Start(req("big.bin"))
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if x := e.List()[0]; x.Done > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !e.Cancel(s.ID) {
		t.Fatal("the job is there")
	}
	close(a.gate)
	got := e.Wait(s.ID)
	if got.State != StateCancelled {
		t.Fatalf("%+v", got)
	}
	if len(b.names()) != 0 {
		t.Fatalf("nothing is left at the destination: %v", b.names())
	}
	// a job that is over is forgotten by a second cancel
	if !e.Cancel(s.ID) || len(e.List()) != 0 {
		t.Fatalf("a finished job is removed: %v", e.List())
	}
}

func TestRefusals(t *testing.T) {
	a, b := newMem(), newMem()
	a.put("/src/f.txt", "1")
	a.put("/src/d/x.txt", "1")
	e := engineOf(a, b)
	for name, r := range map[string]Request{
		"nothing":     {From: Endpoint{Kind: "local"}, To: Endpoint{Kind: "server", ID: "b"}},
		"a path name": req("a/b"),
		"dot dot":     req(".."),
		"policy":      func() Request { x := req("f.txt"); x.Policy = "oops"; return x }(),
		"side":        {From: Endpoint{Kind: "x"}, To: Endpoint{Kind: "local"}, Names: []string{"f"}},
		"same folder": {From: Endpoint{Kind: "local"}, FromDir: "/src", To: Endpoint{Kind: "local"}, ToDir: "/src/", Names: []string{"f.txt"}},
	} {
		if _, err := e.Start(r); err == nil {
			t.Errorf("%s: should be refused", name)
		}
	}
	// a folder into itself
	r := Request{From: Endpoint{Kind: "local"}, FromDir: "/src", To: Endpoint{Kind: "local"}, ToDir: "/src/d/inner", Names: []string{"d"}}
	s, err := e.Start(r)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Wait(s.ID); got.State != StateFailed || !strings.Contains(got.Error, "itself") {
		t.Fatalf("%+v", got)
	}
	// a name that is not in the folder
	s, _ = e.Start(req("ghost.txt"))
	if got := e.Wait(s.ID); got.State != StateFailed {
		t.Fatalf("%+v", got)
	}
}

func TestServerToServerUsesTheRelay(t *testing.T) {
	a, b := newMem(), newMem()
	a.put("/src/f.txt", "payload")
	var calls []string
	e := New(Env{
		Server: func(_, id, _ string) FS {
			if id == "b" {
				return b
			}
			return a
		},
		Relay: func(_ context.Context, _, csrf, fromID, from, toID, to string, size int64) error {
			calls = append(calls, fmt.Sprintf("%s %s:%s>%s:%s %d", csrf, fromID, from, toID, to, size))
			return nil
		},
	})
	r := Request{From: Endpoint{Kind: "server", ID: "a"}, FromDir: "/src", To: Endpoint{Kind: "server", ID: "b"}, ToDir: "/dst", Names: []string{"f.txt"}, CSRF: "tok"}
	s, err := e.Start(r)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Wait(s.ID); got.State != StateDone || got.Done != 7 {
		t.Fatalf("%+v", got)
	}
	if len(calls) != 1 || calls[0] != "tok a:/src/f.txt>b:/dst/f.txt 7" {
		t.Fatalf("the relay: %v", calls)
	}
	if len(b.names()) != 0 {
		t.Fatal("the file did not pass through this computer")
	}
}

// Machines of different Linager servers: the file passes through this computer (no relay), and each side uses the sign-in of its own server.
func TestBetweenTwoLinagerServersTheFileGoesThroughThisComputer(t *testing.T) {
	a, b := newMem(), newMem()
	a.put("/src/f.txt", "payload")
	var asked []string
	relayed := false
	e := New(Env{
		Server: func(server, id, csrf string) FS {
			asked = append(asked, server+"/"+id+"/"+csrf)
			if server == "two" {
				return b
			}
			return a
		},
		Relay: func(context.Context, string, string, string, string, string, string, int64) error {
			relayed = true
			return nil
		},
	})
	r := Request{From: Endpoint{Kind: "server", Server: "one", ID: "m1", CSRF: "tok1"}, FromDir: "/src", To: Endpoint{Kind: "server", Server: "two", ID: "m2", CSRF: "tok2"}, ToDir: "/dst", Names: []string{"f.txt"}}
	s, err := e.Start(r)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Wait(s.ID); got.State != StateDone || got.Done != 7 {
		t.Fatalf("%+v", got)
	}
	if relayed {
		t.Fatal("a relay between two Linager servers does not exist")
	}
	if len(b.names()) != 1 {
		t.Fatalf("the file did not arrive: %v", b.names())
	}
	if len(asked) < 2 || asked[0] != "one/m1/tok1" || asked[1] != "two/m2/tok2" {
		t.Fatalf("the sides: %v", asked)
	}
	// the job says which machines it is of, for the windows to show their own ones, and carries no token
	if len(s.Ends) != 2 || s.Ends[0] != (End{ID: "m1", Server: "one"}) || s.Ends[1] != (End{ID: "m2", Server: "two"}) {
		t.Fatalf("the ends: %+v", s.Ends)
	}
}

// The real disk: a folder tree goes over, a file that is there is replaced whole, and a cancelled copy leaves no half of a file.
func TestLocalDisk(t *testing.T) {
	root := t.TempDir()
	src, dst := filepath.Join(root, "src"), filepath.Join(root, "dst")
	for _, d := range []string{filepath.Join(src, "d", "e"), dst} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_ = os.WriteFile(filepath.Join(src, "a.txt"), []byte("aaa"), 0o644)
	_ = os.WriteFile(filepath.Join(src, "d", "e", "b.txt"), []byte("bbbb"), 0o644)
	_ = os.WriteFile(filepath.Join(dst, "a.txt"), []byte("old"), 0o644)
	l := Local{}
	e := New(Env{Local: l})
	r := Request{From: Endpoint{Kind: "local"}, FromDir: src, To: Endpoint{Kind: "local"}, ToDir: dst, Names: []string{"a.txt", "d"}, Policy: PolicyReplace}
	s, err := e.Start(r)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Wait(s.ID); got.State != StateDone {
		t.Fatalf("%+v", got)
	}
	for p, want := range map[string]string{filepath.Join(dst, "a.txt"): "aaa", filepath.Join(dst, "d", "e", "b.txt"): "bbbb"} {
		if b, err := os.ReadFile(p); err != nil || string(b) != want {
			t.Fatalf("%s: %q %v", p, b, err)
		}
	}
	ents, _ := os.ReadDir(dst)
	for _, x := range ents {
		if strings.HasSuffix(x.Name(), ".linager-part") {
			t.Fatalf("a temporary file is left: %s", x.Name())
		}
	}
	// a broken read leaves nothing under the real name
	if err := l.Create(context.Background(), filepath.Join(dst, "broken.bin"), io.MultiReader(strings.NewReader("half"), errReader{}), -1); err == nil {
		t.Fatal("the error is returned")
	}
	if _, err := os.Stat(filepath.Join(dst, "broken.bin")); err == nil {
		t.Fatal("no half of a file")
	}
	if _, err := os.Stat(filepath.Join(dst, "broken.bin.linager-part")); err == nil {
		t.Fatal("the temporary file is removed")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("the link broke") }

// doer is the Linager server for the tests: a handler behind a client.
type doer struct{ h http.Handler }

func (d doer) Do(ctx context.Context, method, pathQuery string, body io.Reader, size int64, header http.Header) (*http.Response, error) {
	req := httptest.NewRequest(method, pathQuery, body).WithContext(ctx)
	for k, v := range header {
		req.Header[k] = v
	}
	if size >= 0 {
		req.ContentLength = size
	}
	rec := httptest.NewRecorder()
	d.h.ServeHTTP(rec, req)
	return rec.Result(), nil
}

// The files of a server are reached through the API of the Linager server: the paths, the token and the answers are what the server has.
func TestServerSide(t *testing.T) {
	var seen []string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/servers/{id}/files", func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, "list "+r.URL.Query().Get("path"))
		_, _ = w.Write([]byte(`{"path":"/p","entries":[{"name":"d","type":"dir","size":4096,"mtime":5},{"name":"f.txt","type":"file","size":3,"mtime":7},{"name":"l","type":"link","size":0,"mtime":1}]}`))
	})
	mux.HandleFunc("POST /api/servers/{id}/files/mkdir", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		seen = append(seen, "mkdir "+string(b)+" csrf="+r.Header.Get("X-CSRF-Token")+" "+r.Header.Get("Content-Type"))
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("GET /api/servers/{id}/files/download", func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, "download "+r.URL.Query().Get("path"))
		_, _ = w.Write([]byte("abc"))
	})
	mux.HandleFunc("POST /api/servers/{id}/files/upload", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		seen = append(seen, fmt.Sprintf("upload %s %q len=%d csrf=%s", r.URL.Query().Get("path"), b, r.ContentLength, r.Header.Get("X-CSRF-Token")))
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("POST /api/servers/{id}/files/fail", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"error":"forbidden"}`))
	})
	s := Server{D: doer{mux}, ID: "srv 1", CSRF: "tok"}
	ctx := context.Background()
	ents, err := s.List(ctx, "/a b")
	if err != nil || len(ents) != 2 || !ents[0].Dir || ents[1].Name != "f.txt" || ents[1].Size != 3 { // the link is left out
		t.Fatalf("list: %+v %v", ents, err)
	}
	if err := s.Mkdir(ctx, "/x/y"); err != nil {
		t.Fatal(err)
	}
	rc, err := s.Open(ctx, "/x/f.txt")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := io.ReadAll(rc); string(b) != "abc" {
		t.Fatalf("download: %q", b)
	}
	_ = rc.Close()
	if err := s.Create(ctx, "/x/g.txt", strings.NewReader("hello"), 5); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, "/x/big", strings.NewReader(""), MaxUpload+1); err == nil {
		t.Fatal("a file over the limit is refused before it is sent")
	}
	want := []string{"list /a b", `mkdir {"path":"/x/y"} csrf=tok application/json`, "download /x/f.txt", `upload /x/g.txt "hello" len=5 csrf=tok`}
	if strings.Join(seen, "|") != strings.Join(want, "|") {
		t.Fatalf("the requests: %q", seen)
	}
	if got := (Server{D: doer{mux}, ID: "s"}).Join("/", "a"); got != "/a" {
		t.Fatalf("join at the root: %q", got)
	}
	if got := s.Join("/C:/Users/", "x"); got != "/C:/Users/x" {
		t.Fatalf("join: %q", got)
	}
	// an answer with an error gives the code of the server
	resp, _ := s.D.Do(ctx, http.MethodPost, "/api/servers/s/files/fail", nil, 0, nil)
	if err := apiError(resp); err == nil || err.Error() != "forbidden" {
		t.Fatalf("the code of the server: %v", err)
	}
}
