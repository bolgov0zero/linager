//go:build windows

package agent

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"

	"github.com/bolgov0zero/linager/internal/qsfile"
)

// How the program of Quick Support runs: one process with the rights it was started with. Nothing is installed and nothing is
// asked of Windows. It connects only after the person pressed the start button, with the switch as they left it.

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
func RunQSProgram(version string) error {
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
	log, closeLog := qsLog(filepath.Join(os.TempDir(), "linager-quicksupport.log"))
	defer closeLog()
	slog.SetDefault(log)

	win := NewQSWindow()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		var files bool
		select {
		case files = <-win.Start:
		case <-ctx.Done():
			return
		}
		cmds, streams := QSPlatform()
		err := RunQS(ctx, QSOptions{Config: cfg, Version: version, User: sessionUser(ownSession()), Session: ownSession(), FilesTerminal: files,
			UI: win, Disconnect: win.Disconnect, Cmds: cmds, Streams: streams, Log: log})
		switch {
		case errors.Is(err, ErrRevoked):
			win.Revoked()
		case err != nil:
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
