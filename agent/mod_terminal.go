//go:build !windows

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"
)

type termParams struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
	// User opens the shell as another account (the "Users" tab). The agent runs as root, so it needs no
	// password: `runuser -l` starts a login shell for the account. The name is checked against /etc/passwd.
	User string `json:"user"`
	// TID is the mark the panel gives the terminal, so that a file dropped on it can be sent into the folder it is in.
	TID string `json:"tid"`
}

func clampSize(v, def int) int {
	if v < 1 || v > 500 {
		return def
	}
	return v
}

// The shell of a terminal, its language and whether it can be opened as another account: zsh and no accounts on a Mac.
var (
	termShell  = "/bin/bash"
	termLang   = "C.UTF-8"
	termAsUser = true
)

func init() {
	if runtime.GOOS == "darwin" {
		termShell, termLang, termAsUser = "/bin/zsh", "en_US.UTF-8", false
	}
}

// termGrace is how long a shell may take to exit after the hangup before it is killed.
const termGrace = 3 * time.Second

// termEnv builds the environment of a terminal shell. The agent runs as a service whose environment has no HOME,
// so the shell would not find its history file or dotfiles and "cd" would fail with "HOME not set". The values come
// from the user the agent runs as; PROMPT_COMMAND appends every command to the history at once, so it survives a
// session that is cut off.
func termEnv(shell string, base []string) []string {
	env := append([]string{}, base...)
	set := func(k, v string) { env = append(env, k+"="+v) }
	has := func(k string) bool {
		for _, e := range base {
			if len(e) > len(k) && e[:len(k)+1] == k+"=" {
				return true
			}
		}
		return false
	}
	if u, err := user.Current(); err == nil {
		if !has("HOME") && u.HomeDir != "" {
			set("HOME", u.HomeDir)
		}
		if !has("USER") {
			set("USER", u.Username)
		}
		if !has("LOGNAME") {
			set("LOGNAME", u.Username)
		}
	}
	set("SHELL", shell)
	if !has("PROMPT_COMMAND") {
		set("PROMPT_COMMAND", "history -a")
	}
	set("TERM", "xterm-256color")
	set("LANG", termLang)
	return env
}

var (
	scopeOnce sync.Once
	scopeBin  string
)

// systemdRunPath is the path of systemd-run when a terminal can be started in a systemd scope of its own, "" when it cannot (no
// systemd, no systemd-run, or the scope cannot be made: then the shell is started directly, as before). It is probed once.
func systemdRunPath() string {
	scopeOnce.Do(func() {
		if _, err := os.Stat("/run/systemd/system"); err != nil {
			return
		}
		p, err := exec.LookPath("systemd-run")
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if exec.CommandContext(ctx, p, scopeArgs("true")...).Run() == nil { //nolint:gosec // systemd-run found in PATH, the command is `true`
			scopeBin = p
		}
	})
	return scopeBin
}

// scopeArgs are the arguments of systemd-run that start a command in a transient scope: the calling process itself moves into the
// scope and then runs the command (no helper stays behind), and the scope is removed when its last process ends.
func scopeArgs(command string, args ...string) []string {
	return append([]string{"--scope", "--quiet", "--collect", "--description=Linager terminal", "--", command}, args...)
}

// termCommand builds the command of a terminal shell. The agent runs as a systemd service, and when the service is restarted (an
// update of the agent, a restart by hand) systemd ends every process of its control group, so a tmux or screen server started
// from a terminal was lost with it. The shell is therefore started in a scope of its own, outside the control group of the agent:
// the terminal that was open ends with the connection as before, but what it left behind (tmux, screen, nohup) keeps running.
func termCommand(command string, args ...string) *exec.Cmd {
	if sr := systemdRunPath(); sr != "" {
		return exec.Command(sr, scopeArgs(command, args...)...) //nolint:gosec // the terminal is a root shell by design; gated by the terminal module and audit
	}
	return exec.Command(command, args...) //nolint:gosec // see above
}

