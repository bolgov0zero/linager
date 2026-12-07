package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
	"golang.org/x/sys/unix"

	"github.com/bolgov0zero/linager/backup"
	"github.com/bolgov0zero/linager/internal/version"
	"github.com/bolgov0zero/linager/server/store"
)

// The health of the machine the server itself runs on (Settings, Server). The history lives in memory: a day of samples
// taken every 30 seconds, gone with a restart. It is kept apart from the metrics of the agents on purpose.
const (
	healthEvery     = 30 * time.Second
	healthKeep      = 2880 // 24 hours
	healthSizeEvery = 5 * time.Minute
	// an issue is over only when it has not been seen for this long, so that a value near its limit does not flap
	healthCalm        = 5 * time.Minute
	healthSettingsKey = "health.thresholds"
	diskCritPct       = 5.0
	memCritPct        = 95.0
)

// HealthThresholds are the limits an administrator sets.
type HealthThresholds struct {
	DiskFree   int  `json:"disk_free"`   // percent of a disk left
	Memory     int  `json:"memory"`      // percent of the memory in use
	CPU        int  `json:"cpu"`         // percent of the processor
	CPUMinutes int  `json:"cpu_minutes"` // for this long
	PoolWaits  int  `json:"pool_waits"`  // waits for a database connection in an hour
	Problems   bool `json:"problems"`    // shown in the list of problems of the administrators
	Audit      bool `json:"audit"`       // written to the audit log
}

// DefaultHealthThresholds is what a new installation has.
func DefaultHealthThresholds() HealthThresholds {
	return HealthThresholds{DiskFree: 15, Memory: 90, CPU: 85, CPUMinutes: 10, PoolWaits: 5, Problems: true, Audit: true}
}

// Validate checks the limits.
func (t HealthThresholds) Validate() error {
	switch {
	case t.DiskFree < 1 || t.DiskFree > 50:
		return errors.New("disk_free must be between 1 and 50")
	case t.Memory < 50 || t.Memory > 99:
		return errors.New("memory must be between 50 and 99")
	case t.CPU < 50 || t.CPU > 100:
		return errors.New("cpu must be between 50 and 100")
	case t.CPUMinutes < 1 || t.CPUMinutes > 120:
		return errors.New("cpu_minutes must be between 1 and 120")
	case t.PoolWaits < 1 || t.PoolWaits > 1000:
		return errors.New("pool_waits must be between 1 and 1000")
	}
	return nil
}

// HealthIssue is one thing that is not well. The applications write the words: Key names what, Subject which one.
type HealthIssue struct {
	Key     string  `json:"key"`   // disk, memory, cpu, pool, metrics_paused
	Level   string  `json:"level"` // warn, crit
	Subject string  `json:"subject,omitempty"`
	Value   float64 `json:"value"`
	Limit   float64 `json:"limit"`
}

func (i HealthIssue) id() string { return i.Key + "/" + i.Subject }

type healthHost struct {
	CPU      float64 `json:"cpu"`
	Cores    int     `json:"cores"`
	Load1    float64 `json:"load1"`
	MemUsed  uint64  `json:"mem_used"`
	MemTotal uint64  `json:"mem_total"`
	MemPct   float64 `json:"mem_pct"`
	Uptime   uint64  `json:"uptime"`
}

type healthProcess struct {
	Version    string  `json:"version"`
	Uptime     int64   `json:"uptime"`
	CPU        float64 `json:"cpu"`
	RSS        uint64  `json:"rss"`
	Goroutines int     `json:"goroutines"`
	Files      int32   `json:"files"`
	FilesMax   uint64  `json:"files_max"`
}

type healthDatabase struct {
	Version        string  `json:"version"`
	Size           int64   `json:"size"`
	GrowDay        *int64  `json:"grow_day"` // null until an hour of history is there
	Metrics        int64   `json:"metrics"`
	Audit          int64   `json:"audit"`
	Connections    int     `json:"connections"`
	MaxConnections int     `json:"max_connections"`
	LongestQuery   float64 `json:"longest_query"`
	Dir            string  `json:"dir"`
	Writing        bool    `json:"writing"` // false while the disk guard has paused the metrics
}

type healthPool struct {
	Name      string `json:"name"`
	Used      int32  `json:"used"`
	Max       int32  `json:"max"`
	WaitsHour int64  `json:"waits_hour"`
	WaitsDay  int64  `json:"waits_day"`
}

type healthDisk struct {
	Key   string `json:"key"` // database, data, backups
	Path  string `json:"path"`
	Total uint64 `json:"total"`
	Free  uint64 `json:"free"`
}

