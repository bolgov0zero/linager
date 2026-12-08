package agent

import (
	"context"
	"encoding/binary"
	"net"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// darwinCounters are what only the Mach interface of the kernel tells (collect_darwin_cgo.go). A build without cgo has
// none of them: its processor, memory and traffic figures stay zero.
type darwinCounters struct {
	busy, total uint64 // processor ticks since the start
	memUsed     uint64
	net         map[string]netCounters
}

type darwinCollector struct {
	mu                  sync.Mutex
	prevBusy, prevTotal uint64
	prevNet             map[string]netCounters
	prevTime            time.Time

	slow struct {
		sync.Mutex
		failed  []string
		updates int
		recom   int
	}
}

// NewCollector returns the collector of a Mac and starts the refreshers of the slow-changing values: the failed
// services and the updates that Software Update offers.
func NewCollector(ctx context.Context) Collector {
	c := &darwinCollector{}
	c.slow.updates = -1
	go c.refreshSlow(ctx)
	return c
}

func (c *darwinCollector) refreshSlow(ctx context.Context) {
	failedT := time.NewTicker(30 * time.Second)
	updatesT := time.NewTicker(macUpdateEvery)
	defer failedT.Stop()
	defer updatesT.Stop()
	c.updateFailed(ctx)
	go c.RefreshUpdates() //nolint:gosec // it asks the servers of Apple, takes a while and has a time limit of its own
	for {
		select {
		case <-ctx.Done():
			return
		case <-failedT.C:
			c.updateFailed(ctx)
		case <-updatesT.C:
			go c.RefreshUpdates()
		}
	}
}

func (c *darwinCollector) updateFailed(ctx context.Context) {
	cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	units, err := macServiceUnits(cctx)
	if err != nil {
		return
	}
	var names []string
	for _, u := range units {
		if u.Active == "failed" {
			names = append(names, u.Name)
		}
	}
	c.slow.Lock()
	c.slow.failed = names
	c.slow.Unlock()
}

// RefreshUpdates asks Software Update again.
func (c *darwinCollector) RefreshUpdates() {
	ctx, cancel := context.WithTimeout(context.Background(), macUpdateTimeout)
	defer cancel()
	list, _, err := macUpdates.get(ctx, true)
	if err != nil {
		return
	}
	n, r := len(list), 0
	for _, u := range list {
		if u.Recommended {
			r++
		}
	}
	c.slow.Lock()
	c.slow.updates, c.slow.recom = n, r
	c.slow.Unlock()
}

func sysctlString(name string) string {
	v, _ := unix.Sysctl(name)
	return strings.TrimSpace(v)
}

func memTotal() uint64 {
	n, _ := unix.SysctlUint64("hw.memsize")
	return n
}

func (c *darwinCollector) System(agentVersion string) protocol.SystemInfo {
	return protocol.SystemInfo{
		Hostname: hostname(), OS: osName(), Kernel: "Darwin " + sysctlString("kern.osrelease"), Arch: runtime.GOARCH,
		CPUModel: sysctlString("machdep.cpu.brand_string"), CPUCores: runtime.NumCPU(), MemTotal: memTotal(), AgentVersion: agentVersion,
	}
}

// loadAverage reads vm.loadavg: three fixed-point numbers and their scale.
func loadAverage() (load [3]float64) {
	b, err := unix.SysctlRaw("vm.loadavg")
	if err != nil || len(b) < 24 {
		return load
	}
	scale := float64(binary.LittleEndian.Uint64(b[16:24]))
	if scale <= 0 {
		return load
	}
	for i := range load {
		load[i] = float64(binary.LittleEndian.Uint32(b[i*4:])) / scale
	}
	return load
}

// swapUsage reads vm.swapusage: total, available and used bytes.
func swapUsage() (total, used uint64) {
	b, err := unix.SysctlRaw("vm.swapusage")
	if err != nil || len(b) < 24 {
		return 0, 0
	}
	return binary.LittleEndian.Uint64(b), binary.LittleEndian.Uint64(b[16:])
}

func (c *darwinCollector) Collect(now time.Time) protocol.Sample {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := protocol.Sample{TS: now.Unix(), Updates: -1, ImageUpdates: -1}
	k := readDarwinCounters()

	if c.prevTotal > 0 && k.total > c.prevTotal && k.busy >= c.prevBusy {
		s.CPU = float64(k.busy-c.prevBusy) / float64(k.total-c.prevTotal) * 100
	}
	c.prevBusy, c.prevTotal = k.busy, k.total

	s.MemTotal = memTotal()
	s.MemUsed = min(k.memUsed, s.MemTotal)
	if s.MemTotal > 0 {
		s.MemPct = float64(s.MemUsed) / float64(s.MemTotal) * 100
	}
	s.SwapTotal, s.SwapUsed = swapUsage()

	for _, f := range listFilesystems() {
		pct := 0.0
		if f.used+f.avail > 0 {
			pct = float64(f.used) / float64(f.used+f.avail) * 100
		}
		s.Disks = append(s.Disks, protocol.Disk{Mount: f.mount, Device: f.device, FS: f.fs, Total: f.total, Used: f.used, Pct: pct})
		if pct > s.DiskPct && !netFS[f.fs] && f.fs != "smbfs" {
			s.DiskPct = pct
		}
	}

	s.Net = c.collectNet(now, k.net)
	// the cards of a Mac are en0, en1...; with none of them up the interfaces that are not virtual count
	s.RxBps, s.TxBps = trafficTotals(s.Net, func(n string) bool { return strings.HasPrefix(n, "en") }, "")

	s.Load = loadAverage()
	if procs, err := unix.SysctlKinfoProcSlice("kern.proc.all"); err == nil {
		s.Procs = len(procs)
	}
	if tv, err := unix.SysctlTimeval("kern.boottime"); err == nil && tv.Sec > 0 {
		s.BootTime = tv.Sec
		s.Uptime = now.Unix() - s.BootTime
	}
	s.Gui = assistGraphicalMac()

	c.slow.Lock()
	s.FailedServices, s.FailedUnits = len(c.slow.failed), append([]string(nil), c.slow.failed...)
	s.Updates, s.SecurityUpdates = c.slow.updates, 0
	c.slow.Unlock()
	return s
}

// shownIface keeps the cards and the tunnels that have an address, and drops what the system makes for itself.
func shownIface(name string, up bool, ip string) bool {
	for _, p := range []string{"lo", "gif", "stf", "awdl", "llw", "anpi", "ap", "pktap"} {
		if strings.HasPrefix(name, p) {
			return false
		}
	}
	return up && ip != ""
}

func (c *darwinCollector) collectNet(now time.Time, cur map[string]netCounters) []protocol.NetIface {
	dt := now.Sub(c.prevTime).Seconds()
	ifaces, _ := net.Interfaces()
	var out []protocol.NetIface
	for _, ifc := range ifaces {
		n := protocol.NetIface{Iface: ifc.Name, Up: ifc.Flags&net.FlagUp != 0, MAC: ifc.HardwareAddr.String()}
		if n.MAC == "02:00:00:00:00:00" { // what macOS gives a program it does not tell the real address
			n.MAC = ""
		}
		if addrs, err := ifc.Addrs(); err == nil {
			for _, a := range addrs {
				if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
					n.IP = ipn.IP.String()
					break
				}
			}
		}
		if !shownIface(n.Iface, n.Up, n.IP) {
			continue
		}
		if cc, ok := cur[ifc.Name]; ok {
			n.RxTotal, n.TxTotal = cc.rx, cc.tx
			if p, ok := c.prevNet[ifc.Name]; ok && dt > 0 && cc.rx >= p.rx && cc.tx >= p.tx {
				n.RxBps = float64(cc.rx-p.rx) / dt
				n.TxBps = float64(cc.tx-p.tx) / dt
			}
		}
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Iface < out[j].Iface })
	c.prevNet, c.prevTime = cur, now
	return out
}

// listFilesystems reads the mounted volumes without waiting for those that do not answer. On APFS the volumes of one
// disk share its free space, so "used" is what is not available.
func listFilesystems() []fsInfo {
	n, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || n == 0 {
		return nil
	}
	buf := make([]unix.Statfs_t, n+4)
	if n, err = unix.Getfsstat(buf, unix.MNT_NOWAIT); err != nil {
		return nil
	}
	var out []fsInfo
	for _, st := range buf[:n] {
		mount, device, fstype := unix.ByteSliceToString(st.Mntonname[:]), unix.ByteSliceToString(st.Mntfromname[:]), unix.ByteSliceToString(st.Fstypename[:])
		if st.Blocks == 0 || !macMountShown(mount, fstype, st.Flags&unix.MNT_RDONLY != 0, st.Flags&unix.MNT_DONTBROWSE != 0) {
			continue
		}
		bs := uint64(st.Bsize)
		total, avail := st.Blocks*bs, st.Bavail*bs
		used := total - min(total, avail)
		out = append(out, fsInfo{mount: mount, device: device, fs: fstype, total: total, used: used, avail: avail, files: st.Files, free: st.Ffree})
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i].mount) < len(out[j].mount) })
	return out
}
