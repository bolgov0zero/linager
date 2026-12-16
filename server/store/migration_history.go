package store

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// The history of the load and the events of a device, as they go from one server to another.

// HistoryEvent is an event of a device.
type HistoryEvent struct {
	TS      time.Time `json:"ts"`
	Kind    string    `json:"kind"`
	Message string    `json:"message"`
}

// HistoryRows is a piece of one tier, a column per array: Samples only for the rolled-up tiers.
type HistoryRows struct {
	Tier    string      `json:"tier"`
	TS      []time.Time `json:"ts"`
	Samples []int32     `json:"samples,omitempty"`
	Cols    [][]float32 `json:"cols"`
}

// historyColumns are the value columns of a tier, without server_id, ts and samples.
func historyColumns(tier string) []string {
	if tier == "raw" {
		return []string{"cpu", "mem", "disk", "rx", "tx", "load1"}
	}
	var out []string
	for _, m := range metricNames {
		out = append(out, m+"_avg", m+"_min", m+"_max", m+"_p95")
	}
	return out
}

// HistoryCount is how many rows of a tier a device has.
func (s *Store) HistoryCount(ctx context.Context, serverID string, tr Tier) (n int64, err error) {
	err = s.Pool.QueryRow(ctx, `SELECT count(*) FROM `+tr.Table+` WHERE server_id=$1`, serverID).Scan(&n)
	return n, err
}

// ReadHistory returns at most limit rows of a tier that come after `after`, oldest first.
func (s *Store) ReadHistory(ctx context.Context, serverID string, tr Tier, after time.Time, limit int) (*HistoryRows, error) {
	cols := historyColumns(tr.Name)
	sel := "ts, " + strings.Join(cols, ", ")
	if tr.Name != "raw" {
		sel = "ts, samples, " + strings.Join(cols, ", ")
	}
	rows, err := s.Pool.Query(ctx, `SELECT `+sel+` FROM `+tr.Table+` WHERE server_id=$1 AND ts > $2 ORDER BY ts LIMIT $3`, serverID, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &HistoryRows{Tier: tr.Name, Cols: make([][]float32, len(cols))}
	for rows.Next() {
		var ts time.Time
		var samples int32
		vals := make([]float32, len(cols))
		dest := []any{&ts}
		if tr.Name != "raw" {
			dest = append(dest, &samples)
		}
		for i := range vals {
			dest = append(dest, &vals[i])
		}
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		out.TS = append(out.TS, ts)
		if tr.Name != "raw" {
			out.Samples = append(out.Samples, samples)
		}
		for i, v := range vals {
			out.Cols[i] = append(out.Cols[i], v)
		}
	}
	return out, rows.Err()
}

// WriteHistory stores a piece of history under a device; rows older than cutoff (the server keeps less) are dropped and
// rows that are there already are left alone, so a piece may be sent again.
func (s *Store) WriteHistory(ctx context.Context, serverID string, h *HistoryRows, cutoff time.Time) error {
	tr, ok := TierByName(h.Tier)
	if !ok {
		return fmt.Errorf("unknown tier %q", h.Tier)
	}
	cols := historyColumns(tr.Name)
	if len(h.Cols) != len(cols) || tr.Name != "raw" && len(h.Samples) != len(h.TS) {
		return fmt.Errorf("a damaged piece of history")
	}
	for _, c := range h.Cols {
		if len(c) != len(h.TS) {
			return fmt.Errorf("a damaged piece of history")
		}
	}
	// the rows are oldest first: skip what is too old, or from the future (a clock that is far off makes no partitions)
	from, to := 0, len(h.TS)
	for from < to && h.TS[from].Before(cutoff) {
		from++
	}
	future := time.Now().Add(24 * time.Hour)
	for to > from && h.TS[to-1].After(future) {
		to--
	}
	if from == to {
		return nil
	}
	if err := s.EnsureRange(ctx, tr, h.TS[from], h.TS[to-1].Add(time.Second)); err != nil {
		return err
	}
	names, params, args := []string{"server_id", "ts"}, []string{"$2::timestamptz[]"}, []any{serverID, h.TS[from:to]}
	if tr.Name != "raw" {
		args = append(args, h.Samples[from:to])
		names, params = append(names, "samples"), append(params, fmt.Sprintf("$%d::integer[]", len(args)))
	}
	for i, c := range cols {
		args = append(args, h.Cols[i][from:to])
		names, params = append(names, c), append(params, fmt.Sprintf("$%d::real[]", len(args)))
	}
	_, err := s.Pool.Exec(ctx, `INSERT INTO `+tr.Table+` (`+strings.Join(names, ", ")+`)
		SELECT $1, * FROM unnest(`+strings.Join(params, ", ")+`) ON CONFLICT DO NOTHING`, args...)
	return err
}

// DeleteHistory removes the history stored under an id (of a device that never came).
func (s *Store) DeleteHistory(ctx context.Context, serverID string) error {
	for _, tr := range Tiers {
		if _, err := s.Pool.Exec(ctx, `DELETE FROM `+tr.Table+` WHERE server_id=$1`, serverID); err != nil {
			return err
		}
	}
	return nil
}

// AllEvents returns the latest events of a device, oldest first, for a move to another server.
func (s *Store) AllEvents(ctx context.Context, serverID string) ([]HistoryEvent, error) {
	rows, err := s.Pool.Query(ctx, `SELECT ts, kind, message FROM (SELECT ts, kind, message FROM events WHERE server_id=$1 ORDER BY ts DESC LIMIT 5000) e ORDER BY ts`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HistoryEvent{}
	for rows.Next() {
		var e HistoryEvent
		if err := rows.Scan(&e.TS, &e.Kind, &e.Message); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// HoldEvents keeps the events of an expected device until its row is there.
func (s *Store) HoldEvents(ctx context.Context, serverID string, events []byte) error {
	_, err := s.Pool.Exec(ctx, `UPDATE migration_expected SET events=$2 WHERE server_id=$1 AND arrived_at IS NULL`, serverID, events)
	return err
}
