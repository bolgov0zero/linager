package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// WebCheck is the last check of a resource: a GET made by the agent of its server.
type WebCheck struct {
	State string     `json:"state"` // unknown, ok, warn, crit
	Code  *int       `json:"code"`
	Text  string     `json:"text"` // the status line, or why there was no answer
	MS    *int       `json:"ms"`
	At    *time.Time `json:"at"`
}

// WebResource is a web interface opened through the intermediary of a server.
type WebResource struct {
	ID         int64
	ServerID   string
	ServerName string
	GroupID    *int64 // the folder it stands in: its own, or else the one of its server
	OwnGroup   *int64 // the folder that was chosen for it; nil: it follows its server
	Name       string
	Icon       string
	Address    string
	CreatedAt  time.Time
	Access     []int64 // the operators who may open it
	Favorite   bool    // for the user the list was made for
	Check      WebCheck
	ProxyOn    bool // the intermediary of its server is on
	// TLSMode is how the certificate of an https address is judged: "off", "pin" (only the one with the fingerprint TLSPin) or "verify".
	TLSMode string
	TLSPin  string
	// Kind is "web" or "tcp"; LocalPort is the port a TCP resource would like at the computer of the person (0: any).
	Kind      string
	LocalPort int
}

const webCols = `r.id, r.server_id::text, s.name, COALESCE(r.group_id, s.group_id), r.name, r.icon, r.address, r.created_at,
	COALESCE((SELECT array_agg(a.user_id ORDER BY a.user_id) FROM web_resource_access a WHERE a.resource_id=r.id), '{}'),
	EXISTS(SELECT 1 FROM web_favorites f WHERE f.resource_id=r.id AND f.user_id=$1),
	r.check_state, r.check_code, r.check_text, r.check_ms, r.checked_at, s.proxy_enabled, r.tls_mode, r.tls_pin, r.group_id, r.kind, r.local_port`

func scanWeb(r pgx.Row) (*WebResource, error) {
	var w WebResource
	if err := r.Scan(&w.ID, &w.ServerID, &w.ServerName, &w.GroupID, &w.Name, &w.Icon, &w.Address, &w.CreatedAt, &w.Access, &w.Favorite,
		&w.Check.State, &w.Check.Code, &w.Check.Text, &w.Check.MS, &w.Check.At, &w.ProxyOn, &w.TLSMode, &w.TLSPin, &w.OwnGroup, &w.Kind, &w.LocalPort); err != nil {
		return nil, notFound(err)
	}
	return &w, nil
}

