package server_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/bolgov0zero/linager/server/store"
)

// A server has a stable id that is made once and never changes, and a name that only an administrator gives. Every
// signed-in person sees both in /api/me ("server"); a name that is too long or has control characters is refused (spaces and line breaks inside become one space);
// the change goes to the journal.
func TestServerIdentity(t *testing.T) {
	base, db := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	type brief struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	var me struct {
		Server brief `json:"server"`
	}
	if c := admin.do("GET", "/api/me", nil, &me); c != 200 || len(me.Server.ID) != 32 || me.Server.Name != "" {
		t.Fatalf("me before: %d %+v", c, me.Server)
	}
	id := me.Server.ID

	var got struct {
		brief
		Max int `json:"max"`
	}
	for _, bad := range []string{strings.Repeat("я", store.MaxServerName+1), "tab\x00", "esc\x1b"} {
		if c := admin.do("PUT", "/api/server/name", map[string]any{"name": bad}, nil); c != http.StatusUnprocessableEntity {
			t.Errorf("%q: %d, want 422", bad, c)
		}
	}
	if c := admin.do("PUT", "/api/server/name", map[string]any{"name": "  ООО   «Ромашка»  "}, &got); c != 200 || got.Name != "ООО «Ромашка»" || got.ID != id || got.Max != store.MaxServerName {
		t.Fatalf("rename: %d %+v", c, got)
	}
	if c := admin.do("GET", "/api/me", nil, &me); c != 200 || me.Server != (brief{ID: id, Name: "ООО «Ромашка»"}) {
		t.Fatalf("me after: %d %+v", c, me.Server)
	}

	// an operator sees the name in /api/me but cannot read the setting or change it
	if c := admin.do("POST", "/api/users", map[string]any{"login": "helper", "password": "operator-long-password", "role": "operator",
		"modules": []string{"terminal"}}, nil); c != 200 {
		t.Fatalf("create: %d", c)
	}
	op := mustLogin(t, base, "helper", "operator-long-password")
	if c := op.do("GET", "/api/me", nil, &me); c != 200 || me.Server != (brief{ID: id, Name: "ООО «Ромашка»"}) {
		t.Errorf("an operator sees: %d %+v", c, me.Server)
	}
	if c := op.do("PUT", "/api/server/name", map[string]any{"name": "mine"}, nil); c != 403 {
		t.Errorf("an operator renames: %d, want 403", c)
	}
	if c := op.do("GET", "/api/server/identity", nil, nil); c != 403 {
		t.Errorf("an operator reads the setting: %d, want 403", c)
	}

	// the journal has the change
	var n int
	if err := db.Pool.QueryRow(context.Background(), `SELECT count(*) FROM audit_log WHERE action='connection.name' AND result='ok' AND target_name=$1`, "ООО «Ромашка»").Scan(&n); err != nil || n != 1 {
		t.Errorf("audit rows: %d %v", n, err)
	}

	// an empty name clears it; the id stays
	if c := admin.do("PUT", "/api/server/name", map[string]any{"name": " "}, &got); c != 200 || got.Name != "" || got.ID != id {
		t.Fatalf("clear: %d %+v", c, got)
	}
}

// The first calls that come together still agree on one id, and it is the same on the next call.
func TestServerIdentityIDIsMadeOnce(t *testing.T) {
	_, db := startAccountsServer(t)
	ctx := context.Background()
	if _, err := db.Pool.Exec(ctx, `DELETE FROM settings WHERE key=$1`, store.ServerIDSetting); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, 8)
	var wg sync.WaitGroup
	for i := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ids[i], _ = db.ServerIdentity(ctx)
		}()
	}
	wg.Wait()
	for _, id := range ids {
		if len(id) != 32 || id != ids[0] {
			t.Fatalf("ids differ: %v", ids)
		}
	}
	if again, _ := db.ServerIdentity(ctx); again != ids[0] {
		t.Fatalf("the id changed: %q then %q", ids[0], again)
	}
}

func TestCleanServerName(t *testing.T) {
	for in, want := range map[string]string{"": "", "  Офис  ": "Офис", "a \t b": "a b", "two\nlines": "two lines", strings.Repeat("x", store.MaxServerName): strings.Repeat("x", store.MaxServerName)} {
		if got, ok := store.CleanServerName(in); !ok || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, ok, want)
		}
	}
	for _, bad := range []string{strings.Repeat("x", store.MaxServerName+1), "a\x00b", "a\x1bb"} {
		if _, ok := store.CleanServerName(bad); ok {
			t.Errorf("%q must be refused", bad)
		}
	}
}
