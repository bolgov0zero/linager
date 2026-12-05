package server

import (
	"context"
	"log/slog"
	"time"

	"github.com/bolgov0zero/linager/server/store"
)

// Scheduler keeps partitions, roll-ups and retention up to date, and keeps the metrics from filling the disk.
type Scheduler struct {
	DB  *store.Store
	Log *slog.Logger
	// Disk measures the file system of the database; nil: there is no disk guard.
	Disk DiskProbe
	// Pause stops and resumes the writing of the metrics (the last resort of the disk guard).
	Pause func(bool)

	warned bool
}

// The disk guard. Below guardDropBelow percent of free space the oldest metrics are dropped until guardDropUntil percent
// are free (so that it does not act on every look). When nothing is left to drop and less than guardPauseBelow bytes (or
// guardPausePct percent of a small disk) are free, the writing stops: a full disk would stop the whole database.
const (
	guardDropBelow  = 5
	guardDropUntil  = 7
	guardPauseBelow = 1 << 30
	guardPausePct   = 2
	// a partition this small holds nothing: dropping it would free nothing
	emptyPartition = 64 << 10
)

type lookbacks [4]time.Duration // raw->1m, 1m->5m, 5m->15m, 15m->1h

// The roll-up runs in two passes. Every minute only the newest buckets are computed (the open one and the ones just
// closed). Every ten minutes the wide windows catch what came late: an agent sends what it kept while it could not
// reach the server. A row is written only when it got more samples (see store.Aggregate).
var (
	recentLookback  = lookbacks{2 * time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour}
	wideLookback    = lookbacks{55 * time.Minute, 2 * time.Hour, 4 * time.Hour, 8 * time.Hour}
	startupLookback = lookbacks{55 * time.Minute, 8 * time.Hour, 24 * time.Hour, 48 * time.Hour}
)

// Tick performs one maintenance pass.
func (s *Scheduler) Tick(ctx context.Context, now time.Time, lb lookbacks) {
	// raw rows are only kept for about an hour, so the first lookback must stay within it
	for i := 0; i < 4; i++ {
		src, dst := store.Tiers[i], store.Tiers[i+1]
		if err := s.DB.Aggregate(ctx, src, dst, now.Add(-lb[i]), now); err != nil {
			s.Log.Error("aggregate", "tier", dst.Name, "err", err)
		}
	}
}

// Maintain creates upcoming partitions and drops expired ones. The retention is read every time, so a change of the
// settings needs no restart.
func (s *Scheduler) Maintain(ctx context.Context, now time.Time) {
	set, serr := s.DB.MetricsSettings(ctx)
	if serr != nil {
		s.Log.Error("metrics settings: nothing is deleted", "err", serr)
	}
	for _, t := range store.Tiers {
		if err := s.DB.EnsureRange(ctx, t, now, now.Add(2*time.Hour)); err != nil {
			s.Log.Error("ensure partitions", "tier", t.Name, "err", err)
		}
		if serr != nil {
			continue
		}
		if n, err := s.DB.DropExpired(ctx, t, set.Keep(t), now); err != nil {
			s.Log.Error("drop partitions", "tier", t.Name, "err", err)
		} else if n > 0 {
			s.Log.Info("dropped metric partitions", "tier", t.Name, "count", n)
		}
	}
}

func percent(d DiskUsage, n int) uint64 { return d.Total / 100 * uint64(n) } //nolint:gosec // small constants

