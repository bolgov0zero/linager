package local

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bolgov0zero/linager/app/internal/xfer"
)

// The two panels of the file manager: the disk of this computer is listed here (a page cannot read it), and the files are moved by the
// engine of internal/xfer, which the page only starts, watches and answers.

// sessionDoer sends the requests of a transfer with the sign-in to one Linager server (the profile; "" is the current one).
type sessionDoer struct {
	s      *Server
	server string
}

func (d sessionDoer) Do(ctx context.Context, method, pathQuery string, body io.Reader, size int64, header http.Header) (*http.Response, error) {
	sess := d.s.sessOf(d.server)
	if sess == nil {
		return nil, errors.New("not connected")
	}
	return sess.Do(ctx, method, pathQuery, body, size, header)
}

// engine makes the engine on first use.
func (s *Server) engine() *xfer.Engine {
	s.xfMu.Lock()
	defer s.xfMu.Unlock()
	if s.xf == nil {
		s.xf = xfer.New(xfer.Env{
			Local: xfer.Local{},
			Server: func(server, id, csrf string) xfer.FS {
				return xfer.Server{D: sessionDoer{s, server}, ID: id, CSRF: csrf}
			},
			Relay: func(ctx context.Context, server, csrf, fromID, from, toID, to string, size int64) error {
				d := sessionDoer{s, server}
				b, _ := json.Marshal(map[string]any{"from_id": fromID, "from_path": from, "to_id": toID, "to_path": to, "size": size})
				h := http.Header{"Content-Type": {"application/json"}, "X-Csrf-Token": {csrf}}
				resp, err := d.Do(ctx, http.MethodPost, "/api/files/relay", strings.NewReader(string(b)), int64(len(b)), h)
				if err != nil {
					return err
				}
				defer func() { _ = resp.Body.Close() }()
				if resp.StatusCode != http.StatusOK {
					var e struct {
						Error string `json:"error"`
					}
					_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&e)
					if e.Error == "" {
						e.Error = "the server answered " + strconv.Itoa(resp.StatusCode)
					}
					return errors.New(e.Error)
				}
				return nil
			},
		})
	}
	return s.xf
}

func (s *Server) fsHome(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"home": xfer.Home(), "roots": xfer.Roots(), "sep": string(filepath.Separator)})
}

// localPath checks a path of this computer: absolute, and without the tricks of a relative one.
func localPath(p string) (string, bool) {
	if p == "" || !filepath.IsAbs(p) {
		return "", false
	}
	return filepath.Clean(p), true
}

func (s *Server) fsList(w http.ResponseWriter, r *http.Request) {
	p, ok := localPath(r.URL.Query().Get("path"))
	if !ok {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	ents, err := xfer.Local{}.List(r.Context(), p)
	if err != nil {
		fail(w, http.StatusNotFound, "cannot_read")
		return
	}
	if ents == nil {
		ents = []xfer.Entry{}
	}
	parent := filepath.Dir(p)
	if parent == p {
		parent = ""
	}
	writeJSON(w, http.StatusOK, map[string]any{"path": p, "parent": parent, "entries": ents})
}

func (s *Server) fsMkdir(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if !decode(w, r, &req) {
		return
	}
	p, ok := localPath(req.Path)
	if !ok {
		fail(w, http.StatusBadRequest, "bad_request")
		return
	}
	if err := (xfer.Local{}).Mkdir(r.Context(), p); err != nil {
		fail(w, http.StatusConflict, "cannot_create")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) xferStart(w http.ResponseWriter, r *http.Request) {
	var req xfer.Request
	if !decode(w, r, &req) {
		return
	}
	if req.From.Kind == "local" {
		p, ok := localPath(req.FromDir)
		if !ok {
			fail(w, http.StatusBadRequest, "bad_request")
			return
		}
		req.FromDir = p
	}
	if req.To.Kind == "local" {
		p, ok := localPath(req.ToDir)
		if !ok {
			fail(w, http.StatusBadRequest, "bad_request")
			return
		}
		req.ToDir = p
	}
	// a side on a Linager server needs that server open; a side that names none is the current one, and from here on says so
	for _, ep := range []*xfer.Endpoint{&req.From, &req.To} {
		if ep.Kind != "server" {
			continue
		}
		pid, ok := s.resolve(ep.Server)
		if !ok {
			fail(w, http.StatusServiceUnavailable, "not_connected")
			return
		}
		ep.Server = pid
	}
	snap, err := s.engine().Start(req)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) xferList(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"jobs": s.engine().List()})
}

func (s *Server) xferResolve(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	var req struct {
		Action string `json:"action"`
		All    bool   `json:"all"`
	}
	if !decode(w, r, &req) {
		return
	}
	if err := s.engine().Resolve(id, req.Action, req.All); err != nil {
		fail(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) xferCancel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || !s.engine().Cancel(id) {
		fail(w, http.StatusNotFound, "not_found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
