package store

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
)

// KeyboardBlock is a block of four keys of the extra keyboard of the iPhone application. The keys are named by the application ("esc", "f5",
// "~"); the server does not know what they do.
type KeyboardBlock struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Keys []string `json:"keys"`
}

// Keyboard is the extra keyboard of a user: the blocks the user made, and the ids of the two blocks that stand on the bar (a block of the
// application itself, a preset, is named by its id too; empty Slots mean the default two).
type Keyboard struct {
	Blocks []KeyboardBlock `json:"blocks"`
	Slots  []string        `json:"slots"`
}

// UserKeyboard returns the extra keyboard of a user; a user who has not changed it gets an empty one.
func (s *Store) UserKeyboard(ctx context.Context, userID int64) (Keyboard, error) {
	var raw []byte
	err := s.Pool.QueryRow(ctx, `SELECT data FROM user_keyboard WHERE user_id=$1`, userID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return Keyboard{Blocks: []KeyboardBlock{}, Slots: []string{}}, nil
	}
	if err != nil {
		return Keyboard{}, err
	}
	var k Keyboard
	if err := json.Unmarshal(raw, &k); err != nil {
		return Keyboard{}, err
	}
	if k.Blocks == nil {
		k.Blocks = []KeyboardBlock{}
	}
	if k.Slots == nil {
		k.Slots = []string{}
	}
	return k, nil
}

// SetUserKeyboard replaces the extra keyboard of a user.
func (s *Store) SetUserKeyboard(ctx context.Context, userID int64, k Keyboard) error {
	raw, err := json.Marshal(k)
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `INSERT INTO user_keyboard (user_id, data) VALUES ($1,$2::jsonb)
		ON CONFLICT (user_id) DO UPDATE SET data=EXCLUDED.data, updated_at=now()`, userID, string(raw))
	return err
}
