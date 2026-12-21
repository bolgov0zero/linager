// Package tray keeps what the tray of the application shows: the connections the person put there (a terminal, the remote
// desktop or the Assistant of a server) and a short state of the servers. Building the menu is separate from drawing it
// (main.go), so it can be tested.
package tray

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Modes are the connections a server can have in the tray.
var Modes = []string{"terminal", "rdp", "asst"}

// Entry is a server with the connections that are in the tray.
type Entry struct {
	ServerID string   `json:"server_id"`
	Name     string   `json:"name"`
	Modes    []string `json:"modes"`
}

// Store keeps the entries in a file, per profile (the list of servers belongs to one Linager server).
type Store struct {
	path string
	mu   sync.Mutex
	m    map[string][]Entry
}

// Open reads the file (a missing or damaged file is an empty set).
func Open(path string) *Store {
	s := &Store{path: path, m: map[string][]Entry{}}
	if b, err := os.ReadFile(path); err == nil { //nolint:gosec // the application's own file
		var m map[string][]Entry
		if json.Unmarshal(b, &m) == nil && m != nil {
			s.m = m
		}
	}
	return s
}

// List returns the entries of a profile, sorted by name.
func (s *Store) List(profile string) []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]Entry(nil), s.m[profile]...)
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func validMode(m string) bool {
	for _, x := range Modes {
		if x == m {
			return true
		}
	}
	return false
}

// Set puts the connections of a server in the tray; an empty list takes the server out.
func (s *Store) Set(profile string, e Entry) error {
	if profile == "" || e.ServerID == "" || len(e.ServerID) > 64 {
		return errors.New("bad entry")
	}
	modes := make([]string, 0, len(e.Modes))
	for _, m := range Modes { // in a fixed order, without repeats
		for _, x := range e.Modes {
			if x == m {
				modes = append(modes, m)
				break
			}
		}
	}
	for _, x := range e.Modes {
		if !validMode(x) {
			return errors.New("unknown connection")
		}
	}
	e.Modes = modes
	if len(e.Name) > 200 {
		e.Name = e.Name[:200]
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]Entry, 0, len(s.m[profile])+1)
	for _, x := range s.m[profile] {
		if x.ServerID != e.ServerID {
			list = append(list, x)
		}
	}
	if len(modes) > 0 {
		list = append(list, e)
	}
	if len(list) > 100 {
		return errors.New("too many servers in the tray")
	}
	next := make(map[string][]Entry, len(s.m)+1)
	for k, v := range s.m {
		next[k] = v
	}
	if len(list) == 0 {
		delete(next, profile)
	} else {
		next[profile] = list
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(next, "", "  ")
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return err
	}
	s.m = next
	return nil
}

// Rename updates the name of a server in the entries (the name may have changed on the server).
func (s *Store) Rename(profile, serverID, name string) {
	s.mu.Lock()
	var e *Entry
	for i := range s.m[profile] {
		if s.m[profile][i].ServerID == serverID && s.m[profile][i].Name != name {
			c := s.m[profile][i]
			e = &c
		}
	}
	s.mu.Unlock()
	if e != nil {
		e.Name = name
		_ = s.Set(profile, *e)
	}
}

// Prune takes out of the tray the servers the Linager server no longer lists: deleted, or no longer visible to this
// account. servers is the answer of api/servers; anything that is not a list changes nothing.
func (s *Store) Prune(profile string, servers []byte) {
	var list []struct {
		ID string `json:"id"`
	}
	if json.Unmarshal(servers, &list) != nil || list == nil {
		return
	}
	known := make(map[string]bool, len(list))
	for _, x := range list {
		known[x.ID] = true
	}
	for _, e := range s.List(profile) {
		if !known[e.ServerID] {
			e.Modes = nil
			_ = s.Set(profile, e)
		}
	}
}

// Status is the short state of the servers shown at the top of the menu, and what its submenu tells in detail.
type Status struct {
	Total     int `json:"total"`
	Online    int `json:"online"`
	Attention int `json:"attention"` // online servers with a problem (the thresholds of the dashboard)
	Waiting   int `json:"waiting"`   // agents that ask to be approved
	Health    int `json:"health"`    // issues of the Linager server itself (administrators only)

	Troubles []Trouble `json:"-"` // the servers counted by Attention, by name
	Offline  []Trouble `json:"-"` // the servers with no connection, by name
	Agents   []Agent   `json:"-"` // the agents counted by Waiting
}

// Trouble is a server that needs a look; the numbers are zero for what is in order.
type Trouble struct {
	ServerID       string
	Name           string
	CPU            float64
	Mem            float64
	Disk           float64
	FailedServices int
	Reboot         bool
	Updates        int
	Images         int  // Docker images with a newer version (counted when the administrator counts them)
	Agent          bool // the agent is outdated or a newer one is out (likewise)
}

