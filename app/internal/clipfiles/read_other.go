//go:build !darwin && !windows

package clipfiles

import (
	"net/url"
	"os/exec"
	"strings"
)

// ReadFiles returns the files and folders that the clipboard of a Linux desktop holds as copied files: wl-paste under Wayland, xclip under
// X11 (the formats of the file managers). Without either of them there are none to see.
func ReadFiles() ([]string, error) {
	var raw []byte
	if p, err := exec.LookPath("wl-paste"); err == nil {
		raw, _ = exec.Command(p, "--type", "text/uri-list").Output() //nolint:gosec // a program found in the path of the person
	} else if p, err := exec.LookPath("xclip"); err == nil {
		for _, t := range []string{"x-special/gnome-copied-files", "text/uri-list"} {
			if raw, err = exec.Command(p, "-selection", "clipboard", "-o", "-t", t).Output(); err == nil && len(raw) > 0 { //nolint:gosec // as above
				break
			}
		}
	}
	var out []string
	for _, l := range strings.Split(string(raw), "\n") {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "file://") {
			continue
		}
		u, err := url.Parse(l)
		if err != nil || u.Path == "" {
			continue
		}
		out = append(out, u.Path)
	}
	return out, nil
}
