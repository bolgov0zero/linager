package server_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/bolgov0zero/linager/internal/assist"
)

// The Assistant is for administrators and for operators who were given the module "assistant" (it is the access of
// SYSTEM to a screen); an operator with other modules and an auditor are refused. The turning off of RDP is a
// confirmed action that needs the module "desktop".
func TestAssistantRights(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	var id string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('ws','ws','10.0.0.2','\x01','Windows 11','0.4.0',1) RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	mk := func(login, role string, modules []string) {
		if c := admin.do("POST", "/api/users", map[string]any{"login": login, "password": "operator-long-password", "role": role,
			"servers": []string{id}, "modules": modules}, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
	}
	mk("plain", "operator", []string{"services"})
	mk("helper", "operator", []string{"assistant"})
	mk("rdp", "operator", []string{"desktop"})
	mk("viewer", "auditor", nil)

	path := "/api/servers/" + id + "/assistant/settings"
	set := assist.Settings{Colors: assist.Colors256, FPS: 12, Mbit: 3, Auto: true}
	var got assist.Settings
	if c := admin.do("PUT", path, set, nil); c != 200 {
		t.Fatalf("admin saves: %d", c)
	}
	for _, tc := range []struct {
		login            string
		read, write, off int
	}{
		{"plain", 403, 403, 403},
		{"viewer", 403, 403, 403},
		{"helper", 200, 200, 403},
		{"rdp", 403, 403, 409}, // the right to the desktop: it gets as far as the confirmation
	} {
		c := mustLogin(t, base, tc.login, "operator-long-password")
		if code := c.do("GET", path, nil, &got); code != tc.read {
			t.Errorf("%s reads the settings: %d, want %d", tc.login, code, tc.read)
		}
		if code := c.do("PUT", path, set, nil); code != tc.write {
			t.Errorf("%s saves the settings: %d, want %d", tc.login, code, tc.write)
		}
		if code := c.do("POST", "/api/servers/"+id+"/desktop/disable", map[string]any{}, nil); code != tc.off {
			t.Errorf("%s turns RDP off without confirmation: %d, want %d", tc.login, code, tc.off)
		}
		if code := c.do("GET", "/api/servers/"+id+"/assistant?session=console", nil, nil); tc.login != "helper" && code != 403 {
			t.Errorf("%s opens the Assistant: %d, want 403", tc.login, code)
		}
	}
	// the policy for Ctrl+Alt+Del: confirmed, and for the module "assistant" only
	for login, want := range map[string]int{"helper": 409, "plain": 403, "rdp": 403, "viewer": 403} {
		c := mustLogin(t, base, login, "operator-long-password")
		if code := c.do("POST", "/api/servers/"+id+"/assistant/sas", map[string]any{"enable": true}, nil); code != want {
			t.Errorf("%s changes the policy without confirmation: %d, want %d", login, code, want)
		}
	}
	if code := admin.do("POST", "/api/servers/"+id+"/assistant/sas", map[string]any{"enable": true, "confirm": true}, nil); code != http.StatusServiceUnavailable {
		t.Errorf("the policy with an agent that is offline: %d", code)
	}
	// the confirmed turning off reaches the agent, which is not here
	if code := admin.do("POST", "/api/servers/"+id+"/desktop/disable", map[string]any{"confirm": true}, nil); code != http.StatusServiceUnavailable {
		t.Errorf("RDP off with an agent that is offline: %d", code)
	}
	var n int
	if err := db.Pool.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE action='assistant.settings'`).Scan(&n); err != nil || n < 2 {
		t.Errorf("the journal records the changes of the settings: %d %v", n, err)
	}
}

// The number of operators per session is one setting of the whole system: only an administrator reads and changes it, one
// operator is the default, and what is outside 1..4 is refused.
func TestAssistantOperatorsSetting(t *testing.T) {
	base, _ := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	if c := admin.do("POST", "/api/users", map[string]any{"login": "helper", "password": "operator-long-password", "role": "operator",
		"modules": []string{"assistant"}}, nil); c != 200 {
		t.Fatalf("create: %d", c)
	}
	var got struct {
		Operators int `json:"operators"`
		Max       int `json:"max"`
	}
	if c := admin.do("GET", "/api/assistant/operators", nil, &got); c != 200 || got.Operators != 1 || got.Max != assist.MaxOperators {
		t.Fatalf("the default: %d %+v", c, got)
	}
	for _, n := range []int{0, -1, assist.MaxOperators + 1} {
		if c := admin.do("PUT", "/api/assistant/operators", map[string]any{"operators": n}, nil); c != http.StatusUnprocessableEntity {
			t.Errorf("%d operators: %d, want 422", n, c)
		}
	}
	if c := admin.do("PUT", "/api/assistant/operators", map[string]any{"operators": 3}, nil); c != 200 {
		t.Fatalf("save: %d", c)
	}
	if c := admin.do("GET", "/api/assistant/operators", nil, &got); c != 200 || got.Operators != 3 {
		t.Fatalf("saved: %d %+v", c, got)
	}
	op := mustLogin(t, base, "helper", "operator-long-password")
	if c := op.do("GET", "/api/assistant/operators", nil, nil); c != 403 {
		t.Errorf("an operator reads it: %d, want 403", c)
	}
	if c := op.do("PUT", "/api/assistant/operators", map[string]any{"operators": 2}, nil); c != 403 {
		t.Errorf("an operator saves it: %d, want 403", c)
	}
}

// The two ways to open the Assistant are two modules: "assistant" controls the computer, "assistant_view" only watches. An operator
// gets the way that was given, an administrator has both, and the settings of the picture stay with the one who controls.
func TestAssistantWatchModule(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	var id string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('ws','ws','10.0.0.2','\x01','Windows 11','0.4.0',1) RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	for login, mods := range map[string][]string{"driver": {"assistant"}, "watcher": {"assistant_view"}, "both": {"assistant", "assistant_view"}} {
		if c := admin.do("POST", "/api/users", map[string]any{"login": login, "password": "operator-long-password", "role": "operator",
			"servers": []string{id}, "modules": mods}, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
	}
	// the server has no agent here: a request that passes the rights ends at "the agent is offline"
	const open = "/api/servers/%s/assistant?session=console"
	for _, tc := range []struct {
		login       string
		control     int
		watch       int
		setSettings int
	}{
		{"driver", 503, 403, 200},
		{"watcher", 403, 503, 403},
		{"both", 503, 503, 200},
	} {
		c := mustLogin(t, base, tc.login, "operator-long-password")
		if code := c.do("GET", fmt.Sprintf(open, id), nil, nil); code != tc.control {
			t.Errorf("%s opens to control: %d, want %d", tc.login, code, tc.control)
		}
		if code := c.do("GET", fmt.Sprintf(open, id)+"&mode=watch", nil, nil); code != tc.watch {
			t.Errorf("%s opens to watch: %d, want %d", tc.login, code, tc.watch)
		}
		if code := c.do("PUT", "/api/servers/"+id+"/assistant/settings", assist.DefaultSettings(), nil); (code == 200) != (tc.setSettings == 200) {
			t.Errorf("%s saves the picture settings: %d", tc.login, code)
		}
		if code := c.do("GET", "/api/servers/"+id+"/assistant/settings", nil, nil); code != 200 {
			t.Errorf("%s reads the picture settings: %d", tc.login, code)
		}
	}
	if c := admin.do("GET", fmt.Sprintf(open, id)+"&mode=watch", nil, nil); c != 503 {
		t.Errorf("an administrator opens to watch: %d, want 503 (no agent here)", c)
	}
}

// The picture settings belong to the account: one set for every computer, apart from those of other people.
func TestAssistantSettingsPerAccount(t *testing.T) {
	base, db := startAccountsServer(t)
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	if c := admin.do("POST", "/api/users", map[string]any{"login": "reader", "password": "operator-long-password", "role": "auditor"}, nil); c != 200 {
		t.Fatalf("create reader: %d", c)
	}
	var id string
	if err := db.Pool.QueryRow(context.Background(), `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('ws','ws','10.0.0.2','\x01','Windows 11','0.4.0',1) RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}

	set := assist.Settings{Colors: assist.Colors24, FPS: 20, Mbit: 8, Auto: true, Codec: assist.CodecVP9, Ack: true}
	if c := admin.do("PUT", "/api/me/assistant", set, nil); c != 200 {
		t.Fatalf("save: %d", c)
	}
	var got assist.Settings
	if c := admin.do("GET", "/api/servers/"+id+"/assistant/settings", nil, &got); c != 200 || got.Codec != assist.CodecVP9 || got.FPS != 20 || got.Ack {
		t.Fatalf("the settings of the account on a computer: %d %+v", c, got)
	}
	// an application of an earlier version saves without a codec: the choice stays
	old := assist.Settings{Colors: assist.Colors256, FPS: 8, Mbit: 1, Auto: true}
	if c := admin.do("PUT", "/api/servers/"+id+"/assistant/settings", old, nil); c != 200 {
		t.Fatalf("save without a codec: %d", c)
	}
	if c := admin.do("GET", "/api/me/assistant", nil, &got); c != 200 || got.Codec != assist.CodecVP9 || got.FPS != 8 {
		t.Fatalf("after a save without a codec: %d %+v", c, got)
	}
	reader := mustLogin(t, base, "reader", "operator-long-password")
	got = assist.Settings{}
	if c := reader.do("GET", "/api/me/assistant", nil, &got); c != 200 || got.Codec != assist.CodecTiles || got.FPS != 15 {
		t.Fatalf("another account has its own settings: %d %+v", c, got)
	}
	// the effects of the computer are switched off only when asked, and an application that does not know of them keeps the choice
	off := assist.Settings{Colors: assist.Colors24, FPS: 15, Mbit: 4, Auto: true, Effects: assist.EffectsOff}
	if c := admin.do("PUT", "/api/me/assistant", off, nil); c != 200 {
		t.Fatalf("switch the effects off: %d", c)
	}
	off.Effects = ""
	if c := admin.do("PUT", "/api/me/assistant", off, nil); c != 200 {
		t.Fatalf("save without the effects: %d", c)
	}
	if c := admin.do("GET", "/api/me/assistant", nil, &got); c != 200 || got.Effects != assist.EffectsOff {
		t.Fatalf("the choice of the effects stays: %d %+v", c, got)
	}
	if c := admin.do("PUT", "/api/me/assistant", assist.Settings{Colors: assist.Colors24, FPS: 15, Mbit: 4, Effects: "maybe"}, nil); c != 422 {
		t.Fatalf("an unknown value of the effects: %d", c)
	}
	if c := admin.do("PUT", "/api/me/assistant", assist.Settings{Colors: assist.Colors24, FPS: 15, Mbit: 4, Codec: "h264"}, nil); c != 422 {
		t.Fatalf("an unknown codec: %d", c)
	}
}