func (d healthDisk) freePct() float64 {
	if d.Total == 0 {
		return 100
	}
	return float64(d.Free) / float64(d.Total) * 100
}

type healthSample struct {
	at       time.Time
	cpu, mem float64
	conns    float64
	disk     float64 // percent free on the disk of the database, -1 when it cannot be measured
	size     int64
	waits    map[string]int64
}

// HealthView is the answer of GET /api/server/health.
type HealthView struct {
	Updated    int64            `json:"updated"`
	Level      string           `json:"level"`
	Issues     []HealthIssue    `json:"issues"`
	Host       healthHost       `json:"host"`
	Process    healthProcess    `json:"process"`
	Database   healthDatabase   `json:"database"`
	Pools      []healthPool     `json:"pools"`
	Disks      []healthDisk     `json:"disks"`
	Agents     healthAgents     `json:"agents"`
	Windows    int              `json:"windows"`
	Thresholds HealthThresholds `json:"thresholds"`
	History    healthHistory    `json:"history"`
}

type healthAgents struct {
	Online int `json:"online"`
	Total  int `json:"total"`
}

// healthHistory is the day (or the hour) in columns: a point is a bucket of Step seconds with the average and the most.
type healthHistory struct {
	Step    int       `json:"step"`
	TS      []int64   `json:"ts"`
	CPU     []float64 `json:"cpu"`
	CPUMax  []float64 `json:"cpu_max"`
	Mem     []float64 `json:"mem"`
	MemMax  []float64 `json:"mem_max"`
	Conn    []float64 `json:"conn"`
	ConnMax []float64 `json:"conn_max"`
	Disk    []float64 `json:"disk"`
}

// Health collects the state of the machine of the server.
type Health struct {
	db      *store.Store
	hub     *Hub
	live    *Live
	log     *slog.Logger
	dataDir string
	started time.Time

	// set by Run, before it starts to sample
	pools  map[string]*store.Store
	disk   DiskProbe
	paused func() bool

	sampling sync.Mutex // one sample at a time

	mu      sync.Mutex
	ring    []healthSample
	view    HealthView // the latest values, without the history
	facts   store.DatabaseFacts
	dir     string
	factsAt time.Time
	seen    map[string]poolSeen
	active  map[string]time.Time // the issues that are open, with the last time they were seen
}

type poolSeen struct{ empty, canceled int64 }

func newHealth(db *store.Store, hub *Hub, live *Live, dataDir string, log *slog.Logger) *Health {
	return &Health{db: db, hub: hub, live: live, dataDir: dataDir, log: log, started: time.Now(), seen: map[string]poolSeen{}, active: map[string]time.Time{}}
}