// Agent is an agent that asks to be approved.
type Agent struct {
	Hostname string `json:"hostname"`
	Address  string `json:"address"`
}

// Summarize reads the answer of api/dashboard. A server that sends `problems` (the kinds of trouble that count, Settings, Warnings)
// decides which servers need a look; an older one sends none, and the thresholds of levelOf of the interface decide.
func Summarize(dashboard []byte) (Status, error) {
	var d struct {
		Items []struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Online bool   `json:"online"`
			Sample *struct {
				CPU            float64 `json:"cpu"`
				MemPct         float64 `json:"mem_pct"`
				DiskPct        float64 `json:"disk_pct"`
				FailedServices int     `json:"failed_services"`
				RebootRequired bool    `json:"reboot_required"`
				Updates        int     `json:"updates"`
				ImageUpdates   int     `json:"image_updates"`
			} `json:"sample"`
			Problems []string `json:"problems"` // nil: the server does not send it
		} `json:"items"`
		Health *struct {
			Issues []struct{} `json:"issues"`
		} `json:"server_health"`
	}
	if err := json.Unmarshal(dashboard, &d); err != nil {
		return Status{}, err
	}
	st := Status{Total: len(d.Items)}
	if d.Health != nil {
		st.Health = len(d.Health.Issues)
	}
	for _, it := range d.Items {
		t := Trouble{ServerID: it.ID, Name: it.Name}
		if !it.Online {
			st.Offline = append(st.Offline, t)
			continue
		}
		st.Online++
		s := it.Sample
		if s == nil {
			continue
		}
		if it.Problems != nil {
			has := map[string]bool{}
			for _, k := range it.Problems {
				has[k] = true
			}
			if has["cpu"] {
				t.CPU = s.CPU
			}
			if has["mem"] {
				t.Mem = s.MemPct
			}
			if has["disk"] {
				t.Disk = s.DiskPct
			}
			if has["svc"] {
				t.FailedServices = s.FailedServices
			}
			t.Reboot = has["reboot"]
			if has["upd"] {
				t.Updates = s.Updates
			}
			if has["img"] {
				t.Images = s.ImageUpdates
			}
			t.Agent = has["agent"]
			if len(it.Problems) > 0 {
				st.Attention++
				st.Troubles = append(st.Troubles, t)
			}
			continue
		}
		bad := false
		if s.CPU > 75 {
			t.CPU, bad = s.CPU, true
		}
		if s.MemPct > 85 {
			t.Mem, bad = s.MemPct, true
		}
		if s.DiskPct > 80 {
			t.Disk, bad = s.DiskPct, true
		}
		if s.FailedServices > 0 {
			t.FailedServices, bad = s.FailedServices, true
		}
		if s.RebootRequired {
			t.Reboot, bad = true, true
		}
		if s.Updates >= 10 {
			t.Updates, bad = s.Updates, true
		}
		if bad {
			st.Attention++
			st.Troubles = append(st.Troubles, t)
		}
	}
	for _, l := range [][]Trouble{st.Troubles, st.Offline} {
		sort.Slice(l, func(i, j int) bool { return strings.ToLower(l[i].Name) < strings.ToLower(l[j].Name) })
	}
	return st, nil
}

// Folders reads the answers of api/servers and api/groups: for every server that is in a folder, the names of the folders
// from the top level down to its own. Anything unreadable gives no folders.
func Folders(servers, groups []byte) map[string][]string {
	var list []struct {
		ID      string `json:"id"`
		GroupID *int64 `json:"group_id"`
	}
	var gs []struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		ParentID *int64 `json:"parent_id"`
	}
	if json.Unmarshal(servers, &list) != nil || json.Unmarshal(groups, &gs) != nil {
		return nil
	}
	byID := make(map[int64]int, len(gs))
	for i, g := range gs {
		byID[g.ID] = i
	}
	out := map[string][]string{}
	for _, s := range list {
		var path []string
		for id, depth := s.GroupID, 0; id != nil && depth <= len(gs); depth++ {
			i, ok := byID[*id]
			if !ok {
				break // a folder this account does not see: the path starts below it
			}
			path = append([]string{gs[i].Name}, path...)
			id = gs[i].ParentID
		}
		if len(path) > 0 {
			out[s.ID] = path
		}
	}
	return out
}

