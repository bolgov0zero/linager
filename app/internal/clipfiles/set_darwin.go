//go:build darwin

package clipfiles

import (
	"fmt"
	"os/exec"
	"strings"
)

// SetFiles puts files on the pasteboard of macOS the way Finder does when it copies them.
func SetFiles(paths []string) error {
	parts := make([]string, 0, len(paths))
	for _, p := range paths {
		parts = append(parts, fmt.Sprintf(`POSIX file %q`, p))
	}
	script := "set the clipboard to {" + strings.Join(parts, ", ") + "}"
	if out, err := exec.Command("osascript", "-e", script).CombinedOutput(); err != nil { //nolint:gosec // the paths are inside the batch folder of the application
		return fmt.Errorf("osascript: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
