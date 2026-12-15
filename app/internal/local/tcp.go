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
	open map[webKey]*tcpforward.Instance
}

// closeTCPFor closes the ports of one server (an empty id: of every server): the connection they go through is gone (or another one
// takes its place).
func (s *Server) closeTCPFor(server string) {
	s.tcp.mu.Lock()
	defer s.tcp.mu.Unlock()
	for k, i := range s.tcp.open {
		if server == "" || k.server == server {
			i.Close()
			delete(s.tcp.open, k)
		}
	}
}

// tcpOpen starts (or finds) the port of a resource and returns its figures. A port of this computer takes one resource of one server
// only: a resource of another server that wants the same port is refused ("port_busy", with the server and the resource that hold it).
func (s *Server) tcpOpen(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Server string `json:"server"` // the profile the resource is on ("": the current server)
		ID     int64  `json:"id"`
		Port   int    `json:"port"` // the wanted port of this computer (0: any)
	}
	if !decode(w, r, &req) {
		return
	}
	if req.ID < 1 || req.Port < 0 || req.Port > 65535 {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	pid, ok := s.resolve(req.Server)
	sess := s.sessOf(pid)
	if !ok || sess == nil {
		fail(w, http.StatusServiceUnavailable, "not_connected")
		return
	}
	s.tcp.mu.Lock()
	defer s.tcp.mu.Unlock()
	if s.tcp.open == nil {
		s.tcp.open = map[webKey]*tcpforward.Instance{}
	}
	key := webKey{pid, req.ID}
	i := s.tcp.open[key]
	if i != nil && (i.Stats().Closed != "" || i.Stats().Wanted != req.Port) { // closed by itself, or the resource was changed
		i.Close()
		delete(s.tcp.open, key)
		i = nil
	}
	if i == nil {
		if req.Port != 0 {
			for k, o := range s.tcp.open {
				if st := o.Stats(); k != key && st.Closed == "" && st.Port == req.Port {
					writeJSON(w, http.StatusConflict, map[string]any{"error": "port_busy", "server": k.server, "id": k.id})
					return
				}
			}
		}
		id := req.ID
		var err error
		i, err = tcpforward.Start(req.Port, func(ctx context.Context) (net.Conn, error) { return sess.Tunnel(ctx, id) })
		if err != nil {
			fail(w, http.StatusInternalServerError, "tcp")
			return
		}
		s.tcp.open[key] = i
	}
	writeJSON(w, http.StatusOK, i.Stats())
}

func (s *Server) tcpStats(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	pid, _ := s.resolve(serverParam(r))
	s.tcp.mu.Lock()
	i := s.tcp.open[webKey{pid, id}]
	s.tcp.mu.Unlock()
	if i == nil {
		fail(w, http.StatusNotFound, "not_open")
		return
	}
	writeJSON(w, http.StatusOK, i.Stats())
}

func (s *Server) tcpClose(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Server string `json:"server"`
		ID     int64  `json:"id"`
	}
	if !decode(w, r, &req) {
		return
	}
	pid, _ := s.resolve(req.Server)
	key := webKey{pid, req.ID}
	s.tcp.mu.Lock()
	if i := s.tcp.open[key]; i != nil {
		i.Close()
		delete(s.tcp.open, key)
	}
	s.tcp.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
