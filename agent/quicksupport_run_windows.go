//go:build windows

package agent

import (
	"context"
	"crypto/ed25519"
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

// How the program of Quick Support runs. It starts with the rights of the person, in one process, and offers "full access".
// That button asks Windows for the rights of an administrator and starts the program again with them; the new copy takes
// the identity of the old one (and the yes of the person to the operator who is connected), so for the server it is the same
// computer. With the rights it puts a copy of itself into a folder of Program Files that only administrators open, starts it
// as a temporary service (SYSTEM, which can show the lock screen and the questions of UAC to an operator) and stays as the
// window. Closing the window ends the service and removes the copy.

// qsHandover is what the program leaves for its copy with the rights of an administrator, in a file the copy removes.
type qsHandover struct {
	Seed     []byte      `json:"seed"`
	Approved *QSOperator `json:"approved,omitempty"`
	Expires  int64       `json:"expires"`
}

func writeHandover(key ed25519.PrivateKey, approved *QSOperator) (string, error) {
	b, err := json.Marshal(qsHandover{Seed: key.Seed(), Approved: approved, Expires: time.Now().Add(2 * time.Minute).Unix()})
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp("", "linager-qs-*.json")
	if err != nil {
		return "", err
	}
	_, err = f.Write(b)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// readHandover takes what the program left and removes the file; ok is false when there is nothing of use.
func readHandover(path string) (qsHandover, bool) {
	var h qsHandover
	b, err := os.ReadFile(path) //nolint:gosec // the path the program before this one gave
	if err != nil {
		return h, false
	}
	_ = os.Remove(path)
	if json.Unmarshal(b, &h) != nil || len(h.Seed) != ed25519.SeedSize || time.Now().Unix() > h.Expires {
		return qsHandover{}, false
	}
	return h, true
}

const (
	qsElevatedArg = "--elevated"
	qsHandoverArg = "--handover"
	qsIPCName     = "ipc.json"
	qsExeName     = "Linager_QS.exe"
)

type qsIPC struct {
	Addr     string      `json:"addr"`
	Token    string      `json:"token"`
	Session  uint32      `json:"session"`
	User     string      `json:"user"`
	Seed     []byte      `json:"seed"`
	Approved *QSOperator `json:"approved,omitempty"`
}

// qsLog appends to a log in a folder that is NOT ours: the temporary folder of the person, the folder of the program. It
// must not use OpenLog, which gives the whole folder of the log to SYSTEM and the administrators: that is right for the folder
// of the agent and ruins any other one (the betas 1 to 4 of 1.12.0 took the temporary folder from its owner this way).
func qsLog(path string) (*slog.Logger, func()) {
	if st, err := os.Stat(path); err == nil && st.Size() > 1<<20 {
		_ = os.Remove(path)
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) //nolint:gosec // our own log file
	if err != nil {
		return slog.New(slog.DiscardHandler), func() {}
	}
	return slog.New(slog.NewTextHandler(f, nil)), func() { _ = f.Close() }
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
	log, closeLog := qsLog(filepath.Join(os.TempDir(), "linager-quicksupport.log"))
	defer closeLog()
	slog.SetDefault(log)

	var key ed25519.PrivateKey
	var approved *QSOperator
	for i := 0; i+1 < len(args); i++ {
		if args[i] == qsHandoverArg {
			if h, ok := readHandover(args[i+1]); ok {
				key, approved = ed25519.NewKeyFromSeed(h.Seed), h.Approved
			} else {
				log.Warn("nothing to take over from the program before this one")
			}
		}
	}
	if key == nil {
		if _, key, err = ed25519.GenerateKey(rand.Reader); err != nil {
			return err
		}
	}

	win := NewQSWindow(!elevated)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	elevate := make(chan struct{})
	handed := false // only the thread of the window reads and writes it
	win.OnFullAccess = func(owner uintptr) error {
		if elevated || handed {
			return nil
		}
		path, err := writeHandover(key, win.Current())
		if err != nil {
			log.Error("cannot hand over to a copy with more rights", "err", err)
			return err
		}
		// the question of Windows: it returns when the person answered, and an error is a "no" or a reason it could not ask
		params := qsElevatedArg + " " + qsHandoverArg + ` "` + path + `"`
		log.Info("asking Windows for the rights of an administrator")
		if err := windows.ShellExecute(windows.Handle(owner), windows.StringToUTF16Ptr("runas"), windows.StringToUTF16Ptr(exe),
			windows.StringToUTF16Ptr(params), nil, windows.SW_SHOWNORMAL); err != nil {
			log.Warn("full access was not given", "err", err)
			_ = os.Remove(path)
			return err
		}
		handed = true
		close(elevate) // the server is told, so that the record waits for the copy
		go func() {
			select {
			case <-done:
			case <-time.After(5 * time.Second):
			}
			win.Close()
		}()
		return nil
	}
	go func() {
		defer close(done)
		if elevated {
			err := runQSWithService(ctx, win, log, key, approved)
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
			UI: win, Disconnect: win.Disconnect, Cmds: cmds, Streams: streams, Log: log, Key: key, Approved: approved, Elevate: elevate})
		switch {
		case errors.Is(err, ErrRevoked):
			win.Revoked()
		case err != nil && !errors.Is(err, ErrQSHandover):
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

const qsServicePrefix = "LinagerQS-"

// deleteQSService takes the record of a temporary service out of Windows: at once when it has stopped, or as soon as it does.
func deleteQSService(name string) {
	m, err := mgr.Connect()
	if err != nil {
		return
	}
	defer func() { _ = m.Disconnect() }()
	s, err := m.OpenService(name)
	if err != nil {
		return // gone already
	}
	defer func() { _ = s.Close() }()
	_ = s.Delete()
}

// cleanQSServices removes the records of services whose folder under base is gone: what a power cut left behind. A service
// of a program that is running keeps its folder, so it is not touched.
func cleanQSServices(base string) {
	m, err := mgr.Connect()
	if err != nil {
		return
	}
	names, err := m.ListServices()
	_ = m.Disconnect()
	if err != nil {
		return
	}
	for _, name := range names {
		id, ok := strings.CutPrefix(name, qsServicePrefix)
		if !ok || id == "" || strings.ContainsAny(id, `\/.`) {
			continue
		}
		if _, err := os.Stat(filepath.Join(base, id)); os.IsNotExist(err) {
			deleteQSService(name)
		}
	}
}

// cleanQSLeftovers removes the folders of earlier runs that could not remove themselves (a crash, a power cut). A folder in
// use stays: its executable cannot be deleted.
func cleanQSLeftovers(base string) {
	entries, err := os.ReadDir(base)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue // the log of the service
		}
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
func runQSWithService(ctx context.Context, win *QSWindow, log *slog.Logger, key ed25519.PrivateKey, approved *QSOperator) error {
	base, err := qsBaseDir()
	if err != nil {
		return err
	}
	cleanQSLeftovers(base)
	cleanQSServices(base)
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
	ipc, _ := json.Marshal(qsIPC{Addr: ln.Addr().String(), Token: token, Session: ownSession(), User: sessionUser(ownSession()),
		Seed: key.Seed(), Approved: approved})
	if err := os.WriteFile(filepath.Join(dir, qsIPCName), ipc, 0o600); err != nil {
		return err
	}
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("service manager: %w", err)
	}
	defer func() { _ = m.Disconnect() }()
	name := qsServicePrefix + id[:12]
	s, err := m.CreateService(name, copied, mgr.Config{StartType: mgr.StartManual, DisplayName: "Linager Quick Support (temporary)",
		Description: "Exists while the Quick Support window is open."}, "service", dir)
	if err != nil {
		return fmt.Errorf("create the service: %w", err)
	}
	defer func() { _ = s.Close() }()
	// The service is removed on the way out, here and by itself (a window that was killed): a service that marks itself for
	// deletion right after its start is what malware does, and antivirus programs watch for it.
	defer func() {
		if err := s.Delete(); err != nil {
			log.Info("the service is removed already", "err", err)
		}
	}()
	if err := s.Start(); err != nil {
		return fmt.Errorf("start the service: %w", err)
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
	// beside the folder of this run, where only administrators write: it stays when that folder is removed
	log, closeLog := qsLog(filepath.Join(filepath.Dir(dir), "service.log"))
	defer closeLog()
	slog.SetDefault(log)
	return RunService(func(ctx context.Context) error {
		// whatever ends the service, the window closing or going away, its record goes with it
		defer deleteQSService(qsServicePrefix + filepath.Base(dir))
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
		o := QSOptions{Config: cfg, Version: version, User: ipc.User, Elevated: true, Session: ipc.Session, Cmds: cmds, Streams: streams, Log: log,
			Approved: ipc.Approved}
		if len(ipc.Seed) == ed25519.SeedSize {
			o.Key = ed25519.NewKeyFromSeed(ipc.Seed)
		}
		err = ServeQSOverPipe(ctx, conn, ipc.Token, o)
		if err != nil && !errors.Is(err, ErrRevoked) {
			log.Error("quick support stopped", "err", err)
		}
		return nil
	})
}
