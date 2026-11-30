// Package clipfiles puts files that were copied on a remote computer onto the clipboard of this one. A web view cannot put a file on
// the clipboard of the system, so the page hands the files to the application, which keeps them in a temporary folder and tells the
// system that they are what was copied: the person pastes them into a folder as any other copied files.
package clipfiles

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Limits of one batch.
const (
	MaxBytes = 512 << 20
	MaxFiles = 2000
)

// Store keeps the files of the last batch; a new batch replaces it.
type Store struct {
	// Set puts the paths on the clipboard of the system (the first level of the batch: the files and folders that were copied).
	Set func(paths []string) error
	// Read returns the paths that the clipboard of the system holds as copied files (nil: ReadFiles of the platform).
	Read func() ([]string, error)

	mu    sync.Mutex
	root  string // the folder of the batches
	cur   string // the folder of the batch that is being filled
	token string
	bytes int64
	files int
	tops  map[string]bool
	out   *Outgoing
}

// New makes a store under a folder of the user (it is emptied: what an earlier run left is not wanted).
func New(base string, set func([]string) error) (*Store, error) {
	if base == "" {
		base = os.TempDir()
	}
	root := filepath.Join(base, "linager-clipfiles")
	_ = os.RemoveAll(root)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	return &Store{Set: set, root: root}, nil
}

// Start begins a batch and returns its token; the files of the previous one are removed.
func (s *Store) Start() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cur != "" {
		_ = os.RemoveAll(s.cur)
	}
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	s.token = hex.EncodeToString(b)
	s.cur = filepath.Join(s.root, s.token)
	if err := os.Mkdir(s.cur, 0o700); err != nil {
		s.cur, s.token = "", ""
		return "", err
	}
	s.bytes, s.files, s.tops = 0, 0, map[string]bool{}
	return s.token, nil
}

// Rel cleans a path of a file in the batch: slashes of either kind, no empty part, no "..", no drive, nothing absolute.
func Rel(p string) (string, bool) {
	p = strings.ReplaceAll(p, "\\", "/")
	if p == "" || len(p) > 1024 {
		return "", false
	}
	parts := strings.Split(p, "/")
	for _, x := range parts {
		if x == "" || x == "." || x == ".." || strings.ContainsAny(x, ":\x00") || strings.HasSuffix(x, " ") || strings.HasSuffix(x, ".") {
			return "", false
		}
	}
	return strings.Join(parts, "/"), true
}

// Put stores a file of the batch (or makes a folder when r is nil).
func (s *Store) Put(token, rel string, r io.Reader) error {
	clean, ok := Rel(rel)
	if !ok {
		return errors.New("bad path")
	}
	s.mu.Lock()
	if s.cur == "" || token != s.token {
		s.mu.Unlock()
		return errors.New("no such batch")
	}
	dir := s.cur
	if r != nil {
		if s.files >= MaxFiles {
			s.mu.Unlock()
			return errors.New("too many files")
		}
		s.files++
	}
	top, _, _ := strings.Cut(clean, "/")
	s.tops[top] = true
	s.mu.Unlock()
	dest := filepath.Join(dir, filepath.FromSlash(clean))
	if r == nil {
		return os.MkdirAll(dest, 0o700)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) //nolint:gosec // a name inside the batch folder (cleaned by Rel)
	if err != nil {
		return err
	}
	n, cerr := io.Copy(f, io.LimitReader(r, MaxBytes+1))
	if e := f.Close(); cerr == nil {
		cerr = e
	}
	s.mu.Lock()
	s.bytes += n
	over := s.bytes > MaxBytes
	s.mu.Unlock()
	if cerr == nil && over {
		cerr = fmt.Errorf("over %d MB", MaxBytes>>20)
	}
	if cerr != nil {
		_ = os.Remove(dest)
	}
	return cerr
}

