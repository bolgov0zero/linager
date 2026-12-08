package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// The modules of a Mac: services of launchd, processes, the journal, software updates and the reboot.

// ---- services ----

const macDaemonDir = "/Library/LaunchDaemons"

func launchctl(ctx context.Context, args ...string) (string, error) {
	out, err := exec.CommandContext(ctx, "launchctl", args...).CombinedOutput() //nolint:gosec // the arguments are validated by the callers
	return string(out), err
}

// plistLabel reads the label of a property list of launchd (the file may be XML or binary).
func plistLabel(ctx context.Context, path string) string {
	out, err := exec.CommandContext(ctx, "plutil", "-extract", "Label", "raw", "-o", "-", "--", path).Output() //nolint:gosec // a file of a launchd directory
	if err != nil {
		return ""
	}
	l := strings.TrimSpace(string(out))
	if !macLabelRe.MatchString(l) {
		return ""
	}
	return l
}

var plistLabels = struct {
	sync.Mutex
	m map[string]struct {
		mod   time.Time
		label string
	}
}{m: map[string]struct {
	mod   time.Time
	label string
}{}}

// ownDaemons maps the label of every daemon that a program installed to its file.
func ownDaemons(ctx context.Context) map[string]string {
	files, _ := filepath.Glob(macDaemonDir + "/*.plist")
	out := map[string]string{}
	plistLabels.Lock()
	defer plistLabels.Unlock()
	for _, f := range files {
		st, err := os.Stat(f)
		if err != nil {
			continue
		}
		c := plistLabels.m[f]
		if c.label == "" || !c.mod.Equal(st.ModTime()) {
			c.label, c.mod = plistLabel(ctx, f), st.ModTime()
			plistLabels.m[f] = c
		}
		if c.label != "" && c.label != macRollbackLabel {
			out[c.label] = f
		}
	}
	return out
}

func macServiceUnits(ctx context.Context) ([]Unit, error) {
	list, err := launchctl(ctx, "list")
	if err != nil {
		return nil, errors.New("launchctl list failed")
	}
	disabled, _ := launchctl(ctx, "print-disabled", "system")
	return macUnits(parseLaunchctlList(list), parseLaunchctlDisabled(disabled), ownDaemons(ctx)), nil
}

func macSvcList(ctx context.Context, _ json.RawMessage, _ bool) (any, error) {
	units, err := macServiceUnits(ctx)
	if err != nil {
		return nil, err
	}
	return map[string]any{"services": units}, nil
}

// daemonFile finds the property list of a job that is not loaded.
func daemonFile(ctx context.Context, label string) string {
	if f := ownDaemons(ctx)[label]; f != "" {
		return f
	}
	f := "/System/Library/LaunchDaemons/" + label + ".plist"
	if _, err := os.Stat(f); err == nil {
		return f
	}
	return ""
}

func macSvcAction(ctx context.Context, raw json.RawMessage, dangerous bool) (any, error) {
	var p struct{ Unit, Action string }
	if err := json.Unmarshal(raw, &p); err != nil || !macLabelRe.MatchString(p.Unit) || !svcVerbs[p.Action] {
		return nil, errors.New("invalid unit or action")
	}
	if IsDangerousMacService(p.Unit, p.Action) && !dangerous {
		return nil, errDangerous
	}
	target := "system/" + p.Unit
	_, perr := launchctl(ctx, "print", target)
	loaded := perr == nil
	var args []string
	switch p.Action {
	case "enable", "disable":
		args = []string{p.Action, target}
	case "stop":
		if !loaded {
			return map[string]bool{"ok": true}, nil
		}
		args = []string{"bootout", target}
	default: // start, restart
		switch {
		case !loaded:
			f := daemonFile(ctx, p.Unit)
			if f == "" {
				return nil, errors.New("the file of this service was not found")
			}
			args = []string{"bootstrap", "system", f}
		case p.Action == "restart":
			args = []string{"kickstart", "-k", target}
		default:
			args = []string{"kickstart", target}
		}
	}
	if p.Unit == macServiceLabel && (p.Action == "stop" || p.Action == "restart") {
		// this process is the service: the request goes from a session of its own after the answer is sent
		cmd := exec.Command("/bin/sh", "-c", `sleep 2; exec launchctl "$@"`, "sh") //nolint:gosec // fixed script
		cmd.Args = append(cmd.Args, args...)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		go func() { _ = cmd.Wait() }()
		return map[string]bool{"ok": true}, nil
	}
	if out, err := launchctl(ctx, args...); err != nil {
		return nil, errors.New(lastLine(out, "launchctl failed"))
	}
	return map[string]bool{"ok": true}, nil
}

