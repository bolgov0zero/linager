package server_test

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp/totp"

	"github.com/bolgov0zero/linager/internal/config"
	"github.com/bolgov0zero/linager/server"
	"github.com/bolgov0zero/linager/server/store"
)

// startAccountsServer runs a server on a throw-away database and returns the base URL of its application port (host
// "localhost") and the database. The admin is "admin" / "a-long-test-password".
func startAccountsServer(t *testing.T) (base string, db *store.Store) {
	t.Helper()
	dsn := os.Getenv("LINAGER_TEST_DSN")
	if dsn == "" {
		t.Skip("LINAGER_TEST_DSN is not set")
	}
	if !strings.Contains(dsn, "test") {
		t.Fatal("refusing to wipe a database whose DSN does not contain 'test'")
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public`); err != nil {
		t.Fatal(err)
	}
	_ = conn.Close(ctx)
	dir := t.TempDir()
	cfg := &config.Server{DataDir: dir}
	cfg.Database.DSN = dsn
	cfg.App.Listen, cfg.Agents.Listen = freeAddr(t), freeAddr(t)
	cfg.Agents.Hosts = []string{"127.0.0.1"}
	cfg.Admin.CookieSecure = "never"
	cfg.Admin.LoginRate = 1000 // the tests sign in many times a minute
	if err := server.InitKeys(dir, cfg.Agents.Hosts); err != nil {
		t.Fatal(err)
	}
	db, err = store.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := server.CreateAdmin(ctx, db, "admin", "a-long-test-password"); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		_ = server.Run(ctx, cfg, slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn})))
		close(done)
	}()
	t.Cleanup(func() { // the next test wipes the database: the server must be gone by then
		cancel()
		select {
		case <-done:
		case <-time.After(10 * time.Second):
		}
	})
	waitFor(t, "server", func() bool {
		c, e := net.Dial("tcp", cfg.App.Listen)
		if e == nil {
			_ = c.Close()
		}
		return e == nil
	})
	_, port, _ := net.SplitHostPort(cfg.App.Listen)
	return "https://localhost:" + port, db
}

// testClient talks to the application port of a test server: TLS with the certificate of the server itself.
func testClient(jar http.CookieJar) *http.Client {
	return &http.Client{Jar: jar, Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS13}}} //nolint:gosec // a test server with its own certificate
}

func newClient(t *testing.T, base string) *apiClient {
	jar, _ := cookiejar.New(nil)
	return &apiClient{t: t, base: base, hc: testClient(jar)}
}

func (c *apiClient) login(login, password string, extra map[string]string) (int, map[string]any) {
	body := map[string]string{"login": login, "password": password}
	for k, v := range extra {
		body[k] = v
	}
	var out map[string]any
	code := c.do("POST", "/api/login", body, &out)
	if s, ok := out["csrf"].(string); ok {
		c.csrf = s
	}
	return code, out
}

func mustLogin(t *testing.T, base, login, password string) *apiClient {
	t.Helper()
	c := newClient(t, base)
	if code, _ := c.login(login, password, nil); code != 200 {
		t.Fatalf("login %s: %d", login, code)
	}
	return c
}

func TestUsersPasswordRecoveryAndSnippets(t *testing.T) {
	base, _ := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")

	// --- users ---
	if c := admin.do("POST", "/api/users", map[string]string{"login": "Second", "password": "second-long-password"}, nil); c != 200 {
		t.Fatalf("create user: %d", c)
	}
	if c := admin.do("POST", "/api/users", map[string]string{"login": "second", "password": "second-long-password"}, nil); c != http.StatusConflict {
		t.Fatalf("duplicate login must be refused: %d", c)
	}
	if c := admin.do("POST", "/api/users", map[string]string{"login": "third", "password": "short"}, nil); c != http.StatusUnprocessableEntity {
		t.Fatalf("short password: %d", c)
	}
	if c := admin.do("POST", "/api/users", map[string]string{"login": "x y", "password": "third-long-password"}, nil); c != http.StatusUnprocessableEntity {
		t.Fatalf("bad login: %d", c)
	}
	var list struct {
		Users []struct {
			ID      int64  `json:"id"`
			Login   string `json:"login"`
			Current bool   `json:"current"`
		}
	}
	admin.do("GET", "/api/users", nil, &list)
	if len(list.Users) != 2 {
		t.Fatalf("users: %+v", list)
	}
	var selfID, secondID int64
	for _, u := range list.Users {
		if u.Current {
			selfID = u.ID
		}
		if u.Login == "second" {
			secondID = u.ID
		}
	}
	if c := admin.do("DELETE", fmt.Sprintf("/api/users/%d", selfID), map[string]bool{"confirm": true}, nil); c != http.StatusConflict {
		t.Fatalf("deleting yourself must be refused: %d", c)
	}
	if c := admin.do("DELETE", fmt.Sprintf("/api/users/%d", secondID), map[string]bool{}, nil); c != http.StatusConflict {
		t.Fatalf("deleting needs a confirmation: %d", c)
	}

	// --- own password: wrong current refused, other sessions end ---
	second := mustLogin(t, base, "second", "second-long-password")
	other := mustLogin(t, base, "second", "second-long-password")
	if c := second.do("POST", "/api/me/password", map[string]string{"current": "wrong-wrong-wrong", "password": "brand-new-password"}, nil); c != http.StatusForbidden {
		t.Fatalf("wrong current password: %d", c)
	}
	if c := second.do("POST", "/api/me/password", map[string]string{"current": "second-long-password", "password": "brand-new-password"}, nil); c != 200 {
		t.Fatalf("change password: %d", c)
	}
	if c := second.do("GET", "/api/me", nil, nil); c != 200 {
		t.Fatalf("the session that changed the password stays: %d", c)
	}
	if c := other.do("GET", "/api/me", nil, nil); c != http.StatusUnauthorized {
		t.Fatalf("the other session must end: %d", c)
	}
	if code, _ := newClient(t, base).login("second", "second-long-password", nil); code != http.StatusUnauthorized {
		t.Fatalf("the old password must stop working: %d", code)
	}

	// --- reset by an administrator ends the sessions of that user ---
	if c := admin.do("POST", fmt.Sprintf("/api/users/%d/password", secondID), map[string]any{"password": "reset-by-admin-pass"}, nil); c != http.StatusConflict { //nolint:gosec // test password
		t.Fatalf("reset needs a confirmation: %d", c)
	}
	if c := admin.do("POST", fmt.Sprintf("/api/users/%d/password", secondID), map[string]any{"password": "reset-by-admin-pass", "confirm": true}, nil); c != 200 { //nolint:gosec // test password
		t.Fatalf("reset: %d", c)
	}
	if c := second.do("GET", "/api/me", nil, nil); c != http.StatusUnauthorized {
		t.Fatalf("a reset must end the sessions of the user: %d", c)
	}
	second = mustLogin(t, base, "second", "reset-by-admin-pass")

	// --- 2FA with recovery codes ---
	var setup struct{ Secret string }
	second.do("POST", "/api/me/totp/setup", nil, &setup)
	code, _ := totp.GenerateCode(setup.Secret, time.Now())
	var en struct {
		Codes []string `json:"recovery_codes"`
	}
	if c := second.do("POST", "/api/me/totp/enable", map[string]string{"code": code}, &en); c != 200 || len(en.Codes) != 10 {
		t.Fatalf("enable 2FA must return 10 recovery codes: %d %v", c, en.Codes)
	}
	var me struct {
		Left int `json:"recovery_left"`
	}
	second.do("GET", "/api/me", nil, &me)
	if me.Left != 10 {
		t.Fatalf("recovery_left: %d", me.Left)
	}
	var first struct {
		Error string `json:"error"`
	}
	c1 := newClient(t, base)
	if code, out := c1.login("second", "reset-by-admin-pass", nil); code != http.StatusUnauthorized || out["error"] != server.ErrTOTPRequired {
		t.Fatalf("password alone must ask for the second factor: %d %v", code, out)
	}
	_ = first
	// a recovery code works once, typed in lower case without the dash
	typed := strings.ToLower(strings.ReplaceAll(en.Codes[0], "-", ""))
	if code, _ := c1.login("second", "reset-by-admin-pass", map[string]string{"totp": typed}); code != 200 {
		t.Fatalf("recovery code: %d", code)
	}
	if code, _ := newClient(t, base).login("second", "reset-by-admin-pass", map[string]string{"totp": en.Codes[0]}); code != http.StatusUnauthorized {
		t.Fatalf("a used recovery code must be refused: %d", code)
	}
	if code, _ := newClient(t, base).login("second", "reset-by-admin-pass", map[string]string{"totp": "AAAAA-AAAAA"}); code != http.StatusUnauthorized {
		t.Fatalf("an unknown recovery code must be refused: %d", code)
	}
	// regenerate: needs the password, replaces all codes
	if c := second.do("POST", "/api/me/recovery-codes", map[string]string{"password": "nope-nope-nope"}, nil); c != http.StatusForbidden { //nolint:gosec // test password
		t.Fatalf("regenerate needs the password: %d", c)
	}
	var re struct {
		Codes []string `json:"recovery_codes"`
	}
	if c := second.do("POST", "/api/me/recovery-codes", map[string]string{"password": "reset-by-admin-pass"}, &re); c != 200 || len(re.Codes) != 10 { //nolint:gosec // test password
		t.Fatalf("regenerate: %d", c)
	}
	if code, _ := newClient(t, base).login("second", "reset-by-admin-pass", map[string]string{"totp": en.Codes[1]}); code != http.StatusUnauthorized {
		t.Fatalf("old codes must stop working after a regeneration: %d", code)
	}
	if code, _ := newClient(t, base).login("second", "reset-by-admin-pass", map[string]string{"totp": re.Codes[0]}); code != 200 {
		t.Fatalf("a new code must work: %d", code)
	}
	// an administrator resets the 2FA of a user who lost the phone and the codes
	if c := admin.do("POST", fmt.Sprintf("/api/users/%d/2fa/reset", secondID), map[string]bool{"confirm": true}, nil); c != 200 {
		t.Fatalf("2FA reset: %d", c)
	}
	if code, _ := newClient(t, base).login("second", "reset-by-admin-pass", nil); code != 200 {
		t.Fatalf("after a 2FA reset the password alone signs in: %d", code)
	}
	if c := admin.do("DELETE", fmt.Sprintf("/api/users/%d", secondID), map[string]bool{"confirm": true}, nil); c != 200 {
		t.Fatalf("delete user: %d", c)
	}
	if code, _ := newClient(t, base).login("second", "reset-by-admin-pass", nil); code != http.StatusUnauthorized {
		t.Fatalf("a deleted user cannot sign in: %d", code)
	}

	// --- snippets ---
	var sn struct {
		ID int64 `json:"id"`
	}
	if c := admin.do("POST", "/api/snippets", map[string]string{"name": "", "command": "ls"}, nil); c != http.StatusUnprocessableEntity {
		t.Fatalf("empty name: %d", c)
	}
	if c := admin.do("POST", "/api/snippets", map[string]string{"name": "Disk", "command": "df -h\n"}, &sn); c != 200 || sn.ID == 0 {
		t.Fatalf("create snippet: %d", c)
	}
	var sn2 struct {
		ID int64 `json:"id"`
	}
	admin.do("POST", "/api/snippets", map[string]string{"name": "Mem", "command": "free -m"}, &sn2)
	if c := admin.do("PUT", fmt.Sprintf("/api/snippets/%d", sn.ID), map[string]string{"name": "Disk usage", "command": "df -h /"}, nil); c != 200 {
		t.Fatalf("update snippet: %d", c)
	}
	if c := admin.do("PUT", "/api/snippets/order", map[string]any{"ids": []int64{sn2.ID, sn.ID}}, nil); c != 200 {
		t.Fatalf("order: %d", c)
	}
	var sl struct {
		Snippets []struct {
			ID      int64
			Name    string
			Command string
		}
	}
	admin.do("GET", "/api/snippets", nil, &sl)
	if len(sl.Snippets) != 2 || sl.Snippets[0].ID != sn2.ID || sl.Snippets[1].Name != "Disk usage" || sl.Snippets[1].Command != "df -h /" {
		t.Fatalf("snippets: %+v", sl)
	}
	if c := admin.do("POST", fmt.Sprintf("/api/snippets/%d/ran", sn.ID), map[string]string{"server_id": "x"}, nil); c != 200 {
		t.Fatalf("ran: %d", c)
	}
	if c := admin.do("DELETE", fmt.Sprintf("/api/snippets/%d", sn.ID), nil, nil); c != 200 {
		t.Fatalf("delete snippet: %d", c)
	}
	if c := admin.do("DELETE", fmt.Sprintf("/api/snippets/%d", sn.ID), nil, nil); c != http.StatusNotFound {
		t.Fatalf("deleting a deleted snippet: %d", c)
	}
}

// lockDurationForTest is the lock a pair gets after n failures in a row, as the server counts it.
func lockDurationForTest(n int) time.Duration {
	if n < 5 {
		return 0
	}
	return time.Minute
}

func TestResetPasswordCLI(t *testing.T) {
	base, db := startAccountsServer(t)
	old := mustLogin(t, base, "admin", "a-long-test-password")
	ctx := context.Background()
	// a pair that was locked is free again after the reset
	for i := 0; i < 5; i++ {
		if err := db.RecordLoginFail(ctx, "admin", "127.0.0.0/24", lockDurationForTest); err != nil {
			t.Fatal(err)
		}
	}
	if pair, _, err := db.LoginBlocked(ctx, "admin", "127.0.0.0/24"); err != nil || !pair {
		t.Fatalf("the pair must be locked: %v %v", pair, err)
	}
	if err := server.ResetPassword(ctx, db, " Admin ", "brand-new-long-password"); err != nil {
		t.Fatal(err)
	}
	if c := old.do("GET", "/api/me", nil, nil); c != http.StatusUnauthorized {
		t.Fatalf("the old session must end, got %d", c)
	}
	if code, _ := newClient(t, base).login("admin", "a-long-test-password", nil); code == 200 {
		t.Fatal("the old password still works")
	}
	mustLogin(t, base, "admin", "brand-new-long-password")
	if pair, _, _ := db.LoginBlocked(ctx, "admin", "127.0.0.0/24"); pair {
		t.Fatal("the reset must lift the lock")
	}
	if err := server.ResetPassword(ctx, db, "nobody", "brand-new-long-password"); err == nil {
		t.Fatal("an unknown user must be refused")
	}
}

// The name of a person: given when the user is made, shown in the list, changed by an administrator only, and bounded.
func TestUserDisplayName(t *testing.T) {
	base, _ := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	if c := admin.do("POST", "/api/users", map[string]any{"login": "anna", "name": "  Anna Petrova  ", "password": "operator-long-password", "role": "operator"}, nil); c != 200 {
		t.Fatalf("create: %d", c)
	}
	list := func() map[string]string {
		var got struct {
			Users []struct {
				ID    int64  `json:"id"`
				Login string `json:"login"`
				Name  string `json:"name"`
			} `json:"users"`
		}
		if c := admin.do("GET", "/api/users", nil, &got); c != 200 {
			t.Fatalf("list: %d", c)
		}
		out := map[string]string{}
		for _, u := range got.Users {
			out[u.Login] = fmt.Sprintf("%d|%s", u.ID, u.Name)
		}
		return out
	}
	row := list()["anna"]
	id, name, _ := strings.Cut(row, "|")
	if name != "Anna Petrova" {
		t.Fatalf("the name is kept without the spaces around it: %q", name)
	}
	if list()["admin"] == "" {
		t.Fatal("the administrator is in the list")
	}
	if c := admin.do("POST", "/api/users", map[string]any{"login": "tooLong", "name": strings.Repeat("я", 65), "password": "operator-long-password", "role": "operator"}, nil); c != 422 {
		t.Errorf("a name of 65 characters: %d", c)
	}
	if c := admin.do("POST", "/api/users", map[string]any{"login": "boris", "name": "Bo\x07ris", "password": "operator-long-password", "role": "operator"}, nil); c != 422 {
		t.Errorf("a control character in the name: %d, want 422", c)
	}
	if c := admin.do("PUT", "/api/users/"+id+"/name", map[string]any{"name": "Anna P."}, nil); c != 200 {
		t.Fatalf("rename: %d", c)
	}
	if got := list()["anna"]; !strings.HasSuffix(got, "|Anna P.") {
		t.Fatalf("renamed: %q", got)
	}
	op := mustLogin(t, base, "anna", "operator-long-password")
	if c := op.do("PUT", "/api/users/"+id+"/name", map[string]any{"name": "Me"}, nil); c != 403 {
		t.Errorf("an operator renames: %d, want 403", c)
	}
	if c := admin.do("PUT", "/api/users/999999/name", map[string]any{"name": "x"}, nil); c != 404 {
		t.Errorf("an unknown user: %d, want 404", c)
	}
}

// An account that is turned off is kept but cannot sign in, and the sessions it has end at once; the own account and the last
// administrator that can sign in cannot be turned off; it needs a confirmation. The option of the notice is kept and listed.
func TestUserDisableAndNotify(t *testing.T) {
	base, _ := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	if c := admin.do("POST", "/api/users", map[string]any{"login": "olga", "name": "Olga", "password": "operator-long-password", "role": "operator", "notify": true}, nil); c != 200 {
		t.Fatalf("create: %d", c)
	}
	type row struct {
		ID       int64  `json:"id"`
		Login    string `json:"login"`
		Disabled bool   `json:"disabled"`
		Notify   bool   `json:"notify"`
	}
	find := func(login string) row {
		var got struct {
			Users []row `json:"users"`
		}
		if c := admin.do("GET", "/api/users", nil, &got); c != 200 {
			t.Fatalf("list: %d", c)
		}
		for _, u := range got.Users {
			if u.Login == login {
				return u
			}
		}
		t.Fatalf("no user %s", login)
		return row{}
	}
	olga, adm := find("olga"), find("admin")
	if !olga.Notify || olga.Disabled {
		t.Fatalf("the option is kept at creation: %+v", olga)
	}
	op := mustLogin(t, base, "olga", "operator-long-password")
	if c := op.do("GET", "/api/me", nil, nil); c != 200 {
		t.Fatalf("a session of the operator: %d", c)
	}
	path := "/api/users/" + itoa(olga.ID) + "/disabled"
	if c := admin.do("PUT", path, map[string]any{"disabled": true}, nil); c != http.StatusConflict {
		t.Errorf("turning off needs the confirmation: %d", c)
	}
	if c := admin.do("PUT", "/api/users/"+itoa(adm.ID)+"/disabled", map[string]any{"disabled": true, "confirm": true}, nil); c != http.StatusConflict {
		t.Errorf("the own account: %d, want 409", c)
	}
	if c := op.do("PUT", path, map[string]any{"disabled": true, "confirm": true}, nil); c != 403 {
		t.Errorf("an operator turns an account off: %d, want 403", c)
	}
	if c := admin.do("PUT", path, map[string]any{"disabled": true, "confirm": true}, nil); c != 200 {
		t.Fatalf("turn off: %d", c)
	}
	if !find("olga").Disabled {
		t.Fatal("it is listed as off")
	}
	if c := op.do("GET", "/api/me", nil, nil); c != http.StatusUnauthorized {
		t.Errorf("the session ended with it: %d, want 401", c)
	}
	fresh := newClient(t, base)
	if c, _ := fresh.login("olga", "operator-long-password", nil); c != 403 {
		t.Errorf("sign-in with an account that is off: %d, want 403", c)
	}
	if c, _ := fresh.login("olga", "a-wrong-password", nil); c != http.StatusUnauthorized {
		t.Errorf("a wrong password says nothing about it: %d, want 401", c)
	}
	// a second administrator: the first may then be turned off, the last one never
	if c := admin.do("POST", "/api/users", map[string]any{"login": "boss", "password": "boss-long-password"}, nil); c != 200 {
		t.Fatalf("second admin: %d", c)
	}
	boss := find("boss")
	if c := admin.do("PUT", "/api/users/"+itoa(boss.ID)+"/disabled", map[string]any{"disabled": true, "confirm": true}, nil); c != 200 {
		t.Fatalf("turn off the other administrator: %d", c)
	}
	if c := admin.do("PUT", "/api/users/"+itoa(boss.ID)+"/disabled", map[string]any{"disabled": false}, nil); c != 200 {
		t.Fatalf("turn on needs no confirmation: %d", c)
	}
	// the option of the notice
	if c := admin.do("PUT", "/api/users/"+itoa(olga.ID)+"/notify", map[string]any{"enabled": false}, nil); c != 200 {
		t.Fatalf("notify: %d", c)
	}
	if find("olga").Notify {
		t.Fatal("the option is off")
	}
	if c := admin.do("PUT", "/api/users/"+itoa(adm.ID)+"/notify", map[string]any{"enabled": true}, nil); c != 200 {
		t.Fatalf("the own option: %d", c)
	}
	var me struct {
		Notify bool `json:"notify"`
	}
	if c := admin.do("GET", "/api/me", nil, &me); c != 200 || !me.Notify {
		t.Fatalf("the profile shows the own option: %d %+v", c, me)
	}
	if c := admin.do("PUT", path, map[string]any{"disabled": false}, nil); c != 200 {
		t.Fatalf("turn on: %d", c)
	}
	if c, _ := fresh.login("olga", "operator-long-password", nil); c != 200 {
		t.Errorf("sign-in after turning on: %d", c)
	}
}

// The relay of files between servers is for who has the module "files" and sees both servers.
func TestFilesRelayRights(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	var a, b string
	for i, name := range []string{"srv-a", "srv-b"} {
		var id string
		if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
			VALUES ($1,$1,'10.0.0.1',decode(md5($1),'hex'),'Debian','0.1.0',1) RETURNING id::text`, name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			a = id
		} else {
			b = id
		}
	}
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	mk := func(login string, mods []string, servers []string) *apiClient {
		if c := admin.do("POST", "/api/users", map[string]any{"login": login, "password": "operator-long-password", "role": "operator", "modules": mods, "servers": servers}, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
		return mustLogin(t, base, login, "operator-long-password")
	}
	body := map[string]any{"from_id": a, "from_path": "/x", "to_id": b, "to_path": "/y"}
	nofiles := mk("nofiles", []string{"terminal"}, []string{a, b})
	if c := nofiles.do("POST", "/api/files/relay", body, nil); c != 403 {
		t.Errorf("without the module: %d, want 403", c)
	}
	onlyA := mk("onlya", []string{"files"}, []string{a})
	if c := onlyA.do("POST", "/api/files/relay", body, nil); c != 404 {
		t.Errorf("a server the person may not see: %d, want 404", c)
	}
	both := mk("both", []string{"files"}, []string{a, b})
	if c := both.do("POST", "/api/files/relay", body, nil); c == 403 || c == 404 || c == 400 {
		t.Errorf("with the module and both servers the rights pass: %d", c) // the agents are not connected here: 502 or 503
	}
}