// Commit tells the system that what is in the batch is what was copied. It returns how many names were put on the clipboard.
func (s *Store) Commit(token string) (int, error) {
	s.mu.Lock()
	if s.cur == "" || token != s.token {
		s.mu.Unlock()
		return 0, errors.New("no such batch")
	}
	var paths []string
	for top := range s.tops {
		paths = append(paths, filepath.Join(s.cur, top))
	}
	set := s.Set
	s.mu.Unlock()
	if len(paths) == 0 {
		return 0, errors.New("nothing to copy")
	}
	if set == nil {
		return 0, errors.New("the clipboard of the system is not available here")
	}
	sortStrings(paths)
	if err := set(paths); err != nil {
		return 0, err
	}
	return len(paths), nil
}

func sortStrings(a []string) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

// Close removes the files.
func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.root != "" {
		_ = os.RemoveAll(s.root)
	}
	s.cur = ""
}

// Item is one file or folder of what the clipboard holds; Path is relative, with slashes.
type Item struct {
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	Dir   bool   `json:"dir,omitempty"`
	MTime int64  `json:"mtime"`
}

// Outgoing is the files that were copied on this computer and are about to go to a remote one.
type Outgoing struct {
	ID        string `json:"id"`
	Items     []Item `json:"items"`
	Total     int64  `json:"total"`
	Truncated bool   `json:"truncated,omitempty"`
	// Own is true when the files are the ones this store put on the clipboard (copied on the remote computer): they are not sent back.
	Own   bool `json:"own,omitempty"`
	paths []string
}

// ReadOut reads what the clipboard of the system holds as copied files (folders opened into their contents) and keeps it, so that the files
// can be fetched by their index; the answer is empty when the clipboard holds none. Only these files can be fetched, never another path.
func (s *Store) ReadOut() (*Outgoing, error) {
	read := s.Read
	if read == nil {
		read = ReadFiles
	}
	tops, err := read()
	if err != nil {
		return nil, err
	}
	o := &Outgoing{Items: []Item{}}
	o.Own = len(tops) > 0
	root := s.root
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	for _, top := range tops {
		if r, err := filepath.EvalSymlinks(top); err == nil {
			top = r
		}
		if rel, err := filepath.Rel(root, top); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			o.Own = false
		}
	}
	add := func(rel, abs string, info os.FileInfo) {
		if len(o.Items) >= MaxFiles || !SafeItem(rel) {
			o.Truncated = true
			return
		}
		it := Item{Path: rel, Dir: info.IsDir(), MTime: info.ModTime().Unix()}
		if !info.IsDir() {
			it.Size = info.Size()
			o.Total += it.Size
			o.paths = append(o.paths, abs)
		} else {
			o.paths = append(o.paths, "")
		}
		o.Items = append(o.Items, it)
	}
	for _, top := range tops {
		info, err := os.Stat(top)
		if err != nil {
			continue
		}
		add(filepath.Base(top), top, info)
		if !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(top, func(q string, d os.DirEntry, err error) error {
			if err != nil || q == top {
				return nil
			}
			i, err := d.Info()
			if err != nil || (!i.IsDir() && !i.Mode().IsRegular()) {
				return nil
			}
			rel, rerr := filepath.Rel(filepath.Dir(top), q)
			if rerr != nil {
				return nil
			}
			add(filepath.ToSlash(rel), q, i)
			if len(o.Items) >= MaxFiles {
				return filepath.SkipAll
			}
			return nil
		})
	}
	if len(o.Items) == 0 {
		return o, nil
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	o.ID = hex.EncodeToString(b)
	s.mu.Lock()
	s.out = o
	s.mu.Unlock()
	return o, nil
}

// SafeItem says whether a relative path of an item is a plain path: no empty part, no "..", nothing absolute.
func SafeItem(rel string) bool {
	_, ok := Rel(rel)
	return ok
}

// OpenOut opens a file of the last reading by its index.
func (s *Store) OpenOut(id string, index int) (*os.File, int64, error) {
	s.mu.Lock()
	o := s.out
	s.mu.Unlock()
	if o == nil || o.ID != id || index < 0 || index >= len(o.paths) || o.paths[index] == "" {
		return nil, 0, errors.New("no such file")
	}
	f, err := os.Open(o.paths[index]) //nolint:gosec // a file the person copied, named by the reading and not by the page
	if err != nil {
		return nil, 0, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, 0, err
	}
	return f, info.Size(), nil
}
