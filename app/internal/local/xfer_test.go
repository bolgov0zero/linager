package local

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The disk of this computer is listed for the panel, only by an absolute path, and the files move through the engine.
func TestFilePanelsAndTransfers(t *testing.T) {
	s, _, _ := start(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src", "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(root, "src", "a.txt"), []byte("hello"), 0o644)
	_ = os.WriteFile(filepath.Join(root, "src", "d", "b.txt"), []byte("bb"), 0o644)
	if err := os.Mkdir(filepath.Join(root, "dst"), 0o755); err != nil {
		t.Fatal(err)
	}

	var home struct {
		Home  string   `json:"home"`
		Roots []string `json:"roots"`
		Sep   string   `json:"sep"`
	}
	if c := call(t, "GET", s.URL()+"app/fs/home", nil, &home); c != 200 || home.Home == "" || len(home.Roots) == 0 || home.Sep == "" {
		t.Fatalf("home: %d %+v", c, home)
	}
	var list struct {
		Path    string `json:"path"`
		Parent  string `json:"parent"`
		Entries []struct {
			Name string `json:"name"`
			Dir  bool   `json:"dir"`
			Size int64  `json:"size"`
		} `json:"entries"`
	}
	if c := call(t, "GET", s.URL()+"app/fs/list?path="+filepath.Join(root, "src"), nil, &list); c != 200 || len(list.Entries) != 2 || list.Parent != root {
		t.Fatalf("list: %d %+v", c, list)
	}
	for _, bad := range []string{"", "relative/path", "../x"} {
		if c := call(t, "GET", s.URL()+"app/fs/list?path="+bad, nil, nil); c != 400 {
			t.Errorf("the path %q: %d, want 400", bad, c)
		}
	}
	if c := call(t, "GET", s.URL()+"app/fs/list?path="+filepath.Join(root, "ghost"), nil, nil); c != 404 {
		t.Errorf("a folder that is not there: %d", c)
	}
	if c := call(t, "POST", s.URL()+"app/fs/mkdir", map[string]string{"path": filepath.Join(root, "dst", "new")}, nil); c != 200 {
		t.Fatalf("mkdir: %d", c)
	}
	if c := call(t, "POST", s.URL()+"app/fs/mkdir", map[string]string{"path": "relative"}, nil); c != 400 {
		t.Errorf("mkdir of a relative path: %d", c)
	}

	// local to local through the engine
	var snap struct {
		ID    int    `json:"id"`
		State string `json:"state"`
	}
	req := map[string]any{"from": map[string]string{"kind": "local"}, "from_dir": filepath.Join(root, "src"), "to": map[string]string{"kind": "local"}, "to_dir": filepath.Join(root, "dst"), "names": []string{"a.txt", "d"}, "policy": "replace"}
	if c := call(t, "POST", s.URL()+"app/xfer", req, &snap); c != 200 || snap.ID == 0 {
		t.Fatalf("start: %d %+v", c, snap)
	}
	var jobs struct {
		Jobs []struct {
			ID        int    `json:"id"`
			State     string `json:"state"`
			FilesDone int    `json:"files_done"`
		} `json:"jobs"`
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		call(t, "GET", s.URL()+"app/xfer", nil, &jobs)
		if len(jobs.Jobs) == 1 && jobs.Jobs[0].State == "done" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(jobs.Jobs) != 1 || jobs.Jobs[0].State != "done" || jobs.Jobs[0].FilesDone != 2 {
		t.Fatalf("jobs: %+v", jobs)
	}
	if b, err := os.ReadFile(filepath.Join(root, "dst", "d", "b.txt")); err != nil || string(b) != "bb" {
		t.Fatalf("the file is there: %q %v", b, err)
	}
	if c := call(t, "POST", s.URL()+"app/xfer/"+itoa(snap.ID)+"/resolve", map[string]any{"action": "skip"}, nil); c != 409 {
		t.Errorf("a job that does not wait: %d, want 409", c)
	}
	if c := call(t, "DELETE", s.URL()+"app/xfer/"+itoa(snap.ID), nil, nil); c != 200 {
		t.Errorf("forget a finished job: %d", c)
	}
	if c := call(t, "DELETE", s.URL()+"app/xfer/"+itoa(snap.ID), nil, nil); c != 404 {
		t.Errorf("a job that is gone: %d", c)
	}

	// refusals: a relative folder, a server side with no connection, a name with a slash
	bad := map[string]any{"from": map[string]string{"kind": "local"}, "from_dir": "rel", "to": map[string]string{"kind": "local"}, "to_dir": filepath.Join(root, "dst"), "names": []string{"a.txt"}}
	if c := call(t, "POST", s.URL()+"app/xfer", bad, nil); c != 400 {
		t.Errorf("a relative folder: %d", c)
	}
	srv := map[string]any{"from": map[string]string{"kind": "local"}, "from_dir": filepath.Join(root, "src"), "to": map[string]string{"kind": "server", "id": "x"}, "to_dir": "/tmp", "names": []string{"a.txt"}}
	if c := call(t, "POST", s.URL()+"app/xfer", srv, nil); c != 503 {
		t.Errorf("no connection to a server: %d, want 503", c)
	}
	slash := map[string]any{"from": map[string]string{"kind": "local"}, "from_dir": filepath.Join(root, "src"), "to": map[string]string{"kind": "local"}, "to_dir": filepath.Join(root, "dst"), "names": []string{"../a.txt"}}
	if c := call(t, "POST", s.URL()+"app/xfer", slash, nil); c != 400 {
		t.Errorf("a name with a slash: %d", c)
	}
}

func itoa(n int) string {
	b := []byte{}
	if n == 0 {
		return "0"
	}
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// Files copied on a remote computer reach the application one by one and are put on the clipboard of the system when they are whole.
func TestClipboardFilesOfARemoteComputer(t *testing.T) {
	s, _, _ := start(t)
	var set [][]string
	s.o.SetClipboardFiles = func(p []string) error { set = append(set, p); return nil }
	var st struct {
		Token string `json:"token"`
	}
	if c := call(t, "POST", s.URL()+"app/clipfiles", nil, &st); c != 200 || st.Token == "" {
		t.Fatalf("start: %d %+v", c, st)
	}
	put := func(q, body string) int {
		t.Helper()
		req, _ := http.NewRequest("PUT", s.URL()+"app/clipfiles/"+st.Token+"?"+q, strings.NewReader(body))
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		return resp.StatusCode
	}
	if c := put("path=a.txt", "hello"); c != 200 {
		t.Fatalf("a file: %d", c)
	}
	if c := put("path=dir%5Csub%5Cb.txt", "bb"); c != 200 {
		t.Fatalf("a file in a folder: %d", c)
	}
	if c := put("path=empty&dir=1", ""); c != 200 {
		t.Fatalf("a folder: %d", c)
	}
	for _, bad := range []string{"path=../x", "path=%2Fetc%2Fpasswd", "path="} {
		if c := put(bad, "x"); c != 400 {
			t.Errorf("%s: %d, want 400", bad, c)
		}
	}
	var done struct {
		Names int `json:"names"`
	}
	if c := call(t, "POST", s.URL()+"app/clipfiles/"+st.Token+"/commit", nil, &done); c != 200 || done.Names != 3 || len(set) != 1 || len(set[0]) != 3 {
		t.Fatalf("commit: %d %+v %v", c, done, set)
	}
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(set[0][0]), "dir", "sub", "b.txt")); err != nil || string(b) != "bb" {
		t.Fatalf("a file in a folder is there: %q %v", b, err)
	}
	if c := call(t, "POST", s.URL()+"app/clipfiles/wrong/commit", nil, nil); c != 409 {
		t.Errorf("a wrong token: %d, want 409", c)
	}
}

