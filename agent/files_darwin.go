package agent

// The folders of macOS that must not be renamed, deleted or replaced, besides those of every unix.
func init() {
	for _, p := range []string{"/Applications", "/Library", "/System", "/Users", "/Volumes", "/cores", "/private",
		"/private/etc", "/private/tmp", "/private/var", "/tmp", "/System/Volumes", "/System/Volumes/Data", "/usr/local"} {
		protectedPaths[p] = true
	}
}
