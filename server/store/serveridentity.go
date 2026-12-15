package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The identity of this Linager server for the clients that connect to it: a stable id, made once, and a name the
// administrator gives (Settings, Connection). Both live in the settings table; no schema change.
const (
	ServerIDSetting   = "server_id"
	ServerNameSetting = "server_name"
	// MaxServerName is the longest name, in characters.
	MaxServerName = 40
)

// CleanServerName trims a name and says whether the system takes it: at most MaxServerName characters, no control
// characters. An empty name is allowed: it clears the name and the clients show the address instead.
func CleanServerName(name string) (string, bool) {
	name = strings.Join(strings.Fields(name), " ")
	if utf8.RuneCountInString(name) > MaxServerName {
		return "", false
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return "", false
		}
	}
	return name, true
}

func newServerID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ServerIdentity returns the id and the name of this server. The id is made on the first call and never changes
// (two concurrent first calls agree on one id); the name is "" until an administrator gives one.
func (s *Store) ServerIdentity(ctx context.Context) (id, name string) {
	read := func() {
		rows, err := s.Pool.Query(ctx, `SELECT key, value FROM settings WHERE key IN ($1,$2)`, ServerIDSetting, ServerNameSetting)
		if err != nil {
			return
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var raw []byte
			if rows.Scan(&k, &raw) != nil {
				continue
			}
			var v string
			_ = json.Unmarshal(raw, &v)
			if k == ServerIDSetting {
				id = v
			} else {
				name = v
			}
		}
	}
	read()
	if id != "" {
		return id, name
	}
	raw, _ := json.Marshal(newServerID())
	if _, err := s.Pool.Exec(ctx, `INSERT INTO settings (key, value) VALUES ($1,$2) ON CONFLICT (key) DO NOTHING`, ServerIDSetting, raw); err != nil {
		return "", name
	}
	read()
	return id, name
}

// SetServerName stores the name ("" removes it). The caller cleans it with CleanServerName first.
func (s *Store) SetServerName(ctx context.Context, name string) error {
	if name == "" {
		_, err := s.Pool.Exec(ctx, `DELETE FROM settings WHERE key=$1`, ServerNameSetting)
		return err
	}
	return s.SetSetting(ctx, ServerNameSetting, name)
}
