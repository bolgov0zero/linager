//go:build windows

package agent

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// machineEnvKey holds the environment variables of the computer.
const machineEnvKey = `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`

// ensureOnPath makes `linager` known to the shells on computers whose package did not set PATH (the agent update
// replaces the program only). Only an installed copy adds itself. Windows applies the change to shells opened after
// the next sign-in or restart; the terminal of Linager gets it at once, through the environment of this process.
func ensureOnPath(log *slog.Logger) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Dir(exe)
	programs := os.Getenv("ProgramFiles")
	if programs == "" || !strings.EqualFold(dir, filepath.Join(programs, "Linager")) {
		return
	}
	dir += `\` // the same form the package writes, so that its removal takes the entry away
	if v, added := pathWith(os.Getenv("PATH"), dir); added {
		_ = os.Setenv("PATH", v)
	}
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, machineEnvKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		log.Warn("cannot add the program to PATH", "err", err)
		return
	}
	defer func() { _ = k.Close() }()
	// A value that cannot be read is left alone: writing over it would destroy the PATH of the computer.
	old, kind, err := k.GetStringValue("Path")
	if err != nil {
		log.Warn("cannot add the program to PATH", "err", err)
		return
	}
	v, added := pathWith(old, dir)
	if !added {
		return
	}
	if kind == registry.EXPAND_SZ {
		err = k.SetExpandStringValue("Path", v)
	} else {
		err = k.SetStringValue("Path", v)
	}
	if err != nil {
		log.Warn("cannot add the program to PATH", "err", err)
		return
	}
	log.Info("added the program to PATH", "dir", dir)
}
