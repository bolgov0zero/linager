//go:build darwin

package agent

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// procCwd is the working folder of a process group and the owner of the first process of it that lsof can read. lsof ships with
// macOS; the reading of the folder of another process needs the agent's rights, which it has (it runs as root).
func procCwd(pgrp int) (dir string, uid, gid int, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, rerr := exec.CommandContext(ctx, "/usr/sbin/lsof", "-nP", "-a", "-g", strconv.Itoa(pgrp), "-d", "cwd", "-Fpun").Output() //nolint:gosec // a number
	if rerr != nil && len(out) == 0 {
		return "", 0, 0, errors.New("cannot find the folder of the terminal")
	}
	return parseLsofCwd(out)
}

// parseLsofCwd reads the answer of `lsof -F pun`: lines "p<pid>", "u<uid>" and "n<name>"; the first process with a folder wins.
func parseLsofCwd(out []byte) (string, int, int, error) {
	uid := -1
	for _, line := range bytes.Split(out, []byte("\n")) {
		s := string(line)
		switch {
		case strings.HasPrefix(s, "p"):
			uid = -1
		case strings.HasPrefix(s, "u"):
			if n, err := strconv.Atoi(s[1:]); err == nil {
				uid = n
			}
		case strings.HasPrefix(s, "n/") && uid >= 0:
			return s[1:], uid, -1, nil
		}
	}
	return "", 0, 0, errors.New("cannot find the folder of the terminal")
}
