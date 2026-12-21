//go:build windows

package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/bolgov0zero/linager/internal/assist"
)

// The notice on the computer: a small window in the bottom right corner of the screen of the person at the computer that says who is
// connected through the Assistant (variant A of docs/design/redesign/assistant-notice.html: a card with the names and what each may do).
// It cannot be closed while somebody is connected, but it folds into a square with an icon, and a click on the square unfolds it.
//
// Every Assistant that is open on the session has a helper process of its own, and each of them is told the same list. One notice is
// enough, so the helpers share a named mutex of the session ("Local\" is the namespace of the session): the one that holds it draws the
// window. When the owner goes, the panel sends the list again to the helpers that are left (the list changed), and one of them takes over.
// The window lives on a thread of its own with its own message loop; it never touches the thread that grabs the screen.

var (
	procRegisterClassEx   = modUser32.NewProc("RegisterClassExW")
	procCreateWindowEx    = modUser32.NewProc("CreateWindowExW")
	procDefWindowProc     = modUser32.NewProc("DefWindowProcW")
	procShowWindow        = modUser32.NewProc("ShowWindow")
	procGetMessage        = modUser32.NewProc("GetMessageW")
	procTranslateMessage  = modUser32.NewProc("TranslateMessage")
	procDispatchMessage   = modUser32.NewProc("DispatchMessageW")
	procPostMessage       = modUser32.NewProc("PostMessageW")
	procPostQuitMessage   = modUser32.NewProc("PostQuitMessage")
	procDestroyWindow     = modUser32.NewProc("DestroyWindow")
	procBeginPaint        = modUser32.NewProc("BeginPaint")
	procEndPaint          = modUser32.NewProc("EndPaint")
	procInvalidateRect    = modUser32.NewProc("InvalidateRect")
	procSetWindowPos      = modUser32.NewProc("SetWindowPos")
	procSetWindowRgn      = modUser32.NewProc("SetWindowRgn")
	procSystemParamsInfo  = modUser32.NewProc("SystemParametersInfoW")
	procSetTimer          = modUser32.NewProc("SetTimer")
	procKillTimer         = modUser32.NewProc("KillTimer")
	procDrawText          = modUser32.NewProc("DrawTextW")
	procLoadCursor        = modUser32.NewProc("LoadCursorW")
	procGetDpiForSystem   = modUser32.NewProc("GetDpiForSystem")
	procCreateSolidBrush  = modGdi32.NewProc("CreateSolidBrush")
	procFillRect          = modUser32.NewProc("FillRect")
	procCreatePen         = modGdi32.NewProc("CreatePen")
	procRoundRect         = modGdi32.NewProc("RoundRect")
	procMoveToEx          = modGdi32.NewProc("MoveToEx")
	procLineTo            = modGdi32.NewProc("LineTo")
	procSetBkMode         = modGdi32.NewProc("SetBkMode")
	procSetTextColor      = modGdi32.NewProc("SetTextColor")
	procCreateFont        = modGdi32.NewProc("CreateFontW")
	procCreateRoundRgn    = modGdi32.NewProc("CreateRoundRectRgn")
	procCreateMutex       = modKernel32.NewProc("CreateMutexW")
	procGetModuleHandle   = modKernel32.NewProc("GetModuleHandleW")
	procGetUserDefaultUIL = modKernel32.NewProc("GetUserDefaultUILanguage")
)

