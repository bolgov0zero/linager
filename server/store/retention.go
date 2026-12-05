package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

const day = 24 * time.Hour

// MetricsSettings are how long the rolled-up metrics are kept (days) and what happens when the disk runs out of space.
// The raw tier is not a setting: it serves the chart of the last hour and the roll-up.
type MetricsSettings struct {
	M1  int `json:"m1"`
	M5  int `json:"m5"`
	M15 int `json:"m15"`
	H1  int `json:"h1"`
	// WarnPct: warn when less than this share of the disk is free.
	WarnPct int `json:"warn_pct"`
	// DropOldest: when the disk is almost full the oldest metrics are dropped, so that the new ones are still written.
	DropOldest bool `json:"drop_oldest"`
}

// Limit is the shortest and the longest time a tier may be kept, in days. The shortest is one partition: nothing
// shorter can be done, as whole partitions are dropped.
type Limit struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// RetentionLimits are the limits of the tiers that are settings, by tier name.
var RetentionLimits = map[string]Limit{"1m": {1, 90}, "5m": {7, 365}, "15m": {30, 730}, "1h": {30, 1825}}

// The bounds of the warning threshold: it must come before the disk guard acts.
const (
	MinWarnPct = 8
	MaxWarnPct = 50
)

const metricsSettingsKey = "metrics.retention"

// DefaultMetricsSettings are used until the administrator changes them.
func DefaultMetricsSettings() MetricsSettings {
	d := func(name string) int {
		t, _ := TierByName(name)
		return int(t.DefaultRetention / day)
	}
	return MetricsSettings{M1: d("1m"), M5: d("5m"), M15: d("15m"), H1: d("1h"), WarnPct: 15, DropOldest: true}
}

func (m MetricsSettings) days(tier string) int {
	switch tier {
	case "1m":
		return m.M1
	case "5m":
		return m.M5
	case "15m":
		return m.M15
	case "1h":
		return m.H1
	}
	return 0
}

// Keep is how long a tier is kept.
func (m MetricsSettings) Keep(t Tier) time.Duration {
	if d := m.days(t.Name); d > 0 {
		return time.Duration(d) * day
	}
	return t.DefaultRetention
}

// Validate checks the limits and that a coarser tier is not kept for less time than a finer one.
func (m MetricsSettings) Validate() error {
	prev := 0
	for _, t := range Tiers[1:] {
		d, l := m.days(t.Name), RetentionLimits[t.Name]
		if d < l.Min || d > l.Max {
			return fmt.Errorf("the tier %s must be kept for %d..%d days", t.Name, l.Min, l.Max)
		}
		if d < prev {
			return errors.New("a coarser tier cannot be kept for less time than a finer one")
		}
		prev = d
	}
	if m.WarnPct < MinWarnPct || m.WarnPct > MaxWarnPct {
		return fmt.Errorf("the warning threshold must be %d..%d percent", MinWarnPct, MaxWarnPct)
	}
	return nil
}

// Shortens reports whether some tier is kept for less time than before, so that data is going to be deleted.
func (m MetricsSettings) Shortens(was MetricsSettings) bool {
	return slices.ContainsFunc(Tiers[1:], func(t Tier) bool { return m.days(t.Name) < was.days(t.Name) })
}

// MetricsSettings reads the stored settings; the defaults stand for what is missing or no longer valid.
func (s *Store) MetricsSettings(ctx context.Context) (MetricsSettings, error) {
	var raw []byte
	err := s.Pool.QueryRow(ctx, `SELECT value FROM settings WHERE key=$1`, metricsSettingsKey).Scan(&raw)
	if err = notFound(err); errors.Is(err, ErrNotFound) {
		return DefaultMetricsSettings(), nil
	} else if err != nil {
		return MetricsSettings{}, err // do not delete anything by the defaults when the settings cannot be read
	}
	m := DefaultMetricsSettings()
	var text string
	if json.Unmarshal(raw, &text) != nil || json.Unmarshal([]byte(text), &m) != nil || m.Validate() != nil {
		return MetricsSettings{}, errors.New("the stored metrics settings are not valid")
	}
	return m, nil
}

