//go:build !windows

package agent

import (
	"testing"
	"time"
)

func TestCgroupCPUUsage(t *testing.T) {
	files := func(m map[string]string) func(string) string { return func(p string) string { return m[p] } }
	for name, c := range map[string]struct {
		files map[string]string
		want  time.Duration
		ok    bool
	}{
		"v2":      {map[string]string{"/sys/fs/cgroup/cpu.stat": "usage_usec 2500000\nuser_usec 2000000\n"}, 2500 * time.Millisecond, true},
		"v1":      {map[string]string{"/sys/fs/cgroup/cpuacct/cpuacct.usage": "1500000000\n"}, 1500 * time.Millisecond, true},
		"v1 both": {map[string]string{"/sys/fs/cgroup/cpu,cpuacct/cpuacct.usage": "7\n"}, 7, true},
		"none":    {nil, 0, false},
		"garbage": {map[string]string{"/sys/fs/cgroup/cpu.stat": "usage_usec x\n"}, 0, false},
	} {
		got, ok := cgroupCPUUsage(files(c.files))
		if ok != c.ok || (ok && got != c.want) {
			t.Errorf("%s: got %v %v, want %v %v", name, got, ok, c.want, c.ok)
		}
	}
}

func TestContainerCPUPct(t *testing.T) {
	if n := countCPUs("cpu  1 2 3\ncpu0 1 2 3\ncpu1 1 2 3\ncpu12 1 2 3\nintr 5\n"); n != 3 {
		t.Fatalf("cores: %d", n)
	}
	// 5 s of CPU time in 5 s on 4 cores: a quarter.
	if p := containerCPUPct(time.Second, 6*time.Second, 5*time.Second, 4); p != 25 {
		t.Fatalf("pct: %v", p)
	}
	if p := containerCPUPct(0, time.Minute, time.Second, 1); p != 100 {
		t.Fatalf("must be capped: %v", p)
	}
	if p := containerCPUPct(time.Minute, time.Second, time.Second, 1); p != 0 {
		t.Fatalf("counter went back: %v", p)
	}
}

func TestIsHostLoadavg(t *testing.T) {
	if !isHostLoadavg(1400, 90) {
		t.Fatal("the host's thread count must be recognized")
	}
	if isHostLoadavg(93, 90) || isHostLoadavg(80, 90) {
		t.Fatal("a virtualized loadavg counts the container's threads")
	}
	if isHostLoadavg(1400, 0) {
		t.Fatal("without the own count nothing is claimed")
	}
}
