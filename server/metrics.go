package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/server/store"
)

const (
	sparkLen       = 12
	persistEvery   = 30 * time.Second
	maxSampleAge   = 2 * time.Hour
	maxFutureSkew  = 5 * time.Minute
	bootChangeSecs = 60
)

// serverState is the in-memory view of one server.
type serverState struct {
	last      *protocol.Sample
	system    *protocol.SystemInfo
	spark     []float64
	persisted time.Time
	ignored   map[string]bool // failed units the administrator ignores
}

// Metrics ingests samples, keeps the latest state and feeds the live stream.
type Metrics struct {
	// DB takes what the agents send; Read answers the interface, so that the dashboard does not wait for a
	// connection behind the agents.
	DB   *store.Store
	Read *store.Store
	Live *Live
	Log  *slog.Logger

	mu     sync.Mutex
	states map[string]*serverState

	// paused: the disk is full, nothing is added to the history (the live values still go to the screens).
	paused atomic.Bool
}

// Pause stops or resumes the writing of the history.
func (m *Metrics) Pause(on bool) { m.paused.Store(on) }

// Paused reports whether the disk guard has stopped the writing of the metrics.
func (m *Metrics) Paused() bool { return m.paused.Load() }

// NewMetrics creates the ingest service.
func NewMetrics(db *store.Store, live *Live, log *slog.Logger) *Metrics {
	return &Metrics{DB: db, Read: db, Live: live, Log: log, states: map[string]*serverState{}}
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	return math.Min(hi, math.Max(lo, v))
}

func sanitize(s *protocol.Sample) {
	s.CPU = clamp(s.CPU, 0, 100)
	s.MemPct = clamp(s.MemPct, 0, 100)
	s.DiskPct = clamp(s.DiskPct, 0, 100)
	s.RxBps = clamp(s.RxBps, 0, 1e12)
	s.TxBps = clamp(s.TxBps, 0, 1e12)
	for i := range s.Load {
		s.Load[i] = clamp(s.Load[i], 0, 1e6)
	}
	if s.Disks == nil {
		s.Disks = []protocol.Disk{}
	}
	if s.Net == nil {
		s.Net = []protocol.NetIface{}
	}
}

// lockState returns the state of a server with its persisted copy loaded, and returns with m.mu held. The database is
// read without the lock: one server that waits for a connection must not hold up all the others. Two callers may read
// the same server at once; the first to come back wins.
func (m *Metrics) lockState(ctx context.Context, db *store.Store, id string) *serverState {
	m.mu.Lock()
	if st := m.states[id]; st != nil {
		return st
	}
	m.mu.Unlock()
	loaded := loadState(ctx, db, id)
	m.mu.Lock()
	if st := m.states[id]; st != nil {
		return st
	}
	m.states[id] = loaded
	return loaded
}

// loadState reads what is stored about a server; what cannot be read stays empty.
func loadState(ctx context.Context, db *store.Store, id string) *serverState {
	st := &serverState{ignored: map[string]bool{}}
	if ps, err := db.LoadLastState(ctx, id); err == nil {
		if len(ps.LastSample) > 0 {
			var s protocol.Sample
			if json.Unmarshal(ps.LastSample, &s) == nil {
				st.last = &s
			}
		}
		if len(ps.SystemInfo) > 0 {
			var si protocol.SystemInfo
			if json.Unmarshal(ps.SystemInfo, &si) == nil {
				st.system = &si
			}
		}
	}
	if v, err := db.RecentCPU(ctx, id, sparkLen); err == nil {
		st.spark = v
	}
	if list, err := db.IgnoredServices(ctx, id); err == nil {
		for _, u := range list {
			st.ignored[u] = true
		}
	}
	return st
}

// effectiveFailed counts the failed units that are not ignored; without unit names the reported count stays.
func effectiveFailed(s *protocol.Sample, ignored map[string]bool) {
	if len(s.FailedUnits) == 0 || len(ignored) == 0 {
		return
	}
	n := 0
	for _, u := range s.FailedUnits {
		if !ignored[u] {
			n++
		}
	}
	s.FailedServices = n
}

// SetIgnored replaces the ignore list of a server and recounts its last sample at once.
func (m *Metrics) SetIgnored(ctx context.Context, id string, units []string) {
	st := m.lockState(ctx, m.Read, id)
	defer m.mu.Unlock()
	st.ignored = map[string]bool{}
	for _, u := range units {
		st.ignored[u] = true
	}
	if st.last != nil && len(st.last.FailedUnits) > 0 {
		cp := *st.last
		cp.FailedServices = len(cp.FailedUnits)
		effectiveFailed(&cp, st.ignored)
		st.last = &cp
	}
}

// View is a copy of the state for API responses.
type View struct {
	Sample *protocol.Sample
	System *protocol.SystemInfo
	Spark  []float64
}

