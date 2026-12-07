package server

import (
	"net/http"

	"github.com/bolgov0zero/linager/server/store"
)

func (a *Admin) healthGet(w http.ResponseWriter, r *http.Request, _ *store.User) {
	writeJSON(w, http.StatusOK, a.Health.Snapshot(r.Context(), r.URL.Query().Get("period")))
}

// healthThresholdsPut stores the limits; they are applied with the next sample.
func (a *Admin) healthThresholdsPut(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req HealthThresholds
	if !decode(w, r, &req) {
		return
	}
	if err := req.Validate(); err != nil {
		jsonErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	was := a.Health.Thresholds(r.Context())
	if err := a.Health.SetThresholds(r.Context(), req); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "health.settings", "system", "", "", "ok", map[string]any{"from": was, "to": req})
	writeJSON(w, http.StatusOK, req)
}
