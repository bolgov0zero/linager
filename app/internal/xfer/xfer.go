// Package xfer moves files between the two panels of the file manager: this computer and a server, or a server and another one. The
// application does it, not the web view, so a big file is streamed (never held in memory), a transfer can be cancelled, and the web view
// only watches a job and answers its questions (a name that is already there).
package xfer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"
	"sync"
	"time"
)

// Entry is a file or a folder in a panel. Only files and folders are moved (a link or a device is skipped).
type Entry struct {
	Name  string `json:"name"`
	Dir   bool   `json:"dir"`
	Size  int64  `json:"size"`
	MTime int64  `json:"mtime"`
}

// FS is one side of a transfer: the disk of this computer, or the files of a server.
type FS interface {
	List(ctx context.Context, dir string) ([]Entry, error)
	Mkdir(ctx context.Context, p string) error
	Open(ctx context.Context, p string) (io.ReadCloser, error)
	// Create writes a file (an existing one is replaced); size is the length of r, or -1 when it is not known.
	Create(ctx context.Context, p string, r io.Reader, size int64) error
	Join(dir, name string) string
}

// Endpoint names a side: "local", or a machine (ID) of a Linager server. Server is the profile of that Linager server (the
// application may be connected to several; empty is the current one) and CSRF the token of the sign-in to it (empty: the one of
// the request).
type Endpoint struct {
	Kind   string `json:"kind"` // "local" or "server"
	ID     string `json:"id,omitempty"`
	Server string `json:"server,omitempty"`
	CSRF   string `json:"csrf,omitempty"`
}

// Env builds the sides, and may carry a file from a server to another one without passing it through this computer.
type Env struct {
	Local  FS
	Server func(server, id, csrf string) FS
	// Relay moves one file from a machine to another one of the same Linager server (nil: the file goes through this computer).
	// Between machines of different Linager servers the file always goes through this computer.
	Relay func(ctx context.Context, server, csrf, fromID, from, toID, to string, size int64) error
}

// Policies for a name that is already at the destination.
const (
	PolicyAsk     = "ask"
	PolicyReplace = "replace"
	PolicySkip    = "skip"
	PolicyBoth    = "both" // the new one gets another name: "name (2).ext"
)

// Request is what a person asked: these names of a folder go into a folder of the other side.
type Request struct {
	From    Endpoint `json:"from"`
	FromDir string   `json:"from_dir"`
	To      Endpoint `json:"to"`
	ToDir   string   `json:"to_dir"`
	Names   []string `json:"names"`
	CSRF    string   `json:"csrf"`
	Policy  string   `json:"policy"`
}

// States of a job.
const (
	StatePlanning  = "planning"
	StateRunning   = "running"
	StateWaiting   = "waiting" // a name is already there: the person is asked
	StateDone      = "done"
	StateFailed    = "failed"
	StateCancelled = "cancelled"
)

// Side is what is known of one of the two files of a conflict.
type Side struct {
	Size  int64 `json:"size"`
	MTime int64 `json:"mtime"`
}

// Conflict is the question of a job in the state "waiting".
type Conflict struct {
	Name string `json:"name"` // the path under the destination folder
	Src  Side   `json:"src"`
	Dst  Side   `json:"dst"`
}

// End is a machine a job reads from or writes to, without the token of the sign-in: a window shows the jobs of its own machine.
type End struct {
	ID     string `json:"id"`
	Server string `json:"server,omitempty"`
}

func ends(req Request) []End {
	var out []End
	for _, ep := range []Endpoint{req.From, req.To} {
		if ep.Kind == "server" {
			out = append(out, End{ID: ep.ID, Server: ep.Server})
		}
	}
	return out
}

// Snapshot is what the web view sees of a job.
type Snapshot struct {
	ID        int       `json:"id"`
	State     string    `json:"state"`
	Title     string    `json:"title"`   // the first name, and how many more
	Ends      []End     `json:"ends"`    // the machines of the job
	Current   string    `json:"current"` // the file that is moved now
	Total     int64     `json:"total"`   // bytes to move
	Done      int64     `json:"done"`
	Files     int       `json:"files"`
	FilesDone int       `json:"files_done"`
	Skipped   int       `json:"skipped"`
	Error     string    `json:"error,omitempty"`
	Conflict  *Conflict `json:"conflict,omitempty"`
	Started   int64     `json:"started"`
	Finished  int64     `json:"finished,omitempty"`
}

type op struct {
	dir      bool
	src, dst string
	rel      string
	size     int64
	mtime    int64
}

type decision struct {
	action string // replace, skip, both
	all    bool
}

