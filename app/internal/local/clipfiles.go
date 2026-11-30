package local

import (
	"net/http"
	"os"

	"github.com/bolgov0zero/linager/app/internal/clipfiles"
)

// The files that were copied on a remote computer (the remote desktop) are put on the clipboard of this one: the page hands them over one
// by one, then says they are whole (internal/clipfiles).

func (s *Server) clip() (*clipfiles.Store, error) {
	s.clipMu.Lock()
	defer s.clipMu.Unlock()
	if s.clipSt == nil {
		base, err := os.UserCacheDir()
		if err != nil {
			base = os.TempDir()
		}
		set := s.o.SetClipboardFiles
		if set == nil {
			set = clipfiles.SetFiles
		}
		st, err := clipfiles.New(base, set)
		if err != nil {
			return nil, err
		}
		s.clipSt = st
	}
	return s.clipSt, nil
}

func (s *Server) clipStart(w http.ResponseWriter, _ *http.Request) {
	st, err := s.clip()
	if err != nil {
		fail(w, http.StatusInternalServerError, "clip")
		return
	}
	tok, err := st.Start()
	if err != nil {
		fail(w, http.StatusInternalServerError, "clip")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": tok, "max_bytes": clipfiles.MaxBytes, "max_files": clipfiles.MaxFiles})
}

func (s *Server) clipPut(w http.ResponseWriter, r *http.Request) {
	st, err := s.clip()
	if err != nil {
		fail(w, http.StatusInternalServerError, "clip")
		return
	}
	rel := r.URL.Query().Get("path")
	var body = http.MaxBytesReader(w, r.Body, clipfiles.MaxBytes+1)
	if r.URL.Query().Get("dir") == "1" { // a folder: no body
		err = st.Put(r.PathValue("token"), rel, nil)
	} else {
		err = st.Put(r.PathValue("token"), rel, body)
	}
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) clipCommit(w http.ResponseWriter, r *http.Request) {
	st, err := s.clip()
	if err != nil {
		fail(w, http.StatusInternalServerError, "clip")
		return
	}
	n, err := st.Commit(r.PathValue("token"))
	if err != nil {
		fail(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"names": n})
}
