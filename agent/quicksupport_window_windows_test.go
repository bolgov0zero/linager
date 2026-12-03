//go:build windows

package agent

import (
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/bolgov0zero/linager/internal/assist"
)

// The window of Quick Support on a real Windows: the button of full access reaches its handler on the thread of the window,
// and after a session (the window stepped aside) it comes back at the size of its page, with the button inside.
func TestWindowsQSWindow(t *testing.T) {
	w := NewQSWindow(true)
	asked := make(chan uintptr, 4)
	w.OnFullAccess = func(owner uintptr) error {
		asked <- owner
		return windows.ERROR_CANCELLED // as a person who says no
	}
	done := make(chan struct{})
	go func() { defer close(done); w.Run() }()
	<-w.ready
	w.mu.Lock()
	hwnd := w.hwnd
	w.mu.Unlock()
	if hwnd == 0 {
		t.Skip("no window can be made here")
	}
	defer func() {
		noticeShow(assist.Notice{})
		w.Close()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("the window did not close")
		}
	}()
	getClientRect := modUser32.NewProc("GetClientRect")
	height := func() int32 {
		var r winRect
		_, _, _ = getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		return r.Bottom - r.Top
	}
	w.Status(QSOnline)
	time.Sleep(500 * time.Millisecond)
	before := height()

	w.fullAccess()
	select {
	case owner := <-asked:
		if owner != hwnd {
			t.Errorf("the question belongs to %x, not to the window %x", owner, hwnd)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the button did not reach its handler")
	}

	w.Session(&QSOperator{ID: 1, Name: "admin"})
	time.Sleep(time.Second)
	w.Session(nil)
	time.Sleep(time.Second)
	if after := height(); after != before {
		t.Errorf("the window came back %d high, it was %d", after, before)
	}
}
