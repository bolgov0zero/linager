//go:build windows

package agent

import (
	"errors"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const uninstallKey = `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`

// productCode finds the installed package of the agent among the programs of the computer.
func productCode() string {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, uninstallKey, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return ""
	}
	defer func() { _ = k.Close() }()
	names, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return ""
	}
	for _, n := range names {
		if productCodeRe.MatchString(n) && regString(uninstallKey+`\`+n, "DisplayName") == "Linager Agent" {
			return n
		}
	}
	return ""
}

// RemoveInstalled removes the agent from this computer on a person's request. An installed package is removed by
// Windows Installer, started apart from this process, which has to exit for it. A copy that was put by hand loses its
// identity and service only.
func RemoveInstalled(purge bool) error {
	code := productCode()
	if code == "" {
		if err := Uninstall(purge, DefaultDataDir); err != nil {
			return err
		}
		_ = stopService() // this process exits before the delayed stop of Uninstall could run
		return nil
	}
	ps := powerShellPath()
	script := removeScript(code, purge, filepath.Dir(DefaultDataDir))
	// A console of its own, hidden: it lives on when the shell or the terminal of the caller closes.
	for _, flags := range []uint32{windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_BREAKAWAY_FROM_JOB, windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP} {
		cmd := exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command", script) //nolint:gosec // a script built from a checked product code
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
		if err := cmd.Start(); err == nil {
			_ = cmd.Process.Release()
			return nil
		}
	}
	return errors.New("cannot start the removal of the package")
}