// termStream runs a login shell in a PTY and bridges it to the stream.
func termStream(ctx context.Context, raw json.RawMessage, sio *StreamIO) error {
	var p termParams
	_ = json.Unmarshal(raw, &p)
	shell := termShell
	if _, err := os.Stat(shell); err != nil {
		shell = "/bin/sh"
	}
	cmd := termCommand(shell, "-l")
	cmd.Env = termEnv(shell, os.Environ())
	cmd.Dir = homeDir()
	if p.User != "" {
		if !termAsUser {
			return errors.New("a terminal as another user is not available on this system")
		}
		name, err := termUser(p.User)
		if err != nil {
			return err
		}
		// "-w" keeps PROMPT_COMMAND through the login: bash then writes its history after every command (the panel shows it)
		cmd = termCommand("runuser", "-l", "-w", "PROMPT_COMMAND", name) // the name is a regular account found in /etc/passwd
		cmd.Env = []string{"PROMPT_COMMAND=history -a", "TERM=xterm-256color", "LANG=C.UTF-8", "PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"}
	}
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(clampSize(p.Cols, 80)), Rows: uint16(clampSize(p.Rows, 24))}) //nolint:gosec // bounded by clampSize
	if err != nil {
		return err
	}
	defer registerTerm(p.TID, unixTermWhere(ptmx))()
	defer func() {
		_ = ptmx.Close()
		if cmd.Process == nil {
			_ = cmd.Wait()
			return
		}
		// Hang up the shell and give it a moment to exit by itself: bash writes its history only on exit.
		// A shell that ignores the hangup is killed after the grace period.
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGHUP) // process group, set by pty.Start (Setsid)
		exited := make(chan struct{})
		go func() {
			_ = cmd.Wait()
			close(exited)
		}()
		select {
		case <-exited:
		case <-time.After(termGrace):
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			_ = cmd.Process.Kill()
			<-exited
		}
	}()

	done := make(chan error, 1)
	go func() {
		buf := make([]byte, 16<<10)
		for {
			n, err := ptmx.Read(buf)
			if n > 0 {
				if oerr := sio.Out(append([]byte(nil), buf[:n]...)); oerr != nil {
					done <- oerr
					return
				}
			}
			if err != nil {
				done <- nil // shell exited
				return
			}
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-done:
			return err
		case b, ok := <-sio.In:
			if !ok {
				return nil
			}
			if _, err := ptmx.Write(b); err != nil {
				return errors.New("terminal write failed")
			}
		case sz := <-sio.Resize:
			_ = pty.Setsize(ptmx, &pty.Winsize{Cols: uint16(clampSize(sz[0], 80)), Rows: uint16(clampSize(sz[1], 24))}) //nolint:gosec // bounded by clampSize
		}
	}
}

// termUser accepts an account for a terminal as a user: a regular account with a real shell that exists on
// the host, so a name from the browser cannot select anything else.
func termUser(name string) (string, error) {
	if !userNameRe.MatchString(name) {
		return "", errors.New("invalid user")
	}
	b, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return "", err
	}
	for _, u := range parsePasswdAll(string(b)) {
		if u.Name != name {
			continue
		}
		if u.UID != 0 && (u.UID < uidMinHuman || u.UID > uidMaxHuman) {
			return "", errors.New("a terminal can be opened as root or as a regular user only")
		}
		if isNoShell(u.Shell) {
			return "", errors.New("this account has no shell")
		}
		return name, nil
	}
	return "", errors.New("no such user")
}

// homeDir is the working directory of new shells: the home of the user running the agent
// (root in production), or "/" when it is unknown or inaccessible.
func homeDir() string {
	dir := os.Getenv("HOME")
	if dir == "" {
		if u, err := user.Current(); err == nil {
			dir = u.HomeDir
		}
	}
	if st, err := os.Stat(dir); err != nil || !st.IsDir() { //nolint:gosec // HOME of the agent user, only probed
		return "/"
	}
	if f, err := os.Open(dir); err != nil { //nolint:gosec // probing accessibility of the home directory
		return "/"
	} else {
		_ = f.Close()
	}
	return dir
}
