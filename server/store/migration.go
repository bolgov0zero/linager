package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Moving devices to another Linager server (migration 00046). The source holds a job per device, the target what it
// expects; see server/migration.go.

// Passport is what a device takes with it to another server: everything an administrator has set on it, and no rights.
type Passport struct {
	Pubkey       []byte             `json:"pubkey"`
	Name         string             `json:"name"`
	NameCustom   bool               `json:"name_custom"`
	Hostname     string             `json:"hostname"`
	Address      string             `json:"address"`
	OS           string             `json:"os"`
	AgentVersion string             `json:"agent_version"`
	Note         string             `json:"note,omitempty"`
	NoteBy       string             `json:"note_by,omitempty"`
	Folder       []string           `json:"folder,omitempty"` // the names from the top folder down; empty: no folder
	Tags         []PassportTag      `json:"tags,omitempty"`
	ProxyOn      bool               `json:"proxy_on,omitempty"`
	ProxyAllow   string             `json:"proxy_allow,omitempty"`
	Resources    []PassportResource `json:"resources,omitempty"`
	Ignored      []string           `json:"ignored,omitempty"`
	Autorun      string             `json:"autorun,omitempty"`
	AutorunOn    bool               `json:"autorun_on,omitempty"`
	Assistant    json.RawMessage    `json:"assistant,omitempty"`
	// Set by the target: the folder chosen there instead of the one of the source. FolderSet with a nil FolderID: none.
	FolderSet bool   `json:"folder_set,omitempty"`
	FolderID  *int64 `json:"folder_id,omitempty"`
}

// PassportTag is a tag by its name; the colour is taken when the target does not know the name.
type PassportTag struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// PassportResource is a resource of the intermediary of the device. Folder is its own folder; nil: it follows the device.
type PassportResource struct {
	Name      string   `json:"name"`
	Icon      string   `json:"icon"`
	Address   string   `json:"address"`
	TLSMode   string   `json:"tls_mode"`
	TLSPin    string   `json:"tls_pin,omitempty"`
	Kind      string   `json:"kind"`
	LocalPort int      `json:"local_port,omitempty"`
	Folder    []string `json:"folder,omitempty"`
}

// folderPath is the names of a folder and of the folders above it, from the top.
func folderPath(t *tree, id *int64) []string {
	var out []string
	for n := 0; id != nil && n <= len(t.parent); n++ {
		if !t.has(*id) {
			break
		}
		out = append([]string{t.name[*id]}, out...)
		id = t.parent[*id]
	}
	return out
}