// Item is a row of the menu.
type Item struct {
	Kind  string // open, status, sep, header, conn, server, offline, agent, health, more, quit, linager
	Label string
	// Profile is the Linager server (the profile of the application) a row belongs to; "" is the current one. With several servers each has
	// its own submenu ("linager"), and the rows under it say which one they are of.
	Profile  string
	Mode     string // conn: terminal, rdp, asst (the icon and the window)
	ServerID string
	Name     string
	Disabled bool
	Children []Item // status: the submenu with the details
}

// maxDetails is how many servers and agents the submenu of the state names; the rest are one row.
const maxDetails = 15

var words = map[string]map[string]string{
	"ru": {"open": "Открыть", "quit": "Закрыть", "status": "В сети %d из %d", "attention": ", внимание: %d", "waiting": ", ждут: %d",
		"nofolder": "Без папки", "offline": "Нет связи", "agents": "Ждут подтверждения", "more": "Ещё %d, открыть дашборд",
		"cpu": "процессор %.0f %%", "mem": "память %.0f %%", "disk": "диск %.0f %%", "failed": "службы с ошибкой: %d", "reboot": "нужна перезагрузка", "updates": "обновлений: %d", "images": "образов Docker: %d", "agent": "агент устарел", "health": "Сервер Linager: замечаний %d", "warnings": "Предупреждения"},
	"en": {"open": "Open", "quit": "Quit", "status": "Online %d of %d", "attention": ", attention: %d", "waiting": ", waiting: %d",
		"nofolder": "No folder", "offline": "Offline", "agents": "Waiting for approval", "more": "%d more, open the dashboard",
		"cpu": "CPU %.0f%%", "mem": "memory %.0f%%", "disk": "disk %.0f%%", "failed": "failed services: %d", "reboot": "reboot required", "updates": "updates: %d", "images": "Docker images: %d", "agent": "agent is outdated", "health": "Linager server: %d issues", "warnings": "Warnings"},
}

// problems is the line of a server with trouble: its name and everything that is wrong with it.
func problems(w map[string]string, t Trouble) string {
	var p []string
	if t.CPU > 0 {
		p = append(p, sprintf(w["cpu"], t.CPU))
	}
	if t.Mem > 0 {
		p = append(p, sprintf(w["mem"], t.Mem))
	}
	if t.Disk > 0 {
		p = append(p, sprintf(w["disk"], t.Disk))
	}
	if t.FailedServices > 0 {
		p = append(p, sprintf(w["failed"], t.FailedServices))
	}
	if t.Reboot {
		p = append(p, w["reboot"])
	}
	if t.Updates > 0 {
		p = append(p, sprintf(w["updates"], t.Updates))
	}
	if t.Images > 0 {
		p = append(p, sprintf(w["images"], t.Images))
	}
	if t.Agent {
		p = append(p, w["agent"])
	}
	return t.Name + ": " + strings.Join(p, ", ")
}

// details is the submenu of the state: the servers with trouble, those with no connection and the agents that wait.
func details(w map[string]string, st *Status) []Item {
	var out []Item
	left, cut := maxDetails, 0
	section := func(title string, rows []Item) {
		if n := len(rows) - left; n > 0 {
			rows, cut = rows[:left], cut+n
		}
		if len(rows) == 0 {
			return
		}
		left -= len(rows)
		if len(out) > 0 {
			out = append(out, Item{Kind: "sep"})
		}
		if title != "" {
			out = append(out, Item{Kind: "header", Label: title, Disabled: true})
		}
		out = append(out, rows...)
	}
	var bad, off, agents []Item
	for _, t := range st.Troubles {
		bad = append(bad, Item{Kind: "server", Label: problems(w, t), ServerID: t.ServerID, Name: t.Name})
	}
	for _, t := range st.Offline {
		off = append(off, Item{Kind: "offline", Label: t.Name, ServerID: t.ServerID, Name: t.Name})
	}
	for _, a := range st.Agents {
		label := a.Hostname
		if a.Address != "" {
			label += " (" + a.Address + ")"
		}
		agents = append(agents, Item{Kind: "agent", Label: label})
	}
	if st.Health > 0 {
		section("", []Item{{Kind: "health", Label: sprintf(w["health"], st.Health)}})
	}
	section("", bad)
	section(w["offline"], off)
	section(w["agents"], agents)
	if cut > 0 {
		out = append(out, Item{Kind: "sep"}, Item{Kind: "more", Label: sprintf(w["more"], cut)})
	}
	return out
}

