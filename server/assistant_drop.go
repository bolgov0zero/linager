package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/protocol"
	"github.com/bolgov0zero/linager/server/store"
)

// A file dropped on the window of the Assistant goes into a folder of the person who is signed in to the session: the desktop, the
// documents or the downloads. The panel only names the folder; the agent finds the path itself and writes as that person.

var (
	dropFolderRe = regexp.MustCompile(`^(desk|docs|down)$`)
	dropBatchRe  = regexp.MustCompile(`^[A-Za-z0-9_-]{6,64}$`)
)

// maxDropPath is the longest relative path of an entry of a drop.
const maxDropPath = 1024

// dropGate checks what a drop needs besides the module "assistant" of the route: the right to files of that computer (the same as
// for the file manager) and a computer that is not one of Quick Support, whose person agrees to a connection, not to files.
func (a *Admin) dropGate(w http.ResponseWriter, r *http.Request, u *store.User) bool {
	if qsOf(r) != nil || !a.moduleOpen(r, u, "files") {
		jsonErr(w, http.StatusForbidden, "forbidden")
		return false
	}
	return true
}

// assistantDropDirs says whose folders a dropped file would go into and where they are (or that nobody is signed in).
func (a *Admin) assistantDropDirs(w http.ResponseWriter, r *http.Request, u *store.User) {
	if !a.dropGate(w, r, u) {
		return
	}
	session := r.URL.Query().Get("session")
	if session == "" {
		session = "console"
	}
	if !assistSessionRe.MatchString(session) {
		jsonErr(w, http.StatusBadRequest, "invalid session")
		return
	}
	a.proxyCall(w, r, "assistant", "dropdirs", map[string]any{"session": session}, 15*time.Second)
}

// assistantDrop receives one entry of a drop, a file or a folder, into a folder of the person of the session. The panel sends the
// entries one after another; the ones of one drop have the same "batch", so the files of a folder that had to be renamed all go
// into it. Only the entries at the top are written to the journal: a drop of a folder is one line, not one per file.
func (a *Admin) assistantDrop(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	if !a.dropGate(w, r, u) {
		return
	}
	q := r.URL.Query()
	session, folder, batch, rel := q.Get("session"), q.Get("folder"), q.Get("batch"), q.Get("path")
	if session == "" {
		session = "console"
	}
	isDir := q.Get("dir") == "1"
	if !assistSessionRe.MatchString(session) || !dropFolderRe.MatchString(folder) || (batch != "" && !dropBatchRe.MatchString(batch)) ||
		rel == "" || len(rel) > maxDropPath || strings.HasPrefix(rel, "/") {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	a.dropUpload(w, r, u, s, "assistant.drop", map[string]any{"session": session, "folder": folder, "batch": batch, "path": rel, "dir": isDir},
		"assistant.drop", map[string]any{"session": session, "folder": folder, "path": rel}, rel, isDir)
}

// dropUpload carries one entry of a drop to the agent: it opens the stream `stream` with `params`, passes the body of the request as
// the bytes of the file, waits for the answer and writes `action` to the journal for the entries at the top (a folder is one
// line, not one per file). `details` are the fields of that line besides the result.
func (a *Admin) dropUpload(w http.ResponseWriter, r *http.Request, u *store.User, s *store.Server, stream string, params map[string]any, action string, details map[string]any, rel string, isDir bool) {
	top := !strings.Contains(rel, "/")
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer a.hold(r, u, cancel, a.mayOpen(r, u.ID, s.ID, "files"))()
	sh, err := a.Hub.OpenStream(ctx, s.ID, stream, params)
	if err != nil {
		callErr(w, err)
		return
	}
	defer sh.Close()
	var total int64
	if !isDir {
		body := http.MaxBytesReader(w, r.Body, maxUpload)
		buf := make([]byte, 24<<10)
		for {
			n, rerr := body.Read(buf)
			if n > 0 {
				total += int64(n)
				if err := sh.Input(ctx, append([]byte(nil), buf[:n]...)); err != nil {
					callErr(w, err)
					return
				}
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				jsonErr(w, http.StatusRequestEntityTooLarge, protocol.ErrTooLarge)
				return
			}
		}
		if err := sh.Input(ctx, []byte{}); err != nil { // end of file marker
			callErr(w, err)
			return
		}
	}
	select {
	case <-sh.Done():
	case <-ctx.Done():
		jsonErr(w, http.StatusUnauthorized, "unauthorized")
		return
	case <-time.After(60 * time.Second):
		callErr(w, ErrCallTimeout)
		return
	}
	details["bytes"] = total
	if isDir {
		details["dir"] = true
	}
	if reason := sh.Reason(); reason != "" {
		details["error"] = reason
		if top {
			a.audit(r, u, action, "server", s.ID, s.Name, "failed", details)
		}
		callErr(w, &AgentError{Msg: reason})
		return
	}
	var res struct {
		Name    string `json:"name"`
		Path    string `json:"path"`
		Renamed bool   `json:"renamed"`
		Bytes   int64  `json:"bytes"`
		User    string `json:"user"`
		Dir     bool   `json:"dir"`
	}
	for len(sh.Data) > 0 { // the answer of the agent is the one line it sent before it ended
		_ = json.Unmarshal(<-sh.Data, &res)
	}
	if top {
		details["name"], details["target_path"], details["user"], details["renamed"] = res.Name, res.Path, res.User, res.Renamed
		a.audit(r, u, action, "server", s.ID, s.Name, "ok", details)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "name": res.Name, "path": res.Path, "renamed": res.Renamed, "size": total, "user": res.User})
}