const (
	wsPopup         = 0x80000000
	wsExTopmost     = 0x00000008
	wsExToolWindow  = 0x00000080
	wsExNoActivate  = 0x08000000
	wmDestroy       = 0x0002
	wmPaint         = 0x000F
	wmTimer         = 0x0113
	wmLButtonUp     = 0x0202
	wmMouseActivate = 0x0021
	wmApp           = 0x8000
	wmNoticeUpdate  = wmApp + 1
	wmNoticeClose   = wmApp + 2
	maNoActivate    = 3
	swShowNoActiv   = 4
	swpNoActivate   = 0x0010
	swpShowWindow   = 0x0040
	hwndTopmost     = ^uintptr(0) // -1
	spiGetWorkArea  = 0x0030
	idcArrow        = 32512
	dtLeft          = 0x0000
	dtRight         = 0x0002
	dtVCenter       = 0x0004
	dtSingleLine    = 0x0020
	dtNoPrefix      = 0x0800
	dtEndEllipsis   = 0x8000
	bkTransparent   = 1
	psSolid         = 0
	fwNormal        = 400
	fwSemiBold      = 600
	errAlreadyExist = 183
	noticeTimerID   = 1
	noticeMutexName = `Local\LinagerAssistantNotice`
	noticeClass     = "LinagerAssistantNotice"
)

type winRect struct{ Left, Top, Right, Bottom int32 }

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type paintStruct struct {
	DC        uintptr
	Erase     int32
	Paint     winRect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	PtX     int32
	PtY     int32
}

// noticeState is the one notice of this process: what it says, the window and the mutex that makes it the only one in the session.
var noticeState struct {
	mu      sync.Mutex
	ops     []assist.NoticeOp
	locked  bool // an operator has switched the keyboard and the mouse off: one more row, and the window stays while it is so
	hwnd    uintptr
	mutex   windows.Handle // held while this process owns the notice
	started time.Time
	folded  bool
	lang    string
	// qs: the panel of Quick Support. It has its own words and buttons, and no mode beside the names (it is always control).
	qs     *noticeQS
	button winRect // disconnect (Quick Support)
}

// noticeQS is what the panel of Quick Support has that the notice of the Assistant has not.
type noticeQS struct {
	text       qsText
	disconnect func()
}

const noticeMutexQS = `Local\LinagerQuickSupportPanel`

// noticeExtra is the height the button of Quick Support adds under the list.
func noticeExtra(q *noticeQS) float64 {
	if q == nil {
		return 0
	}
	return 40
}

// noticePalette are the colours of the card.
type noticePalette struct{ bg, border, line, text, dim, warn, warnS, ok, accent, accentS uintptr }

// the notice of the Assistant is in the graphite of the application, the panel of Quick Support in the light "Milk"
var (
	noticeDark  = noticePalette{colBG, colBorder, colLine, colText, colDim, colWarn, colWarnS, colOK, colAccent, colAccentS}
	noticeLight = noticePalette{bg: qsColBG, border: qsColBorderH, line: qsColBorder, text: qsColText, dim: qsColDim, warn: qsColWarn,
		warnS: qsColWarnS, ok: qsColOK, accent: qsColAccent, accentS: qsColAccentS}
)

var (
	noticeProcOnce sync.Once
	noticeProcCb   uintptr
)

// ShowNotice shows the notice to the person at the computer, changes it, or takes it away (an empty list).
func (h *winHost) ShowNotice(n assist.Notice) { noticeShow(n) }

func noticeShow(n assist.Notice) {
	noticeState.mu.Lock()
	noticeState.ops = n.Operators
	noticeState.locked = n.Locked
	if len(n.Operators) == 0 && !n.Locked {
		if noticeState.hwnd != 0 {
			_, _, _ = procPostMessage.Call(noticeState.hwnd, wmNoticeClose, 0, 0)
		} else {
			noticeReleaseLocked()
		}
		noticeState.mu.Unlock()
		return
	}
	if noticeState.hwnd != 0 {
		_, _, _ = procPostMessage.Call(noticeState.hwnd, wmNoticeUpdate, 0, 0)
		noticeState.mu.Unlock()
		return
	}
	if noticeState.mutex == 0 {
		mutex := noticeMutexName
		if noticeState.qs != nil {
			mutex = noticeMutexQS // an agent on the same computer keeps its own notice
		}
		name, err := windows.UTF16PtrFromString(mutex)
		if err != nil {
			noticeState.mu.Unlock()
			return
		}
		r, _, e := procCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
		if r == 0 {
			noticeState.mu.Unlock()
			return
		}
		var errno windows.Errno
		if errors.As(e, &errno) && errno == errAlreadyExist {
			_ = windows.CloseHandle(windows.Handle(r)) // another helper of this session shows it
			noticeState.mu.Unlock()
			return
		}
		noticeState.mutex = windows.Handle(r)
	}
	noticeState.started = time.Now()
	noticeState.folded = false
	noticeState.lang = noticeLang(noticeUILanguage())
	ready := make(chan struct{})
	noticeState.mu.Unlock() // the thread of the window takes the lock itself
	go noticeThread(ready)
	<-ready
}