// Job is one transfer.
type Job struct {
	mu       sync.Mutex
	snap     Snapshot
	cancel   context.CancelFunc
	answer   chan decision
	finished chan struct{}
}

func (j *Job) set(f func(s *Snapshot)) {
	j.mu.Lock()
	f(&j.snap)
	j.mu.Unlock()
}

func (j *Job) snapshot() Snapshot {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.snap
}

// Engine runs the jobs.
type Engine struct {
	env  Env
	mu   sync.Mutex
	jobs map[int]*Job
	next int
	now  func() time.Time
}

// New returns an engine.
func New(env Env) *Engine { return &Engine{env: env, jobs: map[int]*Job{}, now: time.Now} }

// MaxKept is how many finished jobs the list keeps.
const MaxKept = 20

func (e *Engine) side(ep Endpoint, csrf string) (FS, error) {
	switch ep.Kind {
	case "local":
		if e.env.Local == nil {
			return nil, errors.New("no local files here")
		}
		return e.env.Local, nil
	case "server":
		if ep.ID == "" || e.env.Server == nil {
			return nil, errors.New("no server")
		}
		if ep.CSRF != "" {
			csrf = ep.CSRF
		}
		return e.env.Server(ep.Server, ep.ID, csrf), nil
	}
	return nil, errors.New("unknown side")
}

// Start begins a job and returns at once; its progress is read with List.
func (e *Engine) Start(req Request) (Snapshot, error) {
	if len(req.Names) == 0 || len(req.Names) > 5000 {
		return Snapshot{}, errors.New("nothing to move")
	}
	switch req.Policy {
	case "":
		req.Policy = PolicyAsk
	case PolicyAsk, PolicyReplace, PolicySkip, PolicyBoth:
	default:
		return Snapshot{}, errors.New("unknown policy")
	}
	src, err := e.side(req.From, req.CSRF)
	if err != nil {
		return Snapshot{}, err
	}
	dst, err := e.side(req.To, req.CSRF)
	if err != nil {
		return Snapshot{}, err
	}
	for _, n := range req.Names {
		if n == "" || n == "." || n == ".." || strings.ContainsAny(n, "/\\") {
			return Snapshot{}, errors.New("bad name")
		}
	}
	if req.From == req.To && src.Join(req.FromDir, "") == dst.Join(req.ToDir, "") {
		return Snapshot{}, errors.New("same folder")
	}
	ctx, cancel := context.WithCancel(context.Background())
	j := &Job{cancel: cancel, answer: make(chan decision), finished: make(chan struct{})}
	e.mu.Lock()
	e.next++
	id := e.next
	title := req.Names[0]
	if len(req.Names) > 1 {
		title = fmt.Sprintf("%s +%d", req.Names[0], len(req.Names)-1)
	}
	j.snap = Snapshot{ID: id, State: StatePlanning, Title: title, Ends: ends(req), Started: e.now().Unix()}
	e.jobs[id] = j
	e.mu.Unlock()
	go e.run(ctx, j, req, src, dst)
	return j.snapshot(), nil
}

// List returns every job, the newest first.
func (e *Engine) List() []Snapshot {
	e.mu.Lock()
	jobs := make([]*Job, 0, len(e.jobs))
	for _, j := range e.jobs {
		jobs = append(jobs, j)
	}
	e.mu.Unlock()
	out := make([]Snapshot, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, j.snapshot())
	}
	sort.Slice(out, func(a, b int) bool { return out[a].ID > out[b].ID })
	return out
}

// Resolve answers the question of a job that waits (action: replace, skip or both; all: the same for the rest).
func (e *Engine) Resolve(id int, action string, all bool) error {
	if action != PolicyReplace && action != PolicySkip && action != PolicyBoth {
		return errors.New("unknown action")
	}
	e.mu.Lock()
	j := e.jobs[id]
	e.mu.Unlock()
	if j == nil {
		return errors.New("no such job")
	}
	select {
	case j.answer <- decision{action, all}:
		return nil
	case <-time.After(2 * time.Second):
		return errors.New("the job does not wait")
	}
}

// Cancel stops a job that runs, or forgets one that is over. It reports whether there was such a job.
func (e *Engine) Cancel(id int) bool {
	e.mu.Lock()
	j := e.jobs[id]
	e.mu.Unlock()
	if j == nil {
		return false
	}
	st := j.snapshot().State
	if st == StateDone || st == StateFailed || st == StateCancelled {
		e.mu.Lock()
		delete(e.jobs, id)
		e.mu.Unlock()
		return true
	}
	j.cancel()
	return true
}

