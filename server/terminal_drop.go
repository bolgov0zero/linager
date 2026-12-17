package server

import (
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/server/store"
)

// A file dropped on a terminal goes into the folder the shell of that terminal is in. The application gives every terminal a mark
// when it opens it (`tid` of the stream); the server remembers whose terminal on which computer the mark is, and a drop names the mark.
// The agent finds the folder itself: the panel never names a path.

// termIDRe is what the mark of a terminal looks like (the agent checks it again).
var termIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{16,64}$`)

// termMark is who opened the terminal with a mark and on which computer.
type termMark struct {
	serverID string
	userID   int64
}

// markTerm remembers the mark of a terminal that is being opened and returns the function that forgets it; ok is false (and
// nothing is remembered) when there is no mark, it is not one, or another terminal has it.
func (a *Admin) markTerm(tid, serverID string, userID int64) (forget func(), ok bool) {
	if !termIDRe.MatchString(tid) {
		return func() {}, false
	}
	a.termMu.Lock()
	defer a.termMu.Unlock()
	if a.termMarks == nil {
		a.termMarks = map[string]termMark{}
	}
	if _, taken := a.termMarks[tid]; taken {
		return func() {}, false
	}
	a.termMarks[tid] = termMark{serverID: serverID, userID: userID}
	return func() {
		a.termMu.Lock()
		delete(a.termMarks, tid)
		a.termMu.Unlock()
	}, true
}

// termMarked says whether the terminal with this mark is open on this computer and was opened by this person.
func (a *Admin) termMarked(tid, serverID string, userID int64) bool {
	a.termMu.Lock()
	defer a.termMu.Unlock()
	m, ok := a.termMarks[tid]
	return ok && m.serverID == serverID && m.userID == userID
}

// termDropGate checks what a drop on a terminal needs besides the module "terminal" of the route: the right to files of that
// computer (the same as for the file manager) and a terminal of this person.
func (a *Admin) termDropGate(w http.ResponseWriter, r *http.Request, u *store.User, serverID, tid string) bool {
	if !a.moduleOpen(r, u, "files") {
		jsonErr(w, http.StatusForbidden, "forbidden")
		return false
	}
	if !termIDRe.MatchString(tid) {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return false
	}
	if !a.termMarked(tid, serverID, u.ID) {
		jsonErr(w, http.StatusNotFound, "terminal not found")
		return false
	}
	return true
}

// terminalDropDir says which folder a file dropped on a terminal would go into (or that the terminal is closed).
func (a *Admin) terminalDropDir(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	tid := r.URL.Query().Get("tid")
	if !a.termDropGate(w, r, u, s.ID, tid) {
		return
	}
	a.proxyCall(w, r, "terminal", "dropdir", map[string]any{"tid": tid}, 15*time.Second)
}

// terminalDrop receives one entry of a drop, a file or a folder, into the folder of a terminal. The application sends the entries one
// after another; the ones of one drop have the same "batch". Only the entries at the top are written to the journal.
func (a *Admin) terminalDrop(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	q := r.URL.Query()
	tid, batch, rel := q.Get("tid"), q.Get("batch"), q.Get("path")
	isDir := q.Get("dir") == "1"
	if (batch != "" && !dropBatchRe.MatchString(batch)) || rel == "" || len(rel) > maxDropPath || strings.HasPrefix(rel, "/") {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	if !a.termDropGate(w, r, u, s.ID, tid) {
		return
	}
	a.dropUpload(w, r, u, s, "terminal.drop", map[string]any{"tid": tid, "batch": batch, "path": rel, "dir": isDir},
		"terminal.drop", map[string]any{"path": rel}, rel, isDir)
}
