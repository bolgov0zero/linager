//go:build !windows && !darwin

package agent

import "os/exec"

const (
	unitPath   = "/etc/systemd/system/" + serviceName
	configPath = "/etc/linager/agent.yaml"
)

// Uninstall removes the agent identity and its systemd service from this host.
// With purge it also deletes the data directory (keys) and the agent configuration.
// The binary itself is left in place because it may also serve the server role.
func Uninstall(purge bool, dataDir string) error {
	return uninstall(purge, dataDir, unitPath, configPath, func(args ...string) error {
		return exec.Command("systemctl", args...).Run() //nolint:gosec // fixed command, arguments are constants
	})
}
