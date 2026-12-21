//go:build windows

package agent

import (
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The lock of the keyboard and the mouse of the computer. Two low-level hooks (WH_KEYBOARD_LL, WH_MOUSE_LL) drop every event that is not
// marked as injected: what the person sitting at the computer presses is dropped, what the helper sends with SendInput (the operators)
// carries the mark and passes. Ctrl+Alt+Del is not a thing a hook can take, so it keeps working (Windows keeps it for the person).
//
// A hook belongs to the desktop of the thread that set it, and the lock screen, the sign-in screen and the UAC prompt are desktops of
// their own: the worker thread follows the desktop that gets the input, as the thread of the picture does, and sets its hooks again there.
var (
	procSetWindowsHookEx    = modUser32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx = modUser32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx      = modUser32.NewProc("CallNextHookEx")
	procPeekMessage         = modUser32.NewProc("PeekMessageW")
	procMsgWaitMultiple     = modUser32.NewProc("MsgWaitForMultipleObjects")
)

const (
	whKeyboardLL   = 13
	whMouseLL      = 14
	llkhfInjected  = 0x10 // KBDLLHOOKSTRUCT.flags
	llmhfInjected  = 0x01 // MSLLHOOKSTRUCT.flags
	pmRemove       = 0x0001
	qsAllInput     = 0x04FF
	lockPollMillis = 100
)

type kbdLLHook struct {
	VK, Scan, Flags, Time uint32
	Extra                 uintptr
}

type msLLHook struct {
	X, Y  int32
	Data  uint32
	Flags uint32
	Time  uint32
	Extra uintptr
}

var (
	lockKeyCb   = windows.NewCallback(func(code, wparam, lparam uintptr) uintptr { return lowLevelHook(code, wparam, lparam, true) })
	lockMouseCb = windows.NewCallback(func(code, wparam, lparam uintptr) uintptr { return lowLevelHook(code, wparam, lparam, false) })
)

// lowLevelHook drops what is not injected (a code below zero is passed on, as the documentation of hooks asks).
func lowLevelHook(code, wparam, lparam uintptr, key bool) uintptr {
	if int32(code) >= 0 && lparam != 0 { //nolint:gosec // a hook code
		var flags, mark uint32
		if key {
			flags, mark = (*kbdLLHook)(ptrOf(lparam)).Flags, llkhfInjected
		} else {
			flags, mark = (*msLLHook)(ptrOf(lparam)).Flags, llmhfInjected
		}
		if flags&mark == 0 {
			return 1 // the person at the computer: nothing reaches the programs
		}
	}
	r, _, _ := procCallNextHookEx.Call(0, code, wparam, lparam)
	return r
}

// inputLock is the worker that holds the hooks while the lock is on.
type inputLock struct {
	mu   sync.Mutex
	stop chan struct{}
	done chan struct{}
}

// SetLock switches the lock on or off; the same value again changes nothing.
func (h *winHost) SetLock(on bool) { h.lk.set(on) }

func (l *inputLock) set(on bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if on == (l.stop != nil) {
		return
	}
	if !on {
		close(l.stop)
		<-l.done
		l.stop, l.done = nil, nil
		return
	}
	l.stop, l.done = make(chan struct{}), make(chan struct{})
	go lockWorker(l.stop, l.done)
}

// lockWorker owns one thread: it sets the hooks on the desktop that gets the input, moves them when that desktop changes, and keeps its
// message queue served (a low-level hook is called through the queue of the thread that set it; the system skips a hook that does not
// answer in time, and then the keys of the person would pass).
func lockWorker(stop <-chan struct{}, done chan<- struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer close(done)
	var hooks [2]uintptr
	var desk uintptr
	deskName := ""
	unhook := func() {
		for i, hk := range hooks {
			if hk != 0 {
				_, _, _ = procUnhookWindowsHookEx.Call(hk)
				hooks[i] = 0
			}
		}
	}
	defer func() {
		unhook()
		if desk != 0 {
			_, _, _ = procCloseDesktop.Call(desk)
		}
	}()
	inst, _, _ := procGetModuleHandle.Call(0)
	for {
		select {
		case <-stop:
			return
		default:
		}
		// follow the desktop that gets the input
		if hd, _, _ := procOpenInputDesktop.Call(0, 0, genericAll); hd != 0 {
			var buf [64]uint16
			var need uint32
			name := ""
			if r, _, _ := procGetUserObjectInfo.Call(hd, uoiName, uintptr(unsafe.Pointer(&buf[0])), unsafe.Sizeof(buf), uintptr(unsafe.Pointer(&need))); r != 0 {
				name = strings.ToLower(windows.UTF16ToString(buf[:]))
			}
			if desk != 0 && name == deskName && hooks[0] != 0 {
				_, _, _ = procCloseDesktop.Call(hd)
			} else {
				unhook() // a thread with hooks cannot change its desktop
				if r, _, _ := procSetThreadDesktop.Call(hd); r != 0 {
					if desk != 0 {
						_, _, _ = procCloseDesktop.Call(desk)
					}
					desk, deskName = hd, name
					hooks[0], _, _ = procSetWindowsHookEx.Call(whKeyboardLL, lockKeyCb, inst, 0)
					hooks[1], _, _ = procSetWindowsHookEx.Call(whMouseLL, lockMouseCb, inst, 0)
				} else {
					_, _, _ = procCloseDesktop.Call(hd)
				}
			}
		}
		// serve the queue: the wait wakes for every message, and the hooks are called from inside it
		_, _, _ = procMsgWaitMultiple.Call(0, 0, 0, lockPollMillis, qsAllInput)
		var msg winMsg
		for {
			if r, _, _ := procPeekMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, pmRemove); r == 0 {
				break
			}
		}
	}
}
