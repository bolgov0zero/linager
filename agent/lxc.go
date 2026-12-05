//go:build !windows

package agent

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// In an LXC container /proc/stat shows the time of the host's cores (lxcfs on cgroup v2 only hides the cores that are
// not the container's), so the load of the container itself is read from its cgroup.

func inLXC() bool { return strings.TrimSpace(read("/run/systemd/container")) == "lxc" }

// cgroupCPUUsage is the CPU time the whole container has used. Inside the container its own cgroup is the root of
// /sys/fs/cgroup: cgroup v2 has cpu.stat there, v1 has the cpuacct controller.
func cgroupCPUUsage(read func(string) string) (time.Duration, bool) {
	for _, line := range strings.Split(read("/sys/fs/cgroup/cpu.stat"), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[0] == "usage_usec" {
			n, err := strconv.ParseUint(f[1], 10, 63)
			return time.Duration(n) * time.Microsecond, err == nil //nolint:gosec // 63 bits
		}
	}
	for _, p := range []string{"/sys/fs/cgroup/cpuacct/cpuacct.usage", "/sys/fs/cgroup/cpu,cpuacct/cpuacct.usage"} {
		if n, err := strconv.ParseUint(strings.TrimSpace(read(p)), 10, 63); err == nil {
			return time.Duration(n), true //nolint:gosec // 63 bits
		}
	}
	return 0, false
}

// countCPUs counts the "cpuN" lines of /proc/stat: lxcfs lists only the cores of the container there, and the list
// follows a change of the cores while the agent runs.
func countCPUs(stat string) int {
	n := 0
	for _, line := range strings.Split(stat, "\n") {
		if len(line) > 3 && strings.HasPrefix(line, "cpu") && line[3] >= '0' && line[3] <= '9' {
			n++
		}
	}
	return n
}

// containerCPUPct is the share of the container's cores that was busy between two readings of the usage.
func containerCPUPct(prev, cur, elapsed time.Duration, cores int) float64 {
	if cur < prev || elapsed <= 0 || cores < 1 {
		return 0
	}
	return min(100, float64(cur-prev)/(float64(elapsed)*float64(cores))*100)
}

// hostLoadMargin is how many threads more than the container has /proc/loadavg may count and still be the
// container's own: threads come and go between the two readings. A host has far more than this in its kernel alone.
const hostLoadMargin = 50

// isHostLoadavg reports whether /proc/loadavg inside a container is the host's. lxcfs virtualizes it only when started
// with --enable-loadavg (Proxmox does not do that); otherwise the file counts the threads of the whole host, many more
// than the container can see in its own /proc.
func isHostLoadavg(loadavgThreads, ownThreads int) bool {
	return ownThreads > 0 && loadavgThreads > ownThreads+hostLoadMargin
}

// countThreads counts the threads of all processes visible in /proc.
func countThreads() int {
	n := 0
	entries, _ := os.ReadDir("/proc")
	for _, e := range entries {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		tasks, _ := os.ReadDir("/proc/" + e.Name() + "/task")
		n += len(tasks)
	}
	return n
}