// The files that the person copied on this computer are described to the page and fetched by their index; no other path can be fetched.
func TestClipboardFilesOfThisComputer(t *testing.T) {
	s, _, _ := start(t)
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "folder", "inner"), 0o700)
	_ = os.WriteFile(filepath.Join(root, "folder", "inner", "b.txt"), []byte("bbb"), 0o600)
	_ = os.WriteFile(filepath.Join(root, "a.txt"), []byte("hello"), 0o600)
	held := []string{filepath.Join(root, "a.txt"), filepath.Join(root, "folder")}
	s.o.ReadClipboardFiles = func() ([]string, error) { return held, nil }
	var got struct {
		ID    string `json:"id"`
		Total int64  `json:"total"`
		Items []struct {
			Path string `json:"path"`
			Size int64  `json:"size"`
			Dir  bool   `json:"dir"`
		} `json:"items"`
	}
	if c := call(t, "POST", s.URL()+"app/clipfiles/read", nil, &got); c != 200 || got.ID == "" || len(got.Items) != 4 || got.Total != 8 {
		t.Fatalf("read: %d %+v", c, got)
	}
	idx := map[string]int{}
	for i, it := range got.Items {
		idx[it.Path] = i
	}
	fetch := func(i int) (int, string) {
		resp, err := http.Get(s.URL() + "app/clipfiles/out/" + got.ID + "/" + itoa(i))
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(b)
	}
	if c, b := fetch(idx["folder/inner/b.txt"]); c != 200 || b != "bbb" {
		t.Fatalf("a file in a folder: %d %q", c, b)
	}
	if c, _ := fetch(idx["folder"]); c != 404 {
		t.Errorf("a folder has no bytes: %d", c)
	}
	if c, _ := fetch(99); c != 404 {
		t.Errorf("an index that is not there: %d", c)
	}
	resp, _ := http.Get(s.URL() + "app/clipfiles/out/wrong/0")
	_ = resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Errorf("a wrong id: %d", resp.StatusCode)
	}
	held = nil
	if c := call(t, "POST", s.URL()+"app/clipfiles/read", nil, &got); c != 200 || len(got.Items) != 0 {
		t.Fatalf("an empty clipboard: %d %+v", c, got)
	}
}