func noticeUILanguage() uint16 {
	r, _, _ := procGetUserDefaultUIL.Call()
	return uint16(r) //nolint:gosec // a small number of pixels or a message parameter
}

// noticeReleaseLocked lets the session have a notice of another helper (noticeState.mu is held).
func noticeReleaseLocked() {
	if noticeState.mutex != 0 {
		_ = windows.CloseHandle(noticeState.mutex)
		noticeState.mutex = 0
	}
}

func noticeScale() float64 {
	r, _, _ := procGetDpiForSystem.Call()
	if r < 96 {
		return 1
	}
	return float64(r) / 96
}

// wp is a coordinate as an argument of a call: the call reads its low 32 bits.
func wp(v int32) uintptr { return uintptr(v) } //nolint:gosec // a coordinate

func rgb(r, g, b uint8) uintptr { return uintptr(r) | uintptr(g)<<8 | uintptr(b)<<16 }

// the palette of the application (the graphite of variant A)
var (
	colBG      = rgb(18, 20, 24)
	colBorder  = rgb(58, 63, 73)
	colLine    = rgb(30, 33, 39)
	colText    = rgb(230, 232, 236)
	colDim     = rgb(102, 109, 121)
	colAccent  = rgb(111, 168, 255)
	colAccentS = rgb(22, 38, 66)
	colWarn    = rgb(244, 188, 99)
	colWarnS   = rgb(52, 42, 24)
	colOK      = rgb(52, 201, 139)
	colBlue    = rgb(59, 130, 246)
)

// the palette of Quick Support ("Milk" of the application)
var (
	qsColBG      = rgb(249, 248, 245)
	qsColSurface = rgb(255, 255, 255)
	qsColBorder  = rgb(230, 227, 218)
	qsColBorderH = rgb(216, 212, 200)
	qsColText    = rgb(36, 35, 31)
	qsColText2   = rgb(91, 89, 81)
	qsColDim     = rgb(151, 148, 138)
	qsColAccent  = rgb(47, 111, 237)
	qsColAccentS = rgb(232, 239, 253)
	qsColOK      = rgb(19, 154, 100)
	qsColWarn    = rgb(201, 128, 10)
	qsColWarnS   = rgb(248, 240, 226)
	qsColCrit    = rgb(217, 63, 61)
	qsColOff     = rgb(179, 185, 196)
)

// noticeLayout is the size of the window for the list that is shown.
func noticeSize(s float64, rows int, folded bool, extra float64) (w, h int32) {
	if folded {
		return int32(48 * s), int32(48 * s)
	}
	return int32(292 * s), int32((12 + 34 + 10 + 9 + float64(rows)*25 + 10 + 18 + 10 + extra) * s)
}

// noticeRowsLocked is how many rows the window has: a row for every operator and one for the lock (noticeState.mu is held).
func noticeRowsLocked() int {
	if noticeState.locked {
		return len(noticeState.ops) + 1
	}
	return len(noticeState.ops)
}

