package main

import (
	"testing"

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
