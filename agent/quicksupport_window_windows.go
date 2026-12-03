//go:build windows

package agent

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/bolgov0zero/linager/internal/assist"
)

// The window of Quick Support: a small card in the graphite of the application that says where things stand and asks before
// anybody connects. It is drawn by hand like the notice of the Assistant (assist_notice_windows.go), whose helpers it uses.

var (
	procAdjustWindowRectEx     = modUser32.NewProc("AdjustWindowRectEx")
	procSetForegroundWindow    = modUser32.NewProc("SetForegroundWindow")
	procMessageBeep            = modUser32.NewProc("MessageBeep")
	procLoadIcon               = modUser32.NewProc("LoadIconW")
	procUpdateWindow           = modUser32.NewProc("UpdateWindow")
	procIsIconic               = modUser32.NewProc("IsIconic")
	procCreateCompatibleBitmap = modGdi32.NewProc("CreateCompatibleBitmap")
	modDwmapi                  = windows.NewLazySystemDLL("dwmapi.dll")
	procDwmSetWindowAttribute  = modDwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsMinimizeBox = 0x00020000
	wmClose       = 0x0010
	wmEraseBkgnd  = 0x0014
	wmQSUpdate    = wmApp + 11
	wmQSAttention = wmApp + 12
	wmQSSession   = wmApp + 13 // a session began (wparam 1) or ended (0)
	wmQSFull      = wmApp + 14 // the person asked for full access
	wmSize        = 0x0005
	sizeRestored  = 0
	swRestore     = 9
	swShow        = 5
	swMinimize    = 6
	dtWordBreak   = 0x0010
	dtCenter      = 0x0001
	smWidth       = 0
	smHeight      = 1
	qsClass       = "LinagerQuickSupport"
	qsWidth       = 380
	// a click that was on its way when the question appeared must not answer it
	qsClickGuard = 700 * time.Millisecond
)

const (
	qsPageStatus = iota
	qsPageAsk
	qsPageSession
	qsPageRevoked
)

// QSWindow is the window; it implements QSUI.
type QSWindow struct {
	// Disconnect receives a value when the person ends the connection.
	Disconnect chan struct{}
	// OnFullAccess is called when the person asks for full access (a program without the rights of an administrator). It runs
	// on the thread of the window, with that window as the owner of the question of Windows: a question asked from elsewhere
	// may stay hidden behind other windows. It returns when the person has answered; nil means the rights are on the way.
	OnFullAccess func(owner uintptr) error

	mu      sync.Mutex
	hwnd    uintptr
	ready   chan struct{}
	lang    string
	text    qsText
	host    string
	limited bool
	online  bool
	revoked bool
	ask     *QSOperator
	askAt   time.Time
	askTill time.Time
	reply   chan bool
	session *QSOperator
	since   time.Time
	shown   int // the page the window was laid out for
	buttons [2]winRect
	asking  bool   // the question of Windows is open
	failed  string // why the last try to get the rights did not work
}

// NewQSWindow prepares the window. limited: the program has no administrator rights.
func NewQSWindow(limited bool) *QSWindow {
	lang := noticeLang(noticeUILanguage())
	return &QSWindow{Disconnect: make(chan struct{}, 1), ready: make(chan struct{}), lang: lang, text: qsStrings(lang), host: hostname(), limited: limited, shown: -1}
}

// Current is who is connected now, or nil.
func (w *QSWindow) Current() *QSOperator {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.session
}

// Close closes the window as the person would.
func (w *QSWindow) Close() { w.post(wmClose) }

// disconnect passes on the wish of the person.
func (w *QSWindow) disconnect() {
	select {
	case w.Disconnect <- struct{}{}:
	default:
	}
}

// fullAccess passes on the other one: to the thread of the window.
func (w *QSWindow) fullAccess() { w.post(wmQSFull) }

