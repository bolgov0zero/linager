package server

import (
	"fmt"
	"net/http"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/server/store"
)

// connectionLimitsView is what Settings, Connection shows: the three limits and the most each may be.
type connectionLimitsView struct {
	Terminal  int `json:"terminal"`
	Desktop   int `json:"desktop"`
	Assistant int `json:"assistant"`
	Max       int `json:"max"`
}

func (a *Admin) connectionLimitsView(r *http.Request) connectionLimitsView {
	l := a.DB.ConnectionLimits(r.Context())
	return connectionLimitsView{Terminal: l.Terminal, Desktop: l.Desktop, Assistant: a.DB.AssistantOperators(r.Context()), Max: store.MaxConnectionLimit}
}

func (a *Admin) connectionLimitsGet(w http.ResponseWriter, r *http.Request, _ *store.User) {
	writeJSON(w, http.StatusOK, a.connectionLimitsView(r))
}

// connectionLimitsSet stores the limits. They apply to what is opened from now on; the open windows stay.
func (a *Admin) connectionLimitsSet(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Terminal  int `json:"terminal"`
		Desktop   int `json:"desktop"`
		Assistant int `json:"assistant"`
	}
	if !decode(w, r, &req) {
		return
	}
	if !store.ValidConnectionLimit(req.Terminal) || !store.ValidConnectionLimit(req.Desktop) || !assist.ValidOperators(req.Assistant) {
		jsonErr(w, http.StatusUnprocessableEntity, fmt.Sprintf("every limit must be 1..%d", store.MaxConnectionLimit))
		return
	}
	was := a.connectionLimitsView(r)
	if err := a.DB.SetConnectionLimits(r.Context(), store.ConnectionLimits{Terminal: req.Terminal, Desktop: req.Desktop}); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := a.DB.SetAssistantOperators(r.Context(), req.Assistant); err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	a.audit(r, u, "connection.limits", "system", "", "", "ok", map[string]any{
		"from": map[string]int{"terminal": was.Terminal, "desktop": was.Desktop, "assistant": was.Assistant},
		"to":   map[string]int{"terminal": req.Terminal, "desktop": req.Desktop, "assistant": req.Assistant}})
	writeJSON(w, http.StatusOK, a.connectionLimitsView(r))
}
