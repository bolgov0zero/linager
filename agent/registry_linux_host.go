//go:build !windows && !darwin

package agent

import (
	"context"
	"log/slog"

	"github.com/bolgov0zero/linager/internal/config"
)

func (r *Registry) registerPlatform(cfg *config.Agent, col Collector, log *slog.Logger, dataDir string) {
	r.registerLinux(cfg, col, log, dataDir)
}

func (r *Registry) startBackground(ctx context.Context) { r.startLinuxBackground(ctx) }

// DevLinuxHost makes an agent of a development machine act as a Linux host; on Linux it is one already.
func DevLinuxHost() {}
