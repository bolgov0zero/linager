package agent

import "golang.org/x/sys/unix"

// osName returns "macOS <version>": the server and the applications tell a Mac by this prefix.
func osName() string {
	v, err := unix.Sysctl("kern.osproductversion")
	if err != nil || v == "" {
		return "macOS"
	}
	return "macOS " + v
}
