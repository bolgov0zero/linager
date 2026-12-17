//go:build !windows

package agent

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/creack/pty"
)

// What runs in a terminal tells where the terminal is: the folder of the program that has the terminal now.
func TestUnixTermWhere(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sleep", "30")
	cmd.Dir = dir
	ptmx, err := pty.Start(cmd)
	if err != nil {
		t.Skip("no pty here: ", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = ptmx.Close()
		_ = cmd.Wait()
	})
	p, err := unixTermWhere(ptmx)()
	if err != nil {
		t.Fatal(err)
	}
	if p.Dir != dir {
		t.Errorf("folder %q, want %q", p.Dir, dir)
	}
	if p.User == "" || p.adopt == nil {
		t.Errorf("place %+v", p)
	}
	// a file the agent makes is given to the person of the shell
	f := filepath.Join(dir, "x")
	if err := os.WriteFile(f, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	p.adopt(f, false)
}

func TestForegroundPgrpOfAFile(t *testing.T) {
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if _, err := foregroundPgrp(f); err == nil {
		t.Error("a file is not a terminal")
	}
}