func noticeThread(ready chan struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	noticeProcOnce.Do(func() { noticeProcCb = windows.NewCallback(noticeWndProc) })
	inst, _, _ := procGetModuleHandle.Call(0)
	cur, _, _ := procLoadCursor.Call(0, idcArrow)
	class, _ := windows.UTF16PtrFromString(noticeClass)
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), WndProc: noticeProcCb, Instance: inst, Cursor: cur, ClassName: class}
	_, _, _ = procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))) // already registered by an earlier window: fine
	noticeState.mu.Lock()
	s := noticeScale()
	w, h := noticeSize(s, noticeRowsLocked(), false, noticeExtra(noticeState.qs))
	noticeState.mu.Unlock()
	title, _ := windows.UTF16PtrFromString("Linager")
	hwnd, _, _ := procCreateWindowEx.Call(wsExTopmost|wsExToolWindow|wsExNoActivate, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)),
		wsPopup, 0, 0, uintptr(w), uintptr(h), 0, 0, inst, 0) //nolint:gosec // a small number of pixels or a message parameter
	if hwnd == 0 {
		noticeState.mu.Lock()
		noticeReleaseLocked()
		noticeState.mu.Unlock()
		close(ready)
		return
	}
	noticeState.mu.Lock()
	noticeState.hwnd = hwnd
	noticeState.mu.Unlock()
	noticeLayout(hwnd)
	_, _, _ = procShowWindow.Call(hwnd, swShowNoActiv)
	_, _, _ = procSetTimer.Call(hwnd, noticeTimerID, 30_000, 0) // the minutes since the connection
	close(ready)
	var m winMsg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 { //nolint:gosec // a small number of pixels or a message parameter
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	noticeState.mu.Lock()
	noticeState.hwnd = 0
	noticeReleaseLocked()
	noticeState.mu.Unlock()
}

// noticeLayout sizes and places the window (the corner of the work area, above the taskbar) and rounds its corners.
func noticeLayout(hwnd uintptr) {
	noticeState.mu.Lock()
	s := noticeScale()
	w, h := noticeSize(s, noticeRowsLocked(), noticeState.folded, noticeExtra(noticeState.qs))
	noticeState.mu.Unlock()
	var wa winRect
	_, _, _ = procSystemParamsInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	margin := int32(12 * s)
	x, y := wa.Right-w-margin, wa.Bottom-h-margin
	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate|swpShowWindow) //nolint:gosec // a small number of pixels or a message parameter
	radius := int32(12 * s)
	if rgn, _, _ := procCreateRoundRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(radius*2), uintptr(radius*2)); rgn != 0 { //nolint:gosec // a small number of pixels or a message parameter
		_, _, _ = procSetWindowRgn.Call(hwnd, rgn, 1) // the window owns the region now
	}
	_, _, _ = procInvalidateRect.Call(hwnd, 0, 1)
}

func noticeWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmMouseActivate:
		return maNoActivate
	case wmPaint:
		noticePaint(hwnd)
		return 0
	case wmTimer:
		_, _, _ = procInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case wmNoticeUpdate:
		noticeLayout(hwnd)
		return 0
	case wmNoticeClose:
		noticeState.mu.Lock()
		again := len(noticeState.ops) > 0 || noticeState.locked // the list came back before the window was taken away: it stays
		noticeState.mu.Unlock()
		if again {
			noticeLayout(hwnd)
			return 0
		}
		_, _, _ = procKillTimer.Call(hwnd, noticeTimerID)
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmLButtonUp:
		x, y := int32(int16(lparam&0xffff)), int32(int16((lparam>>16)&0xffff)) //nolint:gosec // a small number of pixels or a message parameter
		noticeState.mu.Lock()
		s := noticeScale()
		fold := noticeState.folded
		hit := false
		if fold {
			hit = true // anywhere on the square unfolds it
		} else {
			bx, by, bs := int32(292*s)-int32(12*s)-int32(22*s), int32(12*s), int32(22*s)
			hit = x >= bx && x <= bx+bs && y >= by && y <= by+bs
		}
		if hit {
			noticeState.folded = !fold
		}
		var act func()
		if q := noticeState.qs; q != nil && !fold && !hit && inRect(noticeState.button, x, y) {
			act = q.disconnect
		}
		noticeState.mu.Unlock()
		if hit {
			noticeLayout(hwnd)
		}
		if act != nil {
			go act()
		}
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wparam, lparam)
	return r
}

