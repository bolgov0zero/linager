package server_test

import (
	"bufio"
	"context"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// A resource that is added, changed (its operators too) or deleted is told to the clients at once ("web"): the list of an operator
// that lost the access, and its favourites, must not wait for the next poll.
func TestWebChangeIsTold(t *testing.T) {
	base, db := startAccountsServer(t)
	var server string
	if err := db.Pool.QueryRow(context.Background(), `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('web-01','web-01','10.0.0.1',decode(md5('web-01'),'hex'),'Debian','0.1.0',1) RETURNING id::text`).Scan(&server); err != nil {
		t.Fatal(err)
	}
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	if c := admin.do("POST", "/api/users", map[string]any{"login": "olga", "password": "op-long-password", "role": "operator", "modules": []string{"terminal"}}, nil); c != 200 {
		t.Fatalf("create the operator: %d", c)
	}
	olga := userID(t, admin, "olga")
	olgaID, _ := strconv.ParseInt(olga, 10, 64)
	if c := admin.do("PUT", "/api/servers/"+server+"/proxy", map[string]any{"enabled": true, "allow": "127.0.0.1:3000"}, nil); c != 200 {
		t.Fatalf("the intermediary: %d", c)
	}

	cl := mustLogin(t, base, "olga", "op-long-password")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	req, _ := http.NewRequestWithContext(ctx, "GET", cl.base+"/api/live", nil)
	resp, err := cl.hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	lines := bufio.NewScanner(resp.Body)
	if !lines.Scan() {
		t.Fatal("no stream")
	}
	events := make(chan string, 32)
	go func() {
		for lines.Scan() {
			if name, ok := strings.CutPrefix(lines.Text(), "event: "); ok {
				events <- name
			}
		}
	}()
	told := func(what string) {
		t.Helper()
		for {
			select {
			case name := <-events:
				if name == "web" {
					return
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("%s: no event \"web\"", what)
			}
		}
	}

	in := func(access ...int64) map[string]any {
		return map[string]any{"name": "Grafana", "icon": "activity", "server_id": server, "address": "http://127.0.0.1:3000/", "access": access}
	}
	var res webRes
	if c := admin.do("POST", "/api/web/resources", in(olgaID), &res); c != 200 {
		t.Fatalf("create: %d", c)
	}
	told("create")
	if c := admin.do("PUT", "/api/web/resources/"+strconv.FormatInt(res.ID, 10), in(), nil); c != 200 {
		t.Fatalf("take the access away: %d", c)
	}
	told("the access taken away")
	if c := admin.do("DELETE", "/api/web/resources/"+strconv.FormatInt(res.ID, 10), nil, nil); c != 200 {
		t.Fatalf("delete: %d", c)
	}
	told("delete")
}
