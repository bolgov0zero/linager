// Package profiles keeps the servers the application knows: the address, the pinned fingerprint and a name. The
// file holds nothing secret (a fingerprint is public); a saved password lives in the system keychain.
package profiles

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// Profile is a server the person connected to.
type Profile struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Address     string `json:"address"` // host:port of the application port
	Fingerprint string `json:"fingerprint"`
	Login       string `json:"login,omitempty"` // the last login, to fill the form
	// ServerID and ServerName are what the Linager server says about itself (GET /api/me, "server"): its stable id, and the name an
	// administrator gave it. They let the application know a server it already has under another address, and show the name before
	// the person signs in.
	ServerID   string `json:"server_id,omitempty"`
	ServerName string `json:"server_name,omitempty"`
}

type file struct {
	Last     string    `json:"last"`
	Profiles []Profile `json:"profiles"`
}

// Store is the profiles file.
type Store struct {
	path string
	mu   sync.Mutex
	f    file
}

// ErrNotFound means there is no profile with this id.
var ErrNotFound = errors.New("profile not found")

// Open reads the file (a missing file is an empty store).
func Open(path string) (*Store, error) {
	s := &Store{path: path}
	b, err := os.ReadFile(path) //nolint:gosec // the path is the application's own config file
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &s.f); err != nil {
		return nil, err
	}
	return s, nil
}

// DefaultPath is <user config dir>/Linager/profiles.json.
func DefaultPath() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "Linager", "profiles.json"), nil
}

func (s *Store) save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s.f, "", "  ")
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// List returns the profiles, the last used first.
func (s *Store) List() []Profile {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Profile, 0, len(s.f.Profiles))
	for _, p := range s.f.Profiles {
		if p.ID == s.f.Last {
			out = append([]Profile{p}, out...)
		} else {
			out = append(out, p)
		}
	}
	return out
}

// Ordered returns the profiles in the order the person gave them (the order of the file): the order of the servers in the lists.
func (s *Store) Ordered() []Profile {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Profile(nil), s.f.Profiles...)
}

// LastID is the profile used last ("" when none).
func (s *Store) LastID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.f.Last
}

// Reorder puts the profiles in the order of ids; a profile that is not named keeps its place after the named ones, an id that is not a
// profile is ignored.
func (s *Store) Reorder(ids []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	byID := make(map[string]Profile, len(s.f.Profiles))
	for _, p := range s.f.Profiles {
		byID[p.ID] = p
	}
	out := make([]Profile, 0, len(s.f.Profiles))
	for _, id := range ids {
		if p, ok := byID[id]; ok {
			out = append(out, p)
			delete(byID, id)
		}
	}
	for _, p := range s.f.Profiles {
		if _, left := byID[p.ID]; left {
			out = append(out, p)
		}
	}
	s.f.Profiles = out
	return s.save()
}

// Get returns a profile.
func (s *Store) Get(id string) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.f.Profiles {
		if p.ID == id {
			return p, nil
		}
	}
	return Profile{}, ErrNotFound
}

// Put adds a profile or replaces the one with the same address (one profile per server) and makes it the last used.
func (s *Store) Put(p Profile) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, old := range s.f.Profiles {
		if old.Address == p.Address {
			p.ID = old.ID
			if p.Name == "" {
				p.Name = old.Name
			}
			if p.Login == "" {
				p.Login = old.Login
			}
			if p.ServerID == "" {
				p.ServerID, p.ServerName = old.ServerID, old.ServerName
			}
			s.f.Profiles[i] = p
			s.f.Last = p.ID
			return p, s.save()
		}
	}
	if p.ID == "" {
		p.ID = NewID()
	}
	s.f.Profiles = append(s.f.Profiles, p)
	s.f.Last = p.ID
	return p, s.save()
}

// SetLast makes a profile the last used (it comes first in the list).
func (s *Store) SetLast(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.f.Profiles {
		if p.ID == id {
			s.f.Last = id
			return s.save()
		}
	}
	return ErrNotFound
}

// SetIdentity keeps what a server says about itself. dup is the id of another profile whose server has the same id (the same
// server added under another address), "" when there is none.
func (s *Store) SetIdentity(id, serverID, name string) (dup string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	at := -1
	for i, p := range s.f.Profiles {
		switch {
		case p.ID == id:
			at = i
		case serverID != "" && p.ServerID == serverID:
			dup = p.ID
		}
	}
	if at < 0 {
		return "", ErrNotFound
	}
	if s.f.Profiles[at].ServerID == serverID && s.f.Profiles[at].ServerName == name {
		return dup, nil
	}
	s.f.Profiles[at].ServerID, s.f.Profiles[at].ServerName = serverID, name
	return dup, s.save()
}

// Merge makes the profile keep the address and the pinned certificate of the profile drop (the same server, found under a new address)
// and removes drop. The profile keep stays the person's: its name, login, device and saved password are theirs already.
func (s *Store) Merge(keep, drop string) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var k, d = -1, -1
	for i, p := range s.f.Profiles {
		switch p.ID {
		case keep:
			k = i
		case drop:
			d = i
		}
	}
	if k < 0 || d < 0 || k == d {
		return Profile{}, ErrNotFound
	}
	s.f.Profiles[k].Address, s.f.Profiles[k].Fingerprint = s.f.Profiles[d].Address, s.f.Profiles[d].Fingerprint
	kept := s.f.Profiles[k]
	s.f.Profiles = append(s.f.Profiles[:d], s.f.Profiles[d+1:]...)
	s.f.Last = keep
	return kept, s.save()
}

// NewID makes the id of a profile.
func NewID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// SetFingerprint keeps the new certificate of a server that replaced its own. A profile that is not saved yet is left
// alone: it is saved with what its connection was confirmed with, which leads to the new one.
func (s *Store) SetFingerprint(id, fp string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.f.Profiles {
		if s.f.Profiles[i].ID == id {
			s.f.Profiles[i].Fingerprint = fp
			return s.save()
		}
	}
	return ErrNotFound
}

// SetLogin remembers the login of a profile.
func (s *Store) SetLogin(id, login string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.f.Profiles {
		if s.f.Profiles[i].ID == id {
			s.f.Profiles[i].Login = login
			return s.save()
		}
	}
	return ErrNotFound
}

// Delete removes a profile.
func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.f.Profiles[:0]
	for _, p := range s.f.Profiles {
		if p.ID != id {
			out = append(out, p)
		}
	}
	s.f.Profiles = out
	if s.f.Last == id {
		s.f.Last = ""
	}
	return s.save()
}
