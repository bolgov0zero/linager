package agent

import (
	"os"
	"path/filepath"
	"testing"
)

// A stop between the steps of the change of the state leaves the agent on the old server or on the new one, never with
// the state of one and the certificate of the other.
func TestMoveStoppedWhileTheFilesChange(t *testing.T) {
	read := func(dir, name string) string {
		b, _ := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // a file of the test
		return string(b)
	}
	write := func(dir, name, v string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(v), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	old := func() string {
		dir := t.TempDir()
		write(dir, stateFile, "old state")
		write(dir, certFile, "old cert")
		return dir
	}

	// stopped before the new state was in place: nothing changes
	dir := old()
	write(dir, nextCertFile, "new cert")
	write(dir, nextStateFile+".tmp", "new state")
	if err := finishMigration(dir); err != nil || read(dir, stateFile) != "old state" || read(dir, certFile) != "old cert" {
		t.Fatalf("not committed, but changed: %v", err)
	}
	// stopped right after it, and again after the certificate: both are finished
	for _, certMoved := range []bool{false, true} {
		dir = old()
		write(dir, nextStateFile, "new state")
		if certMoved {
			write(dir, certFile, "new cert")
		} else {
			write(dir, nextCertFile, "new cert")
		}
		if err := finishMigration(dir); err != nil || read(dir, stateFile) != "new state" || read(dir, certFile) != "new cert" {
			t.Fatalf("certMoved=%v: %v, %q %q", certMoved, err, read(dir, stateFile), read(dir, certFile))
		}
	}
	// the whole step
	dir = old()
	if err := saveMigrated(dir, &State{Server: "b:1"}, []byte("new cert")); err != nil || read(dir, certFile) != "new cert" {
		t.Fatalf("save: %v", err)
	}
}