// askFull asks Windows for the rights, on the thread of the window.
func (w *QSWindow) askFull(hwnd uintptr) {
	w.mu.Lock()
	if w.OnFullAccess == nil || !w.limited || w.asking {
		w.mu.Unlock()
		return
	}
	w.asking, w.failed = true, ""
	w.mu.Unlock()
	// the window comes forward first: the question belongs to it
	_, _, _ = procShowWindow.Call(hwnd, swRestore)
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	w.layout(hwnd)
	_, _, _ = procUpdateWindow.Call(hwnd)
	err := w.OnFullAccess(hwnd)
	w.mu.Lock()
	w.asking = false
	var code windows.Errno
	switch {
	case err == nil, errors.Is(err, windows.ERROR_CANCELLED): // the person said no: nothing to explain
	case errors.As(err, &code):
		w.failed = fmt.Sprintf(w.text.FullFailed, uint32(code))
	default:
		w.failed = fmt.Sprintf(w.text.FullFailed, uint32(0))
	}
	w.mu.Unlock()
	w.layout(hwnd)
}

func (w *QSWindow) post(msg uintptr) { w.postWith(msg, 0) }

func (w *QSWindow) postWith(msg, wparam uintptr) {
	<-w.ready
	w.mu.Lock()
	h := w.hwnd
	w.mu.Unlock()
	if h != 0 {
		_, _, _ = procPostMessage.Call(h, msg, wparam, 0)
	}
}

// Status implements QSUI.
func (w *QSWindow) Status(state string) {
	w.mu.Lock()
	w.online = state == QSOnline
	w.mu.Unlock()
	w.post(wmQSUpdate)
}

// Session implements QSUI: during a session the panel in the corner says who is connected, and the window steps aside.
func (w *QSWindow) Session(op *QSOperator) {
	w.mu.Lock()
	began := op != nil && w.session == nil
	ended := op == nil && w.session != nil
	if began {
		w.since = time.Now()
	}
	w.session = op
	limited, text := w.limited, w.text
	w.mu.Unlock()
	if op == nil {
		noticeShow(assist.Notice{})
	} else {
		q := &noticeQS{text: text, disconnect: w.disconnect}
		if limited {
			q.full = w.fullAccess
		}
		noticeState.mu.Lock()
		noticeState.qs = q
		noticeState.mu.Unlock()
		noticeShow(assist.Notice{Operators: []assist.NoticeOp{{Name: op.Name}}})
	}
	// the window steps aside and comes back on its own thread, in this order with its own layout
	switch {
	case began:
		w.postWith(wmQSSession, 1)
	case ended:
		w.postWith(wmQSSession, 0)
	default:
		w.post(wmQSUpdate)
	}
}

// Revoked shows that the file is no longer valid.
func (w *QSWindow) Revoked() {
	w.mu.Lock()
	w.revoked, w.session, w.ask = true, nil, nil
	w.mu.Unlock()
	noticeShow(assist.Notice{})
	w.post(wmQSAttention)
}

// Ask implements QSUI.
func (w *QSWindow) Ask(ctx context.Context, op QSOperator) bool {
	reply := make(chan bool, 1)
	w.mu.Lock()
	who := op
	w.ask, w.reply, w.askAt = &who, reply, time.Now()
	if d, ok := ctx.Deadline(); ok {
		w.askTill = d
	} else {
		w.askTill = time.Now().Add(time.Minute)
	}
	w.mu.Unlock()
	w.post(wmQSAttention)
	defer func() {
		w.mu.Lock()
		if w.reply == reply {
			w.ask, w.reply = nil, nil
		}
		w.mu.Unlock()
		w.post(wmQSUpdate)
	}()
	select {
	case ok := <-reply:
		return ok
	case <-ctx.Done():
		return false
	}
}

func (w *QSWindow) pageLocked() int {
	switch {
	case w.revoked:
		return qsPageRevoked
	case w.ask != nil:
		return qsPageAsk
	case w.session != nil:
		return qsPageSession
	}
	return qsPageStatus
}

