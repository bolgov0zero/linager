package server

import (
	"net/http"

	"github.com/bolgov0zero/linager/server/store"
)

// The identity of the server as the clients see it: a stable id and the name the administrator gave. Every client
// takes both from /api/me ("server"); Settings, Connection reads and changes the name here.

func (a *Admin) identityBody(r *http.Request) map[string]any {
	id, name := a.DB.ServerIdentity(r.Context())
	return map[string]any{"id": id, "name": name, "max": store.MaxServerName}
}

func (a *Admin) identityGet(w http.ResponseWriter, r *http.Request, _ *store.User) {
	writeJSON(w, http.StatusOK, a.identityBody(r))
}

// identitySetName changes the name; an empty one removes it. The change goes to the journal.
func (a *Admin) identitySetName(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &req) {
		return
	}
	name, ok := store.CleanServerName(req.Name)
	if !ok {
		jsonErr(w, http.StatusUnprocessableEntity, "the name is at most 40 characters, without control characters")
		return
	}
	_, was := a.DB.ServerIdentity(r.Context())
	if err := a.DB.SetServerName(r.Context(), name); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "connection.name", "system", "", name, "ok", map[string]any{"from": was, "to": name})
	writeJSON(w, http.StatusOK, a.identityBody(r))
}
