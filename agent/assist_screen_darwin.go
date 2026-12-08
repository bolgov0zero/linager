//go:build darwin && cgo

package agent

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation -framework CoreGraphics -framework ApplicationServices -framework ScreenCaptureKit
#import <Foundation/Foundation.h>
#import <CoreGraphics/CoreGraphics.h>
#import <ApplicationServices/ApplicationServices.h>
#import <ScreenCaptureKit/ScreenCaptureKit.h>
#include <stdio.h>

static int lg_screen_allowed(int ask) {
	if (CGPreflightScreenCaptureAccess()) return 1;
	if (ask) CGRequestScreenCaptureAccess(); // the system shows its question once and lists the program in the settings
	return 0;
}

static int lg_input_allowed(int ask) {
	NSDictionary *o = @{(__bridge NSString *)kAXTrustedCheckOptionPrompt: ask ? @YES : @NO};
	return AXIsProcessTrustedWithOptions((__bridge CFDictionaryRef)o) ? 1 : 0;
}

typedef struct { uint32_t id; int x, y, w, h, main; } lg_display;

static int lg_displays(lg_display *out, int max) {
	CGDirectDisplayID ids[16];
	uint32_t n = 0;
	if (CGGetActiveDisplayList(16, ids, &n) != kCGErrorSuccess) return 0;
	int k = 0;
	for (uint32_t i = 0; i < n && k < max; i++) {
		if (CGDisplayMirrorsDisplay(ids[i]) != kCGNullDirectDisplay) continue;
		CGRect b = CGDisplayBounds(ids[i]); // points: the picture is taken at this size and the pointer moves in it
		out[k].id = ids[i];
		out[k].x = (int)b.origin.x;
		out[k].y = (int)b.origin.y;
		out[k].w = (int)b.size.width;
		out[k].h = (int)b.size.height;
		out[k].main = CGDisplayIsMain(ids[i]) ? 1 : 0;
		k++;
	}
	return k;
}

// The filter of each display is kept: asking the system for what can be captured takes longer than a picture.
static NSMutableDictionary *lg_filters;

static void lg_say(char *err, int len, NSError *e, const char *def) {
	snprintf(err, len, "%s", e ? e.localizedDescription.UTF8String : def);
}

static SCContentFilter *lg_filter(uint32_t display, char *err, int errlen) API_AVAILABLE(macos(14.0)) {
	if (!lg_filters) lg_filters = [NSMutableDictionary dictionary];
	SCContentFilter *f = lg_filters[@(display)];
	if (f) return f;
	dispatch_semaphore_t done = dispatch_semaphore_create(0);
	__block SCShareableContent *content = nil;
	__block NSError *failed = nil;
	[SCShareableContent getShareableContentExcludingDesktopWindows:NO onScreenWindowsOnly:YES
		completionHandler:^(SCShareableContent *c, NSError *e) {
			content = c;
			failed = e;
			dispatch_semaphore_signal(done);
		}];
	if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 8 * NSEC_PER_SEC)) != 0) {
		snprintf(err, errlen, "the system did not answer about the screen");
		return nil;
	}
	for (SCDisplay *d in content.displays) {
		if (d.displayID == display) {
			f = [[SCContentFilter alloc] initWithDisplay:d excludingWindows:@[]];
			lg_filters[@(display)] = f;
			return f;
		}
	}
	lg_say(err, errlen, failed, "the display is not there");
	return nil;
}

