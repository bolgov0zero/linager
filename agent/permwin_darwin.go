//go:build darwin && cgo

package agent

/*
#cgo LDFLAGS: -framework AppKit -framework CoreText
#include <stdlib.h>
#include "permwin_darwin.h"
*/
import "C"

import (
	_ "embed"
	"encoding/json"
	"runtime"
	"unsafe"
)

// The font of the project, kept with its licence (macfonts/UFL.txt).
var (
	//go:embed macfonts/Ubuntu-Regular.ttf
	ubuntuRegular []byte
	//go:embed macfonts/Ubuntu-Medium.ttf
	ubuntuMedium []byte
	//go:embed macfonts/Ubuntu-Bold.ttf
	ubuntuBold []byte
)

// A window of macOS lives on the first thread of the program: the first goroutine stays on it.
func init() { runtime.LockOSThread() }

type windowShot struct {
	file    string
	dark    bool
	state   MacPermissions
	waiting int // the row that waits to be switched on, -1 for none
}

func permissionsWindow(exe string, shot windowShot) error {
	texts, err := json.Marshal(permissionTexts)
	if err != nil {
		return err
	}
	cexe, ctexts, cfile := C.CString(exe), C.CString(string(texts)), C.CString(shot.file)
	regular, medium, bold := C.CBytes(ubuntuRegular), C.CBytes(ubuntuMedium), C.CBytes(ubuntuBold)
	defer func() {
		for _, p := range []unsafe.Pointer{unsafe.Pointer(cexe), unsafe.Pointer(ctexts), unsafe.Pointer(cfile), regular, medium, bold} {
			C.free(p)
		}
	}()
	flag := func(v bool) C.int {
		if v {
			return 1
		}
		return 0
	}
	C.lg_permwin(cexe, ctexts, regular, C.int(len(ubuntuRegular)), medium, C.int(len(ubuntuMedium)), bold, C.int(len(ubuntuBold)),
		cfile, flag(shot.dark), flag(shot.state.Screen), flag(shot.state.Input), flag(shot.state.Disk), C.int(shot.waiting))
	return nil
}

// RunPermissionsWindow is `linager agent permissions-window`: it returns when the person closes the window. snapshot,
// when set, draws the window into a PNG file instead ("state": none, waiting or done).
func RunPermissionsWindow(ifNeeded bool, snapshot, state string, dark bool) error {
	exe, err := selfPath()
	if err != nil {
		return err
	}
	if snapshot != "" {
		shot := windowShot{file: snapshot, dark: dark, waiting: -1}
		switch state {
		case "waiting":
			shot.state, shot.waiting = MacPermissions{Screen: true}, 1
		case "done":
			shot.state = MacPermissions{Screen: true, Input: true}
		}
		return permissionsWindow(exe, shot)
	}
	if ifNeeded && screenAllowed(false) && inputAllowed(false) {
		return nil
	}
	return permissionsWindow(exe, windowShot{waiting: -1})
}