func noticeFont(s float64, px int, weight int) uintptr {
	face, _ := windows.UTF16PtrFromString("Segoe UI")
	f, _, _ := procCreateFont.Call(uintptr(int32(-int(float64(px)*s))), 0, 0, 0, uintptr(weight), 0, 0, 0, 1 /* DEFAULT_CHARSET */, 0, 0, 5 /* CLEARTYPE_QUALITY */, 0, uintptr(unsafe.Pointer(face)))
	return f
}

func drawText(dc uintptr, text string, r winRect, flags uintptr, color uintptr) {
	if text == "" {
		return
	}
	u, err := windows.UTF16FromString(text)
	if err != nil {
		return
	}
	_, _, _ = procSetTextColor.Call(dc, color)
	_, _, _ = procDrawText.Call(dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&r)), flags|dtSingleLine|dtNoPrefix)
}

func fillRound(dc, fill, pen uintptr, x, y, w, h, radius int32) {
	b, _, _ := procCreateSolidBrush.Call(fill)
	p, _, _ := procCreatePen.Call(psSolid, 1, pen)
	ob, _, _ := procSelectObject.Call(dc, b)
	op, _, _ := procSelectObject.Call(dc, p)
	_, _, _ = procRoundRect.Call(dc, wp(x), wp(y), wp(x+w), wp(y+h), wp(radius*2), wp(radius*2))
	_, _, _ = procSelectObject.Call(dc, ob)
	_, _, _ = procSelectObject.Call(dc, op)
	_, _, _ = procDeleteObject.Call(b)
	_, _, _ = procDeleteObject.Call(p)
}

