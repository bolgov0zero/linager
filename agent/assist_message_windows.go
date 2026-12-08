//go:build windows

package agent

import (
	"runtime"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/bolgov0zero/linager/internal/assist"
)

// The window of a message of the operator, in the bottom right corner above the notice "Connected to you": who writes, the text and the
// buttons. It never takes the focus, so the Enter of a person who is typing does not press anything, and it does not accept the clicks
// that the Assistant itself makes (see injectedMark): the operator cannot answer in the place of the person.

var (
	procFindWindow          = modUser32.NewProc("FindWindowW")
	procGetWindowRect       = modUser32.NewProc("GetWindowRect")
	procGetMessageExtraInfo = modUser32.NewProc("GetMessageExtraInfo")
)

const (
	messageClass   = "LinagerAssistantMessage"
	wmMessageNew   = wmApp + 11
	messageTimerID = 2
	messageWidth   = 312
	msgWordBreak   = 0x0010
	msgCalcRect    = 0x0400
	msgCenter      = 0x0001
	msgNoPrefix    = 0x0800
	messageLinger  = 4 * time.Second
)

var messageState struct {
	mu      sync.Mutex
	hwnd    uintptr
	msg     assist.Message
	answer  func(string)
	done    string // the line that replaces the buttons once one was pressed
	at      time.Time
	lang    string
	buttons []messageButton
}

type messageButton struct {
	r      winRect
	answer string
}

var (
	messageProcOnce sync.Once
	messageProcCb   uintptr
)

// ShowMessage shows a message to the person at the computer.
func (h *winHost) ShowMessage(m assist.Message, answer func(string)) {
	messageState.mu.Lock()
	messageState.msg, messageState.answer, messageState.done, messageState.at = m, answer, "", time.Now()
	messageState.lang = noticeLang(noticeUILanguage())
	hwnd := messageState.hwnd
	messageState.mu.Unlock()
	if hwnd != 0 {
		_, _, _ = procPostMessage.Call(hwnd, wmMessageNew, 0, 0)
		return
	}
	ready := make(chan struct{})
	go messageThread(ready)
	<-ready
}

func messageThread(ready chan struct{}) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	messageProcOnce.Do(func() { messageProcCb = windows.NewCallback(messageWndProc) })
	inst, _, _ := procGetModuleHandle.Call(0)
	cur, _, _ := procLoadCursor.Call(0, idcArrow)
	class, _ := windows.UTF16PtrFromString(messageClass)
	wc := wndClassEx{Size: uint32(unsafe.Sizeof(wndClassEx{})), WndProc: messageProcCb, Instance: inst, Cursor: cur, ClassName: class}
	_, _, _ = procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc))) // already registered by an earlier window: fine
	title, _ := windows.UTF16PtrFromString("Linager")
	hwnd, _, _ := procCreateWindowEx.Call(wsExTopmost|wsExToolWindow|wsExNoActivate, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)),
		wsPopup, 0, 0, 10, 10, 0, 0, inst, 0)
	if hwnd == 0 {
		close(ready)
		return
	}
	messageState.mu.Lock()
	messageState.hwnd = hwnd
	messageState.mu.Unlock()
	messageLayout(hwnd)
	close(ready)
	var m winMsg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 { //nolint:gosec // the answer of the message loop
			break
		}
		_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		_, _, _ = procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
	messageState.mu.Lock()
	messageState.hwnd = 0
	messageState.mu.Unlock()
}

// messageTextHeight is the height of the wrapped text in pixels.
func messageTextHeight(hwnd uintptr, s float64, text string) int32 {
	dc, _, _ := procGetDC.Call(hwnd)
	if dc == 0 {
		return int32(60 * s)
	}
	defer func() { _, _, _ = procReleaseDC.Call(hwnd, dc) }()
	f := noticeFont(s, 13, fwNormal)
	old, _, _ := procSelectObject.Call(dc, f)
	r := winRect{0, 0, int32((messageWidth - 24) * s), 0}
	drawWrapped(dc, text, &r, msgCalcRect, 0)
	_, _, _ = procSelectObject.Call(dc, old)
	_, _, _ = procDeleteObject.Call(f)
	return r.Bottom - r.Top
}

