//go:build !darwin

package main

import "unsafe"

// Only macOS has windows that cannot go to the full screen by themselves.
func macAllowFullscreen(unsafe.Pointer) {}
