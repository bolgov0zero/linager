//go:build windows

package agent

import (
	"context"
	"runtime"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/bolgov0zero/linager/internal/assist"
)

// The window of Quick Support: a small light card ("Milk" of the application). Before the start it has the switch of the terminal
// and the files; then it says where things stand and asks before anybody connects, and once more before the terminal and the files
// are opened. It is drawn by hand like the notice of the Assistant (assist_notice_windows.go), whose helpers it uses.

var (
	procAdjustWindowRectEx     = modUser32.NewProc("AdjustWindowRectEx")
	procSetForegroundWindow    = modUser32.NewProc("SetForegroundWindow")
	procMessageBeep            = modUser32.NewProc("MessageBeep")
	procLoadIcon               = modUser32.NewProc("LoadIconW")
	procIsIconic               = modUser32.NewProc("IsIconic")
	procCreateCompatibleBitmap = modGdi32.NewProc("CreateCompatibleBitmap")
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
	wmLButtonDown = 0x0201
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
	qsPageStart = iota
	qsPageStatus
	qsPageAsk
	qsPageFiles
	qsPageSession
	qsPageRevoked
)

// what a press can land on
const (
	qsLeft   = iota // the left button of a question
	qsMain          // the button on the right of a question, or the only one
	qsSwitch        // the row of the switch
	qsTargets
)

// QSWindow is the window; it implements QSUI.
type QSWindow struct {
	// Disconnect receives a value when the person ends the connection.
	Disconnect chan struct{}
	// Start receives, once, the switch of the terminal and the files when the person starts the program.
	Start chan bool

	mu      sync.Mutex
	hwnd    uintptr
	ready   chan struct{}
	lang    string
	text    qsText
	host    string
	started bool
	files   bool // the switch
	online  bool
	revoked bool
	ask     *QSOperator
	askKind int // qsPageAsk or qsPageFiles
	askAt   time.Time
	askTill time.Time
	reply   chan bool
	session *QSOperator
	since   time.Time
	shown   int // the page the window was laid out for
	targets [qsTargets]winRect
	// the press a release must belong to: a click is both, on the same thing of the same page
	downOn, downPage int
}