func (w *QSWindow) heightLocked(page int) int {
	switch page {
	case qsPageAsk:
		return 250
	case qsPageSession:
		return 176
	case qsPageStatus:
		switch {
		case w.limited && w.failed != "":
			return 312
		case w.limited:
			return 246
		}
		return 176
	}
	return 186
}

var (
	qsActive   *QSWindow
	qsProcOnce sync.Once
	qsProcCb   uintptr
)

// Run shows the window and returns when the person closes it. It must be called once, and keeps its thread.
func (w *QSWindow) Run() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	setDPIAware()
	qsActive = w
	qsProcOnce.Do(func() { qsProcCb = windows.NewCallback(qsWndProc) })
	inst, _, _ := procGetModuleHandle.Call(0)
	cur, _, _ := procLoadCursor.Call(0, idcArrow)
	class, _ := windows.UTF16PtrFromString(qsClass)
	icon, _, _ := procLoadIcon.Call(inst, 1) // the icon of the application, in the resources of the program
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), WndProc: qsProcCb, Instance: inst, Cursor: cur, ClassName: class, Icon: icon, IconSm: icon}
	_, _, _ = procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	// the question for the rights of an administrator goes through the shell, which wants COM on the thread that asks
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE); err == nil {
		defer windows.CoUninitialize()
	}
	title, _ := windows.UTF16PtrFromString("Linager_QS")
	hwnd, _, _ := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)),
		wsCaption|wsSysMenu|wsMinimizeBox, 0, 0, 100, 100, 0, 0, inst, 0)
	if hwnd == 0 {
		close(w.ready)
		return
	}
	dark := int32(1)
	if procDwmSetWindowAttribute.Find() == nil {
		_, _, _ = procDwmSetWindowAttribute.Call(hwnd, 20 /* DWMWA_USE_IMMERSIVE_DARK_MODE */, uintptr(unsafe.Pointer(&dark)), 4)
	}
	w.mu.Lock()
	w.hwnd = hwnd
	w.mu.Unlock()
	close(w.ready)
	w.layout(hwnd)
	_, _, _ = procShowWindow.Call(hwnd, swShow)
	_, _, _ = procSetForegroundWindow.Call(hwnd)
	_, _, _ = procSetTimer.Call(hwnd, 1, 1000, 0)
	var m winMsg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 { //nolint:gosec // a BOOL
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	w.mu.Lock()
	w.hwnd = 0
	reply := w.reply
	w.mu.Unlock()
	if reply != nil {
		select {
		case reply <- false:
		default:
		}
	}
}

// layout sizes the window for its page and places it: in the middle for a question or the state, in the corner during a
// session so that it does not cover what is being worked on.
func (w *QSWindow) layout(hwnd uintptr) {
	// a minimized window keeps the size it will come back with: it is sized when it is on the screen again
	if r, _, _ := procIsIconic.Call(hwnd); r != 0 {
		return
	}
	s := noticeScale()
	w.mu.Lock()
	page := w.pageLocked()
	height := w.heightLocked(page)
	moved := page != w.shown
	w.shown = page
	w.mu.Unlock()
	r := winRect{0, 0, int32(qsWidth * s), int32(float64(height) * s)}
	_, _, _ = procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), wsCaption|wsSysMenu|wsMinimizeBox, 0, 0)
	cw, ch := r.Right-r.Left, r.Bottom-r.Top
	if moved {
		x, y := (int32(metric(smWidth))-cw)/2, (int32(metric(smHeight))-ch)/2 //nolint:gosec // screen pixels
		after := ^uintptr(1)                                                  // HWND_NOTOPMOST
		if page == qsPageAsk {
			after = hwndTopmost // the question stays in sight; during a session the panel does
		}
		_, _, _ = procSetWindowPos.Call(hwnd, after, wp(x), wp(y), wp(cw), wp(ch), swpNoActivate)
	} else {
		_, _, _ = procSetWindowPos.Call(hwnd, 0, 0, 0, wp(cw), wp(ch), swpNoActivate|0x0004|0x0002) // SWP_NOZORDER, SWP_NOMOVE
	}
	_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
}

func qsWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	w := qsActive
	switch msg {
	case wmEraseBkgnd:
		return 1
	case wmPaint:
		w.paint(hwnd)
		return 0
	case wmTimer:
		_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmQSUpdate:
		w.layout(hwnd)
		return 0
	case wmQSSession:
		if wparam == 1 {
			w.layout(hwnd)
			_, _, _ = procShowWindow.Call(hwnd, swMinimize)
		} else {
			_, _, _ = procShowWindow.Call(hwnd, swShowNoActiv)
			w.layout(hwnd)
		}
		return 0
	case wmQSFull:
		w.askFull(hwnd)
		return 0
	case wmSize:
		if wparam == sizeRestored {
			w.mu.Lock()
			stale := w.shown >= 0 && w.shown != w.pageLocked() // brought back from the taskbar on another page
			w.mu.Unlock()
			if stale {
				_, _, _ = procPostMessage.Call(hwnd, wmQSUpdate, 0, 0)
			}
		}
	case wmQSAttention:
		_, _, _ = procShowWindow.Call(hwnd, swRestore)
		w.layout(hwnd)
		_, _, _ = procSetForegroundWindow.Call(hwnd)
		_, _, _ = procMessageBeep.Call(0x40)
		return 0
	case wmLButtonUp:
		w.click(hwnd, int32(int16(lparam&0xffff)), int32(int16((lparam>>16)&0xffff))) //nolint:gosec // coordinates
		return 0
	case wmClose:
		_, _, _ = procKillTimer.Call(hwnd, 1)
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wparam, lparam)
	return r
}

func inRect(r winRect, x, y int32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

func (w *QSWindow) click(hwnd uintptr, x, y int32) {
	w.mu.Lock()
	page, b, reply, askAt := w.pageLocked(), w.buttons, w.reply, w.askAt
	w.mu.Unlock()
	switch page {
	case qsPageStatus:
		if inRect(b[1], x, y) {
			w.fullAccess()
		}
	case qsPageAsk:
		if time.Since(askAt) < qsClickGuard || reply == nil {
			return
		}
		for i, ok := range []bool{false, true} { // decline, allow
			if inRect(b[i], x, y) {
				select {
				case reply <- ok:
				default:
				}
			}
		}
	case qsPageSession:
		if inRect(b[1], x, y) {
			w.disconnect()
		}
	case qsPageRevoked:
		if inRect(b[1], x, y) {
			_, _, _ = procPostMessage.Call(hwnd, wmClose, 0, 0)
		}
	}
}

// drawLines draws a text wrapped into a rectangle.
func drawLines(dc uintptr, text string, r winRect, color uintptr) {
	u, err := windows.UTF16FromString(text)
	if err != nil || text == "" {
		return
	}
	_, _, _ = procSetTextColor.Call(dc, color)
	_, _, _ = procDrawText.Call(dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&r)), dtWordBreak|dtNoPrefix)
}

