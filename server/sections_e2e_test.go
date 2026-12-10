package server_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
)

// An operator without the Devices section keeps the Console: no history of metrics, no module that only the page of a device
// has, and with the sections named at least one way to connect. An application that does not know the sections changes the
// access without touching the section.
func TestDevicesSectionOfAnOperator(t *testing.T) {
	base, db := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	var id string
	if err := db.Pool.QueryRow(context.Background(), `INSERT INTO servers (name, agent_pubkey) VALUES ('alpha','key-a') RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	user := func(login string, devices any, modules ...string) map[string]any {
		return map[string]any{"login": login, "password": "operator-long-password", "role": "operator", "servers": []string{id},
			"modules": modules, "devices": devices}
	}
	for name, body := range map[string]map[string]any{
		"no way to connect":                 user("none", true, "services"),
		"a module of the page without page": user("page", false, "terminal", "disk"),
	} {
		if c := admin.do("POST", "/api/users", body, nil); c != http.StatusUnprocessableEntity {
			t.Fatalf("%s must be refused: %d", name, c)
		}
	}
	if c := admin.do("POST", "/api/users", user("console", false, "terminal", "files"), nil); c != 200 {
		t.Fatalf("create the operator of the Console: %d", c)
	}

	op := mustLogin(t, base, "console", "operator-long-password")
	var me struct {
		Devices bool `json:"devices"`
	}
	if c := op.do("GET", "/api/me", nil, &me); c != 200 || me.Devices {
		t.Fatalf("me must say there is no Devices section: %d %+v", c, me)
	}
	if c := op.do("GET", "/api/servers/"+id+"/metrics?period=24h", nil, nil); c != http.StatusForbidden {
		t.Fatalf("the history of metrics belongs to the page: %d", c)
	}
	if c := op.do("GET", "/api/servers/"+id, nil, nil); c != 200 {
		t.Fatalf("the windows of the Console need the device: %d", c)
	}

	// an older application sends no section: it stays off, and a module of the page is still refused
	path := "/api/users/" + userID(t, admin, "console") + "/access"
	if c := admin.do("PUT", path, map[string]any{"role": "operator", "servers": []string{id}, "modules": []string{"disk"}}, nil); c != http.StatusUnprocessableEntity {
		t.Fatalf("a module of the page without the section: %d", c)
	}
	if c := admin.do("PUT", path, map[string]any{"role": "operator", "servers": []string{id}, "modules": []string{}}, nil); c != 200 {
		t.Fatalf("an older application is not asked for a way to connect: %d", c)
	}
	has := func() bool {
		var list struct {
			Users []struct {
				Login  string `json:"login"`
				Access struct {
					Devices bool     `json:"devices"`
					Modules []string `json:"modules"`
				} `json:"access"`
			} `json:"users"`
		}
		admin.do("GET", "/api/users", nil, &list)
		i := slices.IndexFunc(list.Users, func(u struct {
			Login  string `json:"login"`
			Access struct {
				Devices bool     `json:"devices"`
				Modules []string `json:"modules"`
			} `json:"access"`
		}) bool {
			return u.Login == "console"
		})
		return i >= 0 && list.Users[i].Access.Devices
	}
	if has() {
		t.Fatal("the section must stay off")
	}
	if c := admin.do("PUT", path, map[string]any{"role": "operator", "servers": []string{id}, "modules": []string{"terminal", "disk"}, "devices": true}, nil); c != 200 || !has() {
		t.Fatalf("the section is given back: %d", c)
	}
	if c := op.do("GET", "/api/servers/"+id+"/metrics?period=24h", nil, nil); c == http.StatusForbidden {
		t.Fatal("the history is open with the section")
	}
}
