package server_test

import (
	"context"
	"net/http"
	"testing"
)

// The virtual machines: the module has to be given to an operator, what stops a machine needs the confirmation, and an
// attempt is written to the audit log. The agent is not connected here, so a call that passes ends in "offline".
func TestVirtAccessAndConfirm(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	var id string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name, agent_pubkey) VALUES ('pve1','k') RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	for _, u := range []map[string]any{
		{"login": "plain", "password": "operator-long-password", "role": "operator", "servers": []string{id}, "modules": []string{"docker"}},
		{"login": "virt", "password": "operator-long-password", "role": "operator", "servers": []string{id}, "modules": []string{"virt"}},
	} {
		if c := admin.do("POST", "/api/users", u, nil); c != 200 {
			t.Fatalf("create user: %d", c)
		}
	}
	plain := mustLogin(t, base, "plain", "operator-long-password")
	if c := plain.do("GET", "/api/servers/"+id+"/virt", nil, nil); c != http.StatusForbidden {
		t.Fatalf("without the module: %d", c)
	}
	oper := mustLogin(t, base, "virt", "operator-long-password")
	if c := oper.do("GET", "/api/servers/"+id+"/virt", nil, nil); c != http.StatusServiceUnavailable {
		t.Fatalf("with the module the call goes to the agent: %d", c)
	}
	machine := "/api/servers/" + id + "/virt/machines/101"
	body := map[string]any{"kind": "vm", "node": "pve1", "machine": "gitlab"}
	for _, path := range []string{"/stop", "/shutdown", "/snapshots/a1/rollback", "/snapshots/a1/delete"} {
		if c := oper.do("POST", machine+path, body, nil); c != http.StatusConflict && c != http.StatusPreconditionRequired {
			t.Fatalf("%s without the confirmation: %d", path, c)
		}
	}
	if c := oper.do("POST", machine+"/destroy", body, nil); c != http.StatusNotFound {
		t.Fatalf("an unknown action: %d", c)
	}
	body["confirm"] = true
	if c := oper.do("POST", machine+"/stop", body, nil); c != http.StatusServiceUnavailable {
		t.Fatalf("confirmed stop: %d", c)
	}
	if c := oper.do("POST", machine+"/snapshots", map[string]any{"kind": "vm", "node": "pve1", "name": "before"}, nil); c != http.StatusServiceUnavailable {
		t.Fatalf("a new snapshot needs no confirmation: %d", c)
	}
	var n int
	if err := db.Pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action IN ('virt.machine.stop','virt.snapshot.create') AND result='failed'`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("both attempts are in the audit log: %d %v", n, err)
	}
}
