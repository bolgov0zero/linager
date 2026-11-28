package local

import (
	"context"
	"net"
	"net/http"
	"net/url"
	"sync"

	"github.com/bolgov0zero/linager/app/internal/webproxy"
)

// The web resources (a web interface that only a server can reach): the page of a tab is shown from a loopback address of its own,
// behind which a small proxy carries every connection through the Linager server and its agent (package webproxy). The interface
// asks here for the address of a resource it has just opened on the server (which wrote it to the journal and said where the resource is).

type webSet struct {
	mu   sync.Mutex
	open map[int64]*webEntry
}

type webEntry struct {
	address string
	inst    *webproxy.Instance
}

// closeWeb stops every proxy: the connection to the server they go through is gone (or another one takes its place).
func (s *Server) closeWeb() {
	s.web.mu.Lock()
	defer s.web.mu.Unlock()
	for id, e := range s.web.open {
		e.inst.Close()
		delete(s.web.open, id)
	}
}

// webOpen starts (or finds) the proxy of a resource and returns the address of its page; reload asks for the page that was open last.
func (s *Server) webOpen(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID      int64  `json:"id"`
		Address string `json:"address"`
		Reload  bool   `json:"reload"`
	}
	if !decode(w, r, &req) {
		return
	}
	if u, err := url.Parse(req.Address); req.ID < 1 || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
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
	s.web.mu.Lock()
	defer s.web.mu.Unlock()
	if s.web.open == nil {
		s.web.open = map[int64]*webEntry{}
	}
	e := s.web.open[req.ID]
	if e != nil && e.address != req.Address { // the resource was changed on the server
		e.inst.Close()
		delete(s.web.open, req.ID)
		e = nil
	}
	if e == nil {
		id := req.ID
		inst, err := webproxy.Start(req.Address, func(ctx context.Context) (net.Conn, error) { return sess.Tunnel(ctx, id) })
		if err != nil {
			fail(w, http.StatusInternalServerError, "web")
			return
		}
		e = &webEntry{address: req.Address, inst: inst}
		s.web.open[id] = e
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": e.inst.URL(req.Reload)})
}

// webClose stops the proxy of a resource whose tab was closed.
func (s *Server) webClose(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int64 `json:"id"`
	}
	if !decode(w, r, &req) {
		return
	}
	s.web.mu.Lock()
	if e := s.web.open[req.ID]; e != nil {
		e.inst.Close()
		delete(s.web.open, req.ID)
	}
	s.web.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// webBrowser opens the page of a resource, whose proxy is running, in the browser of the system.
func (s *Server) webBrowser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID int64 `json:"id"`
	}
	if !decode(w, r, &req) {
		return
	}
	s.web.mu.Lock()
	e := s.web.open[req.ID]
	s.web.mu.Unlock()
	if e == nil {
		fail(w, http.StatusNotFound, "not_open")
		return
	}
	if s.o.OpenBrowser == nil {
		fail(w, http.StatusNotImplemented, "no_browser")
		return
	}
	if err := s.o.OpenBrowser(e.inst.URL(false)); err != nil {
		fail(w, http.StatusInternalServerError, "browser")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
