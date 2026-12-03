//go:build windows

package agent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"github.com/bolgov0zero/linager/internal/qsfile"
)

// How the program of Quick Support runs. It asks for the rights of an administrator. With them it puts a copy of itself into
// a folder of Program Files that only administrators open, starts it as a temporary service (SYSTEM, which can show the lock
// screen and the questions of UAC to an operator) and stays as the window. Without them (the person said no) it does all in
// one process with the rights of the person. Closing the window ends the service and removes the copy.

const (
	qsElevatedArg = "--elevated"
	qsIPCName     = "ipc.json"
	qsExeName     = "Linager_QS.exe"
)

type qsIPC struct {
	Addr    string `json:"addr"`
	Token   string `json:"token"`
	Session uint32 `json:"session"`
	User    string `json:"user"`
}

func qsLog(path string) (*slog.Logger, func()) {
	if f, err := OpenLog(path); err == nil {
		return slog.New(slog.NewTextHandler(f, nil)), func() { _ = f.Close() }
	}
	return slog.New(slog.DiscardHandler), func() {}
}

func ownSession() uint32 {
	var s uint32
	_ = windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &s)
	return s
}

// RunQSProgram is the program a person starts.
func RunQSProgram(version string, args []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cfg, err := qsfile.Read(exe)
	if err != nil {
		text := qsStrings(noticeLang(noticeUILanguage())).Broken
		_, _ = windows.MessageBox(0, windows.StringToUTF16Ptr(text), windows.StringToUTF16Ptr("Linager_QS"), windows.MB_ICONERROR)
		return err
	}
	elevated := windows.GetCurrentProcessToken().IsElevated()
	asked := len(args) > 0 && args[0] == qsElevatedArg
	if !elevated && !asked {
		// the question of Windows; a "no" leaves the program running with the rights of the person
		err := windows.ShellExecute(0, windows.StringToUTF16Ptr("runas"), windows.StringToUTF16Ptr(exe), windows.StringToUTF16Ptr(qsElevatedArg), nil, windows.SW_SHOWNORMAL)
		if err == nil {
			return nil
		}
	}
	log, closeLog := qsLog(filepath.Join(os.TempDir(), "linager-quicksupport.log"))
	defer closeLog()
	slog.SetDefault(log)

	win := NewQSWindow(!elevated)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		if elevated {
			err := runQSWithService(ctx, win, log)
			if err == nil || errors.Is(err, ErrRevoked) {
				if errors.Is(err, ErrRevoked) {
					win.Revoked()
				}
				return
			}
			log.Warn("the temporary service did not work, going on without it", "err", err)
		}
		cmds, streams := QSPlatform(false)
		err := RunQS(ctx, QSOptions{Config: cfg, Version: version, User: sessionUser(ownSession()), Elevated: elevated, Session: ownSession(),
			UI: win, Disconnect: win.Disconnect, Cmds: cmds, Streams: streams, Log: log})
		if errors.Is(err, ErrRevoked) {
			win.Revoked()
		} else if err != nil {
			log.Error("quick support stopped", "err", err)
		}
	}()
	win.Run()
	cancel()
	select {
	case <-done:
	case <-time.After(20 * time.Second):
	}
	return nil
}

func qsToken() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func qsBaseDir() (string, error) {
	pf, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return "", err
	}
	return filepath.Join(pf, "Linager Quick Support"), nil
}

// cleanQSLeftovers removes the folders of earlier runs that could not remove themselves (a crash, a power cut). A folder in
// use stays: its executable cannot be deleted.
func cleanQSLeftovers(base string) {
	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}
	for _, e := range entries {
		dir := filepath.Join(base, e.Name())
		if err := os.Remove(filepath.Join(dir, qsExeName)); err != nil && !os.IsNotExist(err) {
			continue
		}
		_ = os.RemoveAll(dir)
	}
}

func qsCopyProgram(from, to string) error {
	in, err := os.Open(from) //nolint:gosec // this very program
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700) //nolint:gosec // inside a folder of administrators
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}