// Get returns the current view of a server.
func (m *Metrics) Get(ctx context.Context, id string) View {
	st := m.lockState(ctx, m.Read, id)
	defer m.mu.Unlock()
	return View{Sample: st.last, System: st.system, Spark: append([]float64(nil), st.spark...)}
}

// Forget drops the state of a deleted server.
func (m *Metrics) Forget(id string) {
	m.mu.Lock()
	delete(m.states, id)
	m.mu.Unlock()
}

// Ingest stores a batch and publishes the newest sample live.
func (m *Metrics) Ingest(ctx context.Context, serverID string, b *protocol.MetricsBatch) {
	now := time.Now()
	var samples []protocol.Sample
	for _, s := range b.Samples {
		ts := time.Unix(s.TS, 0)
		if now.Sub(ts) > maxSampleAge || ts.Sub(now) > maxFutureSkew {
			continue
		}
		sanitize(&s)
		samples = append(samples, s)
	}
	if len(samples) == 0 && b.System == nil {
		return
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i].TS < samples[j].TS })

	if len(samples) > 0 && !m.paused.Load() {
		raw := make([]store.RawPoint, 0, len(samples))
		for _, s := range samples {
			raw = append(raw, store.RawPoint{TS: time.Unix(s.TS, 0), CPU: float32(s.CPU), Mem: float32(s.MemPct), Disk: float32(s.DiskPct),
				Rx: float32(s.RxBps), Tx: float32(s.TxBps), L1: float32(s.Load[0])})
		}
		if err := m.DB.EnsureRange(ctx, store.Tiers[0], raw[0].TS, raw[len(raw)-1].TS); err != nil {
			m.Log.Error("ensure partitions", "err", err)
			return
		}
		if err := m.DB.InsertRaw(ctx, serverID, raw); err != nil {
			m.Log.Error("insert metrics", "err", err)
			return
		}
	}

	st := m.lockState(ctx, m.DB, serverID)
	if b.System != nil {
		st.system = b.System
	}
	var newest *protocol.Sample
	var events []store.Event
	for i := range samples {
		s := samples[i]
		effectiveFailed(&s, st.ignored)
		if st.last != nil && s.TS <= st.last.TS {
			continue
		}
		if st.last != nil {
			if st.last.BootTime > 0 && s.BootTime-st.last.BootTime > bootChangeSecs {
				events = append(events, store.Event{TS: s.BootTime, Kind: "reboot", Message: "boot time changed"})
			}
			if s.FailedServices > st.last.FailedServices {
				events = append(events, store.Event{TS: s.TS, Kind: "service_failed", Message: "failed services: " + itoa(s.FailedServices)})
			}
		}
		cp := s
		st.last = &cp
		newest = &cp
		st.spark = append(st.spark, s.CPU)
		if len(st.spark) > sparkLen {
			st.spark = st.spark[len(st.spark)-sparkLen:]
		}
	}
	persist := newest != nil && time.Since(st.persisted) > persistEvery || (b.System != nil)
	var lastJSON, sysJSON []byte
	if persist && st.last != nil {
		st.persisted = time.Now()
		lastJSON, _ = json.Marshal(st.last)
	}
	if persist && st.system != nil {
		sysJSON, _ = json.Marshal(st.system)
	}
	m.mu.Unlock()

	for _, e := range events {
		_ = m.DB.AddEvent(ctx, serverID, time.Unix(e.TS, 0), e.Kind, e.Message)
	}
	if persist && lastJSON != nil {
		_ = m.DB.SaveLastState(ctx, serverID, lastJSON, sysJSON)
	}
	if newest != nil {
		m.Live.PublishServer(serverID, "metrics", map[string]any{"server_id": serverID, "sample": newest})
	}
}

// Hostname stores the hostname an agent reports (on connect and whenever it changes). When the server
// name follows it, the rename is recorded as an event and dashboards reload.
func (m *Metrics) Hostname(ctx context.Context, serverID, hostname string) {
	ctx = context.WithoutCancel(ctx)
	oldName, newName, err := m.DB.SyncHostname(ctx, serverID, hostname)
	if err != nil || newName == "" {
		return
	}
	_ = m.DB.AddEvent(ctx, serverID, time.Now(), "rename", oldName+" → "+newName)
	m.Live.Publish("dashboard", map[string]any{})
}

// Status records connect/disconnect transitions as events and announces them.
func (m *Metrics) Status(ctx context.Context, serverID string, online bool) {
	kind, msg := "offline", "agent disconnected"
	if online {
		kind, msg = "online", "agent connected"
	}
	_ = m.DB.AddEvent(context.WithoutCancel(ctx), serverID, time.Now(), kind, msg)
	m.Live.PublishServer(serverID, "status", map[string]any{"server_id": serverID, "online": online, "last_seen_at": time.Now().UTC().Format(time.RFC3339)})
}

func itoa(n int) string { return itoa64(int64(n)) }

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	p := len(b)
	for n > 0 {
		p--
		b[p] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		p--
		b[p] = '-'
	}
	return string(b[p:])
}
