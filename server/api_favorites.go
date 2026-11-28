package server

import (
	"net/http"
	"slices"

	"github.com/bolgov0zero/linager/server/store"
)

type favoriteView struct {
	ServerID string `json:"server_id"`
	Mode     string `json:"mode"`
}

// favoritesList returns the records of the user in the Console; the ones on a server the user may no longer see are left out.
func (a *Admin) favoritesList(w http.ResponseWriter, r *http.Request, u *store.User) {
	list, err := a.DB.Favorites(r.Context(), u.ID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	vis, err := a.visibleServers(r, u)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	out := []favoriteView{}
	for _, f := range list {
		if vis == nil || vis[f.ServerID] {
			out = append(out, favoriteView{ServerID: f.ServerID, Mode: f.Mode})
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// favoriteSet marks a record (PUT) or unmarks it (DELETE). It is the user's own display data, so every role may do it on a
// server it may see, and it is not written to the audit.
func (a *Admin) favoriteSet(on bool) func(http.ResponseWriter, *http.Request, *store.User) {
	return func(w http.ResponseWriter, r *http.Request, u *store.User) {
		mode := r.PathValue("mode")
		if !slices.Contains(store.FavoriteModes, mode) {
			jsonErr(w, http.StatusUnprocessableEntity, "unknown mode")
			return
		}
		if err := a.DB.SetFavorite(r.Context(), u.ID, r.PathValue("id"), mode, on); err != nil {
			jsonErr(w, http.StatusNotFound, "server not found")
			return
		}
		writeJSON(w, http.StatusOK, favoriteView{ServerID: r.PathValue("id"), Mode: mode})
	}
}
