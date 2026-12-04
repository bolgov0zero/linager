package store

import (
	"context"
	"time"
)

// MaxQSLog is how many entries the log of one Quick Support file keeps: the oldest go first.
const MaxQSLog = 500

// qsLogMerge is the longest break of a connection of one run of the program that stays one entry.
const qsLogMerge = 5 * time.Minute

// QSConnection is an entry of the log of a file.
type QSConnection struct {
	Host      string
	User      string
	Address   string
	StartedAt time.Time
	EndedAt   *time.Time // nil: connected now
}

// QSConnected opens the entry of a run of the program, or continues it after a short break, and returns its id.
func (s *Store) QSConnected(ctx context.Context, fileID int64, computerID, host, user, address string) (int64, error) {
	var id int64
	err := s.Pool.QueryRow(ctx, `UPDATE qs_connections SET ended_at=NULL, seen_at=now(), host=$3, username=$4, address=$5
		WHERE id=(SELECT id FROM qs_connections WHERE file_id=$1 AND computer_id=$2 AND coalesce(ended_at, seen_at) > now()-make_interval(secs => $6)
			ORDER BY id DESC LIMIT 1) RETURNING id`, fileID, computerID, host, user, address, qsLogMerge.Seconds()).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err := s.Pool.QueryRow(ctx, `INSERT INTO qs_connections (file_id, computer_id, host, username, address) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		fileID, computerID, host, user, address).Scan(&id); err != nil {
		return 0, err
	}
	_, err = s.Pool.Exec(ctx, `DELETE FROM qs_connections WHERE file_id=$1 AND id NOT IN (SELECT id FROM qs_connections WHERE file_id=$1 ORDER BY id DESC LIMIT $2)`,
		fileID, MaxQSLog)
	return id, err
}

// QSSeen notes that the connection of an entry still answers.
func (s *Store) QSSeen(ctx context.Context, id int64) error {
	_, err := s.Pool.Exec(ctx, `UPDATE qs_connections SET seen_at=now() WHERE id=$1 AND ended_at IS NULL`, id)
	return err
}

// QSDisconnected closes an entry.
func (s *Store) QSDisconnected(ctx context.Context, id int64) error {
	_, err := s.Pool.Exec(ctx, `UPDATE qs_connections SET seen_at=now(), ended_at=now() WHERE id=$1 AND ended_at IS NULL`, id)
	return err
}

// QSCloseStale closes what a server that stopped left open, at the last time the computer was heard.
func (s *Store) QSCloseStale(ctx context.Context) error {
	_, err := s.Pool.Exec(ctx, `UPDATE qs_connections SET ended_at=seen_at WHERE ended_at IS NULL`)
	return err
}

// QSLog returns the log of a file, the newest first.
func (s *Store) QSLog(ctx context.Context, fileID int64) ([]QSConnection, error) {
	rows, err := s.Pool.Query(ctx, `SELECT host, username, address, started_at, ended_at FROM qs_connections WHERE file_id=$1 ORDER BY started_at DESC, id DESC LIMIT $2`,
		fileID, MaxQSLog)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []QSConnection{}
	for rows.Next() {
		var c QSConnection
		if err := rows.Scan(&c.Host, &c.User, &c.Address, &c.StartedAt, &c.EndedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
