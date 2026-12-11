// Package console implements the interactive menu shown by `linager` without arguments: it finds out which role
// (server, agent or both) this host has, shows its state and starts the usual subcommands.
package console

import (
	"os"
	"path/filepath"
	"runtime"
)

// goos is the system the menu runs on; tests set it.
var goos = runtime.GOOS

// On a Mac there is only the agent, and it lives in other places: the data and the configuration of the application support folder, a
// job of launchd instead of a unit of systemd, a log file instead of the journal.
const (
	macAgentLabel = "app.linager.agent"
	macAgentLog   = "/Library/Logs/Linager/agent.log"
	macPlist      = "/Library/LaunchDaemons/" + macAgentLabel + ".plist"
)

// Role is what Linager does on this host.
type Role string

// Roles.
const (
	RoleServer Role = "server"
	RoleAgent  Role = "agent"
)

// Layout holds the places where the installer puts things; tests point it to a temporary directory.
type Layout struct {
	ServerConfig string
	ServerUnit   string
	AgentDir     string
	AgentConfig  string
	AgentUnit    string
}

// DefaultLayout is what `linager install` creates (on Windows, what the package does).
func DefaultLayout() Layout { return defaultLayout() }

// unixLayout is the layout of Linux and macOS.
func unixLayout() Layout {
	if goos == "darwin" {
		return Layout{
			AgentDir:    "/Library/Application Support/Linager/agent",
			AgentConfig: "/Library/Application Support/Linager/agent.yaml",
			AgentUnit:   macPlist,
		}
	}
	return Layout{
		ServerConfig: "/etc/linager/server.yaml",
		ServerUnit:   "/etc/systemd/system/linager-server.service",
		AgentDir:     "/var/lib/linager-agent",
		AgentConfig:  "/etc/linager/agent.yaml",
		AgentUnit:    "/etc/systemd/system/linager-agent.service",
	}
}

// exists is true only when the file can be seen: a directory closed to a non-root user counts as "no".
func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Detect lists the roles found on this host: the server in front, then the agent. An empty list means that
// Linager is not installed. A leftover unit or config is enough, so a half-removed installation stays reachable.
func (l Layout) Detect() []Role {
	if goos == "windows" { // the program is the agent: there is no server and nothing to install from here
		return []Role{RoleAgent}
	}
	var out []Role
	if exists(l.ServerConfig) || exists(l.ServerUnit) {
		out = append(out, RoleServer)
	}
	if exists(filepath.Join(l.AgentDir, "state.json")) || exists(l.AgentUnit) {
		out = append(out, RoleAgent)
	}
	return out
}
