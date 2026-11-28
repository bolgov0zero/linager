package server_test

import (
	"context"
	"net/http"
	"testing"
)

// TestFavorites: a record (a server in a mode) is marked and unmarked by every role on a server it may see, belongs to the
// user alone, comes back in the order it was marked, and a record of a server the user may not see is neither written nor listed.
func TestFavorites(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	ids := make([]string, 2)
	for i, name := range []string{"web", "db"} {
		if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
			VALUES ($1,$1,'10.0.0.1',decode(md5($1),'hex'),'Debian','0.1.0',1) RETURNING id::text`, name).Scan(&ids[i]); err != nil {
			t.Fatal(err)
		}
	}
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	type fav struct {
		ServerID string `json:"server_id"`
		Mode     string `json:"mode"`
	}
	var list []fav
	if code := admin.do("GET", "/api/favorites", nil, &list); code != 200 || len(list) != 0 {
		t.Fatalf("a new user has none: %d %+v", code, list)
	}
	for _, p := range []string{ids[0] + "/favorites/term", ids[0] + "/favorites/rdp", ids[1] + "/favorites/term", ids[0] + "/favorites/term"} {
		if code := admin.do("PUT", "/api/servers/"+p, nil, nil); code != 200 {
			t.Fatalf("mark %s: %d", p, code)
		}
	}
	if code := admin.do("GET", "/api/favorites", nil, &list); code != 200 || len(list) != 3 || list[0] != (fav{ids[0], "term"}) {
		t.Fatalf("marking twice is one record: %d %+v", code, list)
	}
	if code := admin.do("PUT", "/api/servers/"+ids[0]+"/favorites/web", nil, nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("an unknown mode: %d", code)
	}
	if code := admin.do("PUT", "/api/servers/00000000-0000-0000-0000-000000000000/favorites/term", nil, nil); code != http.StatusNotFound {
		t.Fatalf("an unknown server: %d", code)
	}
	if code := admin.do("DELETE", "/api/servers/"+ids[0]+"/favorites/rdp", nil, nil); code != 200 {
		t.Fatalf("unmark: %d", code)
	}
	if code := admin.do("DELETE", "/api/servers/"+ids[0]+"/favorites/rdp", nil, nil); code != 200 {
		t.Fatalf("unmarking twice is harmless: %d", code)
	}
	if code := admin.do("GET", "/api/favorites", nil, &list); code != 200 || len(list) != 2 {
		t.Fatalf("after unmarking: %d %+v", code, list)
	}

	// an operator sees only the own records, only on the servers granted
	if code := admin.do("POST", "/api/users", map[string]any{"login": "oper", "password": "op-long-password", "role": "operator", "servers": []string{ids[0]}, "modules": []string{"terminal"}}, nil); code != 200 {
		t.Fatalf("create operator: %d", code)
	}
	op := mustLogin(t, base, "oper", "op-long-password")
	if code := op.do("GET", "/api/favorites", nil, &list); code != 200 || len(list) != 0 {
		t.Fatalf("the records of the administrator are not the operator's: %d %+v", code, list)
	}
	if code := op.do("PUT", "/api/servers/"+ids[1]+"/favorites/term", nil, nil); code != http.StatusNotFound {
		t.Fatalf("a server that is not granted does not exist for the operator: %d", code)
	}
	if code := op.do("PUT", "/api/servers/"+ids[0]+"/favorites/term", nil, nil); code != 200 {
		t.Fatalf("operator marks: %d", code)
	}
	if code := op.do("GET", "/api/favorites", nil, &list); code != 200 || len(list) != 1 || list[0] != (fav{ids[0], "term"}) {
		t.Fatalf("operator list: %d %+v", code, list)
	}
	// the access is taken away: the record stays in the table but is hidden
	if _, err := db.Pool.Exec(ctx, `DELETE FROM user_servers`); err != nil {
		t.Fatal(err)
	}
	if code := op.do("GET", "/api/favorites", nil, &list); code != 200 || len(list) != 0 {
		t.Fatalf("a record of a server that is no longer visible is hidden: %d %+v", code, list)
	}

	// an auditor may mark too: it is the own display data
	if code := admin.do("POST", "/api/users", map[string]any{"login": "aud", "password": "aud-long-password", "role": "auditor", "servers": []string{ids[1]}, "modules": []string{}}, nil); code != 200 {
		t.Fatalf("create auditor: %d", code)
	}
	aud := mustLogin(t, base, "aud", "aud-long-password")
	if code := aud.do("PUT", "/api/servers/"+ids[1]+"/favorites/term", nil, nil); code != 200 {
		t.Fatalf("auditor marks: %d", code)
	}
}
