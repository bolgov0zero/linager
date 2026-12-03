//go:build windows

package agent

import (
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"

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

// What a power cut left behind: a temporary service whose folder is gone is removed, one whose folder is there stays.
func TestWindowsQSLeftoverServices(t *testing.T) {
	m, err := mgr.Connect()
	if err != nil {
		t.Skip("no rights to the services here: ", err)
	}
	defer func() { _ = m.Disconnect() }()
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "testkept"), 0o700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
	for _, id := range []string{"testkept", "testgone"} {
		s, err := m.CreateService(qsServicePrefix+id, exe, mgr.Config{StartType: mgr.StartManual})
		if err != nil {
			t.Skip("cannot make a service here: ", err)
		}
		_ = s.Close()
		defer deleteQSService(qsServicePrefix + id)
	}
	cleanQSServices(base)
	exists := func(id string) bool {
		s, err := m.OpenService(qsServicePrefix + id)
		if err != nil {
			return false
		}
		_ = s.Close()
		return true
	}
	if !exists("testkept") || exists("testgone") {
		t.Errorf("kept=%v gone=%v", exists("testkept"), exists("testgone"))
	}
}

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