// Wait blocks until the job is over (for tests).
func (e *Engine) Wait(id int) Snapshot {
	e.mu.Lock()
	j := e.jobs[id]
	e.mu.Unlock()
	if j == nil {
		return Snapshot{}
	}
	<-j.finished
	return j.snapshot()
}

func (e *Engine) prune() {
	e.mu.Lock()
	defer e.mu.Unlock()
	var over []int
	for id, j := range e.jobs {
		if s := j.snapshot().State; s == StateDone || s == StateFailed || s == StateCancelled {
			over = append(over, id)
		}
	}
	if len(over) <= MaxKept {
		return
	}
	sort.Ints(over)
	for _, id := range over[:len(over)-MaxKept] {
		delete(e.jobs, id)
	}
}

func (e *Engine) run(ctx context.Context, j *Job, req Request, src, dst FS) {
	defer close(j.finished)
	defer e.prune()
	defer j.cancel()
	finish := func(state string, err error) {
		j.set(func(s *Snapshot) {
			s.State, s.Current, s.Conflict, s.Finished = state, "", nil, e.now().Unix()
			if err != nil {
				s.Error = err.Error()
			}
		})
	}
	ops, err := plan(ctx, src, dst, req)
	if err != nil {
		if ctx.Err() != nil {
			finish(StateCancelled, nil)
		} else {
			finish(StateFailed, err)
		}
		return
	}
	var total int64
	files := 0
	for _, o := range ops {
		if !o.dir {
			total += o.size
			files++
		}
	}
	j.set(func(s *Snapshot) { s.State, s.Total, s.Files = StateRunning, total, files })
	cache := map[string]map[string]Entry{} // the listing of a folder of the destination, kept while the job runs
	policy := req.Policy
	exists := func(p string) (Entry, bool, error) {
		dir, name := splitPath(dst, p)
		l, ok := cache[dir]
		if !ok {
			ents, err := dst.List(ctx, dir)
			if err != nil {
				ents = nil // a folder that is not there yet has nothing in it
			}
			l = map[string]Entry{}
			for _, x := range ents {
				l[x.Name] = x
			}
			cache[dir] = l
		}
		x, found := l[name]
		return x, found, nil
	}
	remember := func(p string, ent Entry) {
		dir, name := splitPath(dst, p)
		if l, ok := cache[dir]; ok {
			ent.Name = name
			l[name] = ent
		}
	}
	skipped := map[string]bool{} // folders that were skipped: nothing goes into them
	for _, o := range ops {
		if ctx.Err() != nil {
			finish(StateCancelled, nil)
			return
		}
		if skipped[parentRel(o.rel)] {
			if o.dir {
				skipped[o.rel] = true
			}
			j.set(func(s *Snapshot) { s.Skipped++ })
			continue
		}
		target := o.dst
		if o.dir {
			if x, found, _ := exists(target); found {
				if x.Dir {
					continue // a folder that is there is merged with
				}
				j.set(func(s *Snapshot) { s.Skipped++ })
				skipped[o.rel] = true
				continue
			}
			if err := dst.Mkdir(ctx, target); err != nil {
				failOr(ctx, finish, err)
				return
			}
			remember(target, Entry{Dir: true})
			continue
		}
		if x, found, _ := exists(target); found {
			if x.Dir {
				j.set(func(s *Snapshot) { s.Skipped++ })
				continue
			}
			act := policy
			if act == PolicyAsk {
				j.set(func(s *Snapshot) {
					s.State = StateWaiting
					s.Conflict = &Conflict{Name: o.rel, Src: Side{o.size, o.mtime}, Dst: Side{x.Size, x.MTime}}
				})
				select {
				case d := <-j.answer:
					act = d.action
					if d.all {
						policy = d.action
					}
				case <-ctx.Done():
					finish(StateCancelled, nil)
					return
				}
				j.set(func(s *Snapshot) { s.State, s.Conflict = StateRunning, nil })
			}
			switch act {
			case PolicySkip:
				j.set(func(s *Snapshot) { s.Skipped++; s.Done += o.size })
				continue
			case PolicyBoth:
				target = freeName(dst, target, func(p string) bool { _, f, _ := exists(p); return f })
			}
		}
		j.set(func(s *Snapshot) { s.Current = o.rel })
		if err := copyOne(ctx, e.env, req, src, dst, o, target, func(n int64) { j.set(func(s *Snapshot) { s.Done += n }) }); err != nil {
			failOr(ctx, finish, err)
			return
		}
		remember(target, Entry{Size: o.size, MTime: o.mtime})
		j.set(func(s *Snapshot) { s.FilesDone++ })
	}
	finish(StateDone, nil)
}

