package agent

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"sync"
)

// A file dropped on a terminal goes into the folder the shell of that terminal is in. The panel names the terminal by the mark it
// gave when it opened it ("tid"); the agent finds the folder itself (the working folder of what runs in the terminal now, not a
// path the panel names), writes as the one the shell runs as, and never replaces what is there.

// termIDRe is what the mark of a terminal looks like: long enough that another terminal's mark cannot be guessed.
var termIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{16,64}$`)

// termPlace is where a terminal is now, and who the files made there belong to.
type termPlace struct {
	Dir   string
	User  string
	adopt func(path string, dir bool) // gives a file or a folder the agent made to the person of the shell (unix); nil where the agent writes as the shell
}

// termWhere finds the place of one open terminal. It is called for every drop: the folder of a shell changes all the time.
type termWhere func() (termPlace, error)

var (
	termMu    sync.Mutex
	termOpen  = map[string]termWhere{}
	errNoTerm = errors.New("the terminal is closed")
)

// registerTerm makes an open terminal known by its mark; the returned function forgets it. A bad mark or one in use is not
// registered (the terminal works, it only cannot take a drop).
func registerTerm(tid string, where termWhere) func() {
	if !termIDRe.MatchString(tid) {
		return func() {}
	}
	termMu.Lock()
	defer termMu.Unlock()
	if _, taken := termOpen[tid]; taken {
		return func() {}
	}
	termOpen[tid] = where
	return func() {
		termMu.Lock()
		delete(termOpen, tid)
		termMu.Unlock()
	}
}

// termPlaceOf is the place of the terminal with this mark.
func termPlaceOf(tid string) (termPlace, error) {
	termMu.Lock()
	where := termOpen[tid]
	termMu.Unlock()
	if where == nil {
		return termPlace{}, errNoTerm
	}
	p, err := where()
	if err != nil {
		return termPlace{}, err
	}
	if st, err := os.Stat(p.Dir); err != nil || !st.IsDir() {
		return termPlace{}, errors.New("the folder of the terminal is gone")
	}
	return p, nil
}

// termDropDirCmd tells the panel which folder a dropped file would go into.
func termDropDirCmd(_ context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct {
		TID string `json:"tid"`
	}
	_ = json.Unmarshal(raw, &p)
	place, err := termPlaceOf(p.TID)
	if errors.Is(err, errNoTerm) {
		return map[string]any{"ok": false, "reason": "closed"}, nil
	}
	if err != nil {
		return map[string]any{"ok": false, "reason": "nofolder", "error": err.Error()}, nil
	}
	return map[string]any{"ok": true, "path": place.Dir, "user": place.User}, nil
}

// termDropStream receives one file or one folder of a drop into the folder of a terminal.
func termDropStream(ctx context.Context, raw json.RawMessage, sio *StreamIO) error {
	var p struct {
		TID   string `json:"tid"`
		Batch string `json:"batch"`
		Path  string `json:"path"`
		Dir   bool   `json:"dir"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return errors.New("invalid request")
	}
	place, err := termPlaceOf(p.TID)
	if err != nil {
		return err
	}
	segs, err := dropSegments(p.Path, dropWindows)
	if err != nil {
		return err
	}
	f, res, err := drops.open(p.Batch, place.Dir, segs, p.Dir, place.adopt)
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

// registerTermDrop adds the drop of a file on a terminal to the commands: it needs the module "files" as well as the terminal.
func registerTermDrop(r *Registry) {
	r.cmds["terminal.dropdir"] = termDropDirCmd
	r.streams["terminal.drop"] = termDropStream
}