// lg_capture draws one picture of the display into dst: w by h pixels, BGRA, rows without gaps.
static int lg_capture(uint32_t display, int w, int h, int cursor, void *dst, char *err, int errlen) {
	if (@available(macOS 14.0, *)) {
		@autoreleasepool {
			SCContentFilter *filter = lg_filter(display, err, errlen);
			if (!filter) return -1;
			SCStreamConfiguration *cfg = [[SCStreamConfiguration alloc] init];
			cfg.width = w;
			cfg.height = h;
			cfg.showsCursor = cursor ? YES : NO;
			cfg.pixelFormat = 'BGRA';
			dispatch_semaphore_t done = dispatch_semaphore_create(0);
			__block CGImageRef image = NULL;
			__block NSError *failed = nil;
			[SCScreenshotManager captureImageWithFilter:filter configuration:cfg
				completionHandler:^(CGImageRef img, NSError *e) {
					if (img) image = CGImageRetain(img);
					failed = e;
					dispatch_semaphore_signal(done);
				}];
			if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 8 * NSEC_PER_SEC)) != 0) {
				snprintf(err, errlen, "the system did not give a picture");
				return -1;
			}
			if (!image) {
				[lg_filters removeObjectForKey:@(display)];
				lg_say(err, errlen, failed, "no picture");
				return -1;
			}
			CGColorSpaceRef space = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
			CGContextRef ctx = CGBitmapContextCreate(dst, w, h, 8, (size_t)w * 4, space,
				(CGBitmapInfo)kCGBitmapByteOrder32Little | (CGBitmapInfo)kCGImageAlphaNoneSkipFirst);
			int rc = -1;
			if (ctx) {
				CGContextDrawImage(ctx, CGRectMake(0, 0, w, h), image);
				CGContextRelease(ctx);
				rc = 0;
			} else {
				snprintf(err, errlen, "cannot draw the picture");
			}
			CGColorSpaceRelease(space);
			CGImageRelease(image);
			return rc;
		}
	}
	snprintf(err, errlen, "the screen can be shown on macOS 14 or newer");
	return -1;
}

static CGEventSourceRef lg_source(void) {
	static CGEventSourceRef s;
	if (!s) s = CGEventSourceCreate(kCGEventSourceStateHIDSystemState);
	return s;
}

static void lg_mouse(int type, double x, double y, int button, int clicks, uint64_t flags) {
	CGEventRef e = CGEventCreateMouseEvent(lg_source(), (CGEventType)type, CGPointMake(x, y), (CGMouseButton)button);
	if (!e) return;
	if (clicks > 0) CGEventSetIntegerValueField(e, kCGMouseEventClickState, clicks);
	CGEventSetFlags(e, (CGEventFlags)flags);
	CGEventPost(kCGHIDEventTap, e);
	CFRelease(e);
}

static void lg_wheel(int vertical, int horizontal) {
	CGEventRef e = CGEventCreateScrollWheelEvent(lg_source(), kCGScrollEventUnitLine, 2, vertical, horizontal);
	if (!e) return;
	CGEventPost(kCGHIDEventTap, e);
	CFRelease(e);
}

static void lg_key(uint16_t key, int down, uint64_t flags, uint64_t mods) {
	CGEventRef e = CGEventCreateKeyboardEvent(lg_source(), (CGKeyCode)key, down ? true : false);
	if (!e) return;
	// the modifiers are those the operator holds; the other flags of the key (arrows, the keypad) stay
	CGEventSetFlags(e, (CGEventFlags)((CGEventGetFlags(e) & ~mods) | flags));
	CGEventPost(kCGHIDEventTap, e);
	CFRelease(e);
}
*/
import "C"

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"sync"
	"time"
	"unsafe"

	"github.com/bolgov0zero/linager/internal/assist"
)

// screenAllowed and inputAllowed tell what the system allows; with ask the system also puts its own question.
func screenAllowed(ask bool) bool {
	v := C.int(0)
	if ask {
		v = 1
	}
	return C.lg_screen_allowed(v) != 0
}

func inputAllowed(ask bool) bool {
	v := C.int(0)
	if ask {
		v = 1
	}
	return C.lg_input_allowed(v) != 0
}

// macAssistBuilt: this build can read the screen.
const macAssistBuilt = true

// Event types and buttons of Quartz.
const (
	cgLeftDown     = 1
	cgLeftUp       = 2
	cgRightDown    = 3
	cgRightUp      = 4
	cgMoved        = 5
	cgLeftDragged  = 6
	cgRightDragged = 7
	cgOtherDown    = 25
	cgOtherUp      = 26
	cgOtherDragged = 27
)

type macDisplay struct {
	id         uint32
	x, y, w, h int
	main       bool
}

func macDisplays() []macDisplay {
	var list [16]C.lg_display
	n := int(C.lg_displays(&list[0], 16))
	out := make([]macDisplay, 0, n)
	for i := range n {
		d := macDisplay{id: uint32(list[i].id), x: int(list[i].x), y: int(list[i].y), w: int(list[i].w), h: int(list[i].h), main: list[i].main != 0}
		if d.main {
			out = append([]macDisplay{d}, out...) // the main display is the first
		} else {
			out = append(out, d)
		}
	}
	return out
}

