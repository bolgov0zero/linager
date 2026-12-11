//go:build windows

package console

import (
	"context"
	"errors"
)

// The Windows build is the agent only: nothing here talks to a server on this computer.
type serverDB struct{}

// Close releases nothing.
func (p *Probe) Close() {}

// Server is never asked for on Windows.
func (p *Probe) Server(context.Context) *ServerStatus {
	return &ServerStatus{Clients: -1, Pending: -1, Users: -1}
}

// Latest: the agent is updated from its server, not from the releases.
func (p *Probe) Latest(context.Context) string { return "" }

// Audit has no server database to write to.
func (p *Probe) Audit(context.Context, string, bool) {}

// Fingerprint belongs to the server.
func (p *Probe) Fingerprint() (fp, listen string, err error) {
	return "", "", errors.New("no server on Windows")
}
