package agent

import "strings"

// pathWith adds dir to a Windows PATH value unless it is already there. The comparison ignores the case, quotes and
// a trailing backslash; the rest of the value is returned as it was.
func pathWith(path, dir string) (string, bool) {
	norm := func(s string) string { return strings.TrimRight(strings.Trim(strings.TrimSpace(s), `"`), `\`) }
	want := norm(dir)
	for _, p := range strings.Split(path, ";") {
		if strings.EqualFold(norm(p), want) {
			return path, false
		}
	}
	if rest := strings.TrimRight(path, ";"); rest != "" {
		return rest + ";" + dir, true
	}
	return dir, true
}