// A file dropped on the window of the Assistant needs the module "assistant" (the route) and the module "files" (the same right as
// the file manager); the request itself is checked before the agent is asked.
func TestAssistantDropRights(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	var id string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('ws','ws','10.0.0.2','\x01','Windows 11','1.25.1',1) RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	mk := func(login, role string, modules []string) {
		if c := admin.do("POST", "/api/users", map[string]any{"login": login, "password": "operator-long-password", "role": role,
			"servers": []string{id}, "modules": modules}, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
	}
	mk("helper", "operator", []string{"assistant"})
	mk("filer", "operator", []string{"files"})
	mk("both", "operator", []string{"assistant", "files"})
	mk("watcher", "operator", []string{"assistant_view", "files"})
	mk("viewer", "auditor", nil)

	dirs := "/api/servers/" + id + "/assistant/drop?session=console"
	put := "/api/servers/" + id + "/assistant/drop?session=console&folder=docs&path=a.txt"
	for _, tc := range []struct {
		login     string
		dirs, put int
	}{
		{"admin", 503, 503}, // allowed: it gets as far as the agent, which is not here
		{"both", 503, 503},
		{"helper", 403, 403},  // no right to files
		{"filer", 403, 403},   // no right to the Assistant
		{"watcher", 403, 403}, // looks only: nothing is put on the computer
		{"viewer", 403, 403},
	} {
		c := admin
		if tc.login != "admin" {
			c = mustLogin(t, base, tc.login, "operator-long-password")
		}
		if code := c.do("GET", dirs, nil, nil); code != tc.dirs {
			t.Errorf("%s asks for the folders: %d, want %d", tc.login, code, tc.dirs)
		}
		if code := c.do("POST", put, map[string]any{}, nil); code != tc.put {
			t.Errorf("%s drops a file: %d, want %d", tc.login, code, tc.put)
		}
	}
	// what is wrong with the request is refused before the agent is asked
	for _, q := range []string{
		"session=console&folder=etc&path=a.txt",
		"session=console&folder=desk&path=",
		"session=console&folder=desk&path=/etc/passwd",
		"session=x&folder=desk&path=a.txt",
		"session=console&folder=desk&path=a.txt&batch=no",
	} {
		if code := admin.do("POST", "/api/servers/"+id+"/assistant/drop?"+q, map[string]any{}, nil); code != 400 {
			t.Errorf("%s: %d, want 400", q, code)
		}
	}
	if code := admin.do("GET", "/api/servers/"+id+"/assistant/drop?session=zz", nil, nil); code != 400 {
		t.Errorf("a bad session: %d, want 400", code)
	}
}

// A file dropped on a terminal needs the module "terminal" (the route) and the module "files", and goes only to a terminal that
// this person opened: a drop on a mark that nobody opened is not found, and a request that is wrong is refused before the agent.
func TestTerminalDropRights(t *testing.T) {
	base, db := startAccountsServer(t)
	ctx := context.Background()
	admin := mustLogin(t, base, "admin", "a-long-test-password")
	var id string
	if err := db.Pool.QueryRow(ctx, `INSERT INTO servers (name,hostname,address,agent_pubkey,os,agent_version,protocol)
		VALUES ('box','box','10.0.0.3','\x01','Debian 12','1.25.3',1) RETURNING id::text`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	mk := func(login, role string, modules []string) {
		if c := admin.do("POST", "/api/users", map[string]any{"login": login, "password": "operator-long-password", "role": role,
			"servers": []string{id}, "modules": modules}, nil); c != 200 {
			t.Fatalf("create %s: %d", login, c)
		}
	}
	mk("shell", "operator", []string{"terminal"})
	mk("filer", "operator", []string{"files"})
	mk("both", "operator", []string{"terminal", "files"})
	mk("viewer", "auditor", nil)

	const tid = "abcdefgh12345678"
	dirs := "/api/servers/" + id + "/terminal/drop?tid=" + tid
	put := "/api/servers/" + id + "/terminal/drop?tid=" + tid + "&path=a.txt"
	for _, tc := range []struct {
		login     string
		dirs, put int
	}{
		{"admin", 404, 404}, // allowed, but nobody opened that terminal
		{"both", 404, 404},
		{"shell", 403, 403},  // no right to files
		{"filer", 403, 403},  // no right to the terminal
		{"viewer", 403, 403}, // an auditor has neither
	} {
		c := admin
		if tc.login != "admin" {
			c = mustLogin(t, base, tc.login, "operator-long-password")
		}
		if code := c.do("GET", dirs, nil, nil); code != tc.dirs {
			t.Errorf("%s asks for the folder: %d, want %d", tc.login, code, tc.dirs)
		}
		if code := c.do("POST", put, map[string]any{}, nil); code != tc.put {
			t.Errorf("%s drops a file: %d, want %d", tc.login, code, tc.put)
		}
	}
	for _, q := range []string{
		"tid=short&path=a.txt",
		"tid=" + tid + "&path=",
		"tid=" + tid + "&path=/etc/passwd",
		"tid=" + tid + "&path=a.txt&batch=no",
	} {
		if code := admin.do("POST", "/api/servers/"+id+"/terminal/drop?"+q, map[string]any{}, nil); code != 400 {
			t.Errorf("%s: %d, want 400", q, code)
		}
	}
	if code := admin.do("GET", "/api/servers/"+id+"/terminal/drop?tid=short", nil, nil); code != 400 {
		t.Errorf("a bad mark: %d, want 400", code)
	}
}
