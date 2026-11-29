package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/bolgov0zero/linager/server/store"
)

// maxAutorunChars is the longest autorun command: a line or a few lines, not a script.
const maxAutorunChars = 2000

// autorunInput is what the server types into a new terminal: the lines of the command, each ended by Enter.
func autorunInput(command string) []byte {
	if strings.TrimSpace(command) == "" {
		return nil
	}
	lines := strings.Split(strings.ReplaceAll(strings.TrimRight(command, "\r\n"), "\r\n", "\n"), "\n")
	return []byte(strings.Join(lines, "\r") + "\r")
}

// serverAutorunSet replaces the command that runs when a terminal of the server is opened (administrators).
func (a *Admin) serverAutorunSet(w http.ResponseWriter, r *http.Request, u *store.User) {
	var req struct {
		Command string `json:"command"`
		// Enabled is the switch; a client that does not know it (an older application) leaves it out, and then the command runs
		// when there is one, as it always did.
		Enabled *bool `json:"enabled"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "bad request")
		return
	}
	cmd := strings.TrimRight(strings.ReplaceAll(req.Command, "\r\n", "\n"), " \t\r\n")
	if !utf8.ValidString(cmd) || utf8.RuneCountInString(cmd) > maxAutorunChars || strings.ContainsRune(cmd, 0) {
		jsonErr(w, http.StatusUnprocessableEntity, "the command is too long or is not text")
		return
	}
	enabled := cmd != ""
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	id := r.PathValue("id")
	if err := a.DB.SetTerminalAutorun(r.Context(), id, cmd, enabled); err != nil {
		jsonErr(w, http.StatusNotFound, "server not found")
		return
	}
	name := id
	if s, err := a.DB.ServerByID(r.Context(), id); err == nil {
		name = s.Name
	}
	// the command itself goes to the journal: it runs by itself on every open terminal of the server
	a.audit(r, u, "server.autorun", "server", id, name, "ok", map[string]any{"command": cmd, "enabled": enabled})
	writeJSON(w, http.StatusOK, map[string]any{"command": cmd, "enabled": enabled})
}
