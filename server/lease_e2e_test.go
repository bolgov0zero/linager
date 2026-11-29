package server_test

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// openLive opens the stream of events of a client and returns a channel that is closed when the server ends the stream.
func openLive(t *testing.T, c *apiClient) (ended <-chan struct{}, stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, "GET", c.base+"/api/live", nil)
	for k, v := range c.headers {
		req.Header.Set(k, v)
	}
	resp, err := c.hc.Do(req)
	if err != nil || resp.StatusCode != 200 {
		cancel()
		t.Fatalf("live: %v", err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() { _ = resp.Body.Close() }()
		buf := make([]byte, 512)
		for {
			if _, err := resp.Body.Read(buf); err != nil {
				return
			}
		}
	}()
	return done, cancel
}

func waitEnded(t *testing.T, what string, ended <-chan struct{}, within time.Duration) {
	t.Helper()
	select {
	case <-ended:
	case <-time.After(within):
		t.Fatalf("%s: the open connection was not closed within %s", what, within)
	}
}

// A connection that stays open ends with the sign-in it was opened by: at once when the server itself revokes the sign-in (sign-out,
// a new password, a removed user), and within a few seconds when nothing announced it (the session row is gone, the role changed).
func TestOpenConnectionsEndWithTheirSignIn(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	for _, login := range []string{"u-out", "u-pw", "u-gone", "u-row", "u-role"} {
		if c := admin.do("POST", "/api/users", map[string]any{"login": login, "password": "operator-long-password", "role": "operator", "modules": []string{"services"}}, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
	}

	// sign-out
	out := mustLogin(t, base, "u-out", "operator-long-password")
	ended, stop := openLive(t, out)
	defer stop()
	if c := out.do("POST", "/api/logout", map[string]any{}, nil); c != 200 {
		t.Fatalf("logout: %d", c)
	}
	waitEnded(t, "sign-out", ended, 3*time.Second)

	// a new password set by the administrator
	pw := mustLogin(t, base, "u-pw", "operator-long-password")
	ended, stop2 := openLive(t, pw)
	defer stop2()
	var id int64
	if err := db.Pool.QueryRow(ctx, `SELECT id FROM users WHERE login='u-pw'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if c := admin.do("POST", "/api/users/"+itoa(id)+"/password", map[string]any{"password": "pw-another-long-password", "confirm": true}, nil); c != 200 {
		t.Fatalf("reset password: %d", c)
	}
	waitEnded(t, "password reset", ended, 3*time.Second)

	// a removed user
	gone := mustLogin(t, base, "u-gone", "operator-long-password")
	ended, stop3 := openLive(t, gone)
	defer stop3()
	if err := db.Pool.QueryRow(ctx, `SELECT id FROM users WHERE login='u-gone'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if c := admin.do("DELETE", "/api/users/"+itoa(id), map[string]any{"confirm": true}, nil); c != 200 {
		t.Fatalf("delete user: %d", c)
	}
	waitEnded(t, "removed user", ended, 3*time.Second)

	// nothing announces it: the row of the session is deleted behind the back of the server
	row := mustLogin(t, base, "u-row", "operator-long-password")
	ended, stop4 := openLive(t, row)
	defer stop4()
	if _, err := db.Pool.Exec(ctx, `DELETE FROM sessions WHERE user_id=(SELECT id FROM users WHERE login='u-row')`); err != nil {
		t.Fatal(err)
	}
	waitEnded(t, "a session that is gone", ended, 12*time.Second)

	// the role changes: the stream of events is closed and the client opens it again with the events of the new role
	role := mustLogin(t, base, "u-role", "operator-long-password")
	ended, stop5 := openLive(t, role)
	defer stop5()
	if err := db.Pool.QueryRow(ctx, `SELECT id FROM users WHERE login='u-role'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if c := admin.do("PUT", "/api/users/"+itoa(id)+"/access", map[string]any{"role": "auditor"}, nil); c != 200 {
		t.Fatalf("change role: %d", c)
	}
	waitEnded(t, "a changed role", ended, 12*time.Second)
}

// A session ends after SessionMaxAge since the sign-in, however often it is used.
func TestSessionHasAnAbsoluteLifetime(t *testing.T) {
	base, db := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	if c := admin.do("GET", "/api/me", nil, nil); c != 200 {
		t.Fatalf("me: %d", c)
	}
	// 29 days since the sign-in and used every day: still alive; 31 days: over
	if _, err := db.Pool.Exec(context.Background(), `UPDATE sessions SET created_at=now()-interval '29 days'`); err != nil {
		t.Fatal(err)
	}
	if c := admin.do("GET", "/api/me", nil, nil); c != 200 {
		t.Fatalf("a session of 29 days: %d", c)
	}
	var left float64
	if err := db.Pool.QueryRow(context.Background(), `SELECT extract(epoch FROM expires_at-now()) FROM sessions`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left > 25*3600 {
		t.Fatalf("the renewal must not go past the 30 days since the sign-in: %.0f s left", left)
	}
	if _, err := db.Pool.Exec(context.Background(), `UPDATE sessions SET created_at=now()-interval '31 days', expires_at=now()+interval '7 days'`); err != nil {
		t.Fatal(err)
	}
	if c := admin.do("GET", "/api/me", nil, nil); c != http.StatusUnauthorized {
		t.Fatalf("a session of 31 days must end: %d", c)
	}
}
