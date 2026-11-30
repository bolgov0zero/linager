//go:build !darwin && !windows

package clipfiles

import (
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"strings"
)

// SetFiles puts files on the clipboard of a Linux desktop: wl-copy under Wayland, xclip under X11 (the format that the file managers of
// GNOME, KDE and Xfce read). Without either of them there is no way, and the error says so.
func SetFiles(paths []string) error {
	uris := make([]string, 0, len(paths))
	for _, p := range paths {
		uris = append(uris, (&url.URL{Scheme: "file", Path: p}).String())
	}
	list := strings.Join(uris, "\n")
	if p, err := exec.LookPath("wl-copy"); err == nil {
		c := exec.Command(p, "--type", "text/uri-list") //nolint:gosec // a program found in the path of the person
		c.Stdin = strings.NewReader(list + "\n")
		if out, err := c.CombinedOutput(); err != nil {
			return fmt.Errorf("wl-copy: %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	if p, err := exec.LookPath("xclip"); err == nil {
		c := exec.Command(p, "-selection", "clipboard", "-t", "x-special/gnome-copied-files") //nolint:gosec // a program found in the path of the person
		c.Stdin = strings.NewReader("copy\n" + list)
		if out, err := c.CombinedOutput(); err != nil {
			return fmt.Errorf("xclip: %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	return errors.New("install wl-copy or xclip to copy files from a remote computer")
}
