//go:build windows

package clipfiles

import (
	"fmt"
	"os/exec"
	"strings"
	"syscall"
)

// SetFiles puts files on the clipboard of Windows the way Explorer does when it copies them.
func SetFiles(paths []string) error {
	quoted := make([]string, 0, len(paths))
	for _, p := range paths {
		quoted = append(quoted, "'"+strings.ReplaceAll(p, "'", "''")+"'")
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "Set-Clipboard -LiteralPath "+strings.Join(quoted, ",")) //nolint:gosec // the paths are inside the batch folder of the application
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("powershell: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