// PassportOf reads the passport of a device.
func (s *Store) PassportOf(ctx context.Context, serverID string) (*Passport, error) {
	p := &Passport{}
	var group *int64
	var assistant []byte
	err := s.Pool.QueryRow(ctx, `SELECT agent_pubkey, name, name_custom, hostname, address, os, agent_version, note, note_updated_by,
		group_id, proxy_enabled, proxy_allow, terminal_autorun, terminal_autorun_enabled, assistant FROM servers WHERE id::text=$1`, serverID).
		Scan(&p.Pubkey, &p.Name, &p.NameCustom, &p.Hostname, &p.Address, &p.OS, &p.AgentVersion, &p.Note, &p.NoteBy,
			&group, &p.ProxyOn, &p.ProxyAllow, &p.Autorun, &p.AutorunOn, &assistant)
	if err != nil {
		return nil, notFound(err)
	}
	p.Assistant = assistant
	t, err := loadTree(ctx, s.Pool)
	if err != nil {
		return nil, err
	}
	p.Folder = folderPath(t, group)
	tags, err := s.ServerTags(ctx, serverID)
	if err != nil {
		return nil, err
	}
	for _, tg := range tags {
		p.Tags = append(p.Tags, PassportTag{Name: tg.Name, Color: tg.Color})
	}
	if p.Ignored, err = s.IgnoredServices(ctx, serverID); err != nil {
		return nil, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT name, icon, address, tls_mode, tls_pin, kind, local_port, group_id FROM web_resources WHERE server_id::text=$1 ORDER BY id`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r PassportResource
		var own *int64
		if err := rows.Scan(&r.Name, &r.Icon, &r.Address, &r.TLSMode, &r.TLSPin, &r.Kind, &r.LocalPort, &own); err != nil {
			return nil, err
		}
		r.Folder = folderPath(t, own)
		p.Resources = append(p.Resources, r)
	}
	return p, rows.Err()
}

/* ---------- the source ---------- */

// MigrationJob is the move of one device, kept by the server it leaves.
type MigrationJob struct {
	ServerID    string    `json:"id"`
	Attempt     string    `json:"attempt"`
	Name        string    `json:"name"`
	OS          string    `json:"os"`
	Target      string    `json:"target"`
	TargetID    string    `json:"target_id"`
	Address     string    `json:"address"`
	Fingerprint string    `json:"fingerprint"`
	History     bool      `json:"history"`
	State       string    `json:"state"`
	Progress    int       `json:"progress"`
	Error       string    `json:"error"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	ExpiresAt   time.Time `json:"expires_at"`
	Pubkey      []byte    `json:"pubkey"` // how the target names the same device
}

// Active reports whether the device may still move.
func (j *MigrationJob) Active() bool {
	return j.State != "done" && j.State != "failed" && j.State != "canceled"
}

const jobCols = `server_id::text, attempt, name, os, target, target_id, address, fingerprint, history, state, progress, error, created_by, created_at, expires_at, pubkey`

func scanJob(r pgx.Row) (*MigrationJob, error) {
	var j MigrationJob
	if err := r.Scan(&j.ServerID, &j.Attempt, &j.Name, &j.OS, &j.Target, &j.TargetID, &j.Address, &j.Fingerprint, &j.History, &j.State,
		&j.Progress, &j.Error, &j.CreatedBy, &j.CreatedAt, &j.ExpiresAt, &j.Pubkey); err != nil {
		return nil, notFound(err)
	}
	return &j, nil
}

// SaveMigrationJob adds the job of a device or replaces the one it had.
func (s *Store) SaveMigrationJob(ctx context.Context, j *MigrationJob) error {
	_, err := s.Pool.Exec(ctx, `INSERT INTO migration_jobs (server_id, attempt, name, os, target, target_id, address, fingerprint, history, created_by, expires_at, pubkey)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (server_id) DO UPDATE SET attempt=$2, name=$3, os=$4, target=$5, target_id=$6, address=$7, fingerprint=$8, history=$9,
			state='waiting', progress=0, error='', created_by=$10, created_at=now(), updated_at=now(), expires_at=$11, pubkey=$12`,
		j.ServerID, j.Attempt, j.Name, j.OS, j.Target, j.TargetID, j.Address, j.Fingerprint, j.History, j.CreatedBy, j.ExpiresAt, j.Pubkey)
	return err
}

// MigrationJob is the job of a device; ErrNotFound without one.
func (s *Store) MigrationJob(ctx context.Context, serverID string) (*MigrationJob, error) {
	return scanJob(s.Pool.QueryRow(ctx, `SELECT `+jobCols+` FROM migration_jobs WHERE server_id::text=$1`, serverID))
}

// MigrationJobs lists the jobs, the oldest first.
func (s *Store) MigrationJobs(ctx context.Context) ([]*MigrationJob, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+jobCols+` FROM migration_jobs ORDER BY created_at, lower(name)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*MigrationJob{}
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// SetMigrationState changes the state of an attempt that is still going; it reports whether it was. A canceled or
// finished attempt, and one that was replaced, is left as it is, so a late message of an agent changes nothing.
func (s *Store) SetMigrationState(ctx context.Context, serverID, attempt, state, reason string) (bool, error) {
	ct, err := s.Pool.Exec(ctx, `UPDATE migration_jobs SET state=$3, error=$4, updated_at=now()
		WHERE server_id::text=$1 AND attempt=$2 AND state NOT IN ('done','failed','canceled')`, serverID, attempt, state, reason)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() > 0, nil
}

// SetMigrationProgress stores how much of the history has gone.
func (s *Store) SetMigrationProgress(ctx context.Context, serverID string, percent int) error {
	_, err := s.Pool.Exec(ctx, `UPDATE migration_jobs SET progress=$2, updated_at=now() WHERE server_id::text=$1`, serverID, percent)
	return err
}

// DeleteMigrationJob forgets the job of a device.
func (s *Store) DeleteMigrationJob(ctx context.Context, serverID string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM migration_jobs WHERE server_id::text=$1`, serverID)
	return err
}