// NewQSWindow prepares the window.
func NewQSWindow() *QSWindow {
	lang := noticeLang(noticeUILanguage())
	return &QSWindow{Disconnect: make(chan struct{}, 1), Start: make(chan bool, 1), ready: make(chan struct{}), lang: lang,
		text: qsStrings(lang), host: hostname(), shown: -1, downOn: -1}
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
	text := w.text
	w.mu.Unlock()
	if op == nil {
		noticeShow(assist.Notice{})
	} else {
		noticeState.mu.Lock()
		noticeState.qs = &noticeQS{text: text, disconnect: w.disconnect}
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
	return w.question(ctx, op, qsPageAsk)
}

// AskFiles implements QSUI.
func (w *QSWindow) AskFiles(ctx context.Context, op QSOperator) bool {
	return w.question(ctx, op, qsPageFiles)
}

// question puts a question on the screen and waits for the answer.
func (w *QSWindow) question(ctx context.Context, op QSOperator, kind int) bool {
	reply := make(chan bool, 1)
	w.mu.Lock()
	who := op
	w.ask, w.askKind, w.reply, w.askAt, w.downOn = &who, kind, reply, time.Now(), -1
	if d, ok := ctx.Deadline(); ok {
		w.askTill = d
	} else {
		w.askTill = time.Now().Add(time.Minute)
	}
	w.mu.Unlock()
	w.post(wmQSAttention)
	defer func() {
		w.mu.Lock()
		mine := w.reply == reply
		if mine {
			w.ask, w.reply = nil, nil
		}
		during := w.session != nil
		w.mu.Unlock()
		if mine && during {
			w.postWith(wmQSSession, 1) // the window steps aside again
			return
		}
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
	case !w.started:
		return qsPageStart
	case w.ask != nil:
		return w.askKind
	case w.session != nil:
		return qsPageSession
	}
	return qsPageStatus
}

func (w *QSWindow) heightLocked(page int) int {
	switch page {
	case qsPageStart:
		return 200
	case qsPageAsk, qsPageFiles:
		return 262
	case qsPageSession:
		return 176
	case qsPageStatus:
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
	title, _ := windows.UTF16PtrFromString("Linager_QS")
	hwnd, _, _ := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)),
		wsCaption|wsSysMenu|wsMinimizeBox, 0, 0, 100, 100, 0, 0, inst, 0)
	if hwnd == 0 {
		close(w.ready)
		return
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

// layout sizes the window for its page and places it in the middle when the page changed.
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
		if page == qsPageAsk || page == qsPageFiles {
			after = hwndTopmost // a question stays in sight; during a session the panel does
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
		w.mu.Lock()
		asking := w.ask != nil
		w.mu.Unlock()
		if wparam == 1 && !asking {
			w.layout(hwnd)
			_, _, _ = procShowWindow.Call(hwnd, swMinimize)
		} else if wparam == 0 {
			_, _, _ = procShowWindow.Call(hwnd, swShowNoActiv)
			w.layout(hwnd)
		}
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
	case wmLButtonDown:
		w.press(int32(int16(lparam&0xffff)), int32(int16((lparam>>16)&0xffff))) //nolint:gosec // coordinates
		return 0
	case wmLButtonUp:
		w.release(hwnd, int32(int16(lparam&0xffff)), int32(int16((lparam>>16)&0xffff))) //nolint:gosec // coordinates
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

func (w *QSWindow) targetLocked(x, y int32) int {
	for i, r := range w.targets {
		if inRect(r, x, y) {
			return i
		}
	}
	return -1
}

func (w *QSWindow) press(x, y int32) {
	w.mu.Lock()
	defer w.mu.Unlock()
	page := w.pageLocked()
	w.downOn, w.downPage = w.targetLocked(x, y), page
	if (page == qsPageAsk || page == qsPageFiles) && time.Since(w.askAt) < qsClickGuard {
		w.downOn = -1
	}
}

// release makes the click: only what was pressed after the page appeared answers it, so a press that began elsewhere (before a
// question was on the screen) does nothing.
func (w *QSWindow) release(hwnd uintptr, x, y int32) {
	w.mu.Lock()
	page, hit := w.pageLocked(), w.targetLocked(x, y)
	if hit < 0 || hit != w.downOn || page != w.downPage {
		w.downOn = -1
		w.mu.Unlock()
		return
	}
	w.downOn = -1
	reply := w.reply
	var start, files bool
	if page == qsPageStart {
		switch hit {
		case qsSwitch:
			w.files = !w.files
		case qsMain:
			w.started, start, files = true, true, w.files
		}
	}
	w.mu.Unlock()
	switch page {
	case qsPageStart:
		if start {
			w.Start <- files
		}
		w.layout(hwnd)
	case qsPageAsk, qsPageFiles:
		if reply != nil {
			select {
			case reply <- hit == qsMain:
			default:
			}
		}
	case qsPageSession:
		w.disconnect()
	case qsPageRevoked:
		_, _, _ = procPostMessage.Call(hwnd, wmClose, 0, 0)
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
	fillBox(dc, 0, 0, width, height, qsColBG)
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
	drawText(dc, "Quick Support", winRect{px(54), px(14), width - px(16), px(32)}, dtVCenter, qsColText)
	_, _, _ = procSelectObject.Call(dc, small)
	drawText(dc, "Linager · "+w.host, winRect{px(54), px(32), width - px(16), px(47)}, dtVCenter|dtEndEllipsis, qsColDim)
	fillBox(dc, px(16), px(58), width-px(32), max(px(1), 1), qsColBorder)

	head := func(text string, color uintptr, dot bool) {
		x := px(16)
		if dot {
			fillRound(dc, color, color, x, px(77), px(9), px(9), px(4))
			x += px(18)
		}
		_, _, _ = procSelectObject.Call(dc, bold)
		drawText(dc, text, winRect{x, px(72), width - px(16), px(92)}, dtVCenter|dtEndEllipsis, qsColText)
	}
	para := func(text string, top, bottom float64, color uintptr) {
		_, _, _ = procSelectObject.Call(dc, body)
		drawLines(dc, text, winRect{px(16), px(top), width - px(16), px(bottom)}, color)
	}
	button := func(i int, text string, left, w2 int32, fill, pen, fg uintptr) {
		top := height - px(46)
		r := winRect{left, top, left + w2, top + px(32)}
		fillRound(dc, fill, pen, r.Left, r.Top, w2, px(32), px(8))
		_, _, _ = procSelectObject.Call(dc, bold)
		drawText(dc, text, r, dtVCenter|dtCenter, fg)
		w.targets[i] = r
	}
	w.targets = [qsTargets]winRect{}
	t := w.text
	white := rgb(255, 255, 255)
	switch page {
	case qsPageStart:
		_, _, _ = procSelectObject.Call(dc, bold)
		drawText(dc, t.Option, winRect{px(16), px(74), width - px(72), px(96)}, dtVCenter|dtEndEllipsis, qsColText)
		track, knob := qsColOff, width-px(56)+px(3)
		if w.files {
			track, knob = qsColAccent, width-px(56)+px(21)
		}
		fillRound(dc, track, track, width-px(56), px(74), px(40), px(22), px(11))
		fillRound(dc, qsColSurface, qsColSurface, knob, px(77), px(16), px(16), px(8))
		w.targets[qsSwitch] = winRect{px(8), px(68), width - px(8), px(102)}
		para(t.OptionHint, 106, 140, qsColText2)
		button(qsMain, t.Start, px(16), width-px(32), qsColAccent, qsColAccent, white)
	case qsPageStatus:
		if w.online {
			head(t.Ready, qsColOK, true)
			para(t.ReadyHint, 100, 150, qsColText2)
		} else {
			head(t.Connecting, qsColWarn, true)
			para(t.ConnectingHint, 100, 150, qsColText2)
		}
	case qsPageAsk, qsPageFiles:
		asks, text := t.Asks, t.AskText
		if page == qsPageFiles {
			asks, text = t.AsksFiles, t.AskFilesText
		}
		// the name and what is asked may need two lines
		fillRound(dc, qsColWarn, qsColWarn, px(16), px(77), px(9), px(9), px(4))
		_, _, _ = procSelectObject.Call(dc, bold)
		drawLines(dc, w.ask.Name+" "+asks, winRect{px(34), px(73), width - px(16), px(112)}, qsColText)
		para(text, 120, 190, qsColText2)
		left := int(time.Until(w.askTill).Seconds())
		half := (width - px(40)) / 2
		deny := t.Deny
		if left > 0 {
			deny += " (" + strconv.Itoa(left) + ")"
		}
		button(qsLeft, deny, px(16), half, qsColSurface, qsColBorderH, qsColText)
		button(qsMain, t.Allow, px(24)+half, half, qsColAccent, qsColAccent, white)
	case qsPageSession:
		head(t.Connected+" "+w.session.Name, qsColOK, true)
		para(noticeSince(w.lang, w.since, time.Now()), 100, 120, qsColText2)
		button(qsMain, t.Disconnect, px(16), width-px(32), qsColCrit, qsColCrit, white)
	case qsPageRevoked:
		head(t.Revoked, qsColWarn, true)
		para(t.RevokedHint, 100, 135, qsColText2)
		button(qsMain, t.Close, px(16), width-px(32), qsColSurface, qsColBorderH, qsColText)
	}
}
