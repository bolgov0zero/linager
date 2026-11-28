package store

import "context"

// Favorite is a server in a mode of connection, marked by a user.
type Favorite struct {
	ServerID string
	Mode     string
}

// FavoriteModes are the modes of the Console that can be marked.
var FavoriteModes = []string{"term", "rdp", "asst"}

// Favorites returns the records of a user, oldest first.
func (s *Store) Favorites(ctx context.Context, userID int64) ([]Favorite, error) {
	rows, err := s.Pool.Query(ctx, `SELECT server_id::text, mode FROM favorites WHERE user_id=$1 ORDER BY created_at, server_id, mode`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Favorite{}
	for rows.Next() {
		var f Favorite
		if err := rows.Scan(&f.ServerID, &f.Mode); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// SetFavorite marks (on) or unmarks a record; doing it twice changes nothing.
func (s *Store) SetFavorite(ctx context.Context, userID int64, serverID, mode string, on bool) error {
	if on {
		_, err := s.Pool.Exec(ctx, `INSERT INTO favorites (user_id, server_id, mode) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, userID, serverID, mode)
		return err
	}
	_, err := s.Pool.Exec(ctx, `DELETE FROM favorites WHERE user_id=$1 AND server_id::text=$2 AND mode=$3`, userID, serverID, mode)
	return err
}