// macScreen is the assistHost of a Mac.
type macScreen struct {
	mu      sync.Mutex
	sel     int // the display shown, -1 for all of them
	cursor  bool
	input   bool
	buf     []byte
	part    []byte
	origin  [2]int // the corner of the picture in the coordinates of the screen
	held    macHeld
	buttons [5]bool
	lastAt  time.Time
	lastB   int
	lastX   int
	lastY   int
	clicks  int
}

var errScreenPermission = errors.New("macOS does not allow Linager to read the screen: on the Mac open System Settings > " +
	"Privacy & Security > Screen & System Audio Recording, switch linager on (add /usr/local/bin/linager with \"+\" if it is not listed) and connect again")

func newMacScreen() (*macScreen, error) {
	// both are asked at once, so that one visit to the Mac is enough
	screen, input := screenAllowed(true), inputAllowed(true)
	if !screen || !input {
		// the person at the Mac gets the window that leads to the settings
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		if err := OpenPermissionsWindow(ctx, true); err != nil {
			slog.Warn("could not show the window of the permissions", "err", err)
		}
		cancel()
	}
	if !screen {
		return nil, errScreenPermission
	}
	if len(macDisplays()) == 0 {
		return nil, errors.New("this Mac has no active display")
	}
	return &macScreen{held: macHeld{}, cursor: true, input: input}, nil
}

func (m *macScreen) canInput() bool { return m.input }

func captureInto(buf []byte, d macDisplay, cursor bool) error {
	var msg [256]C.char
	show := C.int(0)
	if cursor {
		show = 1
	}
	if C.lg_capture(C.uint32_t(d.id), C.int(d.w), C.int(d.h), show, unsafe.Pointer(&buf[0]), &msg[0], C.int(len(msg))) != 0 {
		return errors.New(C.GoString(&msg[0]))
	}
	return nil
}

func sized(b []byte, n int) []byte {
	if cap(b) < n {
		return make([]byte, n)
	}
	return b[:n]
}

func (m *macScreen) Grab() ([]byte, int, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := macDisplays()
	if len(list) == 0 {
		return nil, 0, 0, errors.New("this Mac has no active display")
	}
	if m.sel >= len(list) {
		m.sel = 0
	}
	if m.sel >= 0 || len(list) == 1 {
		d := list[max(m.sel, 0)]
		m.buf = sized(m.buf, d.w*d.h*4)
		if err := captureInto(m.buf, d, m.cursor); err != nil {
			return nil, 0, 0, err
		}
		m.origin = [2]int{d.x, d.y}
		return m.buf, d.w, d.h, nil
	}
	// all of them as one picture
	x0, y0, x1, y1 := list[0].x, list[0].y, list[0].x+list[0].w, list[0].y+list[0].h
	for _, d := range list[1:] {
		x0, y0, x1, y1 = min(x0, d.x), min(y0, d.y), max(x1, d.x+d.w), max(y1, d.y+d.h)
	}
	w, h := x1-x0, y1-y0
	if w <= 0 || h <= 0 || w*h > 64<<20 {
		return nil, 0, 0, errors.New("the displays are too large to show as one picture")
	}
	m.buf = sized(m.buf, w*h*4)
	clear(m.buf)
	for _, d := range list {
		m.part = sized(m.part, d.w*d.h*4)
		if err := captureInto(m.part, d, m.cursor); err != nil {
			return nil, 0, 0, err
		}
		for row := range d.h {
			at := ((d.y-y0+row)*w + d.x - x0) * 4
			copy(m.buf[at:at+d.w*4], m.part[row*d.w*4:])
		}
	}
	m.origin = [2]int{x0, y0}
	return m.buf, w, h, nil
}

func (m *macScreen) Monitors() ([]assist.Monitor, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []assist.Monitor
	for _, d := range macDisplays() {
		out = append(out, assist.Monitor{X: d.x, Y: d.y, W: d.w, H: d.h, Primary: d.main})
	}
	return out, m.sel
}

