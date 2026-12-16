//go:build windows

package agent

import (
	"unsafe"

	"github.com/bolgov0zero/linager/internal/assist"
)

// The shape of the pointer of the session: drawn over black and over white into two small bitmaps, from which the picture with its
// transparency follows (assist.CursorPNG). It works for every kind of cursor, the ones that invert included.

var (
	procGetObject = modGdi32.NewProc("GetObjectW")
	procGdiFlush  = modGdi32.NewProc("GdiFlush")
)

type gdiBitmap struct {
	Type, Width, Height, WidthBytes int32
	Planes, BitsPixel               uint16
	Bits                            uintptr
}

// cursorShapes remembers the pictures by the handle of the cursor.
type cursorShapes map[uintptr]assist.Cursor

// Cursor is the shape of the pointer now and a mark of it; changed is false while the mark is the one that was asked about.
func (h *winHost) Cursor(last uint64) (shape assist.Cursor, mark uint64, changed bool) {
	h.ui.do(func() {
		ci := cursorInfo{Size: uint32(unsafe.Sizeof(cursorInfo{}))}
		if r, _, _ := procGetCursorInfo.Call(uintptr(unsafe.Pointer(&ci))); r == 0 {
			return
		}
		if ci.Flags&1 != 0 {
			mark = uint64(ci.Cursor)
		}
		if mark == last {
			return
		}
		changed = true
		if mark == 0 {
			shape = assist.Cursor{Default: true}
			return
		}
		if h.shapes == nil {
			h.shapes = cursorShapes{}
		}
		var ok bool
		if shape, ok = h.shapes[ci.Cursor]; !ok {
			shape = pictureOfCursor(ci.Cursor)
			if len(h.shapes) > 64 { // programs may make cursors without end
				clear(h.shapes)
			}
			h.shapes[ci.Cursor] = shape
		}
	})
	return shape, mark, changed
}

// pictureOfCursor reads a cursor (UI thread only); the default shape when it cannot.
func pictureOfCursor(cursor uintptr) assist.Cursor {
	none := assist.Cursor{Default: true}
	var ii iconInfo
	if r, _, _ := procGetIconInfo.Call(cursor, uintptr(unsafe.Pointer(&ii))); r == 0 {
		return none
	}
	defer func() {
		if ii.Mask != 0 {
			_, _, _ = procDeleteObject.Call(ii.Mask)
		}
		if ii.Color != 0 {
			_, _, _ = procDeleteObject.Call(ii.Color)
		}
	}()
	of := ii.Color
	if of == 0 {
		of = ii.Mask
	}
	var bm gdiBitmap
	if r, _, _ := procGetObject.Call(of, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm))); r == 0 {
		return none
	}
	w, h := int(bm.Width), int(bm.Height)
	if ii.Color == 0 {
		h /= 2 // a cursor without colours keeps two masks one above the other
	}
	if w <= 0 || h <= 0 || w > assist.MaxCursor || h > assist.MaxCursor {
		return none
	}
	black, ok := drawCursorOver(cursor, w, h, 0)
	if !ok {
		return none
	}
	white, ok := drawCursorOver(cursor, w, h, 0xff)
	if !ok {
		return none
	}
	png, err := assist.CursorPNG(black, white, w, h)
	if err != nil {
		return none
	}
	return assist.Cursor{W: w, H: h, X: min(int(ii.XHot), w-1), Y: min(int(ii.YHot), h-1), PNG: png}
}

// drawCursorOver draws the cursor over a bitmap filled with one byte and returns a copy of the pixels.
func drawCursorOver(cursor uintptr, w, h int, fill byte) ([]byte, bool) {
	dc, _, _ := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		return nil, false
	}
	defer func() { _, _, _ = procDeleteDC.Call(dc) }()
	bi := bitmapInfoHeader{Size: uint32(unsafe.Sizeof(bitmapInfoHeader{})), Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32} //nolint:gosec // small sizes
	var bits unsafe.Pointer
	bmp, _, _ := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return nil, false
	}
	defer func() { _, _, _ = procDeleteObject.Call(bmp) }()
	old, _, _ := procSelectObject.Call(dc, bmp)
	defer func() { _, _, _ = procSelectObject.Call(dc, old) }()
	pix := unsafe.Slice((*byte)(bits), w*h*4)
	for i := range pix {
		pix[i] = fill
	}
	if r, _, _ := procDrawIconEx.Call(dc, 0, 0, cursor, uintptr(w), uintptr(h), 0, 0, diNormal); r == 0 {
		return nil, false
	}
	_, _, _ = procGdiFlush.Call()
	return append([]byte(nil), pix...), true
}
