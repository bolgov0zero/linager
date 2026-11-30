package clipfiles

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelRefusesWhatLeavesTheBatch(t *testing.T) {
	for p, want := range map[string]string{
		"a.txt":         "a.txt",
		`dir\sub\b.md`:  "dir/sub/b.md",
		"dir/sub/b.md":  "dir/sub/b.md",
		"имя файла.txt": "имя файла.txt",
	} {
		if got, ok := Rel(p); !ok || got != want {
			t.Errorf("%q: %q %v", p, got, ok)
		}
	}
	for _, p := range []string{"", "../x", "a/../../x", "/etc/passwd", `C:\x`, "a//b", "a/./b", "a:b", "x\x00y", "end.", "end ", strings.Repeat("a/", 600)} {
		if _, ok := Rel(p); ok {
			t.Errorf("%q must be refused", p)
		}
	}
}

func TestABatchGoesOnTheClipboardAndTheNextOneReplacesIt(t *testing.T) {
	var got [][]string
	s, err := New(t.TempDir(), func(p []string) error { got = append(got, p); return nil })
	if err != nil {
		t.Fatal(err)
	}
	tok, err := s.Start()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Put(tok, "one.txt", strings.NewReader("1")); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(tok, `folder\inner\two.txt`, strings.NewReader("22")); err != nil {
		t.Fatal(err)
	}
	if err := s.Put(tok, "empty", nil); err != nil { // a folder
		t.Fatal(err)
	}
	if err := s.Put("wrong", "x", strings.NewReader("x")); err == nil {
		t.Fatal("a wrong token is refused")
	}
	if err := s.Put(tok, "../escape.txt", strings.NewReader("x")); err == nil {
		t.Fatal("a path out of the batch is refused")
	}
	n, err := s.Commit(tok)
	if err != nil || n != 3 || len(got) != 1 || len(got[0]) != 3 {
		t.Fatalf("commit: %d %v %v", n, err, got)
	}
	for _, p := range got[0] {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("what is on the clipboard is there: %v", err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(filepath.Dir(got[0][0]), "folder", "inner", "two.txt")); string(b) != "22" {
		t.Fatalf("a file in a folder: %q", b)
	}
	first := filepath.Dir(got[0][0])
	tok2, _ := s.Start()
	if _, err := os.Stat(first); err == nil {
		t.Fatal("the next batch removes the files of the last one")
	}
	if _, err := s.Commit(tok); err == nil {
		t.Fatal("the token of an old batch is dead")
	}
	if _, err := s.Commit(tok2); err == nil {
		t.Fatal("an empty batch is not put on the clipboard")
	}
}

func TestLimitsOfABatch(t *testing.T) {
	s, _ := New(t.TempDir(), func([]string) error { return nil })
	tok, _ := s.Start()
	for i := 0; i < MaxFiles; i++ {
		if err := s.Put(tok, "f"+string(rune('a'+i%26))+strings.Repeat("x", i/26), strings.NewReader("")); err != nil {
			t.Fatalf("file %d: %v", i, err)
		}
	}
	if err := s.Put(tok, "one-too-many", strings.NewReader("")); err == nil {
		t.Fatal("more files than the limit are refused")
	}
	tok, _ = s.Start()
	big := &zeros{n: MaxBytes + 10}
	if err := s.Put(tok, "big.bin", big); err == nil {
		t.Fatal("more bytes than the limit are refused")
	}
	if _, err := os.Stat(filepath.Join(s.cur, "big.bin")); err == nil {
		t.Fatal("the file that was over the limit is removed")
	}
}

type zeros struct{ n int64 }

func (z *zeros) Read(p []byte) (int, error) {
	if z.n <= 0 {
		return 0, os.ErrClosed
	}
	if int64(len(p)) > z.n {
		p = p[:z.n]
	}
	z.n -= int64(len(p))
	return len(p), nil
}

// Files that this store put on the clipboard (copied on the remote computer) are told from the person's own, so they are not sent back.
func TestOutgoingKnowsItsOwnFiles(t *testing.T) {
	st, err := New(t.TempDir(), func([]string) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(st.root, "b1", "a.txt")
	_ = os.MkdirAll(filepath.Dir(inside), 0o700)
	_ = os.WriteFile(inside, []byte("x"), 0o600)
	outside := filepath.Join(t.TempDir(), "b.txt")
	_ = os.WriteFile(outside, []byte("y"), 0o600)
	st.Read = func() ([]string, error) { return []string{inside}, nil }
	if o, err := st.ReadOut(); err != nil || !o.Own {
		t.Fatalf("the files of the store are its own: %+v %v", o, err)
	}
	st.Read = func() ([]string, error) { return []string{inside, outside}, nil }
	if o, _ := st.ReadOut(); o.Own {
		t.Fatal("one of the person's own files makes it theirs")
	}
	st.Read = func() ([]string, error) { return []string{outside}, nil }
	if o, _ := st.ReadOut(); o.Own {
		t.Fatal("a file of the person")
	}
}
