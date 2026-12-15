package local

import (
	"net/http"

	"github.com/bolgov0zero/linager/app/internal/profiles"
	"github.com/bolgov0zero/linager/app/internal/remote"
)

// The application keeps one connection to every server that is open (a server of the profiles file that the person
// signed in to or opened). A connection has its own pinned TLS client, cookie jar and device token, so the servers do
// not know about each other and a page that talks to one cannot reach another.
//
// A call that names no server means the current one: the server the person opened last (`cur`). That is how the
// pages that know one server only (and the tray) keep working; a page that knows several names the server in the
// path (/s/<profile id>/api/...), in the query (?server=) or in the body ("server").

// conn is one open connection to a Linager server.
type conn struct {
	sess *remote.Session
	prof profiles.Profile
}

// connOf returns the open connection of a profile; id "" is the current one. nil: there is none.
func (s *Server) connOf(id string) *conn {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == "" {
		id = s.cur
	}
	return s.conns[id]
}

// sessOf returns the session of a profile ("" is the current one) or nil.
func (s *Server) sessOf(id string) *remote.Session {
	if c := s.connOf(id); c != nil {
		return c.sess
	}
	return nil
}

// resolve turns the server a call names into the id of an open connection: "" is the current one; ok is false when it is not open.
func (s *Server) resolve(id string) (string, bool) {
	c := s.connOf(id)
	if c == nil {
		return "", false
	}
	return c.prof.ID, true
}

// OpenProfiles returns the ids of the open connections in the order of the profiles file.
func (s *Server) OpenProfiles() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for _, p := range s.o.Profiles.Ordered() {
		if s.conns[p.ID] != nil {
			out = append(out, p.ID)
		}
	}
	return out
}

// serverParam is the server a call names in its query.
func serverParam(r *http.Request) string { return r.URL.Query().Get("server") }

// ProfileTitle is the name to show for a server in the tray: the name the Linager server gave itself, else the name of the profile.
func (s *Server) ProfileTitle(id string) string {
	p, err := s.o.Profiles.Get(id)
	if err != nil {
		return ""
	}
	if p.ServerName != "" {
		return p.ServerName
	}
	if p.Name != "" {
		return p.Name
	}
	return p.Address
}