func noticePaint(hwnd uintptr) {
	var ps paintStruct
	dc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	defer func() { _, _, _ = procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps))) }()
	noticeState.mu.Lock()
	ops := append([]assist.NoticeOp(nil), noticeState.ops...)
	folded, started, lang, qs := noticeState.folded, noticeState.started, noticeState.lang, noticeState.qs
	locked := noticeState.locked
	noticeState.mu.Unlock()
	s := noticeScale()
	words := noticeStrings(lang)
	pal := noticeDark
	if qs != nil {
		words.Title, words.Via = qs.text.PanelTitle, qs.text.PanelVia
		pal = noticeLight
	}
	rows := len(ops)
	if locked {
		rows++
	}
	w, h := noticeSize(s, rows, folded, noticeExtra(qs))
	px := func(v float64) int32 { return int32(v * s) }
	_, _, _ = procSetBkMode.Call(dc, bkTransparent)
	// the card: the graphite surface with the border of the application
	fillRound(dc, pal.bg, pal.border, 0, 0, w-1, h-1, px(12))
	cell := px(2) // a pixel of the logo is a square of cells: crisp at any scale
	if cell < 2 {
		cell = 2
	}
	if folded {
		// the icon of Linager, with the number of the connected on a badge at the corner and a green dot: the session is on
		drawLogo(dc, (w-14*cell)/2, (h-14*cell)/2, cell)
		if len(ops) > 1 {
			bd := px(18)
			fillRound(dc, colBlue, pal.bg, w-bd-px(3), px(3), bd, bd, bd/2)
			drawText(dc, strconv.Itoa(len(ops)), winRect{w - bd - px(3), px(3), w - px(3), px(3) + bd}, dtVCenter|0x0001 /* DT_CENTER */, rgb(255, 255, 255))
		}
		fillRound(dc, pal.ok, pal.bg, px(5), h-px(14), px(9), px(9), px(4))
		return
	}
	// the head: the tile of the logo, the title, the line under it, and the button that folds
	logo := 14 * cell
	ty := px(12) + (px(34)-logo)/2 // centred on the head
	drawLogo(dc, px(12), ty, cell)
	tx := px(12) + logo + px(10)
	bold := noticeFont(s, 13, fwSemiBold)
	small := noticeFont(s, 11, fwNormal)
	body := noticeFont(s, 12, fwNormal)
	of, _, _ := procSelectObject.Call(dc, bold)
	drawText(dc, words.Title, winRect{tx, px(11), w - px(44), px(28)}, dtVCenter|dtLeft|dtEndEllipsis, pal.text)
	_, _, _ = procSelectObject.Call(dc, small)
	drawText(dc, words.Via, winRect{tx, px(27), w - px(44), px(42)}, dtVCenter|dtLeft|dtEndEllipsis, pal.dim)
	bx, by, bs := w-px(12)-px(22), px(12), px(22)
	_, _, _ = procSelectObject.Call(dc, body)
	drawText(dc, "–", winRect{bx, by, bx + bs, by + bs}, dtVCenter|0x0001, pal.dim) // the fold button: a dash
	// the line under the head, then a row for every operator: the name, and the mode as a small chip
	ly := px(12 + 34 + 10)
	pen, _, _ := procCreatePen.Call(psSolid, 1, pal.line)
	op, _, _ := procSelectObject.Call(dc, pen)
	_, _, _ = procMoveToEx.Call(dc, wp(px(12)), wp(ly), 0)
	_, _, _ = procLineTo.Call(dc, wp(w-px(12)), wp(ly))
	_, _, _ = procSelectObject.Call(dc, op)
	_, _, _ = procDeleteObject.Call(pen)
	y := ly + px(9)
	for _, o := range ops {
		chip, chipFg, chipBg := words.Control, pal.warn, pal.warnS
		if o.Watch {
			chip, chipFg, chipBg = words.Watch, pal.accent, pal.accentS
		}
		cx := w - px(4)
		if qs == nil {
			_, _, _ = procSelectObject.Call(dc, small)
			cw := px(float64(len([]rune(chip)))*6.4 + 16)
			cx = w - px(12) - cw
			fillRound(dc, chipBg, chipBg, cx, y+px(2), cw, px(18), px(5))
			drawText(dc, chip, winRect{cx, y + px(2), cx + cw, y + px(20)}, dtVCenter|0x0001, chipFg)
		}
		_, _, _ = procSelectObject.Call(dc, bold)
		drawText(dc, o.Name, winRect{px(12), y, cx - px(8), y + px(22)}, dtVCenter|dtLeft|dtEndEllipsis, pal.text)
		y += px(25)
	}
	if locked { // the keyboard and the mouse of this computer are switched off by an operator
		_, _, _ = procSelectObject.Call(dc, bold)
		drawText(dc, words.Locked, winRect{px(12), y, w - px(12), y + px(22)}, dtVCenter|dtLeft|dtEndEllipsis, pal.warn)
		y += px(25)
	}
	// the foot: since when, and that it is in the journal
	_, _, _ = procSelectObject.Call(dc, small)
	y += px(10)
	drawText(dc, noticeSince(lang, started, time.Now()), winRect{px(12), y, w / 2, y + px(18)}, dtVCenter|dtLeft|dtEndEllipsis, pal.dim)
	drawText(dc, words.Journal, winRect{w / 2, y, w - px(12), y + px(18)}, dtVCenter|dtRight, pal.dim)
	if qs != nil {
		top := y + px(26)
		r := winRect{px(12), top, w - px(12), top + px(30)}
		fillRound(dc, qsColCrit, qsColCrit, r.Left, r.Top, r.Right-r.Left, px(30), px(8))
		_, _, _ = procSelectObject.Call(dc, bold)
		drawText(dc, qs.text.Disconnect, r, dtVCenter|0x0001, rgb(255, 255, 255))
		noticeState.mu.Lock()
		noticeState.button = r
		noticeState.mu.Unlock()
	}
	_, _, _ = procSelectObject.Call(dc, of)
	for _, f := range []uintptr{bold, small, body} {
		_, _, _ = procDeleteObject.Call(f)
	}
}

