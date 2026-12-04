package server

import (
	"context"
	"log/slog"
	"time"

	"github.com/bolgov0zero/linager/server/store"
)

// The server keeps three pools of database connections, so that a crowd of agents or a long roll-up cannot leave the
// interface without a connection. Together they stay well under the default max_connections (100) of PostgreSQL.
var (
	adminPool = store.PoolOptions{Name: "linager-admin", Max: 10, Min: 2}
	// what the agents send comes again in seconds: a commit does not wait for the disk
	agentsPool      = store.PoolOptions{Name: "linager-agents", Max: 10, Min: 2, AsyncCommit: true}
	maintenancePool = store.PoolOptions{Name: "linager-maintenance", Max: 3, Min: 1}
)

const poolStatsEvery = 30 * time.Second

// watchPools writes the state of a pool that ran short since the last look: somebody had to wait while the pool had all
// its connections, or gave up waiting. (A wait while the pool is still growing is the opening of a connection, not a shortage.)
func watchPools(ctx context.Context, log *slog.Logger, pools map[string]*store.Store) {
	type seen struct{ empty, canceled int64 }
	last := map[string]seen{}
	t := time.NewTicker(poolStatsEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		for name, db := range pools {
			s := db.Pool.Stat()
			now := seen{s.EmptyAcquireCount(), s.CanceledAcquireCount()}
			was := last[name]
			last[name] = now
			if now.canceled == was.canceled && (now.empty == was.empty || s.TotalConns() < s.MaxConns()) {
				continue
			}
			log.Info("database pool: waited for a connection", "pool", name, "acquired", s.AcquiredConns(), "idle", s.IdleConns(),
				"total", s.TotalConns(), "max", s.MaxConns(), "waits", now.empty-was.empty, "canceled", now.canceled-was.canceled)
		}
	}
}
