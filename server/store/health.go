package store

import (
	"context"
	"strconv"
)

// DatabaseFacts is what the section "Server" of the settings shows about the database.
type DatabaseFacts struct {
	Version        string
	Size           int64
	Metrics        int64
	Audit          int64
	Connections    int
	MaxConnections int
	LongestQuery   float64 // seconds the oldest running statement of this database has taken
}

// DatabaseActivity returns what changes from second to second: the connections and the longest statement.
func (s *Store) DatabaseActivity(ctx context.Context) (conns, maxConns int, longest float64, err error) {
	var limit string
	err = s.Pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM pg_stat_activity WHERE backend_type='client backend')::int,
		current_setting('max_connections'),
		coalesce((SELECT max(extract(epoch FROM now()-query_start)) FROM pg_stat_activity
			WHERE state='active' AND datname=current_database() AND pid<>pg_backend_pid()),0)::float8`).Scan(&conns, &limit, &longest)
	if err != nil {
		return 0, 0, 0, err
	}
	maxConns, _ = strconv.Atoi(limit)
	return conns, maxConns, longest, nil
}

// DatabaseSizes returns the size of the database and of its biggest parts. It reads the catalogue of every partition,
// so it is asked every few minutes, not on every request.
func (s *Store) DatabaseSizes(ctx context.Context) (DatabaseFacts, error) {
	var f DatabaseFacts
	err := s.Pool.QueryRow(ctx, `SELECT current_setting('server_version'), pg_database_size(current_database()),
		greatest(pg_total_relation_size('audit_log'), coalesce((SELECT sum(pg_total_relation_size(relid)) FROM pg_partition_tree('audit_log')),0))::bigint`).
		Scan(&f.Version, &f.Size, &f.Audit)
	if err != nil {
		return f, err
	}
	usage, err := s.MetricsUsage(ctx)
	if err != nil {
		return f, err
	}
	for _, u := range usage {
		f.Metrics += u.Bytes
	}
	return f, nil
}

// SettingBytes returns the stored JSON of a setting, or nil when there is none.
func (s *Store) SettingBytes(ctx context.Context, key string) []byte {
	var raw []byte
	if err := s.Pool.QueryRow(ctx, `SELECT value FROM settings WHERE key=$1`, key).Scan(&raw); err != nil {
		return nil
	}
	return raw
}