func macSvcInfo(ctx context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct{ Unit string }
	if err := json.Unmarshal(raw, &p); err != nil || !macLabelRe.MatchString(p.Unit) {
		return nil, errors.New("invalid unit")
	}
	var info UnitInfo
	out, err := launchctl(ctx, "print", "system/"+p.Unit)
	if err != nil {
		return info, nil // not loaded: nothing is known
	}
	_, info.PID = launchdState(out)
	if info.PID <= 0 {
		return info, nil
	}
	cmd := exec.CommandContext(ctx, "ps", "-o", "rss=,lstart=", "-p", strconv.Itoa(info.PID)) //nolint:gosec // a number
	cmd.Env = append(os.Environ(), "TZ=UTC", "LC_ALL=C")
	if b, err := cmd.Output(); err == nil {
		info.Memory, info.Since = parsePSStart(string(b))
	}
	return info, nil
}

// ---- processes ----

func macProcList(ctx context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct {
		Sort string
		N    int
	}
	_ = json.Unmarshal(raw, &p)
	p.N = clampProcRows(p.N)
	cmd := exec.CommandContext(ctx, "ps", "-axww", "-o", "pid=,uid=,pcpu=,rss=,state=,command=")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New("ps failed")
	}
	list := parsePS(string(out), memTotal(), userName)
	sortProcesses(list, p.Sort)
	total := len(list)
	if len(list) > p.N {
		list = list[:p.N]
	}
	return map[string]any{"processes": list, "total": total}, nil
}

// ---- journal ----

// macLogHistory is how far back the first lines of the journal go.
const macLogHistory = "5m"

// lastLines keeps the last n lines of what is written to it.
type lastLines struct {
	n     int
	rest  []byte
	lines [][]byte
}

func (l *lastLines) Write(p []byte) (int, error) {
	data := append(l.rest, p...)
	for {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			break
		}
		l.lines = append(l.lines, append([]byte(nil), data[:i+1]...))
		if len(l.lines) > l.n {
			l.lines = l.lines[1:]
		}
		data = data[i+1:]
	}
	l.rest = append([]byte(nil), data[:min(len(data), 64<<10)]...)
	return len(p), nil
}

// macLogsStream shows the end of the unified log and then follows it.
func macLogsStream(ctx context.Context, raw json.RawMessage, sio *StreamIO) error {
	var p logParams
	_ = json.Unmarshal(raw, &p)
	n := p.Lines
	if n < 0 || n > 1000 {
		n = 200
	}
	unit := ""
	if p.Unit != "" && logUnitRe.MatchString(p.Unit) {
		unit = p.Unit
	}
	pred := macLogPredicate(unit, p.Priority, p.Kernel == "1")
	args := func(first ...string) []string {
		a := append(first, "--style", "compact")
		if pred != "" {
			a = append(a, "--predicate", pred)
		}
		return a
	}
	if n > 0 {
		sctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		tail := &lastLines{n: n}
		cmd := exec.CommandContext(sctx, "log", args("show", "--last", macLogHistory)...) //nolint:gosec // the predicate is made of checked values
		cmd.Stdout = tail
		_ = cmd.Run()
		cancel()
		for _, line := range tail.lines {
			if err := sio.Out(line); err != nil {
				return err
			}
		}
	}
	return pipeCommand(exec.CommandContext(ctx, "log", args("stream")...), sio) //nolint:gosec // see above
}

// ---- software updates ----

const (
	macUpdateEvery   = 6 * time.Hour
	macUpdateTimeout = 150 * time.Second
	macUpdateFresh   = 5 * time.Minute
)

type macUpdateCache struct {
	mu   sync.Mutex
	at   time.Time
	list []MacUpdate
}

var macUpdates = &macUpdateCache{}

// get returns what Software Update offers; the answer of Apple is kept for a few minutes. One question at a time.
func (c *macUpdateCache) get(ctx context.Context, force bool) ([]MacUpdate, time.Time, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.list != nil && (time.Since(c.at) < time.Minute || (!force && time.Since(c.at) < macUpdateFresh)) {
		return c.list, c.at, nil
	}
	cmd := exec.CommandContext(ctx, "softwareupdate", "--list")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, time.Time{}, errors.New("softwareupdate: " + lastLine(string(out), err.Error()))
	}
	c.list, c.at = parseSoftwareUpdate(string(out)), time.Now()
	return c.list, c.at, nil
}

// macUpdateListCmd is "macupdate.list". The agent only lists: macOS asks for the password of the owner of the disk
// before it installs an update, so that is done at the Mac.
func macUpdateListCmd(ctx context.Context, raw json.RawMessage, _ bool) (any, error) {
	var p struct {
		Force bool `json:"force"`
	}
	_ = json.Unmarshal(raw, &p)
	ctx, cancel := context.WithTimeout(ctx, macUpdateTimeout)
	defer cancel()
	list, at, err := macUpdates.get(ctx, p.Force)
	if err != nil {
		return nil, err
	}
	return map[string]any{"updates": list, "checked": at.Unix()}, nil
}

// ---- reboot ----

// macReboot restarts the Mac a moment after answering. It is always a dangerous action.
func macReboot(_ context.Context, _ json.RawMessage, dangerous bool) (any, error) {
	if !dangerous {
		return nil, errDangerous
	}
	go func() {
		time.Sleep(2 * time.Second) // let the result reach the server first
		_ = exec.Command("/sbin/shutdown", "-r", "now").Run()
	}()
	return map[string]bool{"ok": true}, nil
}
