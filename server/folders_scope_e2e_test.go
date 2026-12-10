package server_test

import (
	"context"
	"sort"
	"strings"
	"testing"
)

// The list of folders is not a map of the whole installation for everybody: an operator or an auditor gets the folders they were given
// (with what is under them), the ones their servers and web resources stand in, and the ones above those that the tree needs.
func TestFolderListIsScopedToTheUser(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	mk := func(name string, parent *int64) int64 {
		t.Helper()
		var f folderRow
		if code := admin.do("POST", "/api/groups", map[string]any{"name": name, "parent_id": parent}, &f); code != 200 {
			t.Fatalf("create %q: %d", name, code)
		}
		return f.ID
	}
	prod := mk("Prod", nil)
	web := mk("Web", &prod)
	front := mk("Front", &web)
	_ = mk("Back", &web)
	client := mk("Client X", nil)
	_ = mk("Secret project", &client)
	lab := mk("Lab", nil)
	_ = mk("Lab sub", &lab) // stays empty
	shelf := mk("Shelf", &lab)
	deep := mk("Deep", &shelf)
	addServer := func(name string, group int64) string {
		var id string
		if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol,group_id)
			VALUES ($1,$1,'10.0.0.1',convert_to($1,'UTF8'),'Debian','0.1.0',1,$2) RETURNING id::text`, name, group).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	inFront := addServer("front-1", front)
	inClient := addServer("client-1", client)
	inLab := addServer("lab-1", lab)
	addServer("deep-1", deep)

	mkUser := func(login, role string, body map[string]any) *apiClient {
		t.Helper()
		b := map[string]any{"login": login, "password": "operator-long-password", "role": role}
		for k, v := range body {
			b[k] = v
		}
		if c := admin.do("POST", "/api/users", b, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
		return mustLogin(t, base, login, "operator-long-password")
	}
	names := func(c *apiClient) string {
		t.Helper()
		var l []folderRow
		if code := c.do("GET", "/api/groups", nil, &l); code != 200 {
			t.Fatalf("list: %d", code)
		}
		var out []string
		for _, f := range l {
			out = append(out, f.Name)
		}
		sort.Strings(out)
		return strings.Join(out, ",")
	}
	// a single server: its folder and the ones above, not the siblings of the path (Back) and not the other trees
	one := mkUser("one", "operator", map[string]any{"servers": []string{inFront}})
	if got := names(one); got != "Front,Prod,Web" {
		t.Fatalf("a single server: %s", got)
	}
	// a folder: itself and what is under it that holds something, with the folders on the way; an empty folder is not shown
	given := mkUser("given", "operator", map[string]any{"groups": []int64{lab}})
	if got := names(given); got != "Deep,Lab,Shelf" {
		t.Fatalf("a folder: %s", got)
	}
	// an auditor looks at a server
	audi := mkUser("audi", "auditor", map[string]any{"servers": []string{inClient}})
	if got := names(audi); got != "Client X" {
		t.Fatalf("an auditor: %s", got)
	}
	// a web resource shows the folder of its server, without giving the server
	var uid int64
	if err := db.Pool.QueryRow(ctx, `SELECT id FROM users WHERE login='audi'`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	webu := mkUser("webu", "operator", nil)
	if err := db.Pool.QueryRow(ctx, `SELECT id FROM users WHERE login='webu'`).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	var rid int64
	if err := db.Pool.QueryRow(ctx, `INSERT INTO web_resources (server_id,name,icon,address) VALUES ($1,'Wiki','globe','http://127.0.0.1:1/') RETURNING id`, inLab).Scan(&rid); err != nil {
		t.Fatal(err)
	}
	if got := names(webu); got != "" {
		t.Fatalf("nothing given, nothing known: %q", got)
	}
	if _, err := db.Pool.Exec(ctx, `INSERT INTO web_resource_access (resource_id,user_id) VALUES ($1,$2)`, rid, uid); err != nil {
		t.Fatal(err)
	}
	if got := names(webu); got != "Lab" {
		t.Fatalf("a web resource: %s", got)
	}
	if got := names(admin); got != "Back,Client X,Deep,Front,Lab,Lab sub,Prod,Secret project,Shelf,Web" {
		t.Fatalf("the administrator sees every folder: %s", got)
	}
}