// ExpireMigrations ends the jobs whose time is over and forgets the finished ones after a month.
func (s *Store) ExpireMigrations(ctx context.Context) error {
	if _, err := s.Pool.Exec(ctx, `UPDATE migration_jobs SET state='failed', error='expired', updated_at=now()
		WHERE expires_at < now() AND state NOT IN ('done','failed','canceled')`); err != nil {
		return err
	}
	if _, err := s.Pool.Exec(ctx, `DELETE FROM migration_jobs WHERE updated_at < now() - interval '30 days' AND state IN ('done','failed','canceled')`); err != nil {
		return err
	}
	rows, err := s.Pool.Query(ctx, `SELECT agent_pubkey FROM migration_expected WHERE expires_at < now() OR arrived_at < now() - interval '30 days'`)
	if err != nil {
		return err
	}
	keys, err := pgx.CollectRows(rows, pgx.RowTo[[]byte])
	if err != nil {
		return err
	}
	for _, k := range keys {
		if err := s.DropExpected(ctx, k); err != nil {
			return err
		}
	}
	return nil
}

/* ---------- the target ---------- */

// Expected is a device the target waits for.
type Expected struct {
	ServerID string
	Passport Passport
	Joined   bool
	Arrived  bool
}

// ErrAlreadyHere says that the target already has a device with this key.
var ErrAlreadyHere = errors.New("this device is already on this server")

// Expect remembers a device that is going to come. A device that was expected already keeps its id.
func (s *Store) Expect(ctx context.Context, p *Passport, by string, ttl time.Duration) error {
	var n int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM servers WHERE agent_pubkey=$1`, p.Pubkey).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return ErrAlreadyHere
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	// a row of a device that came once and was deleted since starts over with a new id
	if _, err := s.Pool.Exec(ctx, `DELETE FROM migration_expected WHERE agent_pubkey=$1 AND arrived_at IS NOT NULL`, p.Pubkey); err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO migration_expected (agent_pubkey, passport, created_by, expires_at) VALUES ($1,$2,$3,$4)
		ON CONFLICT (agent_pubkey) DO UPDATE SET passport=$2, created_by=$3, expires_at=$4, created_at=now()`, p.Pubkey, raw, by, time.Now().Add(ttl))
	return err
}

// ExpectedByKey is the expectation of an agent key that has not expired.
func (s *Store) ExpectedByKey(ctx context.Context, pubkey []byte) (*Expected, error) {
	var e Expected
	var raw []byte
	err := s.Pool.QueryRow(ctx, `SELECT server_id::text, passport, joined, arrived_at IS NOT NULL FROM migration_expected
		WHERE agent_pubkey=$1 AND (expires_at > now() OR arrived_at IS NOT NULL)`, pubkey).Scan(&e.ServerID, &raw, &e.Joined, &e.Arrived)
	if err != nil {
		return nil, notFound(err)
	}
	return &e, json.Unmarshal(raw, &e.Passport)
}

// MarkJoined notes that the agent has registered.
func (s *Store) MarkJoined(ctx context.Context, pubkey []byte) error {
	_, err := s.Pool.Exec(ctx, `UPDATE migration_expected SET joined=true WHERE agent_pubkey=$1`, pubkey)
	return err
}

// Incoming is one expected device as the applications see it.
type Incoming struct {
	Pubkey  []byte `json:"pubkey"`
	Name    string `json:"name"`
	Joined  bool   `json:"joined"`
	Arrived bool   `json:"arrived"`
}

