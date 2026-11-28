package server_test

import (
	"context"
	"net/http"
	"testing"
)

type webRes struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Icon     string  `json:"icon"`
	Address  string  `json:"address"`
	ServerID string  `json:"server_id"`
	Favorite bool    `json:"favorite"`
	State    string  `json:"state"`
	Access   []int64 `json:"access"`
}

// TestWebResources: only administrators add, change and remove resources; an operator opens the ones it was given, one by one, and the
// access to a server is neither needed nor enough; the intermediary must be on for the server; a resource keeps its favourites per user.
func TestWebResources(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	ids := make([]string, 3)
	for i, o := range []struct{ name, os string }{{"web-01", "Debian"}, {"db-01", "Debian"}, {"win-01", "Windows Server 2022"}} {
		if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
			VALUES ($1,$1,'10.0.0.1',decode(md5($1),'hex'),$2,'0.1.0',1) RETURNING id::text`, o.name, o.os).Scan(&ids[i]); err != nil {
			t.Fatal(err)
		}
	}
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	mk := func(login, role string, servers []string) int64 {
		body := map[string]any{"login": login, "password": "op-long-password", "role": role, "servers": servers, "modules": []string{"terminal"}}
		var out struct {
			ID int64 `json:"id"`
		}
		if code := admin.do("POST", "/api/users", body, &out); code != 200 {
			t.Fatalf("create %s: %d", login, code)
		}
		var list struct {
			Users []struct {
				ID    int64  `json:"id"`
				Login string `json:"login"`
			}
		}
		admin.do("GET", "/api/users", nil, &list)
		for _, u := range list.Users {
			if u.Login == login {
				return u.ID
			}
		}
		t.Fatalf("no user %s", login)
		return 0
	}
	anna := mk("anna", "operator", []string{ids[0]}) // sees the server of the resource, is not given the resource
	olga := mk("olga", "operator", nil)              // sees no server at all, is given the resource
	_ = mk("aud", "auditor", []string{ids[0]})
	annaC := mustLogin(t, base, "anna", "op-long-password")
	olgaC := mustLogin(t, base, "olga", "op-long-password")
	audC := mustLogin(t, base, "aud", "op-long-password")

	input := func(name, addr, server string, access ...int64) map[string]any {
		return map[string]any{"name": name, "icon": "activity", "server_id": server, "address": addr, "access": access}
	}
	// the intermediary is off: nothing can be added
	if code := admin.do("POST", "/api/web/resources", input("Grafana", "http://127.0.0.1:3000/", ids[0]), nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("the intermediary is off: %d", code)
	}
	// the intermediary: on, with a list that is checked; not for Windows
	if code := admin.do("PUT", "/api/servers/"+ids[0]+"/proxy", map[string]any{"enabled": true, "allow": "10.0.0.0/24\nbad entry !"}, nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("a bad entry of the list: %d", code)
	}
	if code := admin.do("PUT", "/api/servers/"+ids[2]+"/proxy", map[string]any{"enabled": true}, nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("Windows has no intermediary: %d", code)
	}
	if code := annaC.do("PUT", "/api/servers/"+ids[0]+"/proxy", map[string]any{"enabled": true}, nil); code != http.StatusForbidden {
		t.Fatalf("an operator cannot turn it on: %d", code)
	}
	var px struct {
		Enabled bool   `json:"enabled"`
		Allow   string `json:"allow"`
	}
	if code := admin.do("PUT", "/api/servers/"+ids[0]+"/proxy", map[string]any{"enabled": true, "allow": "# the office\n127.0.0.1:3000\n\n10.0.0.0/24"}, &px); code != 200 || !px.Enabled || px.Allow != "127.0.0.1:3000\n10.0.0.0/24" {
		t.Fatalf("turn on: %d %+v", code, px)
	}
	var detail map[string]any
	if code := admin.do("GET", "/api/servers/"+ids[0], nil, &detail); code != 200 || detail["proxy_enabled"] != true || detail["proxy_allow"] != "127.0.0.1:3000\n10.0.0.0/24" {
		t.Fatalf("the server shows it: %d %v %v", code, detail["proxy_enabled"], detail["proxy_allow"])
	}
	detail = map[string]any{}
	if code := annaC.do("GET", "/api/servers/"+ids[0], nil, &detail); code != 200 || detail["proxy_enabled"] != true || detail["proxy_allow"] != nil {
		t.Fatalf("an operator sees that it is on, not the list: %d %v", code, detail["proxy_allow"])
	}

	// what an administrator may type
	for name, in := range map[string]map[string]any{
		"empty name":      input(" ", "http://127.0.0.1:3000/", ids[0]),
		"unknown icon":    {"name": "X", "icon": "skull", "server_id": ids[0], "address": "http://a/"},
		"address":         input("X", "127.0.0.1:3000", ids[0]),
		"credentials":     input("X", "http://u:p@host/", ids[0]),
		"unknown server":  input("X", "http://a/", "00000000-0000-0000-0000-000000000000"),
		"windows server":  input("X", "http://a/", ids[2]),
		"proxy off there": input("X", "http://a/", ids[1]),
	} {
		if code := admin.do("POST", "/api/web/resources", in, nil); code != http.StatusUnprocessableEntity {
			t.Fatalf("%s: %d", name, code)
		}
	}
	if code := annaC.do("POST", "/api/web/resources", input("X", "http://a/", ids[0]), nil); code != http.StatusForbidden {
		t.Fatalf("an operator cannot add: %d", code)
	}

	// a resource for olga; the administrator is not an operator, so the id of an administrator is dropped from the list
	var g, p webRes
	if code := admin.do("POST", "/api/web/resources", input("Grafana", "http://127.0.0.1:3000/#top", ids[0], olga, 1), &g); code != 200 || g.Address != "http://127.0.0.1:3000/" || len(g.Access) != 1 || g.Access[0] != olga || g.State != "off" {
		t.Fatalf("create: %d %+v", code, g)
	}
	if code := admin.do("POST", "/api/web/resources", input("Prometheus", "http://127.0.0.1:9090/", ids[0]), &p); code != 200 || len(p.Access) != 0 {
		t.Fatalf("create without operators: %d %+v", code, p)
	}
	res := func(c *apiClient) []webRes {
		var l []webRes
		if code := c.do("GET", "/api/web/resources", nil, &l); code != 200 {
			t.Fatalf("list: %d", code)
		}
		return l
	}
	if l := res(admin); len(l) != 2 {
		t.Fatalf("an administrator sees all: %+v", l)
	}
	if l := res(olgaC); len(l) != 1 || l[0].ID != g.ID || len(l[0].Access) != 0 {
		t.Fatalf("olga sees the one she was given, and not who else was: %+v", l)
	}
	if l := res(annaC); len(l) != 0 {
		t.Fatalf("anna sees the server but is given no resource: %+v", l)
	}
	if l := res(audC); len(l) != 0 {
		t.Fatalf("an auditor has none: %+v", l)
	}
	idp := func(id int64, tail string) string { return "/api/web/resources/" + itoa(id) + tail }
	if code := olgaC.do("POST", idp(g.ID, "/open"), nil, &g); code != 200 {
		t.Fatalf("olga opens hers although she sees no server: %d", code)
	}
	if code := annaC.do("POST", idp(g.ID, "/open"), nil, nil); code != http.StatusNotFound {
		t.Fatalf("anna does not open a resource that was not given to her: %d", code)
	}
	if code := olgaC.do("POST", idp(p.ID, "/open"), nil, nil); code != http.StatusNotFound {
		t.Fatalf("a resource of the same server that was not given: %d", code)
	}
	if code := olgaC.do("PUT", idp(g.ID, ""), input("X", "http://a/", ids[0]), nil); code != http.StatusForbidden {
		t.Fatalf("an operator cannot change: %d", code)
	}
	if code := olgaC.do("DELETE", idp(g.ID, ""), nil, nil); code != http.StatusForbidden {
		t.Fatalf("an operator cannot remove: %d", code)
	}
	// the tunnel needs the agent: the agent is offline here; and a resource not given does not exist
	if code := olgaC.do("GET", idp(g.ID, "/tunnel"), nil, nil); code != http.StatusServiceUnavailable {
		t.Fatalf("tunnel, agent offline: %d", code)
	}
	if code := annaC.do("GET", idp(g.ID, "/tunnel"), nil, nil); code != http.StatusNotFound {
		t.Fatalf("tunnel of a resource not given: %d", code)
	}
	if code := admin.do("POST", "/api/web/probe", map[string]any{"server_id": ids[0], "address": "http://127.0.0.1:3000/"}, nil); code != http.StatusServiceUnavailable {
		t.Fatalf("probe, agent offline: %d", code)
	}
	if code := admin.do("POST", "/api/web/probe", map[string]any{"server_id": ids[1], "address": "http://127.0.0.1:3000/"}, nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("probe, intermediary off: %d", code)
	}

	// favourites belong to the user who can open the resource
	var fv struct {
		Favorite bool `json:"favorite"`
	}
	if code := olgaC.do("PUT", idp(g.ID, "/favorite"), nil, &fv); code != 200 || !fv.Favorite {
		t.Fatalf("mark: %d", code)
	}
	if code := annaC.do("PUT", idp(g.ID, "/favorite"), nil, nil); code != http.StatusNotFound {
		t.Fatalf("anna cannot mark what she cannot open: %d", code)
	}
	if l := res(olgaC); !l[0].Favorite {
		t.Fatalf("the mark is shown to olga: %+v", l)
	}
	for _, r := range res(admin) {
		if r.Favorite {
			t.Fatalf("the mark is not the administrator's: %+v", r)
		}
	}
	if code := olgaC.do("DELETE", idp(g.ID, "/favorite"), nil, nil); code != 200 {
		t.Fatalf("unmark: %d", code)
	}

	// change: the access is replaced, the server of a resource may change
	var u webRes
	if code := admin.do("PUT", idp(p.ID, ""), input("Prometheus 2", "http://127.0.0.1:9091/", ids[0], olga, anna), &u); code != 200 || u.Name != "Prometheus 2" || len(u.Access) != 2 {
		t.Fatalf("update: %d %+v", code, u)
	}
	if l := res(annaC); len(l) != 1 || l[0].ID != p.ID {
		t.Fatalf("anna is given one now: %+v", l)
	}
	// the intermediary off: the resource stays, it cannot be opened through the tunnel, its state is "off"
	if code := admin.do("PUT", "/api/servers/"+ids[0]+"/proxy", map[string]any{"enabled": false}, nil); code != 200 {
		t.Fatalf("turn off: %d", code)
	}
	if l := res(olgaC); len(l) != 2 || l[0].State != "off" {
		t.Fatalf("the resources stay: %+v", l)
	}
	if code := olgaC.do("GET", idp(g.ID, "/tunnel"), nil, nil); code != http.StatusConflict {
		t.Fatalf("tunnel with the intermediary off: %d", code)
	}
	// removal takes the access with it; a removed server takes its resources
	if code := admin.do("DELETE", idp(g.ID, ""), nil, nil); code != 200 {
		t.Fatalf("delete: %d", code)
	}
	if code := admin.do("DELETE", idp(g.ID, ""), nil, nil); code != http.StatusNotFound {
		t.Fatalf("delete twice: %d", code)
	}
	if _, err := db.Pool.Exec(ctx, `DELETE FROM servers WHERE id::text=$1`, ids[0]); err != nil {
		t.Fatal(err)
	}
	if l := res(admin); len(l) != 0 {
		t.Fatalf("a removed server takes its resources: %+v", l)
	}
	var n int
	_ = db.Pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action IN ('web.create','web.update','web.delete','web.open','server.proxy')`).Scan(&n)
	if n != 7 { // proxy on, 2 create, open, update, proxy off, delete
		t.Fatalf("the actions are in the journal: %d", n)
	}
}