func drawWrapped(dc uintptr, text string, r *winRect, flags, color uintptr) {
	u, err := windows.UTF16FromString(text)
	if err != nil {
		return
	}
	_, _, _ = procSetTextColor.Call(dc, color)
	_, _, _ = procDrawText.Call(dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(r)), flags|msgWordBreak|msgNoPrefix)
}

// messageLayout sizes the window for its text and puts it above the notice, when one is on the screen.
func messageLayout(hwnd uintptr) {
	messageState.mu.Lock()
	text := messageState.msg.Text
	messageState.mu.Unlock()
	s := noticeScale()
	w := int32(messageWidth * s)
	h := int32((12+34+10+10+10+30+12)*s) + messageTextHeight(hwnd, s, text)
	var wa winRect
	_, _, _ = procSystemParamsInfo.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	margin := int32(12 * s)
	bottom := wa.Bottom - margin
	if class, err := windows.UTF16PtrFromString(noticeClass); err == nil {
		if notice, _, _ := procFindWindow.Call(uintptr(unsafe.Pointer(class)), 0); notice != 0 {
			var nr winRect
			if ok, _, _ := procGetWindowRect.Call(notice, uintptr(unsafe.Pointer(&nr))); ok != 0 && nr.Top < bottom {
				bottom = nr.Top - int32(8*s)
			}
		}
	}
	x, y := wa.Right-w-margin, bottom-h
	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, uintptr(x), uintptr(y), uintptr(w), uintptr(h), swpNoActivate|swpShowWindow)
	radius := int32(12 * s)
	if rgn, _, _ := procCreateRoundRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(radius*2), uintptr(radius*2)); rgn != 0 {
		_, _, _ = procSetWindowRgn.Call(hwnd, rgn, 1) // the window owns the region now
	}
	_, _, _ = procInvalidateRect.Call(hwnd, 0, 1)
}

func messageWndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmMouseActivate:
		return maNoActivate
	case wmPaint:
		messagePaint(hwnd)
		return 0
	case wmMessageNew:
		_, _, _ = procKillTimer.Call(hwnd, messageTimerID)
		messageLayout(hwnd)
		return 0
	case wmTimer:
		_, _, _ = procKillTimer.Call(hwnd, messageTimerID)
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmLButtonUp:
		if extra, _, _ := procGetMessageExtraInfo.Call(); extra == injectedMark {
			return 0 // a click of the Assistant itself: only the person at the computer answers
		}
		x, y := int32(int16(lparam&0xffff)), int32(int16((lparam>>16)&0xffff)) //nolint:gosec // coordinates of a small window
		messageState.mu.Lock()
		var answer func(string)
		said := ""
		if messageState.done == "" {
			for _, b := range messageState.buttons {
				if inRect(b.r, x, y) {
					said, answer = b.answer, messageState.answer
					words := messageStrings(messageState.lang)
					messageState.done = words.Done
					if said != assist.AnswerOK {
						messageState.done = words.Answered
					}
				}
			}
		}
		messageState.mu.Unlock()
		if said != "" {
			_, _, _ = procInvalidateRect.Call(hwnd, 0, 1)
			_, _, _ = procSetTimer.Call(hwnd, messageTimerID, uintptr(messageLinger.Milliseconds()), 0)
			if answer != nil {
				go answer(said)
			}
		}
		return 0
	case wmDestroy:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, msg, wparam, lparam)
	return r
}

