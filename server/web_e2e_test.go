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
	// the intermediary: on, with a list that is checked; Windows has it too
	if code := admin.do("PUT", "/api/servers/"+ids[0]+"/proxy", map[string]any{"enabled": true, "allow": "10.0.0.0/24\nbad entry !"}, nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("a bad entry of the list: %d", code)
	}
	for _, on := range []bool{true, false} { // a Windows server takes the switch as a Linux one does (turned off again: the rest of the test counts on it)
		if code := admin.do("PUT", "/api/servers/"+ids[2]+"/proxy", map[string]any{"enabled": on}, nil); code != 200 {
			t.Fatalf("the intermediary of a Windows server (%v): %d", on, code)
		}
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
		"empty name":                input(" ", "http://127.0.0.1:3000/", ids[0]),
		"unknown icon":              {"name": "X", "icon": "skull", "server_id": ids[0], "address": "http://a/"},
		"address":                   input("X", "127.0.0.1:3000", ids[0]),
		"credentials":               input("X", "http://u:p@host/", ids[0]),
		"unknown server":            input("X", "http://a/", "00000000-0000-0000-0000-000000000000"),
		"windows server, proxy off": input("X", "http://a/", ids[2]),
		"proxy off there":           input("X", "http://a/", ids[1]),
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
	if n != 9 { // proxy on, 2 create, open, update, proxy off, delete, and the switch of a Windows server on and off
		t.Fatalf("the actions are in the journal: %d", n)
	}
}