// SetMetricsSettings stores valid settings.
func (s *Store) SetMetricsSettings(ctx context.Context, m MetricsSettings) error {
	if err := m.Validate(); err != nil {
		return err
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return s.SetSetting(ctx, metricsSettingsKey, string(b))
}

// Partition is one child table of a tier.
type Partition struct {
	Name       string
	Start, End time.Time
	Bytes      int64
}

// Partitions lists the partitions of a tier, the oldest first.
func (s *Store) Partitions(ctx context.Context, tr Tier) ([]Partition, error) {
	rows, err := s.Pool.Query(ctx, `SELECT c.relname, pg_total_relation_size(c.oid) FROM pg_inherits i
		JOIN pg_class c ON c.oid=i.inhrelid JOIN pg_class p ON p.oid=i.inhparent WHERE p.relname=$1`, tr.Table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Partition
	for rows.Next() {
		var p Partition
		if err := rows.Scan(&p.Name, &p.Bytes); err != nil {
			return nil, err
		}
		start, err := time.Parse(layouts[tr.Gran], p.Name[len(tr.Table)+1:])
		if err != nil {
			continue
		}
		p.Start, p.End = tr.Gran.Bounds(start)
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Partition) int { return a.Start.Compare(b.Start) })
	return out, rows.Err()
}

// DropPartition drops one partition.
func (s *Store) DropPartition(ctx context.Context, p Partition) error {
	if _, err := s.Pool.Exec(ctx, "DROP TABLE IF EXISTS "+p.Name); err != nil {
		return err
	}
	s.ensured.Delete(p.Name)
	return nil
}

// TierUsage is what a tier takes on the disk now. Rows and RowBytes are of the partitions the planner has counted: the
// two together tell the size of a row.
type TierUsage struct {
	Bytes    int64
	Rows     int64
	RowBytes int64
}

// MetricsUsage returns the size of every tier by name.
func (s *Store) MetricsUsage(ctx context.Context) (map[string]TierUsage, error) {
	out := map[string]TierUsage{}
	for _, t := range Tiers {
		var u TierUsage
		err := s.Pool.QueryRow(ctx, `SELECT coalesce(sum(pg_total_relation_size(c.oid)),0)::bigint, coalesce(sum(c.reltuples) FILTER (WHERE c.reltuples > 0),0)::bigint,
				coalesce(sum(pg_total_relation_size(c.oid)) FILTER (WHERE c.reltuples > 0),0)::bigint
			FROM pg_inherits i JOIN pg_class c ON c.oid=i.inhrelid JOIN pg_class p ON p.oid=i.inhparent WHERE p.relname=$1`, t.Table).Scan(&u.Bytes, &u.Rows, &u.RowBytes)
		if err != nil {
			return nil, err
		}
		out[t.Name] = u
	}
	return out, nil
}

// ServerCount is the number of servers that write metrics.
func (s *Store) ServerCount(ctx context.Context) (int, error) {
	var n int
	err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM servers`).Scan(&n)
	return n, err
}

// DataDirectory is where PostgreSQL keeps the data, when the account of the server may ask.
func (s *Store) DataDirectory(ctx context.Context) (dir string, major int) {
	var num int
	if err := s.Pool.QueryRow(ctx, `SELECT current_setting('server_version_num')::int`).Scan(&num); err == nil {
		major = num / 10000
	}
	if err := s.Pool.QueryRow(ctx, `SELECT current_setting('data_directory')`).Scan(&dir); err != nil {
		dir = ""
	}
	return dir, major
}

// GuardDrop is what the disk guard deleted of one tier: everything before Until.
type GuardDrop struct {
	Tier  string `json:"tier"`
	Until int64  `json:"until"`
}

// GuardEvent is the last time the disk guard deleted data.
type GuardEvent struct {
	At      int64       `json:"at"`
	Bytes   int64       `json:"bytes"`
	Dropped []GuardDrop `json:"dropped"`
}

// GuardState is what the disk guard has done.
type GuardState struct {
	Last *GuardEvent `json:"last"`
	// PausedSince is when the writing of the metrics stopped (0: it is on).
	PausedSince int64 `json:"paused_since"`
}

const guardStateKey = "metrics.guard"

// GuardState reads the state of the disk guard.
func (s *Store) GuardState(ctx context.Context) GuardState {
	var g GuardState
	if v := s.Setting(ctx, guardStateKey); v != "" {
		_ = json.Unmarshal([]byte(v), &g)
	}
	return g
}

// SetGuardState stores the state of the disk guard.
func (s *Store) SetGuardState(ctx context.Context, g GuardState) error {
	b, err := json.Marshal(g)
	if err != nil {
		return err
	}
	return s.SetSetting(ctx, guardStateKey, string(b))
}