// runQSWithService runs the window side: it makes the temporary service and relays what it says. nil: the program is closing.
func runQSWithService(ctx context.Context, win *QSWindow, log *slog.Logger) error {
	base, err := qsBaseDir()
	if err != nil {
		return err
	}
	cleanQSLeftovers(base)
	id, err := qsToken()
	if err != nil {
		return err
	}
	dir := filepath.Join(base, id[:12])
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	defer func() {
		for range 20 { // the executable is free a moment after the service stopped
			if os.RemoveAll(dir) == nil {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		_ = os.Remove(base) // only when empty
	}()
	if err := secureDir(dir); err != nil {
		return fmt.Errorf("close the folder: %w", err)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	copied := filepath.Join(dir, qsExeName)
	if err := qsCopyProgram(exe, copied); err != nil {
		return fmt.Errorf("copy the program: %w", err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer func() { _ = ln.Close() }()
	token, err := qsToken()
	if err != nil {
		return err
	}
	ipc, _ := json.Marshal(qsIPC{Addr: ln.Addr().String(), Token: token, Session: ownSession(), User: sessionUser(ownSession())})
	if err := os.WriteFile(filepath.Join(dir, qsIPCName), ipc, 0o600); err != nil {
		return err
	}
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("service manager: %w", err)
	}
	defer func() { _ = m.Disconnect() }()
	s, err := m.CreateService("LinagerQS-"+id[:12], copied, mgr.Config{StartType: mgr.StartManual, DisplayName: "Linager Quick Support (temporary)",
		Description: "Exists while the Quick Support window is open."}, "service", dir)
	if err != nil {
		return fmt.Errorf("create the service: %w", err)
	}
	defer func() { _ = s.Close() }()
	startErr := s.Start()
	// marked for deletion at once: Windows removes it when it stops, whatever happens to this process
	if err := s.Delete(); err != nil {
		log.Warn("cannot mark the service for deletion", "err", err)
	}
	if startErr != nil {
		return fmt.Errorf("start the service: %w", startErr)
	}
	defer func() {
		_, _ = s.Control(svc.Stop)
		for range 40 {
			if st, err := s.Query(); err != nil || st.State == svc.Stopped {
				return
			}
			time.Sleep(250 * time.Millisecond)
		}
	}()
	deadline := time.Now().Add(20 * time.Second)
	for {
		if t, ok := ln.(*net.TCPListener); ok {
			_ = t.SetDeadline(deadline)
		}
		conn, err := ln.Accept()
		if err != nil {
			return fmt.Errorf("the service did not call: %w", err)
		}
		_ = conn.SetReadDeadline(deadline)
		err = RelayQSWindow(ctx, &qsConn{Conn: conn}, token, win, win.Disconnect)
		_ = conn.Close()
		switch {
		case errors.Is(err, ErrQSToken):
			continue
		case ctx.Err() != nil:
			return nil
		}
		return err
	}
}

// qsConn drops the deadline of the greeting once something was read: the talk after it may be silent for long.
type qsConn struct {
	net.Conn
	cleared bool
}

func (c *qsConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if !c.cleared && n > 0 && strings.Contains(string(p[:n]), "\n") {
		c.cleared = true
		_ = c.SetReadDeadline(time.Time{})
	}
	return n, err
}

// RunQSService is the temporary service (`<program> service <folder>`).
func RunQSService(version, dir string) error {
	log, closeLog := qsLog(filepath.Join(os.Getenv("SystemRoot"), "Temp", "linager-quicksupport-service.log"))
	defer closeLog()
	slog.SetDefault(log)
	return RunService(func(ctx context.Context) error {
		b, err := os.ReadFile(filepath.Join(dir, qsIPCName)) //nolint:gosec // written by the window into a folder of administrators
		if err != nil {
			log.Error("no way to the window", "err", err)
			return err
		}
		_ = os.Remove(filepath.Join(dir, qsIPCName))
		var ipc qsIPC
		if err := json.Unmarshal(b, &ipc); err != nil {
			return err
		}
		exe, err := os.Executable()
		if err != nil {
			return err
		}
		cfg, err := qsfile.Read(exe)
		if err != nil {
			return err
		}
		conn, err := net.DialTimeout("tcp", ipc.Addr, 10*time.Second)
		if err != nil {
			return err
		}
		defer func() { _ = conn.Close() }()
		// should the machine restart with the folder still there, Windows removes the files
		for _, p := range []string{exe, dir} {
			if ptr, perr := windows.UTF16PtrFromString(p); perr == nil {
				_ = windows.MoveFileEx(ptr, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
			}
		}
		cmds, streams := QSPlatform(true)
		err = ServeQSOverPipe(ctx, conn, ipc.Token, QSOptions{Config: cfg, Version: version, User: ipc.User, Elevated: true, Session: ipc.Session,
			Cmds: cmds, Streams: streams, Log: log})
		if err != nil && !errors.Is(err, ErrRevoked) {
			log.Error("quick support stopped", "err", err)
		}
		return nil
	})
}
