//go:build linux

package agent

import "testing"

func TestStatPgrp(t *testing.T) {
	for line, want := range map[string]int{
		"123 (bash) S 100 123 123 34816 123 4194560 0": 123,
		"123 (my (odd) name) S 100 77 123 0 0":         77,
		"garbage":                                      0,
		"1 (x) S":                                      0,
	} {
		if got := statPgrp(line); got != want {
			t.Errorf("statPgrp(%q) = %d, want %d", line, got, want)
		}
	}
}