func failOr(ctx context.Context, finish func(string, error), err error) {
	if ctx.Err() != nil {
		finish(StateCancelled, nil)
		return
	}
	finish(StateFailed, err)
}

func parentRel(rel string) string {
	i := strings.LastIndex(rel, "/")
	if i < 0 {
		return ""
	}
	return rel[:i]
}

// splitPath cuts a path of a side into its folder and its name.
func splitPath(f FS, p string) (dir, name string) {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			d := p[:i]
			if d == "" || strings.HasSuffix(d, ":") {
				d = p[:i+1]
			}
			return d, p[i+1:]
		}
	}
	return "", p
}

// freeName finds a name that is not taken: "name (2).ext", "name (3).ext", ...
func freeName(f FS, p string, taken func(string) bool) string {
	dir, name := splitPath(f, p)
	ext := path.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for n := 2; n < 10000; n++ {
		cand := f.Join(dir, fmt.Sprintf("%s (%d)%s", base, n, ext))
		if !taken(cand) {
			return cand
		}
	}
	return p
}

// plan lists what is to be moved: the folders first, then the files in them.
func plan(ctx context.Context, src, dst FS, req Request) ([]op, error) {
	ents, err := src.List(ctx, req.FromDir)
	if err != nil {
		return nil, fmt.Errorf("cannot read the folder: %w", err)
	}
	byName := map[string]Entry{}
	for _, x := range ents {
		byName[x.Name] = x
	}
	var ops []op
	var walk func(srcDir, dstDir, rel string, depth int) error
	walk = func(srcDir, dstDir, rel string, depth int) error {
		if depth > 64 {
			return errors.New("the folders are too deep")
		}
		l, err := src.List(ctx, srcDir)
		if err != nil {
			return fmt.Errorf("cannot read %s: %w", rel, err)
		}
		sort.Slice(l, func(a, b int) bool { return l[a].Name < l[b].Name })
		for _, x := range l {
			r := rel + "/" + x.Name
			if x.Dir {
				ops = append(ops, op{dir: true, src: src.Join(srcDir, x.Name), dst: dst.Join(dstDir, x.Name), rel: r})
				if err := walk(src.Join(srcDir, x.Name), dst.Join(dstDir, x.Name), r, depth+1); err != nil {
					return err
				}
				continue
			}
			ops = append(ops, op{src: src.Join(srcDir, x.Name), dst: dst.Join(dstDir, x.Name), rel: r, size: x.Size, mtime: x.MTime})
		}
		return nil
	}
	for _, n := range req.Names {
		x, ok := byName[n]
		if !ok {
			return nil, fmt.Errorf("%s is not in the folder", n)
		}
		if x.Dir {
			if req.From == req.To && strings.HasPrefix(src.Join(req.ToDir, "")+"/", src.Join(req.FromDir, n)+"/") {
				return nil, errors.New("a folder cannot go into itself")
			}
			ops = append(ops, op{dir: true, src: src.Join(req.FromDir, n), dst: dst.Join(req.ToDir, n), rel: n})
			if err := walk(src.Join(req.FromDir, n), dst.Join(req.ToDir, n), n, 0); err != nil {
				return nil, err
			}
			continue
		}
		ops = append(ops, op{src: src.Join(req.FromDir, n), dst: dst.Join(req.ToDir, n), rel: n, size: x.Size, mtime: x.MTime})
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return ops, nil
}

// countReader reports what was read and stops at the end of the job.
type countReader struct {
	ctx context.Context
	r   io.Reader
	add func(int64)
}

func (c *countReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := c.r.Read(p)
	if n > 0 {
		c.add(int64(n))
	}
	return n, err
}

func copyOne(ctx context.Context, env Env, req Request, src, dst FS, o op, target string, add func(int64)) error {
	if req.From.Kind == "server" && req.To.Kind == "server" && req.From.Server == req.To.Server && env.Relay != nil {
		csrf := req.From.CSRF
		if csrf == "" {
			csrf = req.CSRF
		}
		if err := env.Relay(ctx, req.From.Server, csrf, req.From.ID, o.src, req.To.ID, target, o.size); err != nil {
			return fmt.Errorf("%s: %w", o.rel, err)
		}
		add(o.size)
		return nil
	}
	rc, err := src.Open(ctx, o.src)
	if err != nil {
		return fmt.Errorf("%s: %w", o.rel, err)
	}
	defer func() { _ = rc.Close() }()
	if err := dst.Create(ctx, target, &countReader{ctx: ctx, r: rc, add: add}, o.size); err != nil {
		return fmt.Errorf("%s: %w", o.rel, err)
	}
	return nil
}
