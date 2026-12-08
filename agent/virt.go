package agent

// The module "virt": the virtual machines of a hypervisor host, Proxmox VE (virt_proxmox.go) or Hyper-V
// (virt_hyperv.go). What both share is here: the shapes of the answers, the checks of what the panel sends and the
// tasks that outlive a request (a shutdown or a rollback may take minutes).

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

// VirtNode is a host of the hypervisor (a node of a Proxmox cluster, the computer itself for Hyper-V).
type VirtNode struct {
	Name   string  `json:"name"`
	Online bool    `json:"online"`
	CPU    float64 `json:"cpu"` // percent
	Cores  int     `json:"cores"`
	Mem    uint64  `json:"mem"`
	MaxMem uint64  `json:"max_mem"`
}

// VirtTask is what a machine is busy with, or how the last such work failed.
type VirtTask struct {
	Action string `json:"action"`
	Since  int64  `json:"since"`
	Error  string `json:"error,omitempty"`
}

// VirtMachine is a record of the list.
type VirtMachine struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Kind       string    `json:"kind"` // vm, lxc
	Node       string    `json:"node"`
	State      string    `json:"state"` // running, stopped, paused, saved, template
	CPU        float64   `json:"cpu"`   // percent
	Cores      int       `json:"cores"`
	Mem        uint64    `json:"mem"`
	MaxMem     uint64    `json:"max_mem"`
	Generation int       `json:"generation,omitempty"` // Hyper-V: 1 or 2
	Disk       uint64    `json:"disk"`                 // 0 when the list does not say
	Uptime     int64     `json:"uptime"`
	Task       *VirtTask `json:"task,omitempty"`
}

// VirtList is the answer of virt.list.
type VirtList struct {
	Platform string        `json:"platform"` // proxmox, hyperv
	Version  string        `json:"version"`
	Cluster  string        `json:"cluster,omitempty"`
	Nodes    []VirtNode    `json:"nodes"`
	Machines []VirtMachine `json:"machines"`
}

// VirtSnapshot is a snapshot (Proxmox) or a checkpoint (Hyper-V). Parent is the ID of the one it was made after.
type VirtSnapshot struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Parent      string `json:"parent,omitempty"`
	Time        int64  `json:"time"`
	Description string `json:"description,omitempty"`
	Memory      bool   `json:"memory"`
	Type        string `json:"type,omitempty"` // Hyper-V: standard, production
}

// VirtInfo is the answer of virt.info: what the list does not carry.
type VirtInfo struct {
	State       string         `json:"state"`
	Addresses   []string       `json:"addresses"`
	System      string         `json:"system,omitempty"`
	Generation  int            `json:"generation,omitempty"`  // Hyper-V: 1 or 2
	GuestAgent  string         `json:"guest_agent,omitempty"` // ok, none; empty when it does not apply
	Autostart   bool           `json:"autostart"`
	Description string         `json:"description,omitempty"`
	Tags        []string       `json:"tags"`
	Networks    []string       `json:"networks"`
	Storage     string         `json:"storage,omitempty"`
	Disk        uint64         `json:"disk"`
	CanSnapshot bool           `json:"can_snapshot"`
	Snapshots   []VirtSnapshot `json:"snapshots"`
	Current     string         `json:"current,omitempty"` // the snapshot the running state was made after
}

// virtRef names a machine.
type virtRef struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	Node string `json:"node"`
}