// connections are the chosen connections, under a header for every folder (the path of a nested one), those with no folder
// last. With no folder at all there are no headers.
func connections(w map[string]string, entries []Entry, folders map[string][]string) []Item {
	sorted := append([]Entry(nil), entries...)
	key := func(e Entry) string { return strings.ToLower(strings.Join(folders[e.ServerID], "\x00")) }
	sort.SliceStable(sorted, func(i, j int) bool { // the entries come sorted by name
		a, b := key(sorted[i]), key(sorted[j])
		if a == "" || b == "" {
			return a != "" && b == ""
		}
		return a < b
	})
	headers := false
	for _, e := range sorted {
		headers = headers || len(folders[e.ServerID]) > 0
	}
	var out []Item
	last := ""
	for i, e := range sorted {
		if headers {
			title := strings.Join(folders[e.ServerID], " / ")
			if title == "" {
				title = w["nofolder"]
			}
			if i == 0 || title != last {
				out, last = append(out, Item{Kind: "header", Label: title, Disabled: true}), title
			}
		}
		for _, m := range e.Modes {
			out = append(out, Item{Kind: "conn", Label: e.Name, Mode: m, ServerID: e.ServerID, Name: e.Name})
		}
	}
	return out
}

// Menu builds the menu: "Open" first, then the state, the connections and "Quit" last. status is nil when it is not known
// (not signed in); folders (may be nil) are the folders of the servers, see Folders.
// serverRows are the rows of one Linager server: the state of its servers and the connections chosen for it.
func serverRows(w map[string]string, status *Status, entries []Entry, folders map[string][]string) []Item {
	var items []Item
	if status != nil {
		label := sprintf(w["status"], status.Online, status.Total)
		if status.Attention > 0 {
			label += sprintf(w["attention"], status.Attention)
		}
		if status.Waiting > 0 {
			label += sprintf(w["waiting"], status.Waiting)
		}
		// with nothing to tell the row is only a line of text
		sub := details(w, status)
		items = append(items, Item{Kind: "status", Label: label, Disabled: len(sub) == 0, Children: sub}, Item{Kind: "sep"})
	}
	if conns := connections(w, entries, folders); len(conns) > 0 {
		items = append(append(items, conns...), Item{Kind: "sep"})
	}
	return items
}

func wordsOf(lang string) map[string]string {
	if w := words[lang]; w != nil {
		return w
	}
	return words["en"]
}

// Menu is the menu of the tray for one Linager server.
func Menu(lang string, status *Status, entries []Entry, folders map[string][]string) []Item {
	w := wordsOf(lang)
	items := []Item{{Kind: "open", Label: w["open"]}, {Kind: "sep"}}
	items = append(items, serverRows(w, status, entries, folders)...)
	return append(items, Item{Kind: "quit", Label: w["quit"]})
}

// Block is what the menu shows of one Linager server when several are open.
type Block struct {
	Profile string
	Title   string
	Status  *Status
	Entries []Entry
	Folders map[string][]string
	// Down: the server did not answer; its entry says so and has nothing under it.
	Down bool
}

func tag(items []Item, profile string) []Item {
	for i := range items {
		items[i].Profile = profile
		items[i].Children = tag(items[i].Children, profile)
	}
	return items
}

// MenuServers is the menu with several Linager servers open: the connections of all of them stand in the menu itself, each server under its own
// heading, and the warnings are one submenu with a submenu of every server in it (its state and what is wrong). The rows say which server
// they are of.
func MenuServers(lang string, blocks []Block) []Item {
	w := wordsOf(lang)
	items := []Item{{Kind: "open", Label: w["open"]}, {Kind: "sep"}}
	var warn []Item
	total := 0
	conns := false
	for _, b := range blocks {
		if b.Down {
			// a server that does not answer says so where its connections would be, and nothing is under it
			items = append(items, Item{Kind: "linager", Label: b.Title + ": " + w["offline"], Profile: b.Profile, Disabled: true})
			conns = true
			continue
		}
		if rows := tag(connections(w, b.Entries, b.Folders), b.Profile); len(rows) > 0 {
			items = append(items, Item{Kind: "header", Label: b.Title, Profile: b.Profile, Disabled: true})
			items = append(items, rows...)
			conns = true
		}
		if b.Status == nil {
			continue
		}
		label := b.Title + " · " + sprintf(w["status"], b.Status.Online, b.Status.Total)
		n := b.Status.Attention + b.Status.Waiting
		if n > 0 {
			label += sprintf(", !%d", n)
		}
		total += n
		sub := tag(details(w, b.Status), b.Profile)
		warn = append(warn, Item{Kind: "linager", Label: label, Profile: b.Profile, Disabled: len(sub) == 0, Children: sub})
	}
	if conns {
		items = append(items, Item{Kind: "sep"})
	}
	if len(warn) > 0 {
		label := w["warnings"]
		if total > 0 {
			label += sprintf(": %d", total)
		}
		items = append(items, Item{Kind: "status", Label: label, Disabled: false, Children: warn}, Item{Kind: "sep"})
	}
	return append(items, Item{Kind: "quit", Label: w["quit"]})
}