// Guard looks at the disk of the database and acts when it runs out of space.
func (s *Scheduler) Guard(ctx context.Context, now time.Time) {
	if s.Disk == nil {
		return
	}
	d, ok := s.Disk()
	if !ok {
		return
	}
	set, err := s.DB.MetricsSettings(ctx)
	if err != nil {
		s.Log.Error("disk guard: metrics settings", "err", err)
		return
	}
	if low := d.Avail < percent(d, set.WarnPct); low != s.warned {
		s.warned = low
		if low {
			s.Log.Warn("the disk of the database is running out of space", "free_bytes", d.Avail, "total_bytes", d.Total)
		}
	}
	state := s.DB.GuardState(ctx)
	changed := false
	if set.DropOldest && d.Avail < percent(d, guardDropBelow) {
		if ev := s.dropOldest(ctx, now, d); ev != nil {
			state.Last, changed = ev, true
			s.Log.Warn("disk guard: dropped the oldest metrics", "bytes", ev.Bytes, "dropped", ev.Dropped)
			s.record(ctx, "metrics.guard.drop", map[string]any{"bytes": ev.Bytes, "dropped": ev.Dropped})
		}
		if now, ok := s.Disk(); ok {
			d = now
		}
	}
	pauseAt := min(uint64(guardPauseBelow), percent(d, guardPausePct))
	switch paused := state.PausedSince > 0; {
	case !paused && d.Avail < pauseAt:
		state.PausedSince, changed = now.Unix(), true
		s.Log.Error("disk guard: the writing of the metrics is stopped", "free_bytes", d.Avail)
		s.record(ctx, "metrics.guard.pause", map[string]any{"free_bytes": d.Avail})
	case paused && d.Avail >= pauseAt+pauseAt/4:
		state.PausedSince, changed = 0, true
		s.Log.Info("disk guard: the writing of the metrics is on again", "free_bytes", d.Avail)
		s.record(ctx, "metrics.guard.resume", map[string]any{"free_bytes": d.Avail})
	}
	if s.Pause != nil {
		s.Pause(state.PausedSince > 0)
	}
	if changed {
		if err := s.DB.SetGuardState(ctx, state); err != nil {
			s.Log.Error("disk guard: store the state", "err", err)
		}
	}
}

// dropOldest drops whole partitions, the finest tier first (the same dates stay in the coarser ones), the oldest first,
// and never what lies within the shortest allowed retention. It returns nil when there was nothing to drop.
func (s *Scheduler) dropOldest(ctx context.Context, now time.Time, d DiskUsage) *store.GuardEvent {
	ev := &store.GuardEvent{At: now.Unix()}
	target := percent(d, guardDropUntil)
	var freed uint64
	for _, t := range store.Tiers[1:] {
		parts, err := s.DB.Partitions(ctx, t)
		if err != nil {
			s.Log.Error("disk guard: partitions", "tier", t.Name, "err", err)
			break
		}
		floor := now.Add(-time.Duration(store.RetentionLimits[t.Name].Min) * 24 * time.Hour)
		var until time.Time
		for _, p := range parts {
			cur, ok := s.Disk()
			// the measure may be late (or look at another disk): what was dropped counts as free too
			if !ok || p.End.After(floor) || max(cur.Avail, d.Avail+freed) >= target {
				break
			}
			if p.Bytes <= emptyPartition {
				continue
			}
			if err := s.DB.DropPartition(ctx, p); err != nil {
				s.Log.Error("disk guard: drop", "partition", p.Name, "err", err)
				break
			}
			freed += uint64(p.Bytes) //nolint:gosec // a size is not negative
			ev.Bytes += p.Bytes
			until = p.End
		}
		if !until.IsZero() {
			ev.Dropped = append(ev.Dropped, store.GuardDrop{Tier: t.Name, Until: until.Unix()})
		}
	}
	if len(ev.Dropped) == 0 {
		return nil
	}
	return ev
}

// record writes what the server did by itself into the audit log.
func (s *Scheduler) record(ctx context.Context, action string, details map[string]any) {
	if err := s.DB.WriteAudit(ctx, store.Audit{Actor: "system", Action: action, TargetType: "system", Details: details}); err != nil {
		s.Log.Error("audit write failed", "action", action, "err", err)
	}
}

// RunOnce performs one wide roll-up pass (used by tests and manual triggers).
func (s *Scheduler) RunOnce(ctx context.Context) { s.Tick(ctx, time.Now(), wideLookback) }

// Run blocks until ctx ends.
func (s *Scheduler) Run(ctx context.Context) {
	s.Guard(ctx, time.Now()) // first, so that a full disk is not written to after a restart
	s.Maintain(ctx, time.Now())
	s.Tick(ctx, time.Now(), startupLookback)
	minute := time.NewTicker(time.Minute)
	maint := time.NewTicker(10 * time.Minute)
	defer minute.Stop()
	defer maint.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-minute.C:
			s.Guard(ctx, now)
			s.Tick(ctx, now, recentLookback)
		case now := <-maint.C:
			s.Maintain(ctx, now)
			s.Tick(ctx, now, wideLookback)
		}
	}
}
