package agent

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDropClean(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		win      bool
	}{
		{"report.pdf", "report.pdf", true},
		{"  a.txt  ", "a.txt", true},
		{"отчёт за ноябрь.pdf", "отчёт за ноябрь.pdf", true},
		{`a:b?.txt`, "a_b_.txt", true},
		{`a:b?.txt`, `a:b?.txt`, false}, // a colon is a name on a Mac or Linux
		{"a/b", "a_b", false},
		{`a\b`, "a_b", false},
		{"name. .", "name", true},
		{"..", "", true},
		{".", "", false},
		{"", "", false},
		{"CON", "_CON", true},
		{"nul.txt", "_nul.txt", true},
		{"console.txt", "console.txt", true},
		{"CON", "CON", false},
		{"...", "", true},
	} {
		if got := dropClean(tc.in, tc.win); got != tc.want {
			t.Errorf("dropClean(%q, win=%v) = %q, want %q", tc.in, tc.win, got, tc.want)
		}
	}
	long := make([]byte, 300)
	for i := range long {
		long[i] = 'a'
	}
	if dropClean(string(long), false) != "" {
		t.Error("a name of 300 bytes is refused")
	}
}

func TestDropSegments(t *testing.T) {
	got, err := dropSegments("photos/2026/a.jpg", false)
	if err != nil || len(got) != 3 || got[2] != "a.jpg" {
		t.Fatalf("%v %v", got, err)
	}
	for _, bad := range []string{"", "..", "a/../b", "a//b", "./a", "a/.", "/a", " /a", "a/ /b"} {
		if _, err := dropSegments(bad, false); err == nil {
			t.Errorf("%q is accepted", bad)
		}
	}
	deep := ""
	for i := 0; i < dropMaxDepth+1; i++ {
		deep += "d/"
	}
	if _, err := dropSegments(deep+"f", false); err == nil {
		t.Error("a path that is too deep is accepted")
	}
}

func TestDropNumbered(t *testing.T) {
	for in, want := range map[string]string{"report.pdf": "report (3).pdf", "archive.tar.gz": "archive.tar (3).gz", ".profile": ".profile (3)", "noext": "noext (3)"} {
		if got := dropNumbered(in, 3); got != want {
			t.Errorf("dropNumbered(%q) = %q, want %q", in, got, want)
		}
	}
}

// A file never replaces another: the name gets a number instead.
func TestDropCreateKeepsWhatIsThere(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"a (1).txt", "a (2).txt"} {
		f, name, err := dropCreate(dir, "a.txt", nil)
		if err != nil || name != want {
			t.Fatalf("name %q, want %q (%v)", name, want, err)
		}
		_ = f.Close()
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(b) != "mine" { //nolint:gosec // a file of the test
		t.Errorf("the file that was there was changed: %q", b)
	}
}

// The files of a folder that was renamed all go into the renamed one, and the entries at the top are told apart.
func TestDropBatchFolder(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "photos"), 0o750); err != nil {
		t.Fatal(err)
	}
	b := &dropBatches{m: map[string]dropBatch{}}
	var adopted []string
	adopt := func(p string, _ bool) { adopted = append(adopted, p) }
	_, res, err := b.open("batch-1", base, []string{"photos"}, true, adopt)
	if err != nil || res.Name != "photos (1)" || !res.Renamed || !res.Dir {
		t.Fatalf("the folder: %+v %v", res, err)
	}
	if _, _, err := b.open("batch-1", base, []string{"photos", "2026"}, true, adopt); err != nil {
		t.Fatal(err)
	}
	f, res, err := b.open("batch-1", base, []string{"photos", "2026", "a.jpg"}, false, adopt)
	if err != nil || f == nil || res.Name != "photos (1)" {
		t.Fatalf("the file: %+v %v", res, err)
	}
	_ = f.Close()
	if _, err := os.Stat(filepath.Join(base, "photos (1)", "2026", "a.jpg")); err != nil {
		t.Errorf("the file is not in the renamed folder: %v", err)
	}
	if entries, _ := os.ReadDir(filepath.Join(base, "photos")); len(entries) != 0 {
		t.Error("something went into the folder that was there before")
	}
	if len(adopted) != 3 {
		t.Errorf("the folders and the file are given to the person: %v", adopted)
	}
	// another drop of the same folder is another folder
	_, res, err = b.open("batch-2", base, []string{"photos"}, true, nil)
	if err != nil || res.Name != "photos (2)" {
		t.Fatalf("a second drop: %+v %v", res, err)
	}
	// a drop of a folder needs its batch
	if _, _, err := b.open("", base, []string{"x", "y"}, false, nil); err == nil {
		t.Error("a file in a folder without a batch is accepted")
	}
}

