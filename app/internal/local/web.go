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
	open map[webKey]*webEntry
}

// webKey names a resource of a server: the ids of resources are only unique on their own server.
type webKey struct {
	server string // the id of the profile
	id     int64
}

type webEntry struct {
	address string
	policy  webproxy.TLSPolicy
	inst    *webproxy.Instance
	tabs    map[string]bool // the tabs that show this resource: the proxy stops with the last of them
}

// closeWeb stops every proxy of every server (the application ends).
func (s *Server) closeWeb() { s.closeWebFor("") }

// closeWebFor stops the proxies and the ports of one server: the connection they go through is gone (or another one takes its place).
// The proxies of the other servers go on. An empty id is every server.
func (s *Server) closeWebFor(server string) {
	s.closeTCPFor(server) // the ports of the TCP resources go through the same connection
	s.web.mu.Lock()
	defer s.web.mu.Unlock()
	for k, e := range s.web.open {
		if server == "" || k.server == server {
			e.inst.Close()
			delete(s.web.open, k)
		}
	}
}

// webOpen starts (or finds) the proxy of a resource and returns the address of its page; reload asks for the page that was open last.
func (s *Server) webOpen(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Server  string `json:"server"` // the profile the resource is on ("": the current server)
		ID      int64  `json:"id"`
		Address string `json:"address"`
		// TLSMode and TLSPin are how the certificate of an https address is judged, as the server keeps them for the resource.
		TLSMode string `json:"tls_mode"`
		TLSPin  string `json:"tls_pin"`
		Reload  bool   `json:"reload"`
		// Tab is the tab that asks (the proxy of a resource serves all its tabs and stops with the last one); Path the page it wants, when
		// it is not the first page of the resource (a link that asked for a new tab, a refresh of the page a tab is on).
		Tab  string `json:"tab"`
		Path string `json:"path"`
	}
	if !decode(w, r, &req) {
		return
	}
	if len(req.Tab) > 64 || (req.Path != "" && !webproxy.ValidPath(req.Path)) {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if u, err := url.Parse(req.Address); req.ID < 1 || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	pid, ok := s.resolve(req.Server)
	sess := s.sessOf(pid)
	if !ok || sess == nil {
		fail(w, http.StatusServiceUnavailable, "not_connected")
		return
	}
	s.web.mu.Lock()
	defer s.web.mu.Unlock()
	if s.web.open == nil {
		s.web.open = map[webKey]*webEntry{}
	}
	key := webKey{pid, req.ID}
	e := s.web.open[key]
	policy := webproxy.TLSPolicy{Mode: req.TLSMode, Pin: req.TLSPin}
	if e != nil && (e.address != req.Address || e.policy != policy) { // the resource was changed on the server
		e.inst.Close()
		delete(s.web.open, key)
		e = nil
	}
	if e == nil {
		id := req.ID
		inst, err := webproxy.Start(req.Address, func(ctx context.Context) (net.Conn, error) { return sess.Tunnel(ctx, id) }, policy)
		if err != nil {
			fail(w, http.StatusInternalServerError, "web")
			return
		}
		e = &webEntry{address: req.Address, policy: policy, inst: inst, tabs: map[string]bool{}}
		s.web.open[key] = e
	}
	e.tabs[req.Tab] = true
	if req.Path != "" {
		if u, ok := e.inst.URLAt(req.Path); ok {
			writeJSON(w, http.StatusOK, map[string]string{"url": u})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": e.inst.URL(req.Reload)})
}

// webClose says that a tab of a resource was closed; the proxy of the resource stops when no tab is left.
func (s *Server) webClose(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Server string `json:"server"`
		ID     int64  `json:"id"`
		Tab    string `json:"tab"`
	}
	if !decode(w, r, &req) {
		return
	}
	pid, _ := s.resolve(req.Server)
	key := webKey{pid, req.ID}
	s.web.mu.Lock()
	if e := s.web.open[key]; e != nil {
		delete(e.tabs, req.Tab)
		if len(e.tabs) == 0 {
			e.inst.Close()
			delete(s.web.open, key)
		}
	}
	s.web.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// webBrowser opens the page of a resource, whose proxy is running, in the browser of the system.
func (s *Server) webBrowser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Server string `json:"server"`
		ID     int64  `json:"id"`
	}
	if !decode(w, r, &req) {
		return
	}
	pid, _ := s.resolve(req.Server)
	s.web.mu.Lock()
	e := s.web.open[webKey{pid, req.ID}]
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

// webExternal opens an address of another site, which a page of a resource linked to in a new tab, in the browser of the system. Only
// http and https, only what a person did by a click (the page of the resource says so; the application passes it on).
func (s *Server) webExternal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URL string `json:"url"`
	}
	if !decode(w, r, &req) {
		return
	}
	u, err := url.Parse(req.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(req.URL) > 2048 {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if s.o.OpenBrowser == nil {
		fail(w, http.StatusNotImplemented, "no_browser")
		return
	}
	if err := s.o.OpenBrowser(u.String()); err != nil {
		fail(w, http.StatusInternalServerError, "browser")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
