package xfer

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Local is the disk of this computer.
type Local struct{}

// List returns the files and folders of a folder; links are followed to what they point at, and what is neither a file nor a folder is left out.
func (Local) List(_ context.Context, dir string) ([]Entry, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(ents))
	for _, e := range ents {
		info, err := os.Stat(filepath.Join(dir, e.Name())) // a link is what it points at
		if err != nil {
			continue
		}
		switch {
		case info.IsDir():
			out = append(out, Entry{Name: e.Name(), Dir: true, MTime: info.ModTime().Unix()})
		case info.Mode().IsRegular():
			out = append(out, Entry{Name: e.Name(), Size: info.Size(), MTime: info.ModTime().Unix()})
		}
	}
	return out, nil
}

// Mkdir makes a folder (one that is there is not an error).
func (Local) Mkdir(_ context.Context, p string) error {
	if err := os.Mkdir(p, 0o755); err != nil && !errors.Is(err, os.ErrExist) { //nolint:gosec // a folder of the person's own files
		return err
	}
	return nil
}

// Open opens a file for reading.
func (Local) Open(_ context.Context, p string) (io.ReadCloser, error) { return os.Open(p) } //nolint:gosec // the person chose this path

// Create writes a file by a temporary name beside it and puts it in its place when it is whole, so a cancelled or a broken transfer
// leaves no half of a file under the real name.
func (Local) Create(ctx context.Context, p string, r io.Reader, _ int64) error {
	tmp := p + ".linager-part"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644) //nolint:gosec // the person chose this path
	if err != nil {
		return err
	}
	_, cerr := io.Copy(f, r)
	if e := f.Close(); cerr == nil {
		cerr = e
	}
	if cerr == nil {
		cerr = ctx.Err()
	}
	if cerr != nil {
		_ = os.Remove(tmp)
		return cerr
	}
	if err := os.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// Join puts a name into a folder.
func (Local) Join(dir, name string) string {
	if name == "" {
		return filepath.Clean(dir)
	}
	return filepath.Join(dir, name)
}

// Roots are the places a person starts from: the drives of Windows, or the root and the home folder elsewhere.
func Roots() []string {
	var out []string
	if filepath.Separator == '\\' {
		for c := 'A'; c <= 'Z'; c++ {
			d := string(c) + `:\`
			if _, err := os.Stat(d); err == nil {
				out = append(out, d)
			}
		}
		return out
	}
	return []string{"/"}
}

// Home is the home folder of the person.
func Home() string {
	h, err := os.UserHomeDir()
	if err != nil || h == "" {
		return string(filepath.Separator)
	}
	return h
}