// TestOperatorWebAccess: the web resources of an operator are given in the form of the user (like the servers), in the same
// list that the form of a resource keeps; a client that does not send the list leaves it as it is, an empty list takes it off,
// and a role other than operator has none.
func TestOperatorWebAccess(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	var sid string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('web-01','web-01','10.0.0.1',decode(md5('web-01'),'hex'),'Debian','0.1.0',1) RETURNING id::text`).Scan(&sid); err != nil {
		t.Fatal(err)
	}
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	if code := admin.do("PUT", "/api/servers/"+sid+"/proxy", map[string]any{"enabled": true, "allow": ""}, nil); code != 200 {
		t.Fatalf("intermediary on: %d", code)
	}
	var g, p webRes
	for i, r := range []*webRes{&g, &p} {
		body := map[string]any{"name": []string{"Grafana", "Prometheus"}[i], "icon": "activity", "server_id": sid, "address": []string{"http://127.0.0.1:3000/", "http://127.0.0.1:9090/"}[i], "access": []int64{}}
		if code := admin.do("POST", "/api/web/resources", body, r); code != 200 {
			t.Fatalf("create resource %d: %d", i, code)
		}
	}
	// the user is created with a resource, in the same form as its servers and modules
	var out struct {
		ID int64 `json:"id"`
	}
	if code := admin.do("POST", "/api/users", map[string]any{"login": "olga", "password": "op-long-password", "role": "operator", "modules": []string{}, "web": []int64{g.ID}}, &out); code != 200 {
		t.Fatalf("create the operator: %d", code)
	}
	webOf := func() []int64 {
		var list struct {
			Users []struct {
				ID     int64 `json:"id"`
				Access *struct {
					Web []int64 `json:"web"`
				} `json:"access"`
			} `json:"users"`
		}
		admin.do("GET", "/api/users", nil, &list)
		for _, u := range list.Users {
			if u.ID == out.ID && u.Access != nil {
				return u.Access.Web
			}
		}
		t.Fatal("the operator has no access in the list")
		return nil
	}
	if w := webOf(); len(w) != 1 || w[0] != g.ID {
		t.Fatalf("the resource of the form: %v", w)
	}
	olga := mustLogin(t, base, "olga", "op-long-password")
	var l []webRes
	if code := olga.do("GET", "/api/web/resources", nil, &l); code != 200 || len(l) != 1 || l[0].ID != g.ID {
		t.Fatalf("she opens the given resource and no other: %d %+v", code, l)
	}
	// the form of the resource shows the same grant, and a change there shows in the form of the user
	if code := admin.do("PUT", "/api/web/resources/"+itoa(p.ID), map[string]any{"name": "Prometheus", "icon": "activity", "server_id": sid, "address": "http://127.0.0.1:9090/", "access": []int64{out.ID}}, nil); code != 200 {
		t.Fatalf("give from the form of a resource: %d", code)
	}
	if w := webOf(); len(w) != 2 {
		t.Fatalf("both ways are one list: %v", w)
	}
	// the form of the application sends no list (the access is given in the window of a user): the resource keeps its operators
	if code := admin.do("PUT", "/api/web/resources/"+itoa(p.ID), map[string]any{"name": "Prometheus 2", "icon": "activity", "server_id": sid, "address": "http://127.0.0.1:9090/"}, nil); code != 200 {
		t.Fatalf("save without the operators: %d", code)
	}
	if w := webOf(); len(w) != 2 {
		t.Fatalf("saving a resource without the list keeps it: %v", w)
	}
	// a client that does not know the list leaves it as it is
	if code := admin.do("PUT", "/api/users/"+itoa(out.ID)+"/access", map[string]any{"role": "operator", "modules": []string{"terminal"}}, nil); code != 200 {
		t.Fatalf("change without the list: %d", code)
	}
	if w := webOf(); len(w) != 2 {
		t.Fatalf("a request without the list keeps the resources: %v", w)
	}
	// an unknown resource is refused and changes nothing
	if code := admin.do("PUT", "/api/users/"+itoa(out.ID)+"/access", map[string]any{"role": "operator", "modules": []string{}, "web": []int64{g.ID, 987654}}, nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("an unknown resource: %d", code)
	}
	if w := webOf(); len(w) != 2 {
		t.Fatalf("a refused change changes nothing: %v", w)
	}
	// a list replaces; an empty list takes everything off
	if code := admin.do("PUT", "/api/users/"+itoa(out.ID)+"/access", map[string]any{"role": "operator", "modules": []string{}, "web": []int64{p.ID}}, nil); code != 200 {
		t.Fatalf("replace the list: %d", code)
	}
	if w := webOf(); len(w) != 1 || w[0] != p.ID {
		t.Fatalf("the list replaces: %v", w)
	}
	if code := admin.do("PUT", "/api/users/"+itoa(out.ID)+"/access", map[string]any{"role": "operator", "modules": []string{}, "web": []int64{}}, nil); code != 200 {
		t.Fatalf("empty the list: %d", code)
	}
	if w := webOf(); len(w) != 0 {
		t.Fatalf("an empty list takes it all off: %v", w)
	}
	// an auditor has no web resources: the change of the role takes them off
	if code := admin.do("PUT", "/api/users/"+itoa(out.ID)+"/access", map[string]any{"role": "operator", "modules": []string{}, "web": []int64{g.ID}}, nil); code != 200 {
		t.Fatalf("give again: %d", code)
	}
	if code := admin.do("PUT", "/api/users/"+itoa(out.ID)+"/access", map[string]any{"role": "auditor", "servers": []string{sid}}, nil); code != 200 {
		t.Fatalf("make an auditor: %d", code)
	}
	if w := webOf(); len(w) != 0 {
		t.Fatalf("an auditor has none: %v", w)
	}
}

// TestWebResourceFolders: a resource stands in the folder of its server until it is given one of its own; the folder only orders the list,
// so a folder given to an operator does not open the resource; a folder that goes takes its resources to its parent.
func TestWebResourceFolders(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	var srv string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('web-01','web-01','10.0.0.1',decode(md5('web-01'),'hex'),'Debian','0.1.0',1) RETURNING id::text`).Scan(&srv); err != nil {
		t.Fatal(err)
	}
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	mkFolder := func(name string, parent *int64) int64 {
		var g struct {
			ID int64 `json:"id"`
		}
		if code := admin.do("POST", "/api/groups", map[string]any{"name": name, "parent_id": parent}, &g); code != 200 {
			t.Fatalf("folder %s: %d", name, code)
		}
		return g.ID
	}
	parent := mkFolder("Offices", nil)
	child := mkFolder("Moscow", &parent)
	other := mkFolder("Labs", nil)
	if code := admin.do("PUT", "/api/servers/"+srv+"/group", map[string]any{"group_id": parent}, nil); code != 200 {
		t.Fatalf("the server goes to a folder: %d", code)
	}
	if code := admin.do("PUT", "/api/servers/"+srv+"/proxy", map[string]any{"enabled": true}, nil); code != 200 {
		t.Fatalf("proxy: %d", code)
	}
	type view struct {
		ID       int64  `json:"id"`
		GroupID  *int64 `json:"group_id"`
		OwnGroup *int64 `json:"own_group_id"`
	}
	in := func(extra map[string]any) map[string]any {
		m := map[string]any{"name": "Grafana", "icon": "activity", "server_id": srv, "address": "http://127.0.0.1:3000/", "access": []int64{}}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	var r view
	if code := admin.do("POST", "/api/web/resources", in(nil), &r); code != 200 || r.GroupID == nil || *r.GroupID != parent || r.OwnGroup != nil {
		t.Fatalf("a new resource stands in the folder of its server: %d %+v", code, r)
	}
	if code := admin.do("POST", "/api/web/resources", in(map[string]any{"folder": 999999}), nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("a folder that is not there: %d", code)
	}
	if code := admin.do("POST", "/api/web/resources", in(map[string]any{"folder": "x"}), nil); code != http.StatusUnprocessableEntity {
		t.Fatalf("a folder that is not a number: %d", code)
	}
	var v2 view
	if code := admin.do("POST", "/api/web/resources", in(map[string]any{"name": "NAS", "folder": other}), &v2); code != 200 || v2.GroupID == nil || *v2.GroupID != other || v2.OwnGroup == nil {
		t.Fatalf("a resource with a folder of its own: %d %+v", code, v2)
	}
	// saved again without the word "folder": it keeps its folder; with null: back to the folder of its server
	if code := admin.do("PUT", "/api/web/resources/"+itoa(v2.ID), in(map[string]any{"name": "NAS 2"}), &v2); code != 200 || v2.OwnGroup == nil || *v2.OwnGroup != other {
		t.Fatalf("it keeps its folder: %d %+v", code, v2)
	}
	if code := admin.do("PUT", "/api/web/resources/"+itoa(v2.ID), in(map[string]any{"folder": nil}), &v2); code != 200 || v2.OwnGroup != nil || *v2.GroupID != parent {
		t.Fatalf("back to the folder of the server: %d %+v", code, v2)
	}
	// a move from the settings of the folders
	if code := admin.do("PUT", "/api/web/resources/"+itoa(r.ID)+"/folder", map[string]any{"folder": child}, &r); code != 200 || *r.GroupID != child || r.OwnGroup == nil {
		t.Fatalf("move: %d %+v", code, r)
	}
	if code := admin.do("PUT", "/api/web/resources/"+itoa(r.ID)+"/folder", map[string]any{"folder": 999999}, nil); code != http.StatusNotFound {
		t.Fatalf("move to a folder that is not there: %d", code)
	}
	// the folder goes: its resources go to the parent
	if code := admin.do("DELETE", "/api/groups/"+itoa(child), map[string]any{"confirm": true}, nil); code != 200 {
		t.Fatalf("delete the folder: %d", code)
	}
	var list []view
	if code := admin.do("GET", "/api/web/resources", nil, &list); code != 200 {
		t.Fatalf("list: %d", code)
	}
	for _, x := range list {
		if x.ID == r.ID && (x.GroupID == nil || *x.GroupID != parent) {
			t.Fatalf("the resource went with its folder to the parent: %+v", x)
		}
	}
	// a folder given to an operator does not open the resource
	if code := admin.do("POST", "/api/users", map[string]any{"login": "olga", "password": "op-long-password", "role": "operator", "groups": []int64{parent}, "modules": []string{"terminal"}}, nil); code != 200 {
		t.Fatalf("operator: %d", code)
	}
	olga := mustLogin(t, base, "olga", "op-long-password")
	var seen []view
	if code := olga.do("GET", "/api/web/resources", nil, &seen); code != 200 || len(seen) != 0 {
		t.Fatalf("a folder does not open a resource: %d %d", code, len(seen))
	}
	if code := olga.do("PUT", "/api/web/resources/"+itoa(r.ID)+"/folder", map[string]any{"folder": other}, nil); code != http.StatusForbidden {
		t.Fatalf("an operator moves it: %d", code)
	}
}
