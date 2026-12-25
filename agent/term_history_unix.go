//go:build !windows

package agent

import (
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"syscall"
)

// termHistoryFile finds the history file of a terminal opened as the given account ("" is the account of the agent): the one of
// bash, or of zsh when that is the shell of the terminal. kind is "" for a shell whose history is not known.
func termHistoryFile(name string) (account, path, kind string, err error) {
	shell, home := termShell, homeDir()
	if name != "" {
		if _, err := termUser(name); err != nil {
			return "", "", "", err
		}
		u, err := user.Lookup(name)
		if err != nil {
			return "", "", "", err
		}
		account, home, shell = name, u.HomeDir, loginShell(name)
	} else if u, err := user.Current(); err == nil {
		account = u.Username
	}
	switch filepath.Base(shell) {
	case "bash", "sh":
		return account, filepath.Join(home, ".bash_history"), histBash, nil
	case "zsh":
		return account, filepath.Join(home, ".zsh_history"), histZsh, nil
	}
	return account, "", "", nil
}

// loginShell is the shell of an account in /etc/passwd ("" when it is not there).
func loginShell(name string) string {
	b, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		if f := strings.Split(line, ":"); len(f) == 7 && f[0] == name {
			return f[6]
		}
	}
	return ""
}

// openHistory opens a history file that belongs to somebody else: a link is not followed (it could name a file that the account
// cannot read, while the agent can), and a pipe does not hold the agent.
func openHistory(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0) //nolint:gosec // the history file of an account checked by termUser
}
