//go:build windows

package agent

import (
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The wallpaper and the visual effects of the session, switched off while the Assistant looks when the settings ask for it: less to
// send and a quicker answer. They belong to the person signed in, not to the service, so the calls are made as that person. Nothing is
// written to the profile: what is switched off comes back when the Assistant ends, and at the next sign-in whatever happens.

var (
	procSystemParametersInfo    = modUser32.NewProc("SystemParametersInfoW")
	procImpersonateLoggedOnUser = windows.NewLazySystemDLL("advapi32.dll").NewProc("ImpersonateLoggedOnUser")
)

const (
	spiSetDeskWallpaper       = 0x0014
	spiGetDeskWallpaper       = 0x0073
	spiSetDragFullWindows     = 0x0025
	spiGetDragFullWindows     = 0x0026
	spiGetAnimation           = 0x0048
	spiSetAnimation           = 0x0049
	spiGetDropShadow          = 0x1024
	spiSetDropShadow          = 0x1025
	spiGetUIEffects           = 0x103E
	spiSetUIEffects           = 0x103F
	spiGetClientAreaAnimation = 0x1042
	spiSetClientAreaAnimation = 0x1043
	spifSendChange            = 0x02 // tell the windows; without the flag that writes the profile

	// effectsWait is how long the Assistant waits for Windows to take the change (a window that hangs may hold it back).
	effectsWait = 5 * time.Second
)

type animationInfo struct {
	Size       uint32
	MinAnimate int32
}

// winLook remembers what was switched off, to switch exactly that on again.
type winLook struct {
	mu        sync.Mutex
	off       bool
	wallpaper []uint16 // the path that was set; empty: there was no picture
	switched  []uint32 // the actions of the effects that were on
	animated  bool
}

// SetEffects switches the wallpaper and the effects of the session off, or puts back what it switched off.
func (h *winHost) SetEffects(off bool) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		// the thread takes the name of another account: it is never given back to the runtime and ends with this goroutine
		runtime.LockOSThread()
		h.look.mu.Lock()
		defer h.look.mu.Unlock()
		if h.look.off == off {
			return
		}
		leave, ok := asPersonOfSession(h.session)
		if !ok {
			return // nobody is signed in: the sign-in screen has no look of a person to change
		}
		defer leave()
		if off {
			h.look.quiet()
		} else {
			h.look.restore()
		}
		h.look.off = off
	}()
	select {
	case <-done:
	case <-time.After(effectsWait):
	}
}

// asPersonOfSession makes this thread act as the person of the session. A program that does not run as SYSTEM (Quick Support) is that
// person already.
func asPersonOfSession(session uint32) (leave func(), ok bool) {
	me, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, false
	}
	if !me.User.Sid.IsWellKnown(windows.WinLocalSystemSid) {
		return func() {}, true
	}
	var token windows.Token
	if err := windows.WTSQueryUserToken(session, &token); err != nil {
		return nil, false
	}
	if r, _, _ := procImpersonateLoggedOnUser.Call(uintptr(token)); r == 0 {
		_ = token.Close()
		return nil, false
	}
	return func() {
		_ = windows.RevertToSelf()
		_ = token.Close()
	}, true
}

func spi(action, param uintptr, value unsafe.Pointer, flags uintptr) bool {
	r, _, _ := procSystemParametersInfo.Call(action, param, uintptr(value), flags)
	return r != 0
}

// setEffect switches one effect. The value of most is in the place of the pointer; the dragging of whole windows takes it as the number.
func setEffect(get uint32, on bool) {
	v := uintptr(0)
	if on {
		v = 1
	}
	if get == spiGetDragFullWindows {
		_, _, _ = procSystemParametersInfo.Call(spiSetDragFullWindows, v, 0, spifSendChange)
		return
	}
	set := uintptr(map[uint32]int{spiGetDropShadow: spiSetDropShadow, spiGetUIEffects: spiSetUIEffects, spiGetClientAreaAnimation: spiSetClientAreaAnimation}[get])
	_, _, _ = procSystemParametersInfo.Call(set, 0, v, spifSendChange)
}

func (l *winLook) quiet() {
	path := make([]uint16, windows.MAX_PATH+1)
	l.wallpaper = nil
	if spi(spiGetDeskWallpaper, uintptr(len(path)), unsafe.Pointer(&path[0]), 0) && path[0] != 0 {
		empty := []uint16{0}
		if spi(spiSetDeskWallpaper, 0, unsafe.Pointer(&empty[0]), spifSendChange) {
			l.wallpaper = path
		}
	}
	l.switched = l.switched[:0]
	for _, get := range []uint32{spiGetDropShadow, spiGetDragFullWindows, spiGetClientAreaAnimation, spiGetUIEffects} {
		var on int32
		if spi(uintptr(get), 0, unsafe.Pointer(&on), 0) && on != 0 {
			setEffect(get, false)
			l.switched = append(l.switched, get)
		}
	}
	info := animationInfo{Size: uint32(unsafe.Sizeof(animationInfo{}))}
	l.animated = false
	if spi(spiGetAnimation, uintptr(info.Size), unsafe.Pointer(&info), 0) && info.MinAnimate != 0 {
		info.MinAnimate = 0
		l.animated = spi(spiSetAnimation, uintptr(info.Size), unsafe.Pointer(&info), spifSendChange)
	}
}

func (l *winLook) restore() {
	if l.wallpaper != nil {
		spi(spiSetDeskWallpaper, 0, unsafe.Pointer(&l.wallpaper[0]), spifSendChange)
		l.wallpaper = nil
	}
	for _, get := range l.switched {
		setEffect(get, true)
	}
	l.switched = l.switched[:0]
	if l.animated {
		info := animationInfo{Size: uint32(unsafe.Sizeof(animationInfo{})), MinAnimate: 1}
		spi(spiSetAnimation, uintptr(info.Size), unsafe.Pointer(&info), spifSendChange)
		l.animated = false
	}
}
