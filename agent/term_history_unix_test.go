//go:build !windows

package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHistoryIsNotReadThroughALink(t *testing.T) {
	dir := t.TempDir()
	secret := filepath.Join(dir, "secret")
	link := filepath.Join(dir, ".bash_history")
	if err := os.WriteFile(secret, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, link); err != nil {
		t.Fatal(err)
	}
	if f, err := openHistory(link); err == nil {
		_ = f.Close()
		t.Fatal("a link was followed")
	}
}
