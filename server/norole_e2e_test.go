package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/bolgov0zero/linager/migrations"
)

// A user without a role row has no right at all: not an administrator, as it once counted.
func TestUserWithoutRole(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	before, err := db.AdminCount(ctx)
	if err != nil || before != 1 {
		t.Fatalf("administrators: %d %v", before, err)
	}
	// a creation that fails leaves no account behind, with any role
	if c := admin.do("POST", "/api/users", map[string]any{"login": "half", "password": "operator-long-password", "role": "operator",
		"groups": []int64{99999}}, nil); c != http.StatusUnprocessableEntity {
		t.Fatalf("an unknown folder: %d", c)
	}
	if _, err := db.UserByLogin(ctx, "half"); err == nil {
		t.Fatal("an account of a failed creation stays")
	}
	body := map[string]any{"login": "oper", "password": "operator-long-password", "role": "operator", "modules": []string{"quicksupport"}}
	if c := admin.do("POST", "/api/users", body, nil); c != 200 {
		t.Fatalf("create: %d", c)
	}
	if c := admin.do("POST", "/api/users", body, nil); c != http.StatusConflict {
		t.Fatalf("a taken login: %d", c)
	}
	oper := mustLogin(t, base, "oper", "operator-long-password")
	u, err := db.UserByLogin(ctx, "oper")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(ctx, `DELETE FROM user_roles WHERE user_id=$1`, u.ID); err != nil {
		t.Fatal(err)
	}
	if role, err := db.RoleOf(ctx, u.ID); err != nil || role != "" {
		t.Fatalf("the role: %q %v", role, err)
	}
	if n, err := db.AdminCount(ctx); err != nil || n != before {
		t.Fatalf("an account without a role counts as an administrator: %d %v", n, err)
	}
	for _, path := range []string{"/api/users", "/api/me", "/api/servers", "/api/quicksupport/computers"} {
		if c := oper.do("GET", path, nil, nil); c != http.StatusUnauthorized {
			t.Errorf("%s without a role: %d, want 401", path, c)
		}
	}
	if code, _ := newClient(t, base).login("oper", "operator-long-password", nil); code != http.StatusForbidden {
		t.Errorf("a sign-in without a role: %d, want 403", code)
	}

	// the migration writes the missing rows as what those accounts were, and says so in the audit log
	raw, err := migrations.FS.ReadFile("00038_user_roles_filled.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(ctx, strings.TrimPrefix(string(raw), "-- +goose Up\n")); err != nil {
		t.Fatal(err)
	}
	if role, err := db.RoleOf(ctx, u.ID); err != nil || role != "admin" {
		t.Fatalf("after the migration: %q %v", role, err)
	}
	var n int
	if err := db.Pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action='user.role.restored' AND target_name='oper'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the audit log: %d %v", n, err)
	}
}