func (w *QSWindow) paint(hwnd uintptr) {
	var ps paintStruct
	screen, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if screen == 0 {
		return
	}
	defer func() { _, _, _ = procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps))) }()
	s := noticeScale()
	px := func(v float64) int32 { return int32(v * s) }
	w.mu.Lock()
	defer w.mu.Unlock()
	page := w.pageLocked()
	width, height := px(qsWidth), px(float64(w.heightLocked(page)))

	// drawn into a bitmap first: the countdown repaints every second and must not flicker
	dc, _, _ := procCreateCompatibleDC.Call(screen)
	bmp, _, _ := procCreateCompatibleBitmap.Call(screen, wp(width), wp(height))
	old, _, _ := procSelectObject.Call(dc, bmp)
	defer func() {
		_, _, _ = procBitBlt.Call(screen, 0, 0, wp(width), wp(height), dc, 0, 0, srcCopy)
		_, _, _ = procSelectObject.Call(dc, old)
		_, _, _ = procDeleteObject.Call(bmp)
		_, _, _ = procDeleteDC.Call(dc)
	}()
	fillBox(dc, 0, 0, width, height, colBG)
	_, _, _ = procSetBkMode.Call(dc, bkTransparent)

	title := noticeFont(s, 15, fwSemiBold)
	bold := noticeFont(s, 13, fwSemiBold)
	body := noticeFont(s, 12, fwNormal)
	small := noticeFont(s, 11, fwNormal)
	first, _, _ := procSelectObject.Call(dc, title)
	defer func() {
		_, _, _ = procSelectObject.Call(dc, first)
		for _, f := range []uintptr{title, bold, body, small} {
			_, _, _ = procDeleteObject.Call(f)
		}
	}()

	drawLogo(dc, px(16), px(16), max(px(2), 2))
	drawText(dc, "Quick Support", winRect{px(54), px(14), width - px(16), px(32)}, dtVCenter, colText)
	_, _, _ = procSelectObject.Call(dc, small)
	drawText(dc, "Linager · "+w.host, winRect{px(54), px(32), width - px(16), px(47)}, dtVCenter|dtEndEllipsis, colDim)
	fillBox(dc, px(16), px(58), width-px(32), max(px(1), 1), colBorder)

	head := func(text string, color uintptr, dot bool) {
		x := px(16)
		if dot {
			fillRound(dc, color, color, x, px(77), px(9), px(9), px(4))
			x += px(18)
		}
		_, _, _ = procSelectObject.Call(dc, bold)
		drawText(dc, text, winRect{x, px(72), width - px(16), px(92)}, dtVCenter|dtEndEllipsis, colText)
	}
	para := func(text string, top, bottom float64, color uintptr) {
		_, _, _ = procSelectObject.Call(dc, body)
		drawLines(dc, text, winRect{px(16), px(top), width - px(16), px(bottom)}, color)
	}
	button := func(i int, text string, left, w2 int32, fill, fg uintptr) {
		top := height - px(46)
		r := winRect{left, top, left + w2, top + px(32)}
		fillRound(dc, fill, fill, r.Left, r.Top, w2, px(32), px(8))
		_, _, _ = procSelectObject.Call(dc, bold)
		drawText(dc, text, r, dtVCenter|dtCenter, fg)
		w.buttons[i] = r
	}
	w.buttons = [2]winRect{}
	t := w.text
	colHint := rgb(184, 186, 190) // the grey of the secondary text was too faint to read here
	switch page {
	case qsPageStatus:
		if w.online {
			head(t.Ready, colOK, true)
			para(t.ReadyHint, 100, 150, colHint)
		} else {
			head(t.Connecting, colWarn, true)
			para(t.ConnectingHint, 100, 150, colHint)
		}
		if w.limited {
			para(t.FullHint, 160, 192, colWarn)
			if w.failed != "" {
				para(w.failed, 196, 262, colWarn)
			}
			label := t.Full
			if w.asking {
				label = t.FullWaiting
			}
			button(1, label, px(16), width-px(32), colBlue, rgb(255, 255, 255))
		}
	case qsPageAsk:
		head(w.ask.Name+" "+t.Asks, colWarn, true)
		para(t.AskText, 100, 180, colText)
		left := int(time.Until(w.askTill).Seconds())
		half := (width - px(40)) / 2
		deny := t.Deny
		if left > 0 {
			deny += " (" + strconv.Itoa(left) + ")"
		}
		button(0, deny, px(16), half, colLine, colText)
		button(1, t.Allow, px(24)+half, half, colBlue, rgb(255, 255, 255))
	case qsPageSession:
		head(t.Connected+" "+w.session.Name, colOK, true)
		para(noticeSince(w.lang, w.since, time.Now()), 100, 120, colHint)
		button(1, t.Disconnect, px(16), width-px(32), rgb(190, 60, 60), rgb(255, 255, 255))
	case qsPageRevoked:
		head(t.Revoked, colWarn, true)
		para(t.RevokedHint, 100, 135, colHint)
		button(1, t.Close, px(16), width-px(32), colLine, colText)
	}
}