// Run samples until ctx ends.
func (h *Health) Run(ctx context.Context, pools map[string]*store.Store, disk DiskProbe, paused func() bool) {
	h.sampling.Lock()
	h.pools, h.disk, h.paused = pools, disk, paused
	h.sampling.Unlock()
	t := time.NewTicker(healthEvery)
	defer t.Stop()
	for {
		h.Sample(ctx, time.Now())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Thresholds returns the limits in force.
func (h *Health) Thresholds(ctx context.Context) HealthThresholds {
	t := DefaultHealthThresholds()
	if raw := h.db.SettingBytes(ctx, healthSettingsKey); raw != nil {
		saved := t
		if json.Unmarshal(raw, &saved) == nil && saved.Validate() == nil {
			t = saved
		}
	}
	return t
}

// SetThresholds stores the limits.
func (h *Health) SetThresholds(ctx context.Context, t HealthThresholds) error {
	raw, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return h.db.SetSettingRaw(ctx, healthSettingsKey, raw)
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func (h *Health) readHost(ctx context.Context) healthHost {
	var out healthHost
	if p, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(p) > 0 {
		out.CPU = round1(p[0])
	}
	out.Cores = runtime.NumCPU()
	if l, err := load.AvgWithContext(ctx); err == nil {
		out.Load1 = math.Round(l.Load1*100) / 100
	}
	if m, err := mem.VirtualMemoryWithContext(ctx); err == nil && m.Total > 0 {
		out.MemTotal = m.Total
		out.MemUsed = m.Total - min(m.Available, m.Total) // the file cache can be given back, so it is not "used"
		out.MemPct = round1(float64(out.MemUsed) / float64(m.Total) * 100)
	}
	if u, err := host.UptimeWithContext(ctx); err == nil {
		out.Uptime = u
	}
	return out
}

func (h *Health) readProcess(ctx context.Context, self *process.Process) healthProcess {
	out := healthProcess{Version: version.Version, Uptime: int64(time.Since(h.started).Seconds()), Goroutines: runtime.NumGoroutine()}
	var lim unix.Rlimit
	if unix.Getrlimit(unix.RLIMIT_NOFILE, &lim) == nil {
		out.FilesMax = uint64(lim.Cur) //nolint:unconvert // the type differs between systems
	}
	if self == nil {
		return out
	}
	if p, err := self.PercentWithContext(ctx, 0); err == nil {
		out.CPU = round1(p / float64(max(runtime.NumCPU(), 1)))
	}
	if m, err := self.MemoryInfoWithContext(ctx); err == nil && m != nil {
		out.RSS = m.RSS
	}
	if n, err := self.NumFDsWithContext(ctx); err == nil {
		out.Files = n
	}
	return out
}

var healthSelf struct {
	once sync.Once
	p    *process.Process
}

func selfProcess() *process.Process {
	healthSelf.once.Do(func() { healthSelf.p, _ = process.NewProcess(int32(os.Getpid())) }) //nolint:gosec // a PID fits
	return healthSelf.p
}

func (h *Health) readDisks() []healthDisk {
	var out []healthDisk
	add := func(key, path string, u DiskUsage, ok bool) {
		if ok {
			out = append(out, healthDisk{Key: key, Path: path, Total: u.Total, Free: u.Avail})
		}
	}
	if h.disk != nil {
		u, ok := h.disk()
		add("database", h.dir, u, ok)
	}
	u, ok := pathUsage(h.dataDir)
	add("data", h.dataDir, u, ok)
	u, ok = pathUsage(backup.DefaultDir)
	add("backups", backup.DefaultDir, u, ok)
	return out
}

// poolNames puts the pools in the order of the page.
var poolNames = []string{"admin", "agents", "maintenance"}

// readPools returns the pools and how many times each of them ran short since the last sample: somebody waited while
// the pool had all its connections, or gave up (the same rule as watchPools).
func (h *Health) readPools() ([]healthPool, map[string]int64) {
	var out []healthPool
	waits := map[string]int64{}
	for _, name := range poolNames {
		db := h.pools[name]
		if db == nil {
			continue
		}
		s := db.Pool.Stat()
		now := poolSeen{s.EmptyAcquireCount(), s.CanceledAcquireCount()}
		was, known := h.seen[name]
		h.seen[name] = now
		var n int64
		if known {
			n = now.canceled - was.canceled
			if s.TotalConns() >= s.MaxConns() {
				n += now.empty - was.empty
			}
		}
		full := "linager-" + name
		waits[full] = max(n, 0)
		out = append(out, healthPool{Name: full, Used: s.AcquiredConns(), Max: s.MaxConns()})
	}
	return out, waits
}

// evaluate lists what is wrong. cpuHigh is true when the processor has been over its limit for the whole of the time
// the limit asks for.
func evaluate(t HealthThresholds, v *HealthView, cpuHigh bool) []HealthIssue {
	issues := []HealthIssue{}
	// one disk may hold several of the folders: it is one issue, named after the first of them
	counted := map[[2]uint64]bool{}
	for _, d := range v.Disks {
		pct := d.freePct()
		if pct >= float64(t.DiskFree) || counted[[2]uint64{d.Total, d.Free}] {
			continue
		}
		counted[[2]uint64{d.Total, d.Free}] = true
		level := "warn"
		if pct < diskCritPct {
			level = "crit"
		}
		issues = append(issues, HealthIssue{Key: "disk", Level: level, Subject: d.Key, Value: round1(pct), Limit: float64(t.DiskFree)})
	}
	if v.Host.MemPct >= float64(t.Memory) {
		level := "warn"
		if v.Host.MemPct >= memCritPct {
			level = "crit"
		}
		issues = append(issues, HealthIssue{Key: "memory", Level: level, Value: v.Host.MemPct, Limit: float64(t.Memory)})
	}
	if cpuHigh {
		issues = append(issues, HealthIssue{Key: "cpu", Level: "warn", Value: v.Host.CPU, Limit: float64(t.CPU)})
	}
	for _, p := range v.Pools {
		if p.WaitsHour > int64(t.PoolWaits) {
			issues = append(issues, HealthIssue{Key: "pool", Level: "warn", Subject: p.Name, Value: float64(p.WaitsHour), Limit: float64(t.PoolWaits)})
		}
	}
	if !v.Database.Writing {
		issues = append(issues, HealthIssue{Key: "metrics_paused", Level: "crit"})
	}
	sort.SliceStable(issues, func(i, j int) bool { return issues[i].Level == "crit" && issues[j].Level != "crit" })
	return issues
}

// firstWord drops what a distribution appends to the version of PostgreSQL ("16.4 (Debian 16.4-1)").
func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

func levelOfIssues(issues []HealthIssue) string {
	level := "ok"
	for _, i := range issues {
		if i.Level == "crit" {
			return "crit"
		}
		level = "warn"
	}
	return level
}

// cpuAbove reports whether every sample of the last minutes is at or over the limit (and the history is that long).
func cpuAbove(ring []healthSample, now time.Time, limit float64, minutes int) bool {
	from := now.Add(-time.Duration(minutes) * time.Minute)
	long := false
	for i := len(ring) - 1; i >= 0; i-- {
		if ring[i].cpu < limit {
			return false
		}
		if !ring[i].at.After(from.Add(healthEvery)) {
			long = true
			break
		}
	}
	return long
}

// Sample measures once, remembers the point and opens or closes the issues.
func (h *Health) Sample(ctx context.Context, now time.Time) {
	h.sampling.Lock()
	defer h.sampling.Unlock()
	if h.pools == nil {
		h.pools = map[string]*store.Store{"admin": h.db}
	}
	cx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	if h.factsAt.IsZero() || now.Sub(h.factsAt) >= healthSizeEvery {
		if f, err := h.db.DatabaseSizes(cx); err != nil {
			h.log.Warn("health: database size", "err", err)
		} else {
			h.facts, h.factsAt = f, now
			if dir, major := h.db.DataDirectory(cx); dir != "" {
				h.dir = dir
			} else if major > 0 {
				h.dir = "/var/lib/postgresql"
			}
		}
	}
	v := HealthView{Updated: now.Unix(), Host: h.readHost(cx), Process: h.readProcess(cx, selfProcess()), Thresholds: h.Thresholds(cx)}
	v.Database = healthDatabase{Version: firstWord(h.facts.Version), Size: h.facts.Size, Metrics: h.facts.Metrics, Audit: h.facts.Audit, Dir: h.dir, Writing: h.paused == nil || !h.paused()}
	if conns, maxConns, longest, err := h.db.DatabaseActivity(cx); err == nil {
		v.Database.Connections, v.Database.MaxConnections, v.Database.LongestQuery = conns, maxConns, round1(longest)
	}
	v.Disks = h.readDisks()
	pools, waits := h.readPools()
	if n, err := h.db.ServerCount(cx); err == nil {
		v.Agents = healthAgents{Online: len(h.hub.OnlineIDs()), Total: n}
	}
	v.Windows = h.live.Count()

	diskFree := -1.0
	for _, d := range v.Disks {
		if d.Key == "database" {
			diskFree = round1(d.freePct())
		}
	}

	h.mu.Lock()
	h.ring = append(h.ring, healthSample{at: now, cpu: v.Host.CPU, mem: v.Host.MemPct, conns: float64(v.Database.Connections), disk: diskFree, size: v.Database.Size, waits: waits})
	if len(h.ring) > healthKeep {
		h.ring = h.ring[len(h.ring)-healthKeep:]
	}
	for i := range pools {
		for _, s := range h.ring {
			pools[i].WaitsDay += s.waits[pools[i].Name]
			if now.Sub(s.at) <= time.Hour {
				pools[i].WaitsHour += s.waits[pools[i].Name]
			}
		}
	}
	v.Pools = pools
	v.Database.GrowDay = growthPerDay(h.ring)
	v.Issues = evaluate(v.Thresholds, &v, cpuAbove(h.ring, now, float64(v.Thresholds.CPU), v.Thresholds.CPUMinutes))
	v.Level = levelOfIssues(v.Issues)
	opened, closed := h.track(v.Issues, now)
	changed := h.view.Level != "" && (h.view.Level != v.Level || len(h.view.Issues) != len(v.Issues))
	h.view = v
	h.mu.Unlock()

	if v.Thresholds.Audit {
		for _, i := range opened {
			h.record(cx, "health.problem", i)
		}
		for _, id := range closed {
			key, subject, _ := strings.Cut(id, "/")
			h.record(cx, "health.recovered", HealthIssue{Key: key, Subject: subject})
		}
	}
	if changed {
		h.live.PublishAdmin("dashboard", map[string]any{})
	}
}

// track opens the new issues and closes those not seen for a while. h.mu is held.
func (h *Health) track(issues []HealthIssue, now time.Time) (opened []HealthIssue, closed []string) {
	for _, i := range issues {
		if _, ok := h.active[i.id()]; !ok {
			opened = append(opened, i)
		}
		h.active[i.id()] = now
	}
	for id, last := range h.active {
		if now.Sub(last) >= healthCalm {
			closed = append(closed, id)
			delete(h.active, id)
		}
	}
	sort.Strings(closed)
	return opened, closed
}

func (h *Health) record(ctx context.Context, action string, i HealthIssue) {
	details := map[string]any{"what": i.Key}
	if i.Subject != "" {
		details["subject"] = i.Subject
	}
	if action == "health.problem" {
		details["value"], details["limit"], details["level"] = i.Value, i.Limit, i.Level
	}
	if err := h.db.WriteAudit(ctx, store.Audit{Action: action, Actor: "system", TargetType: "system", Result: "ok", Details: details}); err != nil {
		h.log.Warn("health: audit", "err", err)
	}
}

// growthPerDay is how fast the database grows, from the history there is (at least an hour of it).
func growthPerDay(ring []healthSample) *int64 {
	var first *healthSample
	for i := range ring {
		if ring[i].size > 0 {
			first = &ring[i]
			break
		}
	}
	if first == nil {
		return nil
	}
	last := ring[len(ring)-1]
	span := last.at.Sub(first.at)
	if span < time.Hour {
		return nil
	}
	g := int64(float64(last.size-first.size) * float64(24*time.Hour) / float64(span))
	return &g
}

// history puts the samples of the last span into buckets of step.
func history(ring []healthSample, now time.Time, span, step time.Duration) healthHistory {
	out := healthHistory{Step: int(step.Seconds()), TS: []int64{}, CPU: []float64{}, CPUMax: []float64{}, Mem: []float64{}, MemMax: []float64{}, Conn: []float64{}, ConnMax: []float64{}, Disk: []float64{}}
	type acc struct {
		n                                       int
		cpu, cpuMax, mem, memMax, conn, connMax float64
		disk                                    float64
	}
	var cur acc
	var bucket int64 = -1
	flush := func() {
		if cur.n == 0 {
			return
		}
		n := float64(cur.n)
		out.TS = append(out.TS, bucket)
		out.CPU, out.CPUMax = append(out.CPU, round1(cur.cpu/n)), append(out.CPUMax, round1(cur.cpuMax))
		out.Mem, out.MemMax = append(out.Mem, round1(cur.mem/n)), append(out.MemMax, round1(cur.memMax))
		out.Conn, out.ConnMax = append(out.Conn, round1(cur.conn/n)), append(out.ConnMax, round1(cur.connMax))
		out.Disk = append(out.Disk, cur.disk)
		cur = acc{}
	}
	size := int64(step.Seconds())
	for _, s := range ring {
		if now.Sub(s.at) > span {
			continue
		}
		b := s.at.Unix() / size * size
		if b != bucket {
			flush()
			bucket = b
		}
		cur.n++
		cur.cpu += s.cpu
		cur.mem += s.mem
		cur.conn += s.conns
		cur.cpuMax, cur.memMax, cur.connMax = math.Max(cur.cpuMax, s.cpu), math.Max(cur.memMax, s.mem), math.Max(cur.connMax, s.conns)
		cur.disk = s.disk
	}
	flush()
	return out
}

// Snapshot returns the latest state with the history of the period ("24h", anything else is the last hour).
func (h *Health) Snapshot(ctx context.Context, period string) HealthView {
	h.mu.Lock()
	empty := len(h.ring) == 0
	h.mu.Unlock()
	if empty {
		h.Sample(ctx, time.Now())
	}
	t := h.Thresholds(ctx)
	h.mu.Lock()
	defer h.mu.Unlock()
	v := h.view
	v.Thresholds = t
	now := time.Now()
	if period == "24h" {
		v.History = history(h.ring, now, 24*time.Hour, 5*time.Minute)
	} else {
		v.History = history(h.ring, now, time.Hour, healthEvery)
	}
	return v
}

// Summary is what the list of problems of an administrator needs: nil when nothing is wrong or it is switched off.
func (h *Health) Summary(ctx context.Context) map[string]any {
	h.mu.Lock()
	level, issues := h.view.Level, h.view.Issues
	h.mu.Unlock()
	if level == "" || level == "ok" || !h.Thresholds(ctx).Problems {
		return nil
	}
	return map[string]any{"level": level, "issues": issues}
}
