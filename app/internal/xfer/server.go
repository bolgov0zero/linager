package xfer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Doer makes a request to the Linager server with the sign-in of the application (remote.Session does).
type Doer interface {
	Do(ctx context.Context, method, pathQuery string, body io.Reader, size int64, header http.Header) (*http.Response, error)
}

// MaxUpload is the largest file the server takes in one upload.
const MaxUpload = 512 << 20

// Server is the files of a server, reached through the API of the Linager server.
type Server struct {
	D    Doer
	ID   string
	CSRF string
}

func (s Server) base() string { return "/api/servers/" + url.PathEscape(s.ID) + "/files" }

func (s Server) hdr(json bool) http.Header {
	h := http.Header{}
	if s.CSRF != "" {
		h.Set("X-CSRF-Token", s.CSRF)
	}
	if json {
		h.Set("Content-Type", "application/json")
	}
	return h
}

// apiError makes an error of a bad answer of the server: its code when it has one.
func apiError(resp *http.Response) error {
	defer func() { _ = resp.Body.Close() }()
	var e struct {
		Error string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&e)
	if e.Error != "" {
		return fmt.Errorf("%s", e.Error)
	}
	return fmt.Errorf("the server answered %d", resp.StatusCode)
}

// List returns the files and folders of a folder of the server.
func (s Server) List(ctx context.Context, dir string) ([]Entry, error) {
	resp, err := s.D.Do(ctx, http.MethodGet, s.base()+"?path="+url.QueryEscape(dir), nil, 0, s.hdr(false))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, apiError(resp)
	}
	defer func() { _ = resp.Body.Close() }()
	var l struct {
		Entries []struct {
			Name  string `json:"name"`
			Type  string `json:"type"`
			Size  int64  `json:"size"`
			MTime int64  `json:"mtime"`
		} `json:"entries"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<20)).Decode(&l); err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(l.Entries))
	for _, e := range l.Entries {
		switch e.Type {
		case "dir":
			out = append(out, Entry{Name: e.Name, Dir: true, MTime: e.MTime})
		case "file":
			out = append(out, Entry{Name: e.Name, Size: e.Size, MTime: e.MTime})
		}
	}
	return out, nil
}

// Mkdir makes a folder on the server.
func (s Server) Mkdir(ctx context.Context, p string) error {
	b, _ := json.Marshal(map[string]string{"path": p})
	resp, err := s.D.Do(ctx, http.MethodPost, s.base()+"/mkdir", strings.NewReader(string(b)), int64(len(b)), s.hdr(true))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return apiError(resp)
	}
	_ = resp.Body.Close()
	return nil
}

// Open reads a file of the server.
func (s Server) Open(ctx context.Context, p string) (io.ReadCloser, error) {
	resp, err := s.D.Do(ctx, http.MethodGet, s.base()+"/download?path="+url.QueryEscape(p), nil, 0, s.hdr(false))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, apiError(resp)
	}
	return resp.Body, nil
}

// Create uploads a file to the server (an existing one is replaced).
func (s Server) Create(ctx context.Context, p string, r io.Reader, size int64) error {
	if size > MaxUpload {
		return errors.New("the file is over 512 MB: the server does not take it in one piece")
	}
	resp, err := s.D.Do(ctx, http.MethodPost, s.base()+"/upload?path="+url.QueryEscape(p), r, size, s.hdr(false))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return apiError(resp)
	}
	_ = resp.Body.Close()
	return nil
}

// Join puts a name into a folder; paths of a server have a slash, a Windows one too ("/C:/Users").
func (Server) Join(dir, name string) string {
	d := strings.TrimRight(dir, "/")
	if name == "" {
		if d == "" {
			return "/"
		}
		return d
	}
	return d + "/" + name
}
