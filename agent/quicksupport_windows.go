//go:build windows

package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"syscall"

	"golang.org/x/sys/windows"
)

// QSPlatform is what a computer with Quick Support can do: the Assistant, the task manager and, when the person switched them on,
// the terminal and the files. All of it with the rights of the person who started the program: the helper of the Assistant is an
// ordinary child of the program in their session, and nothing is installed.
func QSPlatform() (map[string]CmdFunc, map[string]StreamFunc) {
	cmds := map[string]CmdFunc{
		"processes.list":   procList,
		"processes.kill":   procKill,
		"services.list":    svcList,
		"services.info":    svcInfo,
		"files.list":       filesList,
		"files.read":       filesRead,
		"files.write":      filesWrite,
		"files.mkdir":      filesMkdir,
		"files.create":     filesCreate,
		"files.delete":     filesDelete,
		"files.rename":     filesRename,
		"files.stat":       filesStat,
		"files.du":         filesDu,
		"files.copy":       transfer(false),
		"files.move":       transfer(true),
		"terminal.dropdir": termDropDirCmd,
	}
	streams := map[string]StreamFunc{
		"terminal":      termStream,
		"terminal.drop": termDropStream,
		"assistant": func(ctx context.Context, _ json.RawMessage, sio *StreamIO) error {
			return runAssistRelay(ctx, sio, "", launchOwnHelper, nil)
		},
		"files.zip":      filesZip,
		"files.compress": filesCompress,
		"files.extract":  filesExtract,
		"files.download": filesDownload,
		"files.upload":   filesUpload,
	}
	return cmds, streams
}

// execHelper is a helper that is a plain child process.
type execHelper struct {
	cmd  *exec.Cmd
	done chan struct{}
	mu   sync.Mutex
	err  error
}

func (h *execHelper) Done() <-chan struct{} { return h.done }
func (h *execHelper) Err() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.err
}
func (h *execHelper) Kill() { _ = h.cmd.Process.Kill() }

// launchOwnHelper starts the helper of the Assistant as the person who runs the program: it shows the screen of that session.
func launchOwnHelper(_ context.Context, _, addr, token string) (assistHelper, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	var session uint32
	if err := windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &session); err != nil {
		return nil, fmt.Errorf("own session: %w", err)
	}
	cmd := exec.Command(exe, "agent", "assistant-helper", "--addr", addr, "--session", strconv.FormatUint(uint64(session), 10)) //nolint:gosec // this very program
	cmd.Env = append(os.Environ(), assistTokenEnv+"="+token)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start the helper: %w", err)
	}
	h := &execHelper{cmd: cmd, done: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		var ee *exec.ExitError
		h.mu.Lock()
		if errors.As(err, &ee) && ee.ExitCode() != 1 { // 1 is the exit after a Kill
			h.err = errors.New(helperExitText(uint32(ee.ExitCode()))) //nolint:gosec // an exit code
		}
		h.mu.Unlock()
		close(h.done)
	}()
	return h, nil
}
