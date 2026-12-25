package server

import (
	"net/http"
	"time"

	"github.com/bolgov0zero/linager/server/store"
)

// terminalHistory gives the history of commands of the shell of a computer, of the account of the agent or of the one a terminal
// is opened as (the agent checks it again). Whoever may open a terminal may read it: it is a file of that shell. Commands may
// hold secrets, so the reading is written to the journal.
func (a *Admin) terminalHistory(w http.ResponseWriter, r *http.Request, u *store.User) {
	s := a.serverOr404(w, r)
	if s == nil {
		return
	}
	params := map[string]any{}
	user := r.URL.Query().Get("user")
	if user != "" {
		if !termUserRe.MatchString(user) {
			jsonErr(w, http.StatusBadRequest, "invalid request")
			return
		}
		params["user"] = user
	}
	data, err := a.Hub.Call(r.Context(), s.ID, "terminal", "history", params, false, 15*time.Second)
	if err != nil {
		callErr(w, err)
		return
	}
	a.audit(r, u, "terminal.history", "server", s.ID, s.Name, "ok", map[string]any{"user": user})
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(data)
}
