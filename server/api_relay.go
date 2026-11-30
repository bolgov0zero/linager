package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/server/store"
)

// filesRelay moves one file from a server to another one (or to another folder of the same one) without passing it through the computer
// of the person: the panel reads the stream of the first agent and writes it into the stream of the second. The two panels of the file
// manager use it when both sides are servers.
func (a *Admin) filesRelay(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		FromID   string `json:"from_id"`
		FromPath string `json:"from_path"`
		ToID     string `json:"to_id"`
		ToPath   string `json:"to_path"`
		Size     int64  `json:"size"`
	}
	if !decode(w, r, &req) {
		return
	}
	for _, p := range []string{req.FromPath, req.ToPath} {
		if p == "" || !strings.HasPrefix(p, "/") || len(p) > 4096 {
			jsonErr(w, http.StatusBadRequest, "invalid path")
			return
		}
	}
	if req.Size > maxUpload {
		jsonErr(w, http.StatusRequestEntityTooLarge, "too large")
		return
	}
	var from, to *store.Server
	for i, id := range []string{req.FromID, req.ToID} {
		s, err := a.DB.ServerByID(r.Context(), id)
		if err == nil && u.Role != store.RoleAdmin {
			if ok, aerr := a.DB.ServerAllowed(r.Context(), u.ID, s.ID); aerr != nil || !ok {
				err = ErrCallTimeout // any error: a server that is not allowed does not exist for the person
			}
		}
		if err != nil {
			jsonErr(w, http.StatusNotFound, "server not found")
			return
		}
		if i == 0 {
			from = s
		} else {
			to = s
		}
	}
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	defer a.hold(r, u, cancel, a.mayStream(u.ID, from.ID, "files"))()
	defer a.hold(r, u, cancel, a.mayStream(u.ID, to.ID, "files"))()
	src, err := a.Hub.OpenStream(ctx, from.ID, "files.download", map[string]string{"path": req.FromPath})
	if err != nil {
		callErr(w, err)
		return
	}
	defer src.Close()
	dst, err := a.Hub.OpenStream(ctx, to.ID, "files.upload", map[string]string{"path": req.ToPath})
	if err != nil {
		callErr(w, err)
		return
	}
	defer dst.Close()
	var total int64
	push := func(b []byte) bool {
		total += int64(len(b))
		if total > maxUpload {
			jsonErr(w, http.StatusRequestEntityTooLarge, "too large")
			return false
		}
		if err := dst.Input(ctx, append([]byte(nil), b...)); err != nil {
			callErr(w, err)
			return false
		}
		return true
	}
read:
	for {
		select {
		case b := <-src.Data:
			if !push(b) {
				return
			}
		case <-src.Done():
			for { // what is already queued
				select {
				case b := <-src.Data:
					if !push(b) {
						return
					}
					continue
				default:
				}
				break
			}
			if reason := src.Reason(); reason != "" {
				a.audit(r, u, "files.relay", "server", to.ID, to.Name, "failed", map[string]any{"from": from.Name, "from_path": req.FromPath, "to_path": req.ToPath, "error": reason})
				callErr(w, &AgentError{Msg: reason})
				return
			}
			break read
		case <-dst.Done(): // the destination stopped before the end
			callErr(w, &AgentError{Msg: dst.Reason()})
			return
		case <-ctx.Done():
			jsonErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
	}
	if err := dst.Input(ctx, []byte{}); err != nil { // the end of the file
		callErr(w, err)
		return
	}
	select {
	case <-dst.Done():
	case <-ctx.Done():
		jsonErr(w, http.StatusUnauthorized, "unauthorized")
		return
	case <-time.After(60 * time.Second):
		callErr(w, ErrCallTimeout)
		return
	}
	if reason := dst.Reason(); reason != "" {
		a.audit(r, u, "files.relay", "server", to.ID, to.Name, "failed", map[string]any{"from": from.Name, "from_path": req.FromPath, "to_path": req.ToPath, "error": reason})
		callErr(w, &AgentError{Msg: reason})
		return
	}
	a.audit(r, u, "files.relay", "server", to.ID, to.Name, "ok", map[string]any{"from": from.Name, "from_id": from.ID, "from_path": req.FromPath, "to_path": req.ToPath, "bytes": total})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "size": total})
}
