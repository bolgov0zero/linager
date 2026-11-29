//go:build !windows

package agent

import (
	"reflect"
	"strings"
	"testing"
)

// The shell of a terminal is started in a scope of its own, so that a restart of the agent service does not end what the person
// left running (tmux, screen). The command and its arguments go after the separator, whatever they are.
func TestScopeArgs(t *testing.T) {
	got := scopeArgs("runuser", "-l", "anna")
	want := []string{"--scope", "--quiet", "--collect", "--description=Linager terminal", "--", "runuser", "-l", "anna"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("args: %v", got)
	}
	// without systemd (this test may run on a host that has none) the shell is started directly with its own arguments
	if systemdRunPath() == "" {
		c := termCommand("/bin/sh", "-l")
		if len(c.Args) != 2 || c.Args[0] != "/bin/sh" || c.Args[1] != "-l" {
			t.Fatalf("direct start: %v", c.Args)
		}
	}
}

func TestTermEnvHasHomeAndHistory(t *testing.T) {
	env := termEnv("/bin/bash", []string{"PATH=/usr/bin"}) // an agent service environment without HOME
	got := map[string]string{}
	for _, e := range env {
		if k, v, ok := strings.Cut(e, "="); ok {
			got[k] = v
		}
	}
	if got["HOME"] == "" || got["USER"] == "" || got["SHELL"] != "/bin/bash" || got["TERM"] != "xterm-256color" {
		t.Fatalf("env: %v", got)
	}
	if got["PROMPT_COMMAND"] != "history -a" {
		t.Fatalf("history must be appended after every command, got %q", got["PROMPT_COMMAND"])
	}
	keep := termEnv("/bin/bash", []string{"HOME=/srv/x", "PROMPT_COMMAND=echo hi"})
	for _, e := range keep {
		if e == "HOME=/var" || e == "PROMPT_COMMAND=history -a" {
			t.Fatalf("an existing HOME or PROMPT_COMMAND must be kept: %v", keep)
		}
	}
}