// The report of files copied through a remote desktop is an entry of the audit log, for who has the modules "desktop" and "files".
func TestDesktopFilesReport(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	var id string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('win','win','10.0.0.9',decode(md5('win'),'hex'),'Windows 11','0.4.0',1) RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	mk := func(login string, mods []string) *apiClient {
		if c := admin.do("POST", "/api/users", map[string]any{"login": login, "password": "operator-long-password", "role": "operator", "modules": mods, "servers": []string{id}}, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
		return mustLogin(t, base, login, "operator-long-password")
	}
	path := "/api/servers/" + id + "/desktop/files"
	body := map[string]any{"direction": "up", "files": 2, "bytes": 1234, "first": "report.pdf"}
	if c := admin.do("POST", path, body, nil); c != 200 {
		t.Fatalf("an administrator reports: %d", c)
	}
	if c := mk("rdponly", []string{"desktop"}).do("POST", path, body, nil); c != 403 {
		t.Errorf("without the module files: %d, want 403", c)
	}
	if c := mk("filesonly", []string{"files"}).do("POST", path, body, nil); c != 403 {
		t.Errorf("without the module desktop: %d, want 403", c)
	}
	if c := mk("both", []string{"desktop", "files"}).do("POST", path, body, nil); c != 200 {
		t.Errorf("with both: %d", c)
	}
	for name, b := range map[string]map[string]any{
		"direction": {"direction": "sideways", "files": 1},
		"no files":  {"direction": "down", "files": 0},
		"negative":  {"direction": "down", "files": 1, "bytes": -5},
	} {
		if c := admin.do("POST", path, b, nil); c != 400 {
			t.Errorf("%s: %d, want 400", name, c)
		}
	}
	var n int
	_ = db.Pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action='desktop.files' AND details->>'direction'='up' AND (details->>'files')::int=2`).Scan(&n)
	if n != 2 {
		t.Fatalf("the audit log has %d reports, want 2", n)
	}
}
