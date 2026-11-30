//go:build darwin

package clipfiles

import (
	"os"
	"path/filepath"
	"testing"
)

// On a Mac: what SetFiles puts on the pasteboard, ReadFiles reads back (it changes the clipboard of the person who runs the test, so it
// runs only when asked).
func TestMacPasteboardRoundTrip(t *testing.T) {
	if os.Getenv("LINAGER_CLIP_TEST") == "" {
		t.Skip("set LINAGER_CLIP_TEST=1 to try the real pasteboard")
	}
	d := t.TempDir()
	a, b := filepath.Join(d, "a b.txt"), filepath.Join(d, "dir")
	if err := os.WriteFile(a, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(b, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := SetFiles([]string{a, b}); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("read back: %v", got)
	}
}
