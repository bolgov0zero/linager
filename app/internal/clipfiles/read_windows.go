//go:build windows

package clipfiles

import (
	"errors"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32          = windows.NewLazySystemDLL("user32.dll")
	shell32         = windows.NewLazySystemDLL("shell32.dll")
	openClipboard   = user32.NewProc("OpenClipboard")
	closeClipboard  = user32.NewProc("CloseClipboard")
	getClipboardDat = user32.NewProc("GetClipboardData")
	isFormatAvail   = user32.NewProc("IsClipboardFormatAvailable")
	dragQueryFile   = shell32.NewProc("DragQueryFileW")
)

const cfHDrop = 15

// ReadFiles returns the files and folders that the clipboard holds as copied files (what Explorer puts there).
func ReadFiles() ([]string, error) {
	if r, _, _ := isFormatAvail.Call(cfHDrop); r == 0 {
		return nil, nil
	}
	opened := false
	for i := 0; i < 10; i++ {
		if r, _, _ := openClipboard.Call(0); r != 0 {
			opened = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !opened {
		return nil, errors.New("the clipboard is busy")
	}
	defer func() { _, _, _ = closeClipboard.Call() }()
	hd, _, _ := getClipboardDat.Call(cfHDrop)
	if hd == 0 {
		return nil, nil
	}
	n, _, _ := dragQueryFile.Call(hd, 0xFFFFFFFF, 0, 0)
	var out []string
	for i := uintptr(0); i < n && i < 5000; i++ {
		l, _, _ := dragQueryFile.Call(hd, i, 0, 0)
		if l == 0 {
			continue
		}
		buf := make([]uint16, l+1)
		_, _, _ = dragQueryFile.Call(hd, i, uintptr(unsafe.Pointer(&buf[0])), l+1) //nolint:gosec // the buffer of the call
		out = append(out, windows.UTF16ToString(buf))
	}
	return out, nil
}