// WebResources lists the resources a user may open: an administrator all of them, an operator the ones it was given; the
// auditor and others none.
func (s *Store) WebResources(ctx context.Context, userID int64, role string) ([]*WebResource, error) {
	q := `SELECT ` + webCols + ` FROM web_resources r JOIN servers s ON s.id=r.server_id `
	switch role {
	case RoleAdmin:
	case RoleOperator:
		q += `WHERE EXISTS (SELECT 1 FROM web_resource_access a WHERE a.resource_id=r.id AND a.user_id=$1) `
	default:
		return []*WebResource{}, nil
	}
	rows, err := s.Pool.Query(ctx, q+`ORDER BY lower(r.name), r.id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*WebResource{}
	for rows.Next() {
		w, err := scanWeb(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// WebResourceFor returns a resource the user may open (not found for any other: it does not exist for them).
func (s *Store) WebResourceFor(ctx context.Context, id, userID int64, role string) (*WebResource, error) {
	w, err := scanWeb(s.Pool.QueryRow(ctx, `SELECT `+webCols+` FROM web_resources r JOIN servers s ON s.id=r.server_id WHERE r.id=$2`, userID, id))
	if err != nil {
		return nil, err
	}
	if role == RoleAdmin {
		return w, nil
	}
	if role == RoleOperator {
		for _, u := range w.Access {
			if u == userID {
				return w, nil
			}
		}
	}
	return nil, ErrNotFound
}

// WebTarget is what the check needs of a resource.
type WebTarget struct {
	ID       int64
	ServerID string
	Address  string
	Allow    string
	TLSMode  string
	TLSPin   string
	Kind     string
}

// WebTargets lists the resources whose server has the intermediary on.
func (s *Store) WebTargets(ctx context.Context) ([]WebTarget, error) {
	rows, err := s.Pool.Query(ctx, `SELECT r.id, r.server_id::text, r.address, s.proxy_allow, r.tls_mode, r.tls_pin, r.kind FROM web_resources r JOIN servers s ON s.id=r.server_id WHERE s.proxy_enabled ORDER BY r.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WebTarget
	for rows.Next() {
		var t WebTarget
		if err := rows.Scan(&t.ID, &t.ServerID, &t.Address, &t.Allow, &t.TLSMode, &t.TLSPin, &t.Kind); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// CreateWebResource adds a resource with the operators who may open it.
func (s *Store) CreateWebResource(ctx context.Context, w *WebResource) (int64, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO web_resources (server_id, name, icon, address, tls_mode, tls_pin, group_id, kind, local_port) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`, w.ServerID, w.Name, w.Icon, w.Address, w.TLSMode, w.TLSPin, w.OwnGroup, w.Kind, w.LocalPort).Scan(&id); err != nil {
		return 0, err
	}
	if err := setWebAccess(ctx, tx, id, w.Access); err != nil {
		return 0, err
	}
	return id, tx.Commit(ctx)
}

// UpdateWebResource changes a resource; a new address or server resets the last check.
func (s *Store) UpdateWebResource(ctx context.Context, w *WebResource) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx, `UPDATE web_resources SET name=$2, icon=$3, updated_at=now(),
		check_state=CASE WHEN server_id=$4::uuid AND address=$5 AND tls_mode=$6 AND tls_pin=$7 THEN check_state ELSE 'unknown' END,
		server_id=$4::uuid, address=$5, tls_mode=$6, tls_pin=$7, group_id=$8, local_port=$9 WHERE id=$1`, w.ID, w.Name, w.Icon, w.ServerID, w.Address, w.TLSMode, w.TLSPin, w.OwnGroup, w.LocalPort)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	if err := setWebAccess(ctx, tx, w.ID, w.Access); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func setWebAccess(ctx context.Context, tx pgx.Tx, id int64, users []int64) error {
	if _, err := tx.Exec(ctx, `DELETE FROM web_resource_access WHERE resource_id=$1`, id); err != nil {
		return err
	}
	for _, u := range users {
		if _, err := tx.Exec(ctx, `INSERT INTO web_resource_access (resource_id, user_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, id, u); err != nil {
			return err
		}
	}
	return nil
}

// DeleteWebResource removes a resource (its access and favourites go with it).
func (s *Store) DeleteWebResource(ctx context.Context, id int64) error {
	tag, err := s.Pool.Exec(ctx, `DELETE FROM web_resources WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetWebCheck keeps the last check of a resource.
func (s *Store) SetWebCheck(ctx context.Context, id int64, c WebCheck) error {
	_, err := s.Pool.Exec(ctx, `UPDATE web_resources SET check_state=$2, check_code=$3, check_text=$4, check_ms=$5, checked_at=now() WHERE id=$1`, id, c.State, c.Code, c.Text, c.MS)
	return err
}

// SetWebFavorite marks (on) or unmarks a resource for a user; doing it twice changes nothing.
func (s *Store) SetWebFavorite(ctx context.Context, userID, id int64, on bool) error {
	if on {
		_, err := s.Pool.Exec(ctx, `INSERT INTO web_favorites (user_id, resource_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, userID, id)
		return err
	}
	_, err := s.Pool.Exec(ctx, `DELETE FROM web_favorites WHERE user_id=$1 AND resource_id=$2`, userID, id)
	return err
}

// OperatorIDs returns those of the ids that are users with the role of an operator, in the order of the ids.
func (s *Store) OperatorIDs(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return []int64{}, nil
	}
	rows, err := s.Pool.Query(ctx, `SELECT u.id FROM users u JOIN user_roles ur ON ur.user_id=u.id JOIN roles r ON r.id=ur.role_id WHERE u.id = ANY($1) AND r.name=$2 ORDER BY u.id`, ids, RoleOperator)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// ServerProxy returns whether the intermediary of a server is on and its list of the allowed addresses.
func (s *Store) ServerProxy(ctx context.Context, serverID string) (bool, string, error) {
	var on bool
	var allow string
	err := s.Pool.QueryRow(ctx, `SELECT proxy_enabled, proxy_allow FROM servers WHERE id::text=$1`, serverID).Scan(&on, &allow)
	return on, allow, notFound(err)
}

// SetServerProxy turns the intermediary of a server on or off and replaces its list of the allowed addresses.
func (s *Store) SetServerProxy(ctx context.Context, serverID string, on bool, allow string) error {
	tag, err := s.Pool.Exec(ctx, `UPDATE servers SET proxy_enabled=$2, proxy_allow=$3 WHERE id::text=$1`, serverID, on, allow)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ProxyServers returns the ids of the servers whose intermediary is on.
func (s *Store) ProxyServers(ctx context.Context) (map[string]bool, error) {
	rows, err := s.Pool.Query(ctx, `SELECT id::text FROM servers WHERE proxy_enabled`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// SetWebFolder moves a resource to a folder (nil: back to the folder of its server). A folder that does not exist is ErrNotFound.
func (s *Store) SetWebFolder(ctx context.Context, id int64, folder *int64) error {
	tag, err := s.Pool.Exec(ctx, `UPDATE web_resources SET group_id=$2 WHERE id=$1`, id, folder)
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "23503" {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