func TestDropStream(t *testing.T) {
	desk := filepath.Join(t.TempDir(), "Desktop") // does not exist yet: the agent makes it
	old := resolveDrop
	resolveDrop = func(string) (dropPlace, error) {
		return dropPlace{User: "ACME\\ivan", Dirs: map[string]string{"desk": desk}}, nil
	}
	t.Cleanup(func() { resolveDrop = old })

	run := func(params map[string]any, chunks ...[]byte) (dropResult, error) {
		raw, _ := json.Marshal(params)
		in := make(chan []byte, len(chunks)+1)
		for _, c := range chunks {
			in <- c
		}
		in <- []byte{}
		var out []byte
		err := assistDropStream(context.Background(), raw, &StreamIO{In: in, Out: func(b []byte) error { out = append(out, b...); return nil }})
		var res dropResult
		if err == nil {
			err = json.Unmarshal(out, &res)
		}
		return res, err
	}
	res, err := run(map[string]any{"session": "console", "folder": "desk", "path": "a.txt"}, []byte("hel"), []byte("lo"))
	if err != nil || res.Name != "a.txt" || res.Bytes != 5 || res.User != "ACME\\ivan" || res.Renamed {
		t.Fatalf("first: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(filepath.Join(desk, "a.txt")); string(b) != "hello" { //nolint:gosec // a file of the test
		t.Errorf("content %q", b)
	}
	res, err = run(map[string]any{"session": "console", "folder": "desk", "path": "a.txt"}, []byte("x"))
	if err != nil || res.Name != "a (1).txt" || !res.Renamed {
		t.Fatalf("second: %+v %v", res, err)
	}
	// what the panel must not be able to ask for
	for _, bad := range []map[string]any{
		{"folder": "desk", "path": "../x"},
		{"folder": "desk", "path": "/etc/passwd"},
		{"folder": "etc", "path": "a"},
		{"folder": "docs", "path": "a"}, // the person has no such folder here
		{"folder": "desk", "path": ""},
	} {
		if _, err := run(bad); err == nil {
			t.Errorf("%v is accepted", bad)
		}
	}
	if entries, _ := os.ReadDir(filepath.Dir(desk)); len(entries) != 1 {
		t.Errorf("something was written outside the folder: %v", entries)
	}
	// a transfer that is cut leaves no half file
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	raw, _ := json.Marshal(map[string]any{"folder": "desk", "path": "cut.bin"})
	in := make(chan []byte)
	if err := assistDropStream(cancelled, raw, &StreamIO{In: in, Out: func([]byte) error { return nil }}); err == nil {
		t.Error("a cancelled transfer ends well")
	}
	if _, err := os.Stat(filepath.Join(desk, "cut.bin")); err == nil {
		t.Error("a half file is left")
	}
}

func TestDropDirsCmd(t *testing.T) {
	old := resolveDrop
	t.Cleanup(func() { resolveDrop = old })
	resolveDrop = func(string) (dropPlace, error) { return dropPlace{}, errDropNobody }
	got, err := assistDropDirsCmd(context.Background(), json.RawMessage(`{"session":"console"}`), false)
	if m, ok := got.(map[string]any); err != nil || !ok || m["ok"] != false || m["reason"] != "nobody" {
		t.Errorf("nobody: %v %v", got, err)
	}
	resolveDrop = func(string) (dropPlace, error) {
		return dropPlace{User: "u", Dirs: map[string]string{"down": "/d", "desk": "/s"}}, nil
	}
	got, _ = assistDropDirsCmd(context.Background(), json.RawMessage(`{}`), false)
	m := got.(map[string]any)
	dirs := m["dirs"].([]map[string]string)
	if m["ok"] != true || m["user"] != "u" || len(dirs) != 2 || dirs[0]["id"] != "desk" || dirs[1]["id"] != "down" {
		t.Errorf("dirs: %v", got)
	}
}
