package store

import (
	"context"
	"encoding/json"

	"github.com/bolgov0zero/linager/internal/assist"
)

// AssistantSettings returns the picture settings of a user's Assistant (the defaults until they are changed). They are
// the same for every computer and every client of that user.
func (s *Store) AssistantSettings(ctx context.Context, userID int64) (assist.Settings, error) {
	var raw []byte
	if err := s.Pool.QueryRow(ctx, `SELECT assistant FROM users WHERE id=$1`, userID).Scan(&raw); err != nil {
		return assist.Settings{}, notFound(err)
	}
	set := assist.DefaultSettings()
	if len(raw) > 2 { // "{}" is the default
		var got assist.Settings
		if json.Unmarshal(raw, &got) == nil && got.Validate() == nil {
			set = got
		}
	}
	return set, nil
}

// SetAssistantSettings stores the picture settings of a user's Assistant.
func (s *Store) SetAssistantSettings(ctx context.Context, userID int64, set assist.Settings) error {
	set.Ack = false // a matter of one connection, not of the person
	raw, err := json.Marshal(set)
	if err != nil {
		return err
	}
	tag, err := s.Pool.Exec(ctx, `UPDATE users SET assistant=$2 WHERE id=$1`, userID, raw)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// AssistantOperatorsSetting is the key of the number of operators that may have one session open in the Assistant.
const AssistantOperatorsSetting = "assistant_operators"

// AssistantOperators returns how many operators may have the same session of a computer open at once (one until it is changed).
func (s *Store) AssistantOperators(ctx context.Context) int {
	var n int
	if json.Unmarshal(s.SettingRaw(ctx, AssistantOperatorsSetting), &n) != nil || !assist.ValidOperators(n) {
		return 1
	}
	return n
}

// SetAssistantOperators stores the number of operators per session.
func (s *Store) SetAssistantOperators(ctx context.Context, n int) error {
	raw, _ := json.Marshal(n)
	return s.SetSettingRaw(ctx, AssistantOperatorsSetting, raw)
}
