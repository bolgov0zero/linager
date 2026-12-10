package store

import (
	"context"
	"time"
)

// AgentCert is what the page of the certificates knows about an agent. CA and ServerGeneration are 0 for an agent that
// has not connected since the server began to keep them.
type AgentCert struct {
	ID               string
	Name             string
	OS               string
	Version          string
	NotAfter         *time.Time
	CA               int
	ServerGeneration int
}

// SetAgentCert keeps what a connection of an agent showed.
func (s *Store) SetAgentCert(ctx context.Context, id string, notAfter time.Time, ca, serverGeneration int) error {
	_, err := s.Pool.Exec(ctx, `UPDATE servers SET cert_not_after=$2, cert_ca=$3, server_generation=$4 WHERE id=$1`, id, notAfter, ca, serverGeneration)
	return err
}

// AgentCerts lists every registered agent, by name.
func (s *Store) AgentCerts(ctx context.Context) ([]AgentCert, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id::text, name, os, agent_version, cert_not_after, cert_ca, server_generation FROM servers ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []AgentCert{}
	for rows.Next() {
		var a AgentCert
		if err := rows.Scan(&a.ID, &a.Name, &a.OS, &a.Version, &a.NotAfter, &a.CA, &a.ServerGeneration); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
