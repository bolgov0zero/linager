package server

import (
	"cmp"
	"errors"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/bolgov0zero/linager/server/store"
)

const maxDeviceName = 64

// serverRename sets the name a device is shown under everywhere; an empty one gives it back the name of its host.
func (a *Admin) serverRename(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &req) {
		return
	}
	name := strings.TrimSpace(req.Name)
	if utf8.RuneCountInString(name) > maxDeviceName || !utf8.ValidString(name) || strings.ContainsFunc(name, func(c rune) bool { return !unicode.IsPrint(c) }) {
		jsonErr(w, http.StatusUnprocessableEntity, "a name is up to 64 printable characters")
		return
	}
	id := r.PathValue("id")
	old, next, err := a.DB.RenameServer(r.Context(), id, name)
	switch {
	case errors.Is(err, store.ErrNameTaken):
		jsonErr(w, http.StatusConflict, "another device already has that name")
		return
	case errors.Is(err, store.ErrNotFound):
		jsonErr(w, http.StatusNotFound, "server not found")
		return
	case err != nil:
		jsonErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	if old != next {
		a.audit(r, u, "server.rename", "server", id, next, "ok", map[string]any{"from": old, "to": next})
		a.Live.Publish("dashboard", map[string]any{})
	}
	writeJSON(w, http.StatusOK, map[string]string{"name": next})
}

// compareNames orders device names as a person expects: the case does not count, and a run of digits is compared as a
// number ("srv2" stands before "srv10").
func compareNames(a, b string) int {
	x, y := []rune(strings.ToLower(a)), []rune(strings.ToLower(b))
	i, j := 0, 0
	for i < len(x) && j < len(y) {
		if isDigit(x[i]) && isDigit(y[j]) {
			si, sj := i, j
			for i < len(x) && isDigit(x[i]) {
				i++
			}
			for j < len(y) && isDigit(y[j]) {
				j++
			}
			m, n := strings.TrimLeft(string(x[si:i]), "0"), strings.TrimLeft(string(y[sj:j]), "0")
			if c := cmp.Or(cmp.Compare(len(m), len(n)), strings.Compare(m, n)); c != 0 {
				return c
			}
			continue
		}
		if x[i] != y[j] {
			return cmp.Compare(x[i], y[j])
		}
		i++
		j++
	}
	return cmp.Or(cmp.Compare(len(x)-i, len(y)-j), strings.Compare(a, b))
}

func isDigit(r rune) bool { return r >= '0' && r <= '9' }
