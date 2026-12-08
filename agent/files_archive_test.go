//go:build !windows

package agent

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/text/encoding/charmap"

	"github.com/bolgov0zero/linager/internal/protocol"
)

func runArchive(t *testing.T, fn StreamFunc, params map[string]any) (archiveLine, error) {
	t.Helper()
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err = fn(context.Background(), raw, &StreamIO{Out: func(b []byte) error { out.Write(b); return nil }})
	var last archiveLine
	if lines := strings.Split(strings.TrimSpace(out.String()), "\n"); out.Len() > 0 {
		if err := json.Unmarshal([]byte(lines[len(lines)-1]), &last); err != nil {
			t.Fatal(err)
		}
	}
	return last, err
}

func put(t *testing.T, p, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func content(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p) //nolint:gosec // a file of the test
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// zipOf writes an archive with the given entries; a name ending in "/" is a folder.
func zipOf(t *testing.T, p string, entries ...[2]string) {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e[0], Method: zip.Deflate}
		h.NonUTF8 = true // the name goes as it is, without the flag
		f, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.Write([]byte(e[1]))
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	put(t, p, b.String())
}

func TestCompressAndExtract(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "site", "a.txt"), "alpha")
	put(t, filepath.Join(dir, "site", "sub", "b.txt"), "beta")
	if err := os.MkdirAll(filepath.Join(dir, "site", "empty"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/etc", filepath.Join(dir, "site", "link")); err != nil {
		t.Fatal(err)
	}
	res, err := runArchive(t, filesCompress, map[string]any{"dir": dir, "names": []string{"site"}, "name": "site"})
	if err != nil || !res.OK || res.Name != "site.zip" || res.Skipped != 1 || res.Total != 9 {
		t.Fatalf("compress: %+v %v", res, err)
	}
	if _, err := runArchive(t, filesCompress, map[string]any{"dir": dir, "names": []string{"site"}, "name": "site.zip"}); err == nil || err.Error() != protocol.ErrExists {
		t.Fatalf("an archive must not be replaced: %v", err)
	}
	// the folder "site" is there, so the new one gets a number
	res, err = runArchive(t, filesExtract, map[string]any{"path": filepath.Join(dir, "site.zip"), "into": "folder"})
	if err != nil || res.Name != "site (2)" {
		t.Fatalf("extract into a folder: %+v %v", res, err)
	}
	if content(t, filepath.Join(dir, "site (2)", "site", "sub", "b.txt")) != "beta" {
		t.Fatal("content lost")
	}
	if st, err := os.Stat(filepath.Join(dir, "site (2)", "site", "empty")); err != nil || !st.IsDir() {
		t.Fatalf("empty folder lost: %v", err)
	}
	left, _ := filepath.Glob(filepath.Join(dir, ".linager-*"))
	if len(left) != 0 {
		t.Fatalf("temporary files left: %v", left)
	}
}

func TestExtractHereConflicts(t *testing.T) {
	dir := t.TempDir()
	arc := filepath.Join(dir, "a.zip")
	zipOf(t, arc, [2]string{"one.txt", "new"}, [2]string{"two.txt", "2"})
	put(t, filepath.Join(dir, "one.txt"), "old")
	params := func(mode string) map[string]any { return map[string]any{"path": arc, "into": "here", "mode": mode} }

	if _, err := runArchive(t, filesExtract, params("")); err == nil || err.Error() != protocol.ErrExists {
		t.Fatalf("want a question: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "two.txt")); err == nil {
		t.Fatal("nothing is written before the person answers")
	}
	if res, err := runArchive(t, filesExtract, params("skip")); err != nil || res.Skipped != 1 || content(t, filepath.Join(dir, "one.txt")) != "old" {
		t.Fatalf("skip: %+v %v", res, err)
	}
	if _, err := runArchive(t, filesExtract, params("keep")); err != nil || content(t, filepath.Join(dir, "one (2).txt")) != "new" {
		t.Fatalf("keep: %v", err)
	}
	if _, err := runArchive(t, filesExtract, params("replace")); err != nil || content(t, filepath.Join(dir, "one.txt")) != "new" {
		t.Fatalf("replace: %v", err)
	}
}

func TestExtractRefusesToLeaveTheFolder(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	arc := filepath.Join(dir, "bad.zip")
	for _, name := range []string{"../evil", "/abs/evil", `..\evil`, "a/../../evil"} {
		zipOf(t, arc, [2]string{"fine", "x"}, [2]string{name, "x"})
		if _, err := runArchive(t, filesExtract, map[string]any{"path": arc, "into": "here"}); err == nil || err.Error() != protocol.ErrZipUnsafe {
			t.Fatalf("%q: %v", name, err)
		}
		if _, err := os.Stat(filepath.Join(dir, "fine")); err == nil {
			t.Fatal("a bad archive writes nothing")
		}
	}
	// a link that is already in the folder must not carry the files elsewhere
	if err := os.Symlink(outside, filepath.Join(dir, "door")); err != nil {
		t.Fatal(err)
	}
	zipOf(t, arc, [2]string{"door/evil", "x"})
	for _, mode := range []string{"", "replace"} {
		if _, err := runArchive(t, filesExtract, map[string]any{"path": arc, "into": "here", "mode": mode}); err == nil {
			t.Fatal("went through a link")
		}
	}
	_ = filepath.WalkDir(outside, func(p string, d fs.DirEntry, _ error) error {
		if !d.IsDir() {
			t.Fatalf("written outside: %s", p)
		}
		return nil
	})
}

func TestExtractRussianNamesAndBadFiles(t *testing.T) {
	dir := t.TempDir()
	old, err := charmap.CodePage866.NewEncoder().String("Отчёт.txt")
	if err != nil {
		t.Fatal(err)
	}
	arc := filepath.Join(dir, "ru.zip")
	zipOf(t, arc, [2]string{old, "ok"})
	if _, err := runArchive(t, filesExtract, map[string]any{"path": arc, "into": "here"}); err != nil || content(t, filepath.Join(dir, "Отчёт.txt")) != "ok" {
		t.Fatalf("code page 866: %v", err)
	}
	put(t, filepath.Join(dir, "no.zip"), "plain text")
	if _, err := runArchive(t, filesExtract, map[string]any{"path": filepath.Join(dir, "no.zip"), "into": "folder"}); err == nil || err.Error() != protocol.ErrNotZip {
		t.Fatalf("not a zip: %v", err)
	}
}

func TestExtractFileInPlaceOfAFolder(t *testing.T) {
	dir := t.TempDir()
	arc := filepath.Join(dir, "a.zip")
	zipOf(t, arc, [2]string{"docs/readme", "x"}, [2]string{"other", "y"})
	put(t, filepath.Join(dir, "docs"), "a file")
	if _, err := runArchive(t, filesExtract, map[string]any{"path": arc, "into": "here"}); err == nil || err.Error() != protocol.ErrExists {
		t.Fatalf("want a question: %v", err)
	}
	res, err := runArchive(t, filesExtract, map[string]any{"path": arc, "into": "here", "mode": "replace"})
	if err != nil || res.Skipped != 1 || content(t, filepath.Join(dir, "docs")) != "a file" || content(t, filepath.Join(dir, "other")) != "y" {
		t.Fatalf("the file is kept: %+v %v", res, err)
	}
}
