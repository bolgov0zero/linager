//go:build windows

package agent

import (
	"context"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/bolgov0zero/linager/internal/assist"
)

// The program of Quick Support writes its logs into folders that belong to others: it must not change who may use them.
func TestWindowsQSLogLeavesTheFolder(t *testing.T) {
	dir := t.TempDir()
	acl := func() string {
		sd, err := windows.GetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
		if err != nil {
			t.Fatal(err)
		}
		return sd.String()
	}
	before := acl()
	log, closeLog := qsLog(filepath.Join(dir, "x.log"))
	log.Info("hello")
	closeLog()
	if after := acl(); after != before {
		t.Errorf("the rights of the folder changed:\n%s\n%s", before, after)
	}
}

// The window of Quick Support on a real Windows: the switch and the start button, an answer to a question only for a click
// that began on the screen of that question, and the window back at the size of its page after a session.
func TestWindowsQSWindow(t *testing.T) {
	w := NewQSWindow()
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
	// the middle of what can be pressed, as the painting left it
	at := func(target int) uintptr {
		for range 100 {
			_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
			time.Sleep(20 * time.Millisecond)
			w.mu.Lock()
			r := w.targets[target]
			w.mu.Unlock()
			if r.Right > r.Left {
				return uintptr((r.Left+r.Right)/2) | uintptr((r.Top+r.Bottom)/2)<<16 //nolint:gosec // a point of the window
			}
		}
		t.Skip("the window is not painted here")
		return 0
	}
	send := func(msg, point uintptr) { _, _, _ = procPostMessage.Call(hwnd, msg, 0, point) }
	click := func(target int) {
		p := at(target)
		send(wmLButtonDown, p)
		send(wmLButtonUp, p)
	}

	click(qsSwitch)
	time.Sleep(200 * time.Millisecond)
	click(qsMain)
	select {
	case files := <-w.Start:
		if !files {
			t.Error("the switch that was turned on is off")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the program did not start")
	}
	w.Status(QSOnline)
	w.Session(&QSOperator{ID: 1, Name: "admin"})
	time.Sleep(500 * time.Millisecond)

	answer := make(chan bool, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	go func() { answer <- w.AskFiles(ctx, QSOperator{ID: 1, Name: "admin"}) }()
	time.Sleep(qsClickGuard + 500*time.Millisecond)
	allow := at(qsMain)
	send(wmLButtonUp, allow) // the end of a press that began elsewhere
	select {
	case <-answer:
		t.Fatal("a release alone answered the question")
	case <-time.After(500 * time.Millisecond):
	}
	click(qsMain)
	select {
	case ok := <-answer:
		if !ok {
			t.Error("the yes arrived as a no")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no answer")
	}

	w.Session(nil)
	time.Sleep(time.Second)
	if got, want := height(), int32(176*noticeScale()); got != want {
		t.Errorf("the window came back %d high, want %d", got, want)
	}
}
