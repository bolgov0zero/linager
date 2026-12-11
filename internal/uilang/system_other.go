//go:build !windows

package uilang

// systemLanguage: the environment says it all outside Windows.
func systemLanguage() string { return "" }
