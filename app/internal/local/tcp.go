package local

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"sync"

	"github.com/bolgov0zero/linager/app/internal/tcpforward"
)

// The TCP resources: a port of this computer for each one that is open (package tcpforward). The interface opens it after it has opened
// the resource on the server (which wrote it to the journal), asks for the figures while the tab shows them, and closes it with the tab.

type tcpSet struct {
	mu   sync.Mutex
	open map[int64]*tcpforward.Instance
}

// closeTCP closes every port: the connection to the server they go through is gone (or another one takes its place).
func (s *Server) closeTCP() {
	s.tcp.mu.Lock()
	defer s.tcp.mu.Unlock()
	for id, i := range s.tcp.open {
		i.Close()
		delete(s.tcp.open, id)
	}
}

// tcpOpen starts (or finds) the port of a resource and returns its figures.
func (s *Server) tcpOpen(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID   int64 `json:"id"`
		Port int   `json:"port"` // the wanted port of this computer (0: any)
	}
	if !decode(w, r, &req) {
		return
	}
	if req.ID < 1 || req.Port < 0 || req.Port > 65535 {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	s.mu.Lock()
	sess := s.sess
	s.mu.Unlock()
	if sess == nil {
		fail(w, http.StatusServiceUnavailable, "not_connected")
		return
	}
	s.tcp.mu.Lock()
	defer s.tcp.mu.Unlock()
	if s.tcp.open == nil {
		s.tcp.open = map[int64]*tcpforward.Instance{}
	}
	i := s.tcp.open[req.ID]
	if i != nil && (i.Stats().Closed != "" || i.Stats().Wanted != req.Port) { // closed by itself, or the resource was changed
		i.Close()
		i = nil
	}
	if i == nil {
		id := req.ID
		var err error
		i, err = tcpforward.Start(req.Port, func(ctx context.Context) (net.Conn, error) { return sess.Tunnel(ctx, id) })
		if err != nil {
			fail(w, http.StatusInternalServerError, "tcp")
			return
		}
		s.tcp.open[id] = i
	}
	writeJSON(w, http.StatusOK, i.Stats())
}

func (s *Server) tcpStats(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	s.tcp.mu.Lock()
	i := s.tcp.open[id]
	s.tcp.mu.Unlock()
	if i == nil {
		fail(w, http.StatusNotFound, "not_open")
		return
	}
	writeJSON(w, http.StatusOK, i.Stats())
}

func (s *Server) tcpClose(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int64 `json:"id"`
	}
	if !decode(w, r, &req) {
		return
	}
	s.tcp.mu.Lock()
	if i := s.tcp.open[req.ID]; i != nil {
		i.Close()
		delete(s.tcp.open, req.ID)
	}
	s.tcp.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
