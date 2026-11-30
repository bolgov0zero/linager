package server

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// A key that came back from a backup with open permissions is closed again; a closed one and a missing one are left alone.
func TestSecureKeyFilesClosesOpenKeys(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission bits mean nothing on Windows")
	}
	dir := t.TempDir()
	if err := InitKeys(dir, []string{"127.0.0.1"}); err != nil {
		t.Fatal(err)
	}
	if fixed, err := SecureKeyFiles(dir); err != nil || len(fixed) != 0 {
		t.Fatalf("keys that InitKeys wrote are closed already: %v %v", fixed, err)
	}
	for _, n := range []string{"ca.key", "cmd.key"} {
		if err := os.Chmod(filepath.Join(dir, n), 0o644); err != nil { //nolint:gosec // the test makes the keys too open on purpose
			t.Fatal(err)
		}
	}
	_ = os.Remove(filepath.Join(dir, "agents-ec.key")) // a key that is not there is not an error
	_ = os.Chmod(filepath.Join(dir, "ca.crt"), 0o644)  //nolint:gosec // a certificate is public: not touched
	fixed, err := SecureKeyFiles(dir)
	if err != nil || len(fixed) != 2 {
		t.Fatalf("two open keys: %v %v", fixed, err)
	}
	for _, n := range []string{"ca.key", "cmd.key", "agents.key"} {
		if st, _ := os.Stat(filepath.Join(dir, n)); st.Mode().Perm() != 0o600 {
			t.Fatalf("%s: %v", n, st.Mode().Perm())
		}
	}
	if st, _ := os.Stat(filepath.Join(dir, "ca.crt")); st.Mode().Perm() != 0o644 {
		t.Fatal("the certificate is public and stays as it is")
	}
}
