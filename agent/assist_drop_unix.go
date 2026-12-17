//go:build !windows

package agent

import (
	"bufio"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
)

// userDropPlace is the place of a person of a unix computer: the folders of their home (the ones the desktop names in
// ~/.config/user-dirs.dirs on Linux, the fixed ones on a Mac), and the way to give the files the agent makes to them.
func userDropPlace(uid int, name string, macNames bool) (dropPlace, error) {
	u, err := user.LookupId(strconv.Itoa(uid))
	if err != nil || u.HomeDir == "" {
		return dropPlace{}, errDropNobody
	}
	gid, err := strconv.Atoi(u.Gid)
	if err != nil {
		gid = -1
	}
	home := u.HomeDir
	dirs := map[string]string{"desk": filepath.Join(home, "Desktop"), "docs": filepath.Join(home, "Documents"), "down": filepath.Join(home, "Downloads")}
	if !macNames {
		for k, v := range readUserDirs(filepath.Join(home, ".config", "user-dirs.dirs"), home) {
			dirs[k] = v
		}
	}
	adopt := func(path string, _ bool) { _ = os.Lchown(path, uid, gid) }
	return dropPlace{User: name, Dirs: dirs, adopt: adopt}, nil
}

// readUserDirs reads the XDG_DESKTOP_DIR, XDG_DOCUMENTS_DIR and XDG_DOWNLOAD_DIR lines of the file of a person: a person who has
// their folders in another language or place (and a folder moved out of the home) is met where they are.
func readUserDirs(file, home string) map[string]string {
	out := map[string]string{}
	f, err := os.Open(file) //nolint:gosec // the settings of the person
	if err != nil {
		return out
	}
	defer func() { _ = f.Close() }()
	keys := map[string]string{"XDG_DESKTOP_DIR": "desk", "XDG_DOCUMENTS_DIR": "docs", "XDG_DOWNLOAD_DIR": "down"}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		k, v, ok := strings.Cut(line, "=")
		if !ok || keys[k] == "" {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), `"`)
		v = strings.Replace(v, "$HOME", home, 1)
		if filepath.IsAbs(v) && filepath.Clean(v) != filepath.Clean(home) {
			out[keys[k]] = filepath.Clean(v)
		}
	}
	return out
}
