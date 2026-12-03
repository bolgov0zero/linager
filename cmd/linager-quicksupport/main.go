//go:build !windows

// Command linager-quicksupport is the Quick Support program: it runs on Windows only.
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "linager-quicksupport runs on Windows only")
	os.Exit(1)
}
