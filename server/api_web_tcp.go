package server

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/bolgov0zero/linager/server/store"
)

// What went through the tunnels of a TCP resource that a person has open, for one line in the journal when it is closed. The server
// counts the bytes itself; it is kept in memory only.
type tcpUsage struct {
	since          time.Time
	connections    int
	sent, received int64
}

type tcpUses struct {
	mu sync.Mutex
	m  map[[2]int64]*tcpUsage
}

func (t *tcpUses) get(user, res int64) *tcpUsage {
	if t.m == nil {
		t.m = map[[2]int64]*tcpUsage{}
	}
	k := [2]int64{user, res}
	if t.m[k] == nil {
		t.m[k] = &tcpUsage{since: time.Now()}
	}
	return t.m[k]
}

// start begins a count when the resource is opened (a count that is already running goes on: the same resource in a second window).
func (t *tcpUses) start(user, res int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.get(user, res)
}

func (t *tcpUses) connect(user, res int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.get(user, res).connections++
}

func (t *tcpUses) add(user, res, sent, received int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if u := t.m[[2]int64{user, res}]; u != nil {
		u.sent += sent
		u.received += received
	}
}

func (t *tcpUses) take(user, res int64) *tcpUsage {
	t.mu.Lock()
	defer t.mu.Unlock()
	k := [2]int64{user, res}
	u := t.m[k]
	delete(t.m, k)
	return u
}

// webClose is called by the application when the person closes a TCP resource: the journal gets how long it was open and what went through.
func (a *Admin) webClose(w http.ResponseWriter, r *http.Request, u *store.User) {
	res := a.webFor(w, r, u)
	if res == nil {
		return
	}
	if use := a.tcpUse.take(u.ID, res.ID); use != nil {
		a.audit(r, u, "web.close", "web", strconv.FormatInt(res.ID, 10), res.Name, "ok", map[string]any{"server": res.ServerName, "address": res.Address,
			"seconds": int64(time.Since(use.since).Seconds()), "connections": use.connections, "sent": use.sent, "received": use.received})
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
