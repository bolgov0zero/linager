package tray

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreKeepsConnectionsPerProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "tray.json")
	s := Open(path)
	if err := s.Set("p1", Entry{ServerID: "a", Name: "web", Modes: []string{"asst", "terminal", "terminal"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("p1", Entry{ServerID: "b", Name: "Alpha", Modes: []string{"rdp"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("p2", Entry{ServerID: "c", Name: "other", Modes: []string{"terminal"}}); err != nil {
		t.Fatal(err)
	}
	l := s.List("p1")
	if len(l) != 2 || l[0].Name != "Alpha" || strings.Join(l[1].Modes, ",") != "terminal,asst" {
		t.Fatalf("sorted by name, modes in a fixed order without repeats: %+v", l)
	}
	if len(s.List("p2")) != 1 || len(s.List("none")) != 0 {
		t.Fatal("entries belong to the profile")
	}
	// it survives a restart
	if got := Open(path).List("p1"); len(got) != 2 {
		t.Fatalf("not kept: %+v", got)
	}
	// an empty list takes the server out
	if err := s.Set("p1", Entry{ServerID: "a", Name: "web"}); err != nil || len(s.List("p1")) != 1 {
		t.Fatalf("remove: %v %+v", err, s.List("p1"))
	}
	if s.Set("p1", Entry{ServerID: "a", Modes: []string{"ssh"}}) == nil || s.Set("", Entry{ServerID: "a"}) == nil || s.Set("p1", Entry{}) == nil {
		t.Fatal("an unknown connection, no profile and no server must be refused")
	}
	s.Rename("p1", "b", "Beta")
	if s.List("p1")[0].Name != "Beta" {
		t.Fatal("rename")
	}
}

func TestPruneTakesOutServersThatAreGone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tray.json")
	s := Open(path)
	for _, e := range []struct{ profile, id string }{{"p1", "a"}, {"p1", "b"}, {"p2", "c"}} {
		if err := s.Set(e.profile, Entry{ServerID: e.id, Name: e.id, Modes: []string{"terminal"}}); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"x", "null", `{"error":"no"}`} {
		s.Prune("p1", []byte(bad))
	}
	if len(s.List("p1")) != 2 {
		t.Fatalf("an unreadable answer changes nothing: %+v", s.List("p1"))
	}
	s.Prune("p1", []byte(`[{"id":"b"}]`))
	again := Open(path)
	if l := again.List("p1"); len(l) != 1 || l[0].ServerID != "b" {
		t.Fatalf("kept: %+v", l)
	}
	if len(again.List("p2")) != 1 {
		t.Fatal("another profile was touched")
	}
	s.Prune("p1", []byte(`[]`))
	if len(s.List("p1")) != 0 {
		t.Fatal("no servers left")
	}
}

func TestSummarizeUsesTheThresholdsOfTheDashboard(t *testing.T) {
	js := `{"items":[
	 {"online":true,"sample":{"cpu":10,"mem_pct":20,"disk_pct":30}},
	 {"online":true,"sample":{"cpu":80,"mem_pct":20,"disk_pct":30}},
	 {"online":true,"sample":{"cpu":10,"mem_pct":20,"disk_pct":30,"reboot_required":true}},
	 {"online":true,"sample":{"cpu":10,"mem_pct":20,"disk_pct":30,"updates":10}},
	 {"online":false,"sample":{"cpu":99}},
	 {"online":true}]}`
	st, err := Summarize([]byte(js))
	if err != nil || st.Total != 6 || st.Online != 5 || st.Attention != 3 {
		t.Fatalf("%+v %v", st, err)
	}
	if _, err := Summarize([]byte("x")); err == nil {
		t.Fatal("not json")
	}
}

func TestMenuHasOpenFirstAndQuitLast(t *testing.T) {
	es := []Entry{{ServerID: "a", Name: "web", Modes: []string{"terminal", "rdp"}}}
	m := Menu("ru", &Status{Total: 15, Online: 12, Attention: 2, Waiting: 1}, es, nil)
	if m[0].Kind != "open" || m[0].Label != "Открыть" || m[len(m)-1].Kind != "quit" || m[len(m)-1].Label != "Закрыть" {
		t.Fatalf("first and last: %+v", m)
	}
	var conns []Item
	var status string
	for _, it := range m {
		if it.Kind == "conn" {
			conns = append(conns, it)
		}
		if it.Kind == "status" {
			status = it.Label
		}
	}
	if len(conns) != 2 || conns[0].Mode != "terminal" || conns[1].Mode != "rdp" || conns[0].Label != "web" {
		t.Fatalf("connections: %+v", conns)
	}
	if status != "В сети 12 из 15, внимание: 2, ждут: 1" {
		t.Fatalf("status: %q", status)
	}
	// not signed in: no state, no connections, but Open and Quit
	m = Menu("en", nil, nil, nil)
	if len(m) != 3 || m[0].Label != "Open" || m[2].Label != "Quit" {
		t.Fatalf("empty menu: %+v", m)
	}
}

// rows writes a menu as lines: the label of every row, "-" for a separator, "#" before a header.
func rows(items []Item) string {
	var out []string
	for _, it := range items {
		switch it.Kind {
		case "sep":
			out = append(out, "-")
		case "header":
			out = append(out, "#"+it.Label)
		default:
			out = append(out, it.Label)
		}
	}
	return strings.Join(out, "\n")
}

func TestConnectionsAreGroupedByFolder(t *testing.T) {
	servers := `[{"id":"a","group_id":2},{"id":"b","group_id":3},{"id":"c","group_id":null},{"id":"d","group_id":3},{"id":"e","group_id":99}]`
	groups := `[{"id":1,"name":"Клиенты","parent_id":null},{"id":2,"name":"Альфа","parent_id":1},{"id":3,"name":"Офис","parent_id":null}]`
	f := Folders([]byte(servers), []byte(groups))
	if strings.Join(f["a"], "/") != "Клиенты/Альфа" || strings.Join(f["b"], "/") != "Офис" || len(f["c"]) != 0 || len(f["e"]) != 0 {
		t.Fatalf("folders: %+v", f)
	}
	var es []Entry
	for _, e := range [][2]string{{"a", "alfa-dc"}, {"c", "mail"}, {"b", "web"}, {"d", "db"}} { // not in the order of the folders
		es = append(es, Entry{ServerID: e[0], Name: e[1], Modes: []string{"terminal"}})
	}
	want := "Открыть\n-\n#Клиенты / Альфа\nalfa-dc\n#Офис\nweb\ndb\n#Без папки\nmail\n-\nЗакрыть"
	if got := rows(Menu("ru", nil, es, f)); got != want {
		t.Fatalf("menu:\n%s", got)
	}
	// no folder at all: no headers
	if got := rows(Menu("ru", nil, es[:2], nil)); got != "Открыть\n-\nalfa-dc\nmail\n-\nЗакрыть" {
		t.Fatalf("flat menu:\n%s", got)
	}
	if Folders([]byte("x"), []byte(groups)) != nil {
		t.Fatal("not json")
	}
}

func TestStateRowTellsWhatIsWrong(t *testing.T) {
	st, err := Summarize([]byte(`{"items":[
	 {"id":"w","name":"web-02","online":true,"sample":{"mem_pct":88,"reboot_required":true}},
	 {"id":"d","name":"db-01","online":true,"sample":{"disk_pct":91,"failed_services":2}},
	 {"id":"ok","name":"ok","online":true,"sample":{"cpu":75,"mem_pct":85,"disk_pct":80,"updates":9}},
	 {"id":"n","name":"nas","online":false}]}`))
	if err != nil {
		t.Fatal(err)
	}
	st.Waiting, st.Agents = 1, []Agent{{Hostname: "srv-new", Address: "10.0.3.7"}}
	row := Menu("ru", &st, nil, nil)[2]
	want := "db-01: диск 91 %, службы с ошибкой: 2\nweb-02: память 88 %, нужна перезагрузка\n-\n#Нет связи\nnas\n-\n#Ждут подтверждения\nsrv-new (10.0.3.7)"
	if row.Kind != "status" || row.Disabled || rows(row.Children) != want {
		t.Fatalf("details:\n%s", rows(row.Children))
	}
	if row.Children[0].ServerID != "d" {
		t.Fatalf("target: %+v", row.Children[0])
	}
	// nothing to tell: only a line of text
	quiet := Menu("en", &Status{Total: 2, Online: 2}, nil, nil)[2]
	if !quiet.Disabled || len(quiet.Children) != 0 {
		t.Fatalf("quiet: %+v", quiet)
	}
	// a long list is cut
	many := Status{}
	for i := 0; i < maxDetails+3; i++ {
		many.Offline = append(many.Offline, Trouble{Name: "s"})
	}
	many.Agents = []Agent{{Hostname: "x"}}
	sub := Menu("en", &many, nil, nil)[2].Children
	if last := sub[len(sub)-1]; last.Kind != "more" || last.Label != "4 more, open the dashboard" || len(sub) != maxDetails+3 {
		t.Fatalf("cut: %d rows, %+v", len(sub), sub[len(sub)-1])
	}
}

// A server that sends `problems` decides which servers need a look: the thresholds of the interface are not used then.
func TestSummarizeFollowsTheProblemsOfTheServer(t *testing.T) {
	st, err := Summarize([]byte(`{"items":[
	 {"id":"a","name":"a","online":true,"sample":{"cpu":99,"mem_pct":20,"disk_pct":30},"problems":[]},
	 {"id":"b","name":"b","online":true,"sample":{"cpu":10,"mem_pct":20,"disk_pct":30,"image_updates":7},"problems":["img","agent"]},
	 {"id":"c","name":"c","online":true,"sample":{"cpu":80,"mem_pct":20,"disk_pct":30},"problems":["cpu"]},
	 {"id":"d","name":"d","online":false,"problems":["off"]}]}`))
	if err != nil || st.Total != 4 || st.Online != 3 || st.Attention != 2 || len(st.Troubles) != 2 {
		t.Fatalf("%+v %v", st, err)
	}
	if st.Troubles[0].Name != "b" || st.Troubles[0].Images != 7 || !st.Troubles[0].Agent || st.Troubles[0].CPU != 0 {
		t.Fatalf("b: %+v", st.Troubles[0])
	}
	if got := problems(words["en"], st.Troubles[0]); got != "b: Docker images: 7, agent is outdated" {
		t.Fatalf("the line: %q", got)
	}
	if st.Troubles[1].Name != "c" || st.Troubles[1].CPU != 80 {
		t.Fatalf("c: %+v", st.Troubles[1])
	}
	if len(st.Offline) != 1 || st.Offline[0].Name != "d" {
		t.Fatalf("offline: %+v", st.Offline)
	}
}

// With several Linager servers each one is a submenu with its own rows, and the rows say which server they are of.
func TestMenuWithSeveralServers(t *testing.T) {
	office := Block{Profile: "p1", Title: "Office", Status: &Status{Online: 3, Total: 4, Attention: 1, Troubles: []Trouble{{ServerID: "a", Name: "web", CPU: 90}}},
		Entries: []Entry{{ServerID: "a", Name: "web", Modes: []string{"terminal"}}}}
	home := Block{Profile: "p2", Title: "Home", Down: true}
	lab := Block{Profile: "p3", Title: "Lab", Status: &Status{Online: 1, Total: 1}, Entries: []Entry{{ServerID: "c", Name: "pi", Modes: []string{"rdp", "asst"}}}}
	items := MenuServers("en", []Block{office, home, lab})
	kinds := ""
	for _, it := range items {
		kinds += it.Kind + ","
	}
	// the connections of every server stand in the menu (a heading for each server), then one submenu of warnings
	if kinds != "open,sep,header,conn,linager,header,conn,conn,sep,status,sep,quit," {
		t.Fatalf("the shape: %s", kinds)
	}
	if h := items[2]; h.Label != "Office" || !h.Disabled || h.Profile != "p1" {
		t.Fatalf("the heading of a server: %+v", h)
	}
	if c := items[3]; c.Kind != "conn" || c.Profile != "p1" || c.ServerID != "a" || c.Mode != "terminal" {
		t.Fatalf("a connection knows its server: %+v", c)
	}
	if c := items[7]; c.Profile != "p3" || c.ServerID != "c" || c.Mode != "asst" {
		t.Fatalf("the connection of another server: %+v", c)
	}
	if d := items[4]; !d.Disabled || d.Children != nil || !strings.Contains(d.Label, "Home") || !strings.Contains(d.Label, "Offline") {
		t.Fatalf("a server that does not answer: %+v", d)
	}
	st := items[9]
	if st.Label != "Warnings: 1" || st.Disabled || len(st.Children) != 2 {
		t.Fatalf("the warnings: %+v", st)
	}
	o := st.Children[0]
	if o.Profile != "p1" || !strings.Contains(o.Label, "Office") || !strings.Contains(o.Label, "3 of 4") || !strings.Contains(o.Label, "!1") || o.Disabled {
		t.Fatalf("the warnings of a server: %+v", o)
	}
	if len(o.Children) != 1 || o.Children[0].Kind != "server" || o.Children[0].Profile != "p1" {
		t.Fatalf("what is wrong knows its server: %+v", o.Children)
	}
	// a server with nothing wrong is a row that cannot be opened
	if l := st.Children[1]; !l.Disabled || !strings.Contains(l.Label, "Lab") || l.Profile != "p3" {
		t.Fatalf("a server in order: %+v", l)
	}
	// one server keeps the menu it always had
	if one := Menu("en", office.Status, office.Entries, nil); one[2].Kind != "status" {
		t.Fatalf("the menu of one server: %+v", one)
	}
}

func TestMenuWithSeveralServersHasNoEmptyParts(t *testing.T) {
	// no connections anywhere: no separator before the warnings, and no heading for a server without any
	a := Block{Profile: "p1", Title: "A", Status: &Status{Online: 1, Total: 1}}
	b := Block{Profile: "p2", Title: "B", Status: &Status{Online: 1, Total: 1}}
	kinds := ""
	for _, it := range MenuServers("ru", []Block{a, b}) {
		kinds += it.Kind + ","
	}
	if kinds != "open,sep,status,sep,quit," {
		t.Fatalf("the shape: %s", kinds)
	}
}
