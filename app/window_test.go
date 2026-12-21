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

// The editor is opened from "Files", which is a small window over the full screen: it must be one too, or macOS gives it a full
// screen of its own.
func TestOverFullscreen(t *testing.T) {
	for _, c := range []struct {
		name                   string
		full, aux, any, expect bool
	}{
		{"from a window on the full screen", true, false, true, true},
		{"from a small window over the full screen", false, true, true, true},
		{"the full screen is gone since", false, true, false, false},
		{"from a window of the desktop, another one on the full screen", false, false, true, false},
	} {
		if got := overFullscreen(c.full, c.aux, func() bool { return c.any }); got != c.expect {
			t.Errorf("%s: %v", c.name, got)
		}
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
	hideWindowed(windowOps{
		isFullscreen: func() bool { mu.Lock(); defer mu.Unlock(); return full },
		leave: func() {
			note("leave")
			go func() { time.Sleep(30 * time.Millisecond); mu.Lock(); full = false; mu.Unlock() }()
		},
		hide:    func() { note("hide"); close(done) },
		show:    func() { note("show") },
		visible: func() bool { return false },
	}, 5*time.Millisecond, time.Second, time.Millisecond)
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

// macOS: the window is hidden when the system says it has left the full screen, not when the flag of the style changes.
func TestHideWindowedWaitsForTheExitEvent(t *testing.T) {
	exited := make(chan struct{}, 1)
	hidden := make(chan struct{})
	hideWindowed(windowOps{
		isFullscreen: func() bool { return true },
		leave:        func() {},
		hide:         func() { close(hidden) },
		show:         func() {},
		visible:      func() bool { return false },
		exited:       exited,
	}, time.Millisecond, 2*time.Second, time.Millisecond)
	select {
	case <-hidden:
		t.Fatal("hidden before the window left the full screen")
	case <-time.After(100 * time.Millisecond):
	}
	exited <- struct{}{}
	select {
	case <-hidden:
	case <-time.After(2 * time.Second):
		t.Fatal("not hidden after the exit")
	}
}

// A window that is still visible after "hide" is marked as hidden for nothing, and its close button would be dead: it is shown again.
func TestHideWindowedShowsAWindowThatDidNotGo(t *testing.T) {
	shown := make(chan struct{})
	hideWindowed(windowOps{
		isFullscreen: func() bool { return true },
		leave:        func() {},
		hide:         func() {},
		show:         func() { close(shown) },
		visible:      func() bool { return true },
	}, time.Millisecond, 10*time.Millisecond, time.Millisecond)
	select {
	case <-shown:
	case <-time.After(2 * time.Second):
		t.Fatal("a window that stayed on the screen was left marked as hidden")
	}
}

func TestHideWindowedLeavesAHiddenWindowAlone(t *testing.T) {
	shown := false
	var mu sync.Mutex
	done := make(chan struct{})
	hideWindowed(windowOps{
		isFullscreen: func() bool { return true },
		leave:        func() {},
		hide:         func() {},
		show:         func() { mu.Lock(); shown = true; mu.Unlock() },
		visible:      func() bool { close(done); return false },
	}, time.Millisecond, 10*time.Millisecond, time.Millisecond)
	<-done
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if shown {
		t.Fatal("a hidden window was shown")
	}
}

func TestHideWindowedAtOnceWhenNotFullscreen(t *testing.T) {
	hidden, left := false, false
	hideWindowed(windowOps{
		isFullscreen: func() bool { return false },
		leave:        func() { left = true },
		hide:         func() { hidden = true },
		show:         func() {},
		visible:      func() bool { return false },
	}, time.Millisecond, time.Second, time.Millisecond)
	if !hidden || left {
		t.Fatalf("hidden=%v left=%v", hidden, left)
	}
}

func TestHideWindowedGivesUpWaiting(t *testing.T) {
	done := make(chan struct{})
	hideWindowed(windowOps{
		isFullscreen: func() bool { return true },
		leave:        func() {},
		hide:         func() { close(done) },
		show:         func() {},
		visible:      func() bool { return false },
	}, 5*time.Millisecond, 40*time.Millisecond, time.Millisecond)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("a window that does not leave the full screen was never hidden")
	}
}

// The person asks for the full screen in a window that was made over the full screen: it stops being an auxiliary one, once.
func TestReleaseAux(t *testing.T) {
	small, other := new(application.WebviewWindow), new(application.WebviewWindow)
	w := &windows{aux: map[*application.WebviewWindow]bool{small: true}}
	if w.releaseAux(other) {
		t.Fatal("an ordinary window was not an auxiliary one")
	}
	if !w.releaseAux(small) {
		t.Fatal("the auxiliary window is released")
	}
	if w.releaseAux(small) || w.aux[small] {
		t.Fatal("it is released once")
	}
}
