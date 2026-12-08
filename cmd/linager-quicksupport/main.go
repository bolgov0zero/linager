//go:build !windows && !android

// Command linager-quicksupport is the Quick Support program: it runs on Windows, and as the core of the application for Android.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "linager-quicksupport runs on Windows and inside the Android application only")
	os.Exit(1)
}
