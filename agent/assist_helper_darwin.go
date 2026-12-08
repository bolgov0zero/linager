//go:build darwin && cgo

package agent

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
)

// RunAssistHelper is `linager agent assistant-helper` on a Mac: it runs as the person at the Mac, calls the agent back
// on the loopback with the token read from its standard input, and serves the screen until the stream ends. The return
// value is the exit code.
func RunAssistHelper(ctx context.Context, addr string, session int) (int, error) {
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	token := strings.TrimSpace(line)
	host, _, err := net.SplitHostPort(addr)
	if err != nil || host != "127.0.0.1" || len(token) != 64 {
		return helperExitConnect, errors.New("bad address or token")
	}
	conn, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return helperExitConnect, err
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.Write([]byte(token)); err != nil {
		return helperExitConnect, err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	screen, err := newMacScreen()
	if err != nil {
		_ = assist.WriteJSON(conn, assist.TypeEnd, assist.End{Reason: err.Error()})
		return helperExitScreen, err
	}
	// the display is woken and does not go to sleep while somebody looks at it
	pid := strconv.Itoa(os.Getpid())
	_ = exec.Command("/usr/bin/caffeinate", "-u", "-t", "2").Start()
	awake := exec.Command("/usr/bin/caffeinate", "-d", "-i", "-w", pid) //nolint:gosec // our own process number
	if awake.Start() == nil {
		defer func() { _ = awake.Process.Kill() }()
	}
	info := assist.Hello{Session: session, User: os.Getenv("USER"), Platform: "mac", NoInput: !screen.canInput()}
	if info.NoInput {
		log.Warn("the Accessibility permission is not given: the screen can be watched only")
	}
	if err := runAssistLoop(ctx, conn, screen, info, log); err != nil {
		return helperExitLoop, err
	}
	return 0, nil
}
