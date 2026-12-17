package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/bolgov0zero/linager/internal/protocol"
)

// A file dropped on the window of the Assistant goes into one of three folders of the person who is signed in to that session:
// the desktop, the documents or the downloads. The agent finds the folders itself (the person's own, not a path the panel names),
// never replaces what is there, and on Windows writes as that person, so the file is theirs.

// The ids of the folders the panel names.
var dropFolderIDs = []string{"desk", "docs", "down"}

// resolveDrop finds the person of a session; a test puts its own in the place of the platform.
var resolveDrop = resolveDropPlace

// errDropNobody is the answer when nobody is signed in to the session: there are no folders.
var errDropNobody = errors.New("nobody is signed in")

// dropPlace is what the platform knows about the person of a session.
type dropPlace struct {
	User string            // the name shown (DOMAIN\name)
	Dirs map[string]string // folder id to its path
	// enter makes this goroutine act as the person and returns the way back (Windows); nil where the agent writes as itself.
	enter func() (leave func(), err error)
	// adopt gives a file or a folder the agent made to the person (unix); nil on Windows, where enter does it.
	adopt func(path string, dir bool)
}

// dropWindows says that the computer is a Windows one, whose names have more rules.
var dropWindows = runtime.GOOS == "windows"

// dropMaxPath is the longest path that is accepted.
const dropMaxPath = 1024

// dropMaxDepth is the deepest folder that is accepted.
const dropMaxDepth = 64

// windowsReserved are the names Windows keeps for devices; a file cannot be called so, with any extension.
var windowsReserved = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[0-9]|lpt[0-9])(\..*)?$`)

// dropClean turns one name of a path into one that the computer takes, or "" when nothing is left. On Windows the characters it
// forbids become "_", and a trailing dot or space goes (Windows drops them silently, which would change the name behind the back).
func dropClean(name string, windows bool) string {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return ""
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case r == 0 || r == '/' || r == '\\':
			b.WriteRune('_')
		case windows && (r < 32 || strings.ContainsRune(`<>:"|?*`, r)):
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}
	out := b.String()
	if windows {
		out = strings.TrimRight(out, ". ")
		if out == "" {
			return ""
		}
		if windowsReserved.MatchString(out) {
			out = "_" + out
		}
	}
	if len(out) > 255 {
		return ""
	}
	return out
}

// dropSegments splits the path the panel sends ("photos/2026/a.jpg") into clean names. The path is relative: a name that goes up or
// is empty is refused, whatever the panel says.
func dropSegments(rel string, windows bool) ([]string, error) {
	if rel == "" || len(rel) > dropMaxPath {
		return nil, errors.New("invalid path")
	}
	parts := strings.Split(rel, "/")
	if len(parts) > dropMaxDepth {
		return nil, errors.New("invalid path")
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if strings.TrimSpace(p) == ".." || strings.TrimSpace(p) == "." || strings.TrimSpace(p) == "" {
			return nil, errors.New("invalid path")
		}
		c := dropClean(p, windows)
		if c == "" {
			return nil, errors.New("invalid path")
		}
		out = append(out, c)
	}
	return out, nil
}

// dropNumbered is name with a number before its extension: "report.pdf" becomes "report (2).pdf". A name that only starts with a dot
// (".profile") has no extension.
func dropNumbered(name string, n int) string {
	ext := filepath.Ext(name)
	if ext == name {
		ext = ""
	}
	return fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), n, ext)
}

// dropTries is how many numbers are tried before the transfer gives up.
const dropTries = 999

