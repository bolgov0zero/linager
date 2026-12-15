package profiles

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d", "profiles.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a, err := s.Put(Profile{Name: "a", Address: "a:1", Fingerprint: "SHA256:a"})
	if err != nil || a.ID == "" {
		t.Fatalf("put: %+v %v", a, err)
	}
	b, _ := s.Put(Profile{Name: "b", Address: "b:1", Fingerprint: "SHA256:b"})
	if l := s.List(); len(l) != 2 || l[0].ID != b.ID {
		t.Fatalf("the last used goes first: %+v", l)
	}
	// the same address replaces (a new pin after the person confirmed a new certificate) and keeps the id and the login
	_ = s.SetLogin(a.ID, "admin")
	a2, _ := s.Put(Profile{Address: "a:1", Fingerprint: "SHA256:new"})
	if a2.ID != a.ID || a2.Fingerprint != "SHA256:new" || a2.Name != "a" || a2.Login != "admin" || len(s.List()) != 2 {
		t.Fatalf("replace: %+v", a2)
	}
	// it survives a restart, and the file is private
	s2, err := Open(path)
	if err != nil || len(s2.List()) != 2 {
		t.Fatalf("reopen: %v %+v", err, s2.List())
	}
	if fi, err := os.Stat(path); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("the file must be 600: %v %v", fi, err)
	}
	if err := s2.Delete(a.ID); err != nil || len(s2.List()) != 1 {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s2.Get(a.ID); err != ErrNotFound {
		t.Fatalf("get after delete: %v", err)
	}
}

func TestMemorySecrets(t *testing.T) {
	var m Memory
	if _, err := m.Get("p"); err != ErrNoSecret {
		t.Fatal(err)
	}
	_ = m.Set("p", "x")
	if v, _ := m.Get("p"); v != "x" {
		t.Fatal(v)
	}
	_ = m.Delete("p")
	if _, err := m.Get("p"); err != ErrNoSecret {
		t.Fatal(err)
	}
}

func TestPrefs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "prefs.json")
	p := OpenPrefs(path)
	if len(p.All()) != 0 {
		t.Fatal("a new set must be empty")
	}
	if err := p.Merge(map[string]string{"theme": "light", "layout": "rows"}); err != nil {
		t.Fatal(err)
	}
	if err := p.Merge(map[string]string{"layout": ""}); err != nil {
		t.Fatal(err)
	}
	again := OpenPrefs(path).All()
	if again["theme"] != "light" || len(again) != 1 {
		t.Fatalf("not kept: %v", again)
	}
	if err := p.Merge(map[string]string{"": "x"}); err == nil {
		t.Fatal("an empty key must be refused")
	}
	if st, err := os.Stat(path); err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("mode: %v %v", st, err)
	}
}

// The same Linager server found under another address is told by its id; merging keeps the old profile with the new address.
func TestIdentityAndMerge(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "profiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	a, _ := st.Put(Profile{Name: "office", Address: "office.lan:8443", Fingerprint: "SHA256:aaa", Login: "ann"})
	b, _ := st.Put(Profile{Name: "home", Address: "home.example.org:8443", Fingerprint: "SHA256:bbb"})
	if dup, err := st.SetIdentity(a.ID, "srv-1", "Office"); err != nil || dup != "" {
		t.Fatalf("first: %q %v", dup, err)
	}
	if dup, err := st.SetIdentity(b.ID, "srv-2", ""); err != nil || dup != "" {
		t.Fatalf("a different server: %q %v", dup, err)
	}
	// the profile a replaced by Put with the same address keeps what the server said
	again, _ := st.Put(Profile{Address: "office.lan:8443", Fingerprint: "SHA256:aaa2"})
	if again.ServerID != "srv-1" || again.ServerName != "Office" || again.Login != "ann" {
		t.Fatalf("put keeps the identity: %+v", again)
	}
	// the same server under a new address
	c, _ := st.Put(Profile{Name: "office-ddns", Address: "office.example.org:8443", Fingerprint: "SHA256:ccc"})
	if dup, err := st.SetIdentity(c.ID, "srv-1", "Office"); err != nil || dup != a.ID {
		t.Fatalf("the duplicate: %q %v", dup, err)
	}
	if _, err := st.SetIdentity("nobody", "srv-9", ""); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown profile: %v", err)
	}
	kept, err := st.Merge(a.ID, c.ID)
	if err != nil || kept.ID != a.ID || kept.Address != "office.example.org:8443" || kept.Fingerprint != "SHA256:ccc" || kept.Name != "office" || kept.Login != "ann" {
		t.Fatalf("merge: %+v %v", kept, err)
	}
	if len(st.List()) != 2 {
		t.Fatalf("one profile less: %+v", st.List())
	}
	if _, err := st.Get(c.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("the duplicate is gone")
	}
	if l := st.List(); l[0].ID != a.ID {
		t.Fatal("the kept one is the last used")
	}
	if err := st.SetLast(b.ID); err != nil || st.List()[0].ID != b.ID {
		t.Fatalf("set last: %v", err)
	}
	if _, err := st.Merge(a.ID, a.ID); err == nil {
		t.Fatal("a profile cannot be merged into itself")
	}
}

func TestReorder(t *testing.T) {
	st, _ := Open(filepath.Join(t.TempDir(), "profiles.json"))
	a, _ := st.Put(Profile{Address: "a:1"})
	b, _ := st.Put(Profile{Address: "b:1"})
	c, _ := st.Put(Profile{Address: "c:1"})
	ids := func() string {
		out := ""
		for _, p := range st.Ordered() {
			out += p.Address[:1]
		}
		return out
	}
	if ids() != "abc" || st.LastID() != c.ID {
		t.Fatalf("the order they came in: %s", ids())
	}
	if err := st.Reorder([]string{c.ID, "zzz", a.ID}); err != nil || ids() != "cab" {
		t.Fatalf("reorder: %s %v", ids(), err)
	}
	if st.LastID() != c.ID || st.List()[0].ID != c.ID {
		t.Fatal("the last used is its own matter")
	}
	_ = b
	again, _ := Open(st.path)
	if got := again.Ordered(); len(got) != 3 || got[0].ID != c.ID || got[1].ID != a.ID {
		t.Fatalf("kept in the file: %+v", got)
	}
}
