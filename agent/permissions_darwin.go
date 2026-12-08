package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// The permissions belong to the program that asks. A process started from Terminal asks in the name of Terminal, so
// both the window and the check are started by launchd itself, as a job of the session of the person at the Mac.

const (
	macWindowLabel = "app.linager.agent.permissions"
	macProbeLabel  = "app.linager.agent.probe"
	// macPendingFile in the data directory: nobody was signed in at the installation, the window is shown at the next
	// sign-in.
	macPendingFile = "permissions-pending"
)

var errNobodySignedIn = errors.New("nobody is signed in at this Mac: sign in at its screen and run the command again")

// sessionUID is the person whose session the window goes to. Root may serve the person at the screen; anybody else only
// their own session.
func sessionUID() (uint32, error) {
	uid, ok := consoleOwner()
	if !ok {
		return 0, errNobodySignedIn
	}
	if os.Getuid() != 0 && int(uid) != os.Getuid() {
		return 0, errors.New("another person is at the screen of this Mac: run with sudo")
	}
	return uid, nil
}

func selfPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, e := filepath.EvalSymlinks(exe); e == nil {
		exe = r
	}
	return exe, nil
}

// startInSession loads a one-time launchd job into the graphical session of uid. out receives what it prints.
func startInSession(ctx context.Context, uid uint32, label, dir, out string, args []string) error {
	job := launchdJob{Label: label, Args: args, Log: out}
	plist := filepath.Join(dir, label+".plist")
	if err := os.WriteFile(plist, []byte(job.plist()), 0o644); err != nil { //nolint:gosec // launchd wants a readable file
		return err
	}
	domain := "gui/" + strconv.FormatUint(uint64(uid), 10)
	_ = exec.CommandContext(ctx, "launchctl", "bootout", domain+"/"+label).Run() //nolint:gosec // fixed names; the job of the last time
	var msg []byte
	var err error
	for range 10 {
		if msg, err = exec.CommandContext(ctx, "launchctl", "bootstrap", domain, plist).CombinedOutput(); err == nil { //nolint:gosec // our own file
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
	return fmt.Errorf("launchctl bootstrap: %w: %s", err, strings.TrimSpace(string(msg)))
}

// sessionDir is a directory of one call, given to the person of the session when root made it.
func sessionDir(uid uint32) (string, error) {
	dir, err := os.MkdirTemp("/private/tmp", "linager-permissions-*")
	if err != nil {
		return "", err
	}
	if os.Getuid() == 0 {
		if err := os.Chown(dir, int(uid), -1); err != nil {
			_ = os.RemoveAll(dir)
			return "", err
		}
	}
	return dir, nil
}

// OpenPermissionsWindow shows the window of the permissions to the person at the Mac. With ifNeeded the window closes
// at once, unseen, when what the Assistant needs is already allowed.
func OpenPermissionsWindow(ctx context.Context, ifNeeded bool) error {
	if !macAssistBuilt {
		return errors.New("this build cannot read the screen")
	}
	uid, err := sessionUID()
	if err != nil {
		return err
	}
	exe, err := selfPath()
	if err != nil {
		return err
	}
	dir, err := sessionDir(uid)
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }() // launchd has read the file by the time it answers
	args := []string{exe, "agent", "permissions-window"}
	if ifNeeded {
		args = append(args, "--if-needed")
	}
	return startInSession(ctx, uid, macWindowLabel, dir, "", args)
}

// CheckPermissions asks, in the name of the agent, what the system allows it.
func CheckPermissions(ctx context.Context) (MacPermissions, error) {
	var none MacPermissions
	if !macAssistBuilt {
		return none, errors.New("this build cannot read the screen")
	}
	uid, err := sessionUID()
	if err != nil {
		return none, err
	}
	exe, err := selfPath()
	if err != nil {
		return none, err
	}
	dir, err := sessionDir(uid)
	if err != nil {
		return none, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	out := filepath.Join(dir, "state")
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if err := startInSession(ctx, uid, macProbeLabel, dir, out, []string{exe, "agent", "permissions-probe"}); err != nil {
		return none, err
	}
	defer func() {
		_ = exec.Command("launchctl", "bootout", "gui/"+strconv.FormatUint(uint64(uid), 10)+"/"+macProbeLabel).Run() //nolint:gosec // fixed names
	}()
	for {
		if b, err := os.ReadFile(out); err == nil { //nolint:gosec // our own file
			if p, err := parsePermissions(string(b)); err == nil {
				return p, nil
			}
		}
		select {
		case <-ctx.Done():
			return none, errors.New("the check of the permissions did not answer")
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// fullDiskAccess has no question of its own in the system: a file that only it opens tells.
func fullDiskAccess() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	f, err := os.Open(filepath.Join(home, "Library/Application Support/com.apple.TCC/TCC.db")) //nolint:gosec // opened and closed, never read
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

// RunPermissionsProbe is `linager agent permissions-probe`: it prints the state as one line of JSON. With request
// "screen" or "input" it asks the system first, which also puts linager into the list of the settings.
func RunPermissionsProbe(request string) error {
	p := MacPermissions{Screen: screenAllowed(request == "screen"), Input: inputAllowed(request == "input"), Disk: fullDiskAccess()}
	return json.NewEncoder(os.Stdout).Encode(p)
}

// watchPendingPermissions shows the window at the first sign-in when nobody was at the Mac during the installation.
func watchPendingPermissions(ctx context.Context, dataDir string, log *slog.Logger) {
	flag := filepath.Join(dataDir, macPendingFile)
	if _, err := os.Stat(flag); err != nil || !macAssistBuilt {
		return
	}
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		if _, ok := consoleOwner(); ok {
			// the desktop of a person who has just signed in takes a while to be ready
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
			err := OpenPermissionsWindow(ctx, true)
			if err == nil {
				_ = os.Remove(flag)
				return
			}
			if log != nil {
				log.Warn("could not show the window of the permissions", "err", err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