// fillBox fills a rectangle with a colour.
func fillBox(dc uintptr, x, y, w, h int32, color uintptr) {
	b, _, _ := procCreateSolidBrush.Call(color)
	r := winRect{x, y, x + w, y + h}
	_, _, _ = procFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), b)
	_, _, _ = procDeleteObject.Call(b)
}

// drawLogo draws the pixel logo of Linager (web/public/icon.svg: a 14 by 14 grid, a dark tile, a cursor of four pixels and a blue
// bar) with the top left corner at x, y; cell is the side of a pixel of the logo.
func drawLogo(dc uintptr, x, y, cell int32) {
	fillRound(dc, rgb(15, 18, 24), colBorder, x, y, 14*cell, 14*cell, 3*cell)
	white := rgb(230, 233, 239)
	for _, p := range [][2]int32{{2, 3}, {4, 5}, {6, 7}, {4, 9}} {
		fillBox(dc, x+p[0]*cell, y+p[1]*cell, 2*cell, 2*cell, white)
	}
	fillBox(dc, x+8*cell, y+10*cell, 4*cell, 2*cell, rgb(125, 156, 255))
}

// RunNoticeDemo is `linager agent notice-demo`: it shows the notice the way the Assistant does, with no server and no service, so that
// the window can be looked at on a Windows computer. It walks through the cases (one operator, two, four, one, nobody, again) and then
// keeps the window for `hold`. Run it twice at once to see that there is one window for the session.
func RunNoticeDemo(ctx context.Context, hold time.Duration, out io.Writer) {
	setDPIAware()
	ru, en := "Анна Петрова", "Boris Orlov"
	if noticeLang(noticeUILanguage()) != "ru" {
		ru = "Anna Petrova"
	}
	anna := assist.NoticeOp{Name: ru}
	boris := assist.NoticeOp{Name: en, Watch: true}
	clara := assist.NoticeOp{Name: "Клара Новикова-Смирнова-Долгорукая (длинное имя)"}
	dmitry := assist.NoticeOp{Name: "dmitry.kim", Watch: true}
	steps := []struct {
		after time.Duration
		say   string
		ops   []assist.NoticeOp
	}{
		{0, "one operator controls", []assist.NoticeOp{anna}},
		{8 * time.Second, "a second one only watches", []assist.NoticeOp{anna, boris}},
		{8 * time.Second, "four operators, one with a long name", []assist.NoticeOp{anna, boris, clara, dmitry}},
		{8 * time.Second, "back to one", []assist.NoticeOp{anna}},
		{8 * time.Second, "nobody: the window goes", nil},
		{4 * time.Second, "somebody comes again", []assist.NoticeOp{boris, anna}},
	}
	_, _ = fmt.Fprintln(out, "The notice is in the bottom right corner. Click the dash to fold it into a square and the square to unfold it.")
	_, _ = fmt.Fprintln(out, "Ctrl+C ends the demo.")
	for _, st := range steps {
		select {
		case <-ctx.Done():
			noticeShow(assist.Notice{})
			return
		case <-time.After(st.after):
		}
		_, _ = fmt.Fprintln(out, "-", st.say)
		noticeShow(assist.Notice{Operators: append([]assist.NoticeOp{}, st.ops...)})
	}
	select {
	case <-ctx.Done():
	case <-time.After(hold):
	}
	noticeShow(assist.Notice{})
	time.Sleep(300 * time.Millisecond) // the window thread ends its loop
}