// dropCreate makes a new file called name in dir, or "name (1)" and so on when that is taken: nothing is replaced. It returns the
// file and the name it got.
func dropCreate(dir, name string, adopt func(string, bool)) (*os.File, string, error) {
	for n := 0; n <= dropTries; n++ {
		try := name
		if n > 0 {
			try = dropNumbered(name, n)
		}
		f, err := os.OpenFile(filepath.Join(dir, try), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // a file of the person, under their folder
		if err == nil {
			if adopt != nil {
				adopt(f.Name(), false)
			}
			return f, try, nil
		}
		if !os.IsExist(err) {
			return nil, "", fsErr(err)
		}
	}
	return nil, "", errors.New("too many files with this name")
}

// dropMkdir makes a new folder called name in dir, or "name (1)" and so on.
func dropMkdir(dir, name string, adopt func(string, bool)) (string, error) {
	for n := 0; n <= dropTries; n++ {
		try := name
		if n > 0 {
			try = dropNumbered(name, n)
		}
		err := os.Mkdir(filepath.Join(dir, try), 0o755) //nolint:gosec // a folder of the person
		if err == nil {
			if adopt != nil {
				adopt(filepath.Join(dir, try), true)
			}
			return try, nil
		}
		if !os.IsExist(err) {
			return "", fsErr(err)
		}
	}
	return "", errors.New("too many folders with this name")
}

// dropMkdirAll makes the folders of path below base that are missing, each given to the person.
func dropMkdirAll(base string, parts []string, adopt func(string, bool)) (string, error) {
	cur := base
	for _, p := range parts {
		cur = filepath.Join(cur, p)
		if st, err := os.Stat(cur); err == nil {
			if !st.IsDir() {
				return "", errors.New("a file is in the way of a folder")
			}
			continue
		}
		if err := os.Mkdir(cur, 0o755); err != nil && !os.IsExist(err) { //nolint:gosec // a folder of the person
			return "", fsErr(err)
		}
		if adopt != nil {
			adopt(cur, true)
		}
	}
	return cur, nil
}

// dropBatches remembers, for the transfer of one drop, what a folder at its top was called when it was made: its files come one
// at a time, and all of them go into the same folder, even when "photos" had to become "photos (1)".
type dropBatches struct {
	mu sync.Mutex
	m  map[string]dropBatch
}

type dropBatch struct {
	name string
	at   time.Time
}

var drops = &dropBatches{m: map[string]dropBatch{}}

var batchID = regexp.MustCompile(`^[A-Za-z0-9_-]{6,64}$`)

// dropResult is what the panel gets back for one entry.
type dropResult struct {
	Name    string `json:"name"` // the name at the top that it got
	Path    string `json:"path"` // where it is now
	Renamed bool   `json:"renamed"`
	Bytes   int64  `json:"bytes"`
	User    string `json:"user"`
	Dir     bool   `json:"dir,omitempty"`
}

// open makes what segs names below base and returns the file to fill (nil for a folder).
func (b *dropBatches) open(batch, base string, segs []string, isDir bool, adopt func(string, bool)) (*os.File, dropResult, error) {
	top := segs[0]
	if len(segs) == 1 && !isDir {
		f, name, err := dropCreate(base, top, adopt)
		if err != nil {
			return nil, dropResult{}, err
		}
		return f, dropResult{Name: name, Path: filepath.Join(base, name), Renamed: name != top}, nil
	}
	if !batchID.MatchString(batch) {
		return nil, dropResult{}, errors.New("invalid request")
	}
	key := batch + "\x00" + base + "\x00" + top
	b.mu.Lock()
	for k, v := range b.m {
		if time.Since(v.at) > time.Hour {
			delete(b.m, k)
		}
	}
	made, ok := b.m[key]
	if !ok {
		name, err := dropMkdir(base, top, adopt)
		if err != nil {
			b.mu.Unlock()
			return nil, dropResult{}, err
		}
		made = dropBatch{name: name, at: time.Now()}
		b.m[key] = made
	}
	b.mu.Unlock()
	rest := segs[1:]
	dirParts, file := rest, ""
	if !isDir {
		dirParts, file = rest[:len(rest)-1], rest[len(rest)-1]
	}
	dir, err := dropMkdirAll(filepath.Join(base, made.name), dirParts, adopt)
	if err != nil {
		return nil, dropResult{}, err
	}
	res := dropResult{Name: made.name, Path: filepath.Join(base, made.name), Renamed: made.name != top, Dir: isDir}
	if isDir {
		return nil, res, nil
	}
	f, _, err := dropCreate(dir, file, adopt)
	if err != nil {
		return nil, dropResult{}, err
	}
	return f, res, nil
}

// assistDropDirsCmd tells the panel whose folders a dropped file would go into and where they are.
func assistDropDirsCmd(_ context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct {
		Session string `json:"session"`
	}
	_ = json.Unmarshal(raw, &p)
	place, err := resolveDrop(p.Session)
	if errors.Is(err, errDropNobody) {
		return map[string]any{"ok": false, "reason": "nobody"}, nil
	}
	if err != nil {
		return nil, err
	}
	dirs := make([]map[string]string, 0, len(dropFolderIDs))
	for _, id := range dropFolderIDs {
		if d := place.Dirs[id]; d != "" {
			dirs = append(dirs, map[string]string{"id": id, "path": d})
		}
	}
	return map[string]any{"ok": true, "user": place.User, "dirs": dirs}, nil
}

// assistDropStream receives one file or one folder of a drop into a folder of the person of the session.
func assistDropStream(ctx context.Context, raw json.RawMessage, sio *StreamIO) error {
	var p struct {
		Session string `json:"session"`
		Folder  string `json:"folder"`
		Batch   string `json:"batch"`
		Path    string `json:"path"`
		Dir     bool   `json:"dir"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return errors.New("invalid request")
	}
	place, err := resolveDrop(p.Session)
	if err != nil {
		return err
	}
	base := place.Dirs[p.Folder]
	if base == "" {
		return errors.New("invalid request")
	}
	segs, err := dropSegments(p.Path, dropWindows)
	if err != nil {
		return err
	}
	if place.enter != nil {
		leave, err := place.enter()
		if err != nil {
			return err
		}
		defer leave()
	}
	if st, err := os.Stat(base); err != nil || !st.IsDir() {
		if err := os.MkdirAll(base, 0o755); err != nil { //nolint:gosec // a folder of the person
			return fsErr(err)
		}
		if place.adopt != nil {
			place.adopt(base, true)
		}
	}
	f, res, err := drops.open(p.Batch, base, segs, p.Dir, place.adopt)
	if err != nil {
		return err
	}
	res.User = place.User
	if f != nil {
		n, err := dropFill(ctx, f, sio)
		if err != nil {
			_ = os.Remove(f.Name())
			return err
		}
		res.Bytes = n
	}
	out, _ := json.Marshal(res)
	return sio.Out(out)
}

// dropFill copies what the server sends into f until the empty chunk that ends a file, then closes it.
func dropFill(ctx context.Context, f *os.File, sio *StreamIO) (int64, error) {
	var total int64
	for {
		select {
		case <-ctx.Done():
			_ = f.Close()
			return 0, errors.New("upload cancelled")
		case b, ok := <-sio.In:
			if !ok {
				_ = f.Close()
				return 0, errors.New("upload cancelled")
			}
			if len(b) == 0 {
				return total, f.Close()
			}
			total += int64(len(b))
			if total > maxUploadSize {
				_ = f.Close()
				return 0, errors.New(protocol.ErrTooLarge)
			}
			if _, err := f.Write(b); err != nil {
				_ = f.Close()
				return 0, err
			}
		}
	}
}
