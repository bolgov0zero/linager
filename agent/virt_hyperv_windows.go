//go:build windows

package agent

import (
	"os"
	"path/filepath"
)

// hypervAvailable reports whether this computer runs Hyper-V and has the PowerShell module to manage it.
func hypervAvailable() bool {
	system := filepath.Join(os.Getenv("SystemRoot"), "System32")
	if _, err := os.Stat(filepath.Join(system, "vmms.exe")); err != nil {
		return false
	}
	_, err := os.Stat(filepath.Join(system, "WindowsPowerShell", "v1.0", "Modules", "Hyper-V"))
	return err == nil
}

func newHvDriver() *hvDriver { return &hvDriver{ps: runPS} }
