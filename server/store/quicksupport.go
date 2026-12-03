package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrUnknownTag is a tag of Quick Support that does not exist.
var ErrUnknownTag = errors.New("unknown tag")

// QSTag is a tag of Quick Support with how often it is used.
type QSTag struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Files int    `json:"files"`
	Users int    `json:"users"`
}

// QSFile is an issued Quick Support program.
type QSFile struct {
	ID        int64      `json:"id"`
	Label     string     `json:"label"`
	Server    string     `json:"server"`
	Nonce     []byte     `json:"-"`
	CreatedBy string     `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	RevokedBy string     `json:"revoked_by,omitempty"`
	Tags      []TagRef   `json:"tags"`
}

// QSTags lists the tags of Quick Support by name.
func (s *Store) QSTags(ctx context.Context) ([]QSTag, error) {
	rows, err := s.Pool.Query(ctx, `SELECT t.id, t.name, t.color,
		(SELECT count(*) FROM qs_file_tags f JOIN qs_files q ON q.id=f.file_id WHERE f.tag_id=t.id AND q.revoked_at IS NULL),
		(SELECT count(*) FROM user_qs_tags u WHERE u.tag_id=t.id)
		FROM qs_tags t ORDER BY lower(t.name)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []QSTag{}
	for rows.Next() {
		var t QSTag
		if err := rows.Scan(&t.ID, &t.Name, &t.Color, &t.Files, &t.Users); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// CreateQSTag adds a tag.
func (s *Store) CreateQSTag(ctx context.Context, name, color string) (*QSTag, error) {
	var n int
	if err := s.Pool.QueryRow(ctx, `SELECT count(*) FROM qs_tags`).Scan(&n); err != nil {
		return nil, err
	}
	if n >= MaxTagsTotal {
		return nil, ErrTooManyTags
	}
	t := &QSTag{Name: name, Color: color}
	if err := s.Pool.QueryRow(ctx, `INSERT INTO qs_tags (name, color) VALUES ($1,$2) RETURNING id`, name, color).Scan(&t.ID); err != nil {
		return nil, tagErr(err)
	}
	return t, nil
}

// UpdateQSTag renames or recolours a tag.
func (s *Store) UpdateQSTag(ctx context.Context, id int64, name, color string) error {
	ct, err := s.Pool.Exec(ctx, `UPDATE qs_tags SET name=$2, color=$3 WHERE id=$1`, id, name, color)
	if err != nil {
		return tagErr(err)
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteQSTag takes a tag off every file and out of every grant, and returns its name.
func (s *Store) DeleteQSTag(ctx context.Context, id int64) (string, error) {
	var name string
	err := s.Pool.QueryRow(ctx, `DELETE FROM qs_tags WHERE id=$1 RETURNING name`, id).Scan(&name)
	return name, notFound(err)
}

const qsFileCols = `id, label, server, nonce, created_by, created_at, revoked_at, revoked_by`

func scanQSFile(row pgx.Row) (*QSFile, error) {
	f := &QSFile{Tags: []TagRef{}}
	err := row.Scan(&f.ID, &f.Label, &f.Server, &f.Nonce, &f.CreatedBy, &f.CreatedAt, &f.RevokedAt, &f.RevokedBy)
	if err != nil {
		return nil, notFound(err)
	}
	return f, nil
}

// qsTagsOf fills the tags of the files.
func (s *Store) qsTagsOf(ctx context.Context, files ...*QSFile) error {
	if len(files) == 0 {
		return nil
	}
	byID := map[int64]*QSFile{}
	ids := make([]int64, 0, len(files))
	for _, f := range files {
		byID[f.ID] = f
		ids = append(ids, f.ID)
	}
	rows, err := s.Pool.Query(ctx, `SELECT f.file_id, t.id, t.name, t.color FROM qs_file_tags f JOIN qs_tags t ON t.id=f.tag_id
		WHERE f.file_id = ANY($1) ORDER BY lower(t.name)`, ids)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var t TagRef
		if err := rows.Scan(&id, &t.ID, &t.Name, &t.Color); err != nil {
			return err
		}
		byID[id].Tags = append(byID[id].Tags, t)
	}
	return rows.Err()
}

// QSFiles lists the issued files, the newest first, the revoked ones after the others.
func (s *Store) QSFiles(ctx context.Context) ([]*QSFile, error) {
	rows, err := s.Pool.Query(ctx, `SELECT `+qsFileCols+` FROM qs_files ORDER BY revoked_at IS NOT NULL, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*QSFile{}
	for rows.Next() {
		f, err := scanQSFile(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, s.qsTagsOf(ctx, out...)
}

// QSFileByID returns one file with its tags.
func (s *Store) QSFileByID(ctx context.Context, id int64) (*QSFile, error) {
	f, err := scanQSFile(s.Pool.QueryRow(ctx, `SELECT `+qsFileCols+` FROM qs_files WHERE id=$1`, id))
	if err != nil {
		return nil, err
	}
	return f, s.qsTagsOf(ctx, f)
}

func setQSFileTags(ctx context.Context, tx pgx.Tx, fileID int64, tags []int64) error {
	if _, err := tx.Exec(ctx, `DELETE FROM qs_file_tags WHERE file_id=$1`, fileID); err != nil {
		return err
	}
	for _, id := range tags {
		var known bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM qs_tags WHERE id=$1)`, id).Scan(&known); err != nil {
			return err
		}
		if !known {
			return ErrUnknownTag
		}
		if _, err := tx.Exec(ctx, `INSERT INTO qs_file_tags (file_id, tag_id) VALUES ($1,$2) ON CONFLICT DO NOTHING`, fileID, id); err != nil {
			return err
		}
	}
	return nil
}

// CreateQSFile records a new file with its tags.
func (s *Store) CreateQSFile(ctx context.Context, label, server string, nonce []byte, by string, tags []int64) (*QSFile, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id int64
	if err := tx.QueryRow(ctx, `INSERT INTO qs_files (label, server, nonce, created_by) VALUES ($1,$2,$3,$4) RETURNING id`,
		label, server, nonce, by).Scan(&id); err != nil {
		return nil, err
	}
	if err := setQSFileTags(ctx, tx, id, tags); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.QSFileByID(ctx, id)
}

// UpdateQSFile changes the label and the tags of a file; the program that was already downloaded stays valid.
func (s *Store) UpdateQSFile(ctx context.Context, id int64, label string, tags []int64) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ct, err := tx.Exec(ctx, `UPDATE qs_files SET label=$2 WHERE id=$1`, id, label)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	if err := setQSFileTags(ctx, tx, id, tags); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RevokeQSFile revokes a file for good. A file already revoked is not found.
func (s *Store) RevokeQSFile(ctx context.Context, id int64, by string) error {
	ct, err := s.Pool.Exec(ctx, `UPDATE qs_files SET revoked_at=now(), revoked_by=$2 WHERE id=$1 AND revoked_at IS NULL`, id, by)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteQSFile takes a revoked file out of the list. A file that is not revoked is not found: it is revoked first.
func (s *Store) DeleteQSFile(ctx context.Context, id int64) error {
	ct, err := s.Pool.Exec(ctx, `DELETE FROM qs_files WHERE id=$1 AND revoked_at IS NOT NULL`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// QSAllowed reports whether an operator may reach the computers of a file: the right "quicksupport" and one of the tags of the file.
// A file without tags is for administrators only.
func (s *Store) QSAllowed(ctx context.Context, userID, fileID int64) (bool, error) {
	var ok bool
	err := s.Pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM user_modules WHERE user_id=$1 AND module='quicksupport')
		AND EXISTS (SELECT 1 FROM qs_file_tags f JOIN user_qs_tags u ON u.tag_id=f.tag_id WHERE f.file_id=$2 AND u.user_id=$1)`, userID, fileID).Scan(&ok)
	return ok, err
}