func (m *macScreen) SelectMonitor(i int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if i < -1 || i >= len(macDisplays()) {
		return errors.New("no such display")
	}
	m.sel = i
	return nil
}

func (m *macScreen) move(x, y int) {
	typ, btn := cgMoved, 0
	switch {
	case m.buttons[0]:
		typ = cgLeftDragged
	case m.buttons[2]:
		typ, btn = cgRightDragged, 1
	case m.buttons[1]:
		typ, btn = cgOtherDragged, 2
	}
	C.lg_mouse(C.int(typ), C.double(m.origin[0]+x), C.double(m.origin[1]+y), C.int(btn), 0, C.uint64_t(m.held.flags()))
}

func (m *macScreen) Do(in assist.Input) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.input {
		// the permission may have been given while the session is open
		if m.input = C.lg_input_allowed(0) != 0; !m.input {
			return errors.New("the Accessibility permission is not given")
		}
	}
	switch in.T {
	case assist.InMove:
		m.move(in.X, in.Y)
	case assist.InBtn:
		m.move(in.X, in.Y)
		// the browser numbers the buttons left, middle, right, back, forward; Quartz left 0, right 1, middle 2
		btn := [5]int{0, 2, 1, 3, 4}[in.B]
		typ := cgOtherDown
		switch in.B {
		case 0:
			typ = cgLeftDown
		case 2:
			typ = cgRightDown
		}
		if !in.Down {
			typ++
		}
		if in.Down {
			// two presses close in time and place are a double click
			if m.lastB == in.B && time.Since(m.lastAt) < 500*time.Millisecond && abs(in.X-m.lastX) < 5 && abs(in.Y-m.lastY) < 5 {
				m.clicks = m.clicks%3 + 1
			} else {
				m.clicks = 1
			}
			m.lastB, m.lastAt, m.lastX, m.lastY = in.B, time.Now(), in.X, in.Y
		}
		m.buttons[in.B] = in.Down
		C.lg_mouse(C.int(typ), C.double(m.origin[0]+in.X), C.double(m.origin[1]+in.Y), C.int(btn), C.int(max(m.clicks, 1)), C.uint64_t(m.held.flags()))
	case assist.InWheel:
		// three lines for a notch; a positive wheel of Quartz scrolls up and left
		C.lg_wheel(C.int(-3*in.DY), C.int(-3*in.DX))
	case assist.InKey:
		key, ok := scanToMac(in.Sc, in.Ext)
		if !ok {
			return errors.New("a Mac has no such key")
		}
		m.held.press(key, in.Down)
		down := C.int(0)
		if in.Down {
			down = 1
		}
		C.lg_key(C.uint16_t(key), down, C.uint64_t(m.held.flags()), C.uint64_t(macFlagMods))
	case assist.InCAD:
		return errors.New("Ctrl+Alt+Del does not exist on a Mac")
	}
	return nil
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func clipCommand(name string) *exec.Cmd {
	c := exec.Command(name) //nolint:gosec // pbpaste or pbcopy
	c.Env = append(os.Environ(), "LANG=en_US.UTF-8", "LC_CTYPE=UTF-8")
	return c
}

func (m *macScreen) ClipboardGet() (string, error) {
	c := clipCommand("/usr/bin/pbpaste")
	out, err := c.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := c.Start(); err != nil {
		return "", err
	}
	var b bytes.Buffer
	_, err = io.Copy(&b, io.LimitReader(out, assist.MaxClip+1))
	_, _ = io.Copy(io.Discard, out)
	if werr := c.Wait(); err == nil {
		err = werr
	}
	if err != nil {
		return "", err
	}
	if b.Len() > assist.MaxClip {
		return "", errors.New("the clipboard is too long")
	}
	return b.String(), nil
}

func (m *macScreen) ClipboardSet(text string) error {
	c := clipCommand("/usr/bin/pbcopy")
	c.Stdin = bytes.NewReader([]byte(text))
	return c.Run()
}

func (m *macScreen) Desktop() string { return "default" }

func (m *macScreen) SetShowCursor(show bool) {
	m.mu.Lock()
	m.cursor = show
	m.mu.Unlock()
}

func (m *macScreen) TypeText(string, string) error { return errTypeUnsupported }
