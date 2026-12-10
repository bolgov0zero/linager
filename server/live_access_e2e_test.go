package server_test

import (
	"bufio"
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

// A change of the access is told to the clients of that user only, at once.
func TestAccessChangeIsToldToItsUser(t *testing.T) {
	base, _ := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	for _, login := range []string{"anna", "boris"} {
		if c := admin.do("POST", "/api/users", map[string]any{"login": login, "password": "operator-long-password", "role": "operator", "modules": []string{"terminal"}}, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
	}
	events := func(login string) <-chan string {
		cl := mustLogin(t, base, login, "operator-long-password")
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		t.Cleanup(cancel)
		req, _ := http.NewRequestWithContext(ctx, "GET", cl.base+"/api/live", nil)
		resp, err := cl.hc.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = resp.Body.Close() })
		lines := bufio.NewScanner(resp.Body)
		if !lines.Scan() { // the stream is open: the first line is the pause for a new try
			t.Fatal("no stream")
		}
		out := make(chan string, 32)
		go func() {
			for lines.Scan() {
				if name, ok := strings.CutPrefix(lines.Text(), "event: "); ok {
					out <- name
				}
			}
		}()
		return out
	}
	anna, boris := events("anna"), events("boris")
	if c := admin.do("PUT", "/api/users/"+userID(t, admin, "anna")+"/access", map[string]any{"role": "operator", "modules": []string{"terminal", "files"}}, nil); c != 200 {
		t.Fatalf("change the access: %d", c)
	}
	// the events of the dashboard follow the change for everybody: "access" comes before them, for its user alone
	first := func(ch <-chan string) []string {
		var got []string
		for {
			select {
			case name := <-ch:
				got = append(got, name)
				if name == "dashboard" {
					return got
				}
			case <-time.After(5 * time.Second):
				t.Fatalf("no event of the dashboard: %v", got)
			}
		}
	}
	if got := strings.Join(first(anna), " "); !strings.Contains(got, "access") {
		t.Errorf("the changed user was not told: %s", got)
	}
	if got := strings.Join(first(boris), " "); strings.Contains(got, "access") {
		t.Errorf("another user was told: %s", got)
	}
}
