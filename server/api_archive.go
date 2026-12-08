package server

import (
	"context"
	"encoding/json"
	"net/http"
	"path"
	"strings"

	"github.com/bolgov0zero/linager/server/store"
)

// Zip archives made and opened on the managed computer. The answer of both is a stream of JSON lines
// ({"done","total","current"}, then {"ok":true,...} or {"error":...}); dropping the request cancels the work.

func absPath(p string) bool { return strings.HasPrefix(p, "/") && len(p) <= 4096 }

func baseName(n string) bool {
	return n != "" && n != "." && n != ".." && len(n) <= 255 && !strings.ContainsAny(n, "/\x00")
}

// fileCompress puts entries of a folder into a new zip archive in it.
func (a *Admin) fileCompress(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	var req struct {
		Dir   string   `json:"dir"`
		Names []string `json:"names"`
		Name  string   `json:"name"`
	}
	if !decode(w, r, &req) {
		return
	}
	if !absPath(req.Dir) || len(req.Names) == 0 || len(req.Names) > 1000 {
		jsonErr(w, http.StatusBadRequest, "invalid path")
		return
	}
	for _, n := range append([]string{req.Name}, req.Names...) {
		if !baseName(n) {
			jsonErr(w, http.StatusBadRequest, "invalid name")
			return
		}
	}
	a.archiveStream(w, r, u, s, "files.compress",
		map[string]any{"dir": req.Dir, "names": req.Names, "name": req.Name},
		map[string]any{"path": path.Join(req.Dir, req.Name), "count": len(req.Names)})
}

// fileExtract opens a zip archive in its folder (into: "here") or into a new folder named after it ("folder").
func (a *Admin) fileExtract(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	var req struct {
		Path    string `json:"path"`
		Into    string `json:"into"`
		Mode    string `json:"mode"`
		Confirm bool   `json:"confirm"`
	}
	if !decode(w, r, &req) {
		return
	}
	if !absPath(req.Path) {
		jsonErr(w, http.StatusBadRequest, "invalid path")
		return
	}
	switch {
	case req.Into != "here" && req.Into != "folder":
		jsonErr(w, http.StatusBadRequest, "invalid mode")
		return
	case req.Mode != "" && req.Mode != "fail" && req.Mode != "replace" && req.Mode != "skip" && req.Mode != "keep":
		jsonErr(w, http.StatusBadRequest, "invalid mode")
		return
	case req.Mode == "replace" && !req.Confirm:
		needConfirm(w)
		return
	}
	a.archiveStream(w, r, u, s, "files.extract",
		map[string]any{"path": req.Path, "into": req.Into, "mode": req.Mode},
		map[string]any{"path": req.Path, "into": req.Into, "mode": req.Mode})
}

// archiveStream passes the lines of the agent on as they come. A failure before the first line is an ordinary error
// answer; a later one is the last line.
func (a *Admin) archiveStream(w http.ResponseWriter, r *http.Request, u *store.User, s *store.Server, module string, params, details map[string]any) {
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer a.hold(r, u, cancel, a.mayStream(u.ID, s.ID, "files"))()
	finished := func(reason string) {
		res := "ok"
		if reason != "" {
			res, details["error"] = "failed", reason
		}
		a.audit(r, u, module, "server", s.ID, s.Name, res, details)
	}
	sh, err := a.Hub.OpenStream(ctx, s.ID, module, params)
	if err != nil {
		finished(err.Error())
		callErr(w, err)
		return
	}
	defer sh.Close()
	flush := http.NewResponseController(w)
	started := false
	send := func(b []byte) bool {
		if !started {
			started = true
			h := w.Header()
			h.Set("Content-Type", "application/x-ndjson")
			h.Set("Cache-Control", "no-store")
			h.Set("X-Accel-Buffering", "no") // nginx: do not buffer the stream
		}
		if _, err := w.Write(b); err != nil {
			return false
		}
		_ = flush.Flush()
		return true
	}
	for {
		select {
		case b := <-sh.Data:
			if !send(b) {
				finished("cancelled")
				return
			}
		case <-sh.Done():
			for more := true; more; {
				select {
				case b := <-sh.Data:
					send(b)
				default:
					more = false
				}
			}
			reason := sh.Reason()
			finished(reason)
			switch {
			case reason == "":
			case !started:
				callErr(w, &AgentError{Msg: reason})
			default:
				line, _ := json.Marshal(map[string]string{"error": reason})
				send(append(line, '\n'))
			}
			return
		case <-ctx.Done():
			finished("cancelled")
			return
		}
	}
}
