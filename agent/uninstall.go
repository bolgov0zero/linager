//go:build !windows

package agent

import (
	"os"
	"path/filepath"
)

// systemd paths and names used for self-removal.
const serviceName = "linager-agent.service"

func uninstall(purge bool, dataDir, unit, config string, systemctl func(args ...string) error) error {
	// Always drop the identity so a stray restart cannot reconnect.
	for _, f := range []string{certFile, stateFile} {
		_ = os.Remove(filepath.Join(dataDir, f))
	}
	if purge {
		_ = os.RemoveAll(dataDir)
		_ = os.Remove(config)
	}
	_ = systemctl("disable", serviceName)
	_ = os.Remove(unit)
	_ = systemctl("daemon-reload")
	// --no-block: this very process is the service, stop must not wait for itself.
	// A missing unit (already removed) is not an error.
	_ = systemctl("stop", "--no-block", serviceName)
	return nil
}
