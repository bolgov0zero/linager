package console

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/config"
)

// Service is the state of a systemd unit.
type Service struct {
	State string    // active, inactive, failed, activating, deactivating, not-found or unknown
	Since time.Time // when it became active
}

// ServerStatus is what the menu shows about the server. A number of -1 means "could not be read".
type ServerStatus struct {
	Service     Service
	AppPort     string // the port of the application ("" when it is not set)
	AgentListen string
	DBOK        bool
	DBErr       string
	Clients     int
	Pending     int
	Users       int
	Access      string // off, white or black
	LastBackup  time.Time
	NeedRoot    bool // the configuration is closed to this user
	ConfigErr   string
}

// AgentStatus is what the menu shows about the agent.
type AgentStatus struct {
	Service    Service
	Enrolled   bool
	Server     string
	ModulesOn  int
	ModulesAll int
	NeedRoot   bool
}

// Probe collects the state. The zero value is not usable: build it with NewProbe.
type Probe struct {
	Layout  Layout
	Version string
	// Exec runs a command and returns its standard output; tests replace it.
	Exec func(ctx context.Context, name string, args ...string) (string, error)

	serverDB // the connection to the database of the server, on systems that can run one
}

// NewProbe returns a probe for the real system.
func NewProbe(l Layout, version string) *Probe {
	return &Probe{Layout: l, Version: version, Exec: func(ctx context.Context, name string, args ...string) (string, error) {
		out, err := exec.CommandContext(ctx, name, args...).Output() //nolint:gosec // fixed commands
		return string(out), err
	}}
}

func (p *Probe) service(ctx context.Context, unit string) Service {
	if goos == "windows" {
		return win.service()
	}
	if goos == "darwin" {
		return p.macService(ctx)
	}
	out, err := p.Exec(ctx, "systemctl", "show", unit, "-p", "ActiveState", "-p", "LoadState", "-p", "ActiveEnterTimestamp", "--timestamp=unix")
	if err != nil && out == "" {
		return Service{State: "unknown"}
	}
	var s Service
	load := ""
	for _, l := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(strings.TrimSpace(l), "=")
		switch k {
		case "ActiveState":
			s.State = v
		case "LoadState":
			load = v
		case "ActiveEnterTimestamp":
			if n, err := strconv.ParseInt(strings.TrimPrefix(v, "@"), 10, 64); err == nil && n > 0 {
				s.Since = time.Unix(n, 0)
			}
		}
	}
	if load == "not-found" {
		s.State = "not-found"
	}
	if s.State == "" {
		s.State = "unknown"
	}
	return s
}

// macService is the state of the launchd job of the agent. launchd tells it to anybody; the job itself is the first "state" line of
// the answer (the lines of the coalitions below it are indented deeper).
func (p *Probe) macService(ctx context.Context) Service {
	out, err := p.Exec(ctx, "launchctl", "print", "system/"+macAgentLabel)
	if err != nil && out == "" {
		if exists(p.Layout.AgentUnit) {
			return Service{State: "inactive"} // the file is there, the job is not loaded
		}
		return Service{State: "not-found"}
	}
	return parseLaunchd(out)
}

// parseLaunchd reads the answer of `launchctl print`: running is active; a job that launchd could not start, or keeps starting again
// after it ended with an error, is failed; anything else waits.
func parseLaunchd(out string) Service {
	state, code, pid := "", "", false
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(l, "\tstate = "):
			if state == "" {
				state = strings.TrimSpace(strings.TrimPrefix(l, "\tstate = "))
			}
		case strings.HasPrefix(l, "\tpid = "):
			pid = true
		case strings.HasPrefix(l, "\tlast exit code = "):
			code = strings.TrimSpace(strings.TrimPrefix(l, "\tlast exit code = "))
		case strings.HasPrefix(l, "\tjob state = spawn failed"):
			return Service{State: "failed"}
		}
	}
	switch {
	case state == "running" || pid:
		return Service{State: "active"}
	case state == "spawn scheduled" || (code != "" && code != "0" && !strings.HasPrefix(code, "(never")):
		return Service{State: "failed"}
	case state == "":
		return Service{State: "unknown"}
	}
	return Service{State: "inactive"}
}

// Agent reads the state of the agent.
func (p *Probe) Agent(ctx context.Context) *AgentStatus {
	st := &AgentStatus{ModulesAll: len(config.AgentModules)}
	st.Service = p.service(ctx, "linager-agent")
	b, err := os.ReadFile(filepath.Join(p.Layout.AgentDir, "state.json")) //nolint:gosec // fixed name inside the data dir
	switch {
	case err == nil:
		var s struct {
			Server string `json:"server"`
		}
		if json.Unmarshal(b, &s) == nil {
			st.Enrolled, st.Server = s.Server != "", s.Server
		}
	case errors.Is(err, fs.ErrPermission):
		st.NeedRoot = true
	}
	if c, err := config.LoadAgent(p.Layout.AgentConfig); err == nil {
		st.ModulesOn = len(c.List())
	} else {
		st.ModulesOn = -1
	}
	return st
}
