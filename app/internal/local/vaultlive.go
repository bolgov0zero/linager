package local

import (
	"io"
	"net/http"
	"sync"
)

// maxLive is the most the open vault of the windows may take (the entries as the page holds them, and the key of the file).
const maxLive = 8 << 20

// liveVault keeps the vault that is open, in the memory of the application and nowhere else, so that a window that is opened later
// (a terminal, a remote desktop, the file manager in a window of its own) finds the vault open, and a lock in one window locks it in
// all. The body is the page's own record; it is opaque here. It goes with the end of the application and is never written to disk.
type liveVault struct {
	mu   sync.Mutex
	body []byte
}

func (l *liveVault) get() []byte {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]byte(nil), l.body...)
}

func (l *liveVault) set(b []byte) {
	l.mu.Lock()
	defer l.mu.Unlock()
	clear(l.body)
	l.body = b
}

// vaultLiveGet gives the open vault of the windows (an empty object when none is open).
func (s *Server) vaultLiveGet(w http.ResponseWriter, _ *http.Request) {
	b := s.live.get()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if len(b) == 0 {
		b = []byte("{}")
	}
	_, _ = w.Write(b)
}

// vaultLivePut keeps the open vault of a window for the others.
func (s *Server) vaultLivePut(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(io.LimitReader(r.Body, maxLive+1))
	if err != nil || len(b) == 0 || len(b) > maxLive {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	s.live.set(b)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// vaultLiveDelete forgets it: the vault was locked.
func (s *Server) vaultLiveDelete(w http.ResponseWriter, _ *http.Request) {
	s.live.set(nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
