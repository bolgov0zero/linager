package agent

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

const (
	macPlistPath    = "/Library/LaunchDaemons/" + macServiceLabel + ".plist"
	macRollbackPath = "/Library/LaunchDaemons/" + macRollbackLabel + ".plist"
	macRestartPath  = "/Library/LaunchDaemons/" + macRestartLabel + ".plist"
	macLogDir       = "/Library/Logs/Linager"
	macNewsyslog    = "/etc/newsyslog.d/linager.conf"
)

// Uninstall removes the agent identity and its launchd service from this Mac. With purge it also deletes the data
// directory (keys), the configuration and the log. The binary is left in place.
func Uninstall(purge bool, dataDir string) error {
	// Always drop the identity so a stray restart cannot reconnect.
	for _, f := range []string{certFile, stateFile} {
		_ = os.Remove(filepath.Join(dataDir, f))
	}
	if purge {
		_ = os.RemoveAll(dataDir)
		_ = os.Remove(DefaultConfigPath)
		_ = os.RemoveAll(macLogDir)
		_ = os.Remove(macNewsyslog)
	}
	stopRollbackTimer()
	_ = os.Remove(macPlistPath)
	// This very process may be the service: the request to unload it goes from a session of its own and is not waited for.
	cmd := exec.Command("launchctl", "bootout", "system/"+macServiceLabel)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	_ = cmd.Start() // a job that is not loaded is not an error
	return nil
}
