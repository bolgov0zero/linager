//go:build linux

package agent

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"syscall"
)

// procCwd is the working folder of a process group (its leader, or, when the leader is gone, any member that can be read) and the
// owner of the process.
func procCwd(pgrp int) (dir string, uid, gid int, err error) {
	for _, pid := range procsOfGroup(pgrp) {
		d, derr := os.Readlink("/proc/" + strconv.Itoa(pid) + "/cwd")
		if derr != nil {
			continue
		}
		if strings.HasSuffix(d, " (deleted)") {
			return "", 0, 0, errors.New("the folder of the terminal is gone")
		}
		st, serr := os.Stat("/proc/" + strconv.Itoa(pid))
		if serr != nil {
			continue
		}
		uid, gid = 0, -1
		if sys, ok := st.Sys().(*syscall.Stat_t); ok {
			uid, gid = int(sys.Uid), int(sys.Gid)
		}
		return d, uid, gid, nil
	}
	return "", 0, 0, errors.New("cannot find the folder of the terminal")
}

// procsOfGroup lists the leader of a group first, then the other members that /proc shows.
func procsOfGroup(pgrp int) []int {
	out := []int{pgrp}
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return out
	}
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == pgrp {
			continue
		}
		b, err := os.ReadFile("/proc/" + e.Name() + "/stat") //nolint:gosec // a number under /proc
		if err == nil && statPgrp(string(b)) == pgrp {
			out = append(out, pid)
		}
	}
	return out
}

// statPgrp is the process group in a line of /proc/PID/stat ("pid (name) state ppid pgrp ..."); the name may hold spaces and
// brackets, so the fields are counted from the last bracket. 0 when the line is not understood.
func statPgrp(line string) int {
	i := strings.LastIndexByte(line, ')')
	if i < 0 {
		return 0
	}
	f := strings.Fields(line[i+1:])
	if len(f) < 3 {
		return 0
	}
	n, err := strconv.Atoi(f[2])
	if err != nil {
		return 0
	}
	return n
}
