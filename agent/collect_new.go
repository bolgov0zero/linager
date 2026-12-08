//go:build !windows && !darwin

package agent

import "context"

// NewCollector returns the /proc-based collector and starts background refreshers
// for the slow-changing values (failed services, apt updates).
func NewCollector(ctx context.Context) Collector {
	c := &linuxCollector{lxc: inLXC()}
	c.slow.updates = -1
	go c.refreshSlow(ctx)
	return c
}
