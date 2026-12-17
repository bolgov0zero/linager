package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"

	"github.com/bolgov0zero/linager/internal/config"
)

// The Assistant of a Mac: the screen of the person signed in at the Mac. The service runs as root outside any session,
// so a helper is started inside the session of that person; it reads the screen with ScreenCaptureKit and presses keys
// with the events of Quartz. macOS asks the person to allow both, once, in System Settings. The sign-in screen (nobody
// signed in) is not shown.

// registerAssistant adds the Assistant to a Mac. A build without cgo cannot read the screen and does not offer it.
func registerAssistant(r *Registry, cfg *config.Agent) {
	if !macAssistBuilt {
		r.modules = without(r.modules, "assistant")
		return
	}
	if cfg.Enabled("assistant") {
		r.streams["assistant"] = macAssistantStream
		r.cmds["assistant.sessions"] = macAssistSessionsCmd
		if cfg.Enabled("files") {
			r.cmds["assistant.dropdirs"] = assistDropDirsCmd
			r.streams["assistant.drop"] = assistDropStream
		}
	}
}

// consoleOwner is the person whose session is on the screen of the Mac: the owner of /dev/console. Root owns it at the
// sign-in screen.
func consoleOwner() (uid uint32, ok bool) {
	st, err := os.Stat("/dev/console")
	if err != nil {
		return 0, false
	}
	s, is := st.Sys().(*syscall.Stat_t)
	if !is || s.Uid < 500 { // accounts of people start at 501
		return 0, false
	}
	return s.Uid, true
}

// assistGraphicalMac says whether there is a screen to offer: the applications show the Assistant for the Mac then.
func assistGraphicalMac() bool {
	_, ok := consoleOwner()
	return macAssistBuilt && ok
}

func listMacAssistSessions() []AssistSession {
	uid, ok := consoleOwner()
	if !ok {
		return []AssistSession{}
	}
	return []AssistSession{{ID: uid, Type: "console", User: userName(uid), State: "active", Console: true, Screen: true}}
}

func macAssistSessionsCmd(context.Context, json.RawMessage, bool) (any, error) {
	return map[string]any{"sessions": listMacAssistSessions()}, nil
}

func macAssistantStream(ctx context.Context, params json.RawMessage, sio *StreamIO) error {
	var p struct {
		Session string `json:"session"`
	}
	_ = json.Unmarshal(params, &p)
	return runAssistRelay(ctx, sio, p.Session, launchMacHelper, nil)
}

type macHelperProc struct {
	cmd  *exec.Cmd
	done chan struct{}
	mu   sync.Mutex
	err  error
	kill bool
}

func (h *macHelperProc) Done() <-chan struct{} { return h.done }

func (h *macHelperProc) Err() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.err
}

// Kill ends the helper and what it started: they are one process group.
func (h *macHelperProc) Kill() {
	h.mu.Lock()
	h.kill = true
	h.mu.Unlock()
	if h.cmd.Process != nil {
		_ = syscall.Kill(-h.cmd.Process.Pid, syscall.SIGKILL)
	}
}

// launchMacHelper starts `linager agent assistant-helper` in the session of the person at the Mac and with their rights:
// `launchctl asuser` puts it into their session, `sudo -u` takes their account. The one-time token goes on the standard
// input, where no other process can read it.
func launchMacHelper(_ context.Context, session, addr, token string) (assistHelper, error) {
	uid, ok := consoleOwner()
	if !ok {
		return nil, errors.New("nobody is signed in at this Mac: the sign-in screen cannot be shown")
	}
	id := strconv.FormatUint(uint64(uid), 10)
	if session != "" && session != "console" && session != id {
		return nil, fmt.Errorf("no session %s", session)
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	args := []string{exe, "agent", "assistant-helper", "--addr", addr, "--session", id}
	if os.Getuid() == 0 {
		args = append([]string{"/bin/launchctl", "asuser", id, "/usr/bin/sudo", "-n", "-H", "-u", userName(uid), "--"}, args...)
	} else if int(uid) != os.Getuid() {
		return nil, errors.New("the agent can show only the session of its own account when it does not run as root")
	}
	cmd := exec.Command(args[0], args[1:]...) //nolint:gosec // our own binary and system tools
	cmd.Dir = "/"
	tail := &tailWriter{max: 400}
	cmd.Stderr = io.MultiWriter(os.Stderr, tail) // the log of the agent shows what the helper says, and so does the panel
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start the helper: %w", err)
	}
	_, _ = io.WriteString(in, token+"\n")
	_ = in.Close()
	h := &macHelperProc{cmd: cmd, done: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		h.mu.Lock()
		var ee *exec.ExitError
		if err != nil && !h.kill && errors.As(err, &ee) && ee.ExitCode() > 0 {
			msg := helperExitText(uint32(ee.ExitCode())) //nolint:gosec // a small exit code
			if t := tail.String(); t != "" {
				msg += ": " + t
			}
			h.err = errors.New(msg)
		} else if err != nil && !h.kill {
			h.err = err
		}
		h.mu.Unlock()
		close(h.done)
	}()
	return h, nil
}