// IncomingList lists what is expected and what has lately come.
func (s *Store) IncomingList(ctx context.Context) ([]Incoming, error) {
	rows, err := s.Pool.Query(ctx, `SELECT agent_pubkey, passport->>'name', joined, arrived_at IS NOT NULL FROM migration_expected ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Incoming{}
	for rows.Next() {
		var i Incoming
		if err := rows.Scan(&i.Pubkey, &i.Name, &i.Joined, &i.Arrived); err != nil {
			return nil, err
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

// DropExpected forgets a device that is not going to come, with the history it has sent ahead. The history of a device
// that did come stays.
func (s *Store) DropExpected(ctx context.Context, pubkey []byte) error {
	var id string
	var arrived bool
	err := s.Pool.QueryRow(ctx, `DELETE FROM migration_expected WHERE agent_pubkey=$1 RETURNING server_id::text, arrived_at IS NOT NULL`, pubkey).Scan(&id, &arrived)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil || arrived {
		return err
	}
	return s.DeleteHistory(ctx, id)
}

// Arrive makes the device of an expectation: the row, and everything its passport says. It returns the new row. Folders
// and tags the server does not know are made here, so that a move that was canceled leaves nothing behind.
func (s *Store) Arrive(ctx context.Context, pubkey []byte) (*Server, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id string
	var raw, events []byte
	// the lock makes a second connection of the same agent wait, and then find nothing to do
	err = tx.QueryRow(ctx, `SELECT server_id::text, passport, events FROM migration_expected WHERE agent_pubkey=$1 AND arrived_at IS NULL AND joined FOR UPDATE`, pubkey).Scan(&id, &raw, &events)
	if err != nil {
		return nil, notFound(err)
	}
	var p Passport
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	if err := lockTree(ctx, tx); err != nil {
		return nil, err
	}
	var group *int64
	if p.FolderSet {
		if p.FolderID != nil {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM server_groups WHERE id=$1`, *p.FolderID).Scan(&n); err != nil {
				return nil, err
			}
			if n > 0 {
				group = p.FolderID
			}
		}
	} else if group, err = ensureFolder(ctx, tx, p.Folder); err != nil {
		return nil, err
	}
	name := uniqueName(ctx, tx, p.Name, "")
	assistant := []byte(p.Assistant)
	if !json.Valid(assistant) {
		assistant = []byte("{}")
	}
	srv, err := scanSrv(tx.QueryRow(ctx, `INSERT INTO servers (id, name, name_custom, hostname, address, agent_pubkey, os, agent_version, protocol,
		note, note_updated_by, note_updated_at, group_id, proxy_enabled, proxy_allow, terminal_autorun, terminal_autorun_enabled, assistant)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,1,$9,$10,CASE WHEN $9='' THEN NULL ELSE now() END,$11,$12,$13,$14,$15,$16) RETURNING `+srvCols,
		id, name, p.NameCustom, p.Hostname, p.Address, pubkey, p.OS, p.AgentVersion, p.Note, p.NoteBy, group, p.ProxyOn, p.ProxyAllow,
		p.Autorun, p.AutorunOn, assistant))
	if err != nil {
		return nil, err
	}
	for i, t := range p.Tags {
		color := t.Color
		if !ValidTagColor(color) {
			color = DefaultTagColor
		}
		var tagID int64
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM tags`).Scan(&n); err != nil {
			return nil, err
		}
		if n < MaxTagsTotal {
			if _, err := tx.Exec(ctx, `INSERT INTO tags (name, color) VALUES ($1,$2) ON CONFLICT (lower(name)) DO NOTHING`, t.Name, color); err != nil {
				return nil, err
			}
		}
		if err := tx.QueryRow(ctx, `SELECT id FROM tags WHERE lower(name)=lower($1)`, t.Name).Scan(&tagID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue // the registry is full
			}
			return nil, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO server_tags (server_id, tag_id, position) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, id, tagID, i); err != nil {
			return nil, err
		}
	}
	for _, u := range p.Ignored {
		if _, err := tx.Exec(ctx, `INSERT INTO ignored_services (server_id, unit) VALUES ($1,$2) ON CONFLICT DO NOTHING`, id, u); err != nil {
			return nil, err
		}
	}
	for _, r := range p.Resources {
		var own *int64
		if !p.FolderSet && len(r.Folder) > 0 {
			if own, err = ensureFolder(ctx, tx, r.Folder); err != nil {
				return nil, err
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO web_resources (server_id, name, icon, address, tls_mode, tls_pin, group_id, kind, local_port) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			id, r.Name, r.Icon, r.Address, r.TLSMode, r.TLSPin, own, r.Kind, r.LocalPort); err != nil {
			return nil, err
		}
	}
	var ev []HistoryEvent
	if err := json.Unmarshal(events, &ev); err != nil {
		return nil, err
	}
	for _, e := range ev {
		if _, err := tx.Exec(ctx, `INSERT INTO events (server_id, ts, kind, message) VALUES ($1,$2,$3,$4)`, id, e.TS, e.Kind, e.Message); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE migration_expected SET arrived_at=now(), events='[]' WHERE agent_pubkey=$1`, pubkey); err != nil {
		return nil, err
	}
	return srv, tx.Commit(ctx)
}

