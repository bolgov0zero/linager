package agent

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/bolgov0zero/linager/internal/config"
)

// MacInstall is what `linager agent install` needs on a Mac.
type MacInstall struct {
	Server      string // host:port of the server's agent port
	Fingerprint string // of the server certificate; empty: Confirm is asked about the one the server presents
	Confirm     func(fingerprint string) bool
	JoinToken   string // secret of an install link
	DataDir     string
	Force       bool
	// AgentVersion is the version being installed.
	AgentVersion string
	Say          func(string)
}

// macBinary is where the agent is installed: /usr/local is the place of programs that are not part of the system.
const macBinary = "/usr/local/bin/linager"

// InstallMac puts the running binary in place, pairs the Mac with the server and loads the launchd service.
func InstallMac(ctx context.Context, o MacInstall) error {
	if os.Getuid() != 0 {
		return errors.New("run with sudo")
	}
	host, port, err := net.SplitHostPort(o.Server)
	if err != nil || host == "" || port == "" {
		return errors.New("the server must be given as host:port")
	}
	if _, err := os.Stat(filepath.Join(o.DataDir, stateFile)); err == nil && !o.Force {
		return fmt.Errorf("this Mac is already paired (%s); remove it first with `sudo linager agent uninstall --purge` or add --force", o.DataDir)
	}
	// a service that runs now would use the files that are about to change
	_ = exec.Command("launchctl", "bootout", "system/"+macServiceLabel).Run()
	if o.Force {
		for _, f := range []string{certFile, stateFile, keyFile} {
			_ = os.Remove(filepath.Join(o.DataDir, f))
		}
	}

	o.Say("Installing " + macBinary)
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if r, e := filepath.EvalSymlinks(exe); e == nil {
		exe = r
	}
	if exe != macBinary {
		if err := os.MkdirAll(filepath.Dir(macBinary), 0o755); err != nil { //nolint:gosec // a directory of programs
			return err
		}
		if err := copyExecutable(exe, macBinary); err != nil {
			return err
		}
	}
	if err := writeMacConfig(DefaultConfigPath); err != nil {
		return err
	}

	o.Say("Pairing with " + o.Server)
	if err := os.MkdirAll(o.DataDir, 0o700); err != nil {
		return err
	}
	err = Enroll(ctx, EnrollOptions{
		Server: o.Server, Fingerprint: o.Fingerprint, DataDir: o.DataDir, AgentVersion: o.AgentVersion, JoinToken: o.JoinToken,
		Confirm: o.Confirm,
		Show: func(key, code, fp string) {
			o.Say(fmt.Sprintf("\nKey:         %s\nCheck code:  %s\nFingerprint: %s\n\nIf the application asks, enter the key and make sure the check code matches. Waiting...", key, code, fp))
		},
	})
	if err != nil {
		return err
	}

	o.Say("Starting the service")
	if err := os.MkdirAll(macLogDir, 0o755); err != nil { //nolint:gosec // the log directory of the system
		return err
	}
	// the log is turned over by the system: five files of at most 10 MB
	rotate := "# logfilename  [owner:group]  mode count size(KB) when flags\n" + macLogDir + "/agent.log  root:wheel  640  5  10240  *  J\n"
	if err := os.MkdirAll(filepath.Dir(macNewsyslog), 0o755); err == nil { //nolint:gosec // a directory of the system
		_ = os.WriteFile(macNewsyslog, []byte(rotate), 0o644) //nolint:gosec // newsyslog wants a readable file
	}
	if err := loadMacService(ctx, o.DataDir); err != nil {
		return err
	}
	showPermissions(ctx, o)
	return nil
}

// showPermissions leads the person at the Mac through the permissions of the Assistant, now or at the next sign-in.
// Nothing here fails the installation: the agent runs already.
func showPermissions(ctx context.Context, o MacInstall) {
	cfg, err := config.LoadAgent(DefaultConfigPath)
	if !macAssistBuilt || (err == nil && !cfg.Enabled("assistant")) {
		return
	}
	// the window is opened by the installed program: the permissions are given to it, not to the downloaded copy
	if _, ok := consoleOwner(); ok {
		out, err := exec.CommandContext(ctx, macBinary, "agent", "permissions", "--if-needed", "--quiet").CombinedOutput()
		if err == nil {
			o.Say("A window on the screen of this Mac leads through the permissions for the screen. Later: linager agent permissions")
			return
		}
		o.Say("The window of the permissions could not be opened: " + strings.TrimSpace(string(out)))
	}
	if err := os.WriteFile(filepath.Join(o.DataDir, macPendingFile), nil, 0o600); err == nil {
		o.Say("The window of the permissions will be shown at the next sign-in. It can be opened with: linager agent permissions")
	}
}

func loadMacService(ctx context.Context, dataDir string) error {
	job := launchdJob{Label: macServiceLabel, KeepAlive: true, Log: macLogDir + "/agent.log",
		Args: []string{macBinary, "agent", "run", "--data-dir", dataDir, "--config", DefaultConfigPath}}
	if err := os.WriteFile(macPlistPath, []byte(job.plist()), 0o644); err != nil { //nolint:gosec // launchd wants a readable file owned by root
		return err
	}
	_ = exec.CommandContext(ctx, "launchctl", "enable", "system/"+macServiceLabel).Run()
	// the unload above may still be going on: launchd refuses to load the job until it is gone
	var out []byte
	var err error
	for range 10 {
		if out, err = exec.CommandContext(ctx, "launchctl", "bootstrap", "system", macPlistPath).CombinedOutput(); err == nil { //nolint:gosec // our own file
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
	return fmt.Errorf("launchctl bootstrap: %w: %s", err, strings.TrimSpace(string(out)))
}

// writeMacConfig creates agent.yaml with every module enabled; an existing file is kept.
func writeMacConfig(path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // the directory is traversable, the file itself is 0600
		return err
	}
	var b strings.Builder
	b.WriteString("# Linager agent: switch modules off by setting them to false, then restart the service:\n" +
		"#   sudo launchctl kickstart -k system/" + macServiceLabel + "\nmodules:\n")
	for _, m := range config.AgentModules {
		fmt.Fprintf(&b, "  %s: true\n", m)
	}
	return os.WriteFile(path, []byte(b.String()), 0o600)
}