type virtRequest struct {
	virtRef
	Action      string `json:"action"`
	Force       bool   `json:"force"` // stop although a shutdown is running
	Snapshot    string `json:"snapshot"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Memory      bool   `json:"memory"`
	First       bool   `json:"first"` // a snapshot of the present state before a rollback
	Start       bool   `json:"start"` // start after a rollback
}

// virtDriver is a hypervisor.
type virtDriver interface {
	list(ctx context.Context) (*VirtList, error)
	info(ctx context.Context, ref virtRef) (*VirtInfo, error)
	// check refuses a request that this hypervisor cannot do, before a task is made of it.
	check(req *virtRequest, what string) error
	action(ctx context.Context, req virtRequest) error
	snapshot(ctx context.Context, req virtRequest) error
	rollback(ctx context.Context, req virtRequest) error
	deleteSnapshot(ctx context.Context, req virtRequest) error
}

var virtNodeRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// virtText reports whether a name or a description of the panel is a plain line of text.
func virtText(s string, max int) bool {
	if len([]rune(s)) > max {
		return false
	}
	return !strings.ContainsFunc(s, unicode.IsControl)
}

// virtDangerous are the actions that stop or restart a machine: the panel asks before them and says so to the agent.
var virtDangerous = []string{"shutdown", "reboot", "stop", "reset"}

const (
	// virtQuick is how long a request waits for a task, so that a task that fails at once is reported at once.
	virtQuick = 4 * time.Second
	// virtLimit ends a task that never returns; virtShown is how long a failure stays in the list.
	virtLimit = 20 * time.Minute
	virtShown = 2 * time.Minute
)

type virtTasks struct {
	mu    sync.Mutex
	tasks map[string]*virtRunning
	quick time.Duration
}

type virtRunning struct {
	VirtTask
	done    bool
	endedAt time.Time
}

func newVirtTasks() *virtTasks { return &virtTasks{tasks: map[string]*virtRunning{}, quick: virtQuick} }

// start runs fn apart from the request. A machine does one thing at a time; only a forced stop may overtake a shutdown.
func (t *virtTasks) start(key, action string, overtake bool, fn func(context.Context) error) error {
	t.mu.Lock()
	if r := t.tasks[key]; r != nil && !r.done && (!overtake || r.Action != "shutdown") {
		t.mu.Unlock()
		return errBusy
	}
	r := &virtRunning{VirtTask: VirtTask{Action: action, Since: time.Now().Unix()}}
	t.tasks[key] = r
	t.mu.Unlock()

	result := make(chan error, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), virtLimit)
		defer cancel()
		err := fn(ctx)
		t.mu.Lock()
		r.done, r.endedAt = true, time.Now()
		if err != nil {
			r.Error = err.Error()
		}
		t.mu.Unlock()
		result <- err
	}()
	select {
	case err := <-result:
		t.mu.Lock()
		if t.tasks[key] == r {
			delete(t.tasks, key) // the request itself tells how it went
		}
		t.mu.Unlock()
		return err
	case <-time.After(t.quick):
		return nil
	}
}

// of returns what to show for a machine: a running task, or a failure that is still fresh.
func (t *virtTasks) of(key string) *VirtTask {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.tasks[key]
	if r == nil {
		return nil
	}
	if r.done && (r.Error == "" || time.Since(r.endedAt) > virtShown) {
		delete(t.tasks, key)
		return nil
	}
	task := r.VirtTask
	return &task
}

type virtModule struct {
	drv   virtDriver
	tasks *virtTasks
}

func newVirtModule(drv virtDriver) *virtModule {
	return &virtModule{drv: drv, tasks: newVirtTasks()}
}

// register adds the commands of the module.
func (m *virtModule) register(r *Registry) {
	r.cmds["virt.list"] = m.listCmd
	r.cmds["virt.info"] = m.infoCmd
	r.cmds["virt.action"] = m.actionCmd
	r.cmds["virt.snapshot"] = m.snapshotCmd("snapshot")
	r.cmds["virt.rollback"] = m.snapshotCmd("rollback")
	r.cmds["virt.deleteSnapshot"] = m.snapshotCmd("deleteSnapshot")
}

func (m *virtModule) listCmd(ctx context.Context, _ json.RawMessage, _ bool) (any, error) {
	l, err := m.drv.list(ctx)
	if err != nil {
		return nil, err
	}
	for i := range l.Machines {
		// what the agent itself runs wins; otherwise what the hypervisor says it is doing stays
		if task := m.tasks.of(l.Machines[i].ID); task != nil {
			l.Machines[i].Task = task
		}
	}
	return l, nil
}

func virtParse(raw json.RawMessage) (virtRequest, error) {
	var req virtRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return req, errors.New("invalid request")
	}
	if req.Kind != "vm" && req.Kind != "lxc" {
		return req, errors.New("invalid kind")
	}
	if !virtNodeRe.MatchString(req.Node) {
		return req, errors.New("invalid node")
	}
	return req, nil
}

func (m *virtModule) infoCmd(ctx context.Context, raw json.RawMessage, _ bool) (any, error) {
	req, err := virtParse(raw)
	if err != nil {
		return nil, err
	}
	if err := m.drv.check(&req, "info"); err != nil {
		return nil, err
	}
	return m.drv.info(ctx, req.virtRef)
}

func (m *virtModule) actionCmd(_ context.Context, raw json.RawMessage, dangerous bool) (any, error) {
	req, err := virtParse(raw)
	if err != nil {
		return nil, err
	}
	if err := m.drv.check(&req, "action"); err != nil {
		return nil, err
	}
	if slices.Contains(virtDangerous, req.Action) && !dangerous {
		return nil, errDangerous
	}
	err = m.tasks.start(req.ID, req.Action, req.Force && req.Action == "stop", func(ctx context.Context) error { return m.drv.action(ctx, req) })
	if err != nil {
		return nil, err
	}
	return map[string]any{"ok": true, "task": m.tasks.of(req.ID)}, nil
}

func (m *virtModule) snapshotCmd(what string) CmdFunc {
	return func(_ context.Context, raw json.RawMessage, dangerous bool) (any, error) {
		req, err := virtParse(raw)
		if err != nil {
			return nil, err
		}
		if err := m.drv.check(&req, what); err != nil {
			return nil, err
		}
		if what != "snapshot" && !dangerous {
			return nil, errDangerous
		}
		run := map[string]func(context.Context, virtRequest) error{"snapshot": m.drv.snapshot, "rollback": m.drv.rollback, "deleteSnapshot": m.drv.deleteSnapshot}[what]
		if err := m.tasks.start(req.ID, what, false, func(ctx context.Context) error { return run(ctx, req) }); err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "task": m.tasks.of(req.ID)}, nil
	}
}