func messagePaint(hwnd uintptr) {
	var ps paintStruct
	dc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if dc == 0 {
		return
	}
	defer func() { _, _, _ = procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps))) }()
	messageState.mu.Lock()
	m, done, at, lang := messageState.msg, messageState.done, messageState.at, messageState.lang
	messageState.mu.Unlock()
	s := noticeScale()
	px := func(v float64) int32 { return int32(v * s) }
	words := messageStrings(lang)
	var wr winRect
	_, _, _ = procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&wr)))
	w, h := wr.Right-wr.Left, wr.Bottom-wr.Top
	_, _, _ = procSetBkMode.Call(dc, bkTransparent)
	fillRound(dc, colBG, colBorder, 0, 0, w-1, h-1, px(12))
	cell := max(px(2), 2)
	logo := 14 * cell
	drawLogo(dc, px(12), px(12)+(px(34)-logo)/2, cell)
	tx := px(12) + logo + px(10)
	bold := noticeFont(s, 13, fwSemiBold)
	small := noticeFont(s, 11, fwNormal)
	body := noticeFont(s, 13, fwNormal)
	of, _, _ := procSelectObject.Call(dc, bold)
	drawText(dc, m.From, winRect{tx, px(11), w - px(12), px(28)}, dtVCenter|dtLeft|dtEndEllipsis, colText)
	_, _, _ = procSelectObject.Call(dc, small)
	verb := words.Writes
	if m.Kind == assist.MessageAsk {
		verb = words.Asks
	}
	drawText(dc, verb+" · "+at.Format("15:04"), winRect{tx, px(27), w - px(12), px(42)}, dtVCenter|dtLeft, colDim)
	ly := px(12 + 34 + 10)
	fillBox(dc, px(12), ly, w-px(24), 1, colBorder)
	_, _, _ = procSelectObject.Call(dc, body)
	text := winRect{px(12), ly + px(10), w - px(12), h - px(52)}
	drawWrapped(dc, m.Text, &text, 0, colText)

	var buttons []messageButton
	top := h - px(42)
	if done != "" {
		_, _, _ = procSelectObject.Call(dc, small)
		drawText(dc, done, winRect{px(12), top, w - px(12), top + px(30)}, dtVCenter|dtLeft, colDim)
	} else {
		_, _, _ = procSelectObject.Call(dc, bold)
		right := w - px(12)
		add := func(label, answer string, primary bool) {
			r := winRect{right - px(88), top, right, top + px(30)}
			bg, border, fg := colLine, colBorder, colText
			if primary {
				bg, border, fg = colAccent, colAccent, colBG
			}
			fillRound(dc, bg, border, r.Left, r.Top, r.Right-r.Left, r.Bottom-r.Top, px(6))
			drawText(dc, label, r, dtVCenter|msgCenter, fg)
			buttons = append(buttons, messageButton{r, answer})
			right = r.Left - px(7)
		}
		if m.Kind == assist.MessageAsk {
			add(words.Yes, assist.AnswerYes, true)
			add(words.No, assist.AnswerNo, false)
		} else {
			add(words.OK, assist.AnswerOK, true)
		}
	}
	messageState.mu.Lock()
	messageState.buttons = buttons
	messageState.mu.Unlock()
	_, _, _ = procSelectObject.Call(dc, of)
	for _, f := range []uintptr{bold, small, body} {
		_, _, _ = procDeleteObject.Call(f)
	}
}

// messageText are the words of the window of a message.
type messageText struct{ Writes, Asks, OK, Yes, No, Done, Answered string }

func messageStrings(lang string) messageText {
	if lang == "ru" {
		return messageText{Writes: "пишет", Asks: "спрашивает", OK: "Понятно", Yes: "Да", No: "Нет", Done: "Отмечено. Окно закроется само.", Answered: "Ответ отправлен. Окно закроется само."}
	}
	return messageText{Writes: "writes", Asks: "asks", OK: "OK", Yes: "Yes", No: "No", Done: "Noted. The window closes by itself.", Answered: "The answer is sent. The window closes by itself."}
}
