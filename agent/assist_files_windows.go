//go:build windows

package agent

import (
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Files on the clipboard of the Windows session: the format that Explorer uses when it copies files (CF_HDROP: a list of paths) and the
// "Preferred DropEffect" next to it, which says "copy" (without it a paste into a folder of the same drive may move the files).

var (
	modShell32                       = windows.NewLazySystemDLL("shell32.dll")
	procDragQueryFile                = modShell32.NewProc("DragQueryFileW")
	procRegisterClipboardFmt         = modUser32.NewProc("RegisterClipboardFormatW")
	cfHDrop                  uintptr = 15
)

const (
	gmemZeroInit = 0x0040
	dropEffectCp = 1
)

// ClipboardFiles is the list of files that the clipboard of the session holds as copied files.
func (h *winHost) ClipboardFiles() (paths []string, err error) {
	h.ui.do(func() {
		h.syncDesktop()
		paths, err = clipboardFiles()
	})
	return
}

// SetClipboardFiles puts files on the clipboard of the session as copied files.
func (h *winHost) SetClipboardFiles(paths []string) (err error) {
	h.ui.do(func() {
		h.syncDesktop()
		err = clipboardSetFiles(paths)
	})
	return
}

// PasteDir is the folder of the pasted files: a folder of the machine that every person of it can read (the helper runs as the system, and
// the files are pasted by the person at the computer).
func (h *winHost) PasteDir() string {
	base := os.Getenv("ProgramData")
	if base == "" {
		base = `C:\ProgramData`
	}
	return filepath.Join(base, "Linager", "paste")
}

func clipboardFiles() ([]string, error) {
	if err := openClipboard(); err != nil {
		return nil, err
	}
	defer func() { _, _, _ = procCloseClipboard.Call() }()
	hd, _, _ := procGetClipboardData.Call(cfHDrop)
	if hd == 0 {
		return nil, nil // no files on the clipboard
	}
	n, _, _ := procDragQueryFile.Call(hd, 0xFFFFFFFF, 0, 0)
	var out []string
	for i := uintptr(0); i < n && i < 5000; i++ {
		l, _, _ := procDragQueryFile.Call(hd, i, 0, 0)
		if l == 0 {
			continue
		}
		buf := make([]uint16, l+1)
		_, _, _ = procDragQueryFile.Call(hd, i, uintptr(unsafe.Pointer(&buf[0])), l+1) //nolint:gosec // the buffer of the call
		out = append(out, windows.UTF16ToString(buf))
	}
	return out, nil
}

func clipboardSetFiles(paths []string) error {
	if len(paths) == 0 {
		return errors.New("no files")
	}
	// DROPFILES: the offset of the list (20), the point (0, 0), "not in the non-client area", "wide"; then the paths, each ending with a zero, and one more zero
	var list []uint16
	for _, p := range paths {
		u, err := windows.UTF16FromString(p)
		if err != nil {
			return errors.New("a path has a zero character")
		}
		list = append(list, u...) // UTF16FromString ends the string with its zero
	}
	list = append(list, 0)
	const header = 20
	size := header + len(list)*2
	hm, _, _ := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, uintptr(size))
	if hm == 0 {
		return errors.New("out of memory")
	}
	p, _, _ := procGlobalLock.Call(hm)
	if p == 0 {
		_, _, _ = procGlobalFree.Call(hm)
		return errors.New("cannot lock the memory")
	}
	raw := unsafe.Slice((*byte)(ptrOf(p)), size)                                 //nolint:gosec // the block of global memory that was just locked
	raw[0] = header                                                              // pFiles
	raw[16] = 1                                                                  // fWide
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(&raw[header])), len(list)), list) //nolint:gosec // the paths go into the block after its header
	_, _, _ = procGlobalUnlock.Call(hm)
	effect := dropEffectHandle()
	if err := openClipboard(); err != nil {
		_, _, _ = procGlobalFree.Call(hm)
		if effect != 0 {
			_, _, _ = procGlobalFree.Call(effect)
		}
		return err
	}
	defer func() { _, _, _ = procCloseClipboard.Call() }()
	_, _, _ = procEmptyClipboard.Call()
	if r, _, _ := procSetClipboardData.Call(cfHDrop, hm); r == 0 {
		_, _, _ = procGlobalFree.Call(hm)
		if effect != 0 {
			_, _, _ = procGlobalFree.Call(effect)
		}
		return errors.New("SetClipboardData failed")
	}
	if effect != 0 {
		if fmtID, _, _ := procRegisterClipboardFmt.Call(uintptr(unsafe.Pointer(mustUTF16("Preferred DropEffect")))); fmtID != 0 {
			if r, _, _ := procSetClipboardData.Call(fmtID, effect); r == 0 {
				_, _, _ = procGlobalFree.Call(effect)
			}
		}
	}
	return nil // the clipboard owns the memory now
}

// dropEffectHandle is a block of global memory with the number "copy".
func dropEffectHandle() uintptr {
	hm, _, _ := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, 4)
	if hm == 0 {
		return 0
	}
	p, _, _ := procGlobalLock.Call(hm)
	if p == 0 {
		_, _, _ = procGlobalFree.Call(hm)
		return 0
	}
	*(*uint32)(ptrOf(p)) = dropEffectCp
	_, _, _ = procGlobalUnlock.Call(hm)
	return hm
}

func mustUTF16(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}
