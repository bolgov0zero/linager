package main

import (
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// A window opened from a window on the full screen is an auxiliary one (small, over it); from any other it keeps the default, so that
// the remote desktop and the Assistant can still go to the full screen themselves.
func TestMacBehaviorOver(t *testing.T) {
	if got := macBehaviorOver(false); got != application.MacWindowCollectionBehaviorDefault {
		t.Fatalf("normal opener: %v", got)
	}
	got := macBehaviorOver(true)
	if got&application.MacWindowCollectionBehaviorFullScreenAuxiliary == 0 || got&application.MacWindowCollectionBehaviorFullScreenPrimary != 0 {
		t.Fatalf("full-screen opener must give an auxiliary window, not a primary one: %v", got)
	}
}

func TestHideWindowedLeavesTheFullScreenFirst(t *testing.T) {
	var mu sync.Mutex
	var log []string
	full := true
	note := func(s string) {
		mu.Lock()
		defer mu.Unlock()
		log = append(log, s)
	}
	done := make(chan struct{})
	hideWindowed(
		func() bool { mu.Lock(); defer mu.Unlock(); return full },
		func() {
			note("leave")
			go func() { time.Sleep(30 * time.Millisecond); mu.Lock(); full = false; mu.Unlock() }()
		},
		func() { note("hide"); close(done) },
		5*time.Millisecond, time.Second)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("never hidden")
	}
	if got := strings.Join(log, ","); got != "leave,hide" {
		t.Fatalf("order: %s", got)
	}
	if full {
		t.Fatal("hidden while still on the full screen")
	}
}

func TestHideWindowedAtOnceWhenNotFullscreen(t *testing.T) {
	hidden, left := false, false
	hideWindowed(func() bool { return false }, func() { left = true }, func() { hidden = true }, time.Millisecond, time.Second)
	if !hidden || left {
		t.Fatalf("hidden=%v left=%v", hidden, left)
	}
}

func TestHideWindowedGivesUpWaiting(t *testing.T) {
	done := make(chan struct{})
	hideWindowed(func() bool { return true }, func() {}, func() { close(done) }, 5*time.Millisecond, 40*time.Millisecond)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("a window that does not leave the full screen was never hidden")
	}
}
