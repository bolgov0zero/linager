//go:build !windows

package agent

import (
	"errors"
	"os"
	"os/user"
	"strconv"

	"golang.org/x/sys/unix"
)

// unixTermWhere finds where a shell of a pseudo terminal is: the working folder of what runs in the terminal now (the shell at its
// prompt, or the program it started), and who that is. The agent writes the file there as itself and gives it to that person.
func unixTermWhere(ptmx *os.File) termWhere {
	return func() (termPlace, error) {
		pgrp, err := foregroundPgrp(ptmx)
		if err != nil {
			return termPlace{}, err
		}
		dir, uid, gid, err := procCwd(pgrp)
		if err != nil {
			return termPlace{}, err
		}
		name := strconv.Itoa(uid)
		if u, err := user.LookupId(name); err == nil {
			name = u.Username
			if gid < 0 {
				if g, err := strconv.Atoi(u.Gid); err == nil {
					gid = g
				}
			}
		}
		adopt := func(path string, _ bool) { _ = os.Lchown(path, uid, gid) }
		return termPlace{Dir: dir, User: name, adopt: adopt}, nil
	}
}

// foregroundPgrp is the process group that has the terminal now. Fd() would put the terminal into blocking mode, which the reader
// of its output must not see, so the descriptor is only borrowed.
func foregroundPgrp(ptmx *os.File) (int, error) {
	rc, err := ptmx.SyscallConn()
	if err != nil {
		return 0, err
	}
	pgrp := 0
	var ierr error
	if err := rc.Control(func(fd uintptr) { pgrp, ierr = unix.IoctlGetInt(int(fd), unix.TIOCGPGRP) }); err != nil { //nolint:gosec // a descriptor number
		return 0, err
	}
	if ierr != nil || pgrp <= 0 {
		return 0, errors.New("cannot tell what runs in the terminal")
	}
	return pgrp, nil
}