// ensureFolder finds the folder of a path of names, making what is missing. A level that cannot be made (too many
// folders, too deep) ends the path there.
func ensureFolder(ctx context.Context, tx pgx.Tx, path []string) (*int64, error) {
	var parent *int64
	for _, name := range path {
		name = strings.TrimSpace(name)
		if name == "" {
			break
		}
		var id int64
		err := tx.QueryRow(ctx, `SELECT id FROM server_groups WHERE lower(name)=lower($1) AND parent_id IS NOT DISTINCT FROM $2`, name, parent).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			t, lerr := loadTree(ctx, tx)
			if lerr != nil {
				return nil, lerr
			}
			if len(t.order) >= MaxGroups || parent != nil && t.depth(*parent)+1 > MaxGroupDepth {
				break
			}
			err = tx.QueryRow(ctx, `INSERT INTO server_groups (name, parent_id, position) VALUES ($1,$2, (SELECT COALESCE(MAX(position), 0) + 1 FROM server_groups)) RETURNING id`, name, parent).Scan(&id)
		}
		if err != nil {
			return nil, err
		}
		parent = &id
	}
	return parent, nil
}

// SharedPlaces names the folders (by path) and the tags of the passports that exist here and are already given to
// somebody: a device that comes into them is seen by those users at once.
func (s *Store) SharedPlaces(ctx context.Context, folders [][]string, tags []string) (sharedFolders, sharedTags []string, err error) {
	t, err := loadTree(ctx, s.Pool)
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.Pool.Query(ctx, `SELECT DISTINCT group_id FROM user_groups`)
	if err != nil {
		return nil, nil, err
	}
	granted, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]bool{}
	for _, path := range folders {
		if len(path) == 0 {
			continue
		}
		// the deepest folder of the path that exists: a grant of it or of one above it reaches the device
		var deepest *int64
		for _, name := range path {
			var next *int64
			for _, id := range t.order {
				p := t.parent[id]
				same := p == nil && deepest == nil || p != nil && deepest != nil && *p == *deepest
				if same && strings.EqualFold(t.name[id], name) {
					v := id
					next = &v
					break
				}
			}
			if next == nil {
				break
			}
			deepest = next
		}
		if deepest == nil {
			continue
		}
		for _, g := range granted {
			if t.within(*deepest, g) {
				label := strings.Join(path, " / ")
				if !seen[label] {
					seen[label] = true
					sharedFolders = append(sharedFolders, label)
				}
				break
			}
		}
	}
	if len(tags) > 0 {
		low := make([]string, len(tags))
		for i, n := range tags {
			low[i] = strings.ToLower(n)
		}
		rows, err := s.Pool.Query(ctx, `SELECT DISTINCT t.name FROM user_tags u JOIN tags t ON t.id=u.tag_id WHERE lower(t.name) = ANY($1) ORDER BY 1`, low)
		if err != nil {
			return nil, nil, err
		}
		if sharedTags, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return nil, nil, err
		}
	}
	return sharedFolders, sharedTags, nil
}

// PendingMigrationBlock says why a device cannot move now: a change of its network or firewall waits for its
// confirmation, or its agent is being updated. Empty: nothing stands in the way. A change whose time to confirm is over does
// not count, though its row may still be there: the agent has rolled it back, and the row goes only when the Network or the
// Firewall of the device is opened.
func (s *Store) PendingMigrationBlock(ctx context.Context, serverID string) (string, error) {
	var pending, updating int
	if err := s.Pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM pending_changes WHERE server_id::text=$1 AND deadline > $2),
		(SELECT count(*) FROM agent_updates WHERE server_id::text=$1 AND status='updating')`, serverID, time.Now().Add(-10*time.Second)).Scan(&pending, &updating); err != nil {
		return "", err
	}
	switch {
	case pending > 0:
		return "pending_change", nil
	case updating > 0:
		return "updating", nil
	}
	return "", nil
}
