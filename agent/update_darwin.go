package agent

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// prevFileName is the saved copy of the binary before an update, inside the data directory.
const prevFileName = "linager.prev"

// replaceExecutable puts the new file in place of the binary atomically (a new file, so the signature the system has
// remembered for the old one does not apply to it).
func replaceExecutable(tmp, exe string) error { return os.Rename(tmp, exe) }

// restoreExecutable puts the saved binary back in place of exe.
func restoreExecutable(prev, exe string) error { return copyExecutable(prev, exe) }

// prepareRollback does nothing here: the file of a running program can be replaced.
func prepareRollback() {}

// rollbackDone is called by the rollback job once the old binary is back: its file must not start again at the next
// boot. The job itself ends right after.
func rollbackDone() { _ = os.Remove(macRollbackPath) }

// armRollback loads a one-shot launchd job that runs the OLD binary, waits and puts it back unless the new agent has
// confirmed itself by then. It is a job of its own, so the restart of the agent does not end it, and its file in
// LaunchDaemons makes it run again after a reboot in the middle of an update.
func armRollback(dir, exe string) error {
	job := launchdJob{Label: macRollbackLabel, Log: macLogDir + "/rollback.log", Args: []string{prevPath(dir), "agent", "rollback-update",
		"--data-dir", dir, "--binary", exe, "--after", strconv.Itoa(int(RollbackDelay.Seconds())) + "s"}}
	stopRollbackTimer()
	_ = os.MkdirAll(macLogDir, 0o755)                                                 //nolint:gosec // the log directory of the system
	if err := os.WriteFile(macRollbackPath, []byte(job.plist()), 0o644); err != nil { //nolint:gosec // launchd wants a readable file owned by root
		return err
	}
	if out, err := exec.Command("launchctl", "bootstrap", "system", macRollbackPath).CombinedOutput(); err != nil {
		_ = os.Remove(macRollbackPath)
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// stopRollbackTimer cancels the rollback job of an update.
func stopRollbackTimer() {
	_ = os.Remove(macRollbackPath)
	_ = exec.Command("launchctl", "bootout", "system/"+macRollbackLabel).Run()
}

// restartService restarts the agent service by loading its job again (see restartScript). The new job starts the agent a moment after
// this process has been asked to end. When that cannot be arranged the job is only kicked, as before.
func restartService() error {
	job := launchdJob{Label: macRestartLabel, Log: macLogDir + "/restart.log", Args: []string{"/bin/sh", "-c", restartScript(macPlistPath, macRestartPath)}}
	_ = exec.Command("launchctl", "bootout", "system/"+macRestartLabel).Run()        // one that an earlier restart left
	_ = os.MkdirAll(macLogDir, 0o755)                                                //nolint:gosec // the log directory of the system
	if err := os.WriteFile(macRestartPath, []byte(job.plist()), 0o644); err == nil { //nolint:gosec // launchd wants a readable file owned by root
		if exec.Command("launchctl", "bootstrap", "system", macRestartPath).Run() == nil {
			return nil
		}
		_ = os.Remove(macRestartPath)
	}
	return exec.Command("launchctl", "kickstart", "-k", "system/"+macServiceLabel).Run()
}

// serviceState is the state of the agent service as launchd reports it.
func serviceState() string {
	out, err := exec.Command("launchctl", "print", "system/"+macServiceLabel).Output()
	if err != nil {
		return "not loaded"
	}
	state, _ := launchdState(string(out))
	if state == "" {
		return "unknown"
	}
	return state
}
