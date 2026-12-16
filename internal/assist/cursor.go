package assist

import (
	"bytes"
	"image"
	"image/png"
)

// Cursor is the shape of the pointer of the computer: the viewer gives its own pointer this shape, so it changes at once and costs
// no picture. Default: the ordinary arrow of the viewer (the computer hides its pointer, or the shape is not known).
type Cursor struct {
	Default bool   `json:"default,omitempty"`
	W       int    `json:"w,omitempty"`
	H       int    `json:"h,omitempty"`
	X       int    `json:"x,omitempty"` // the hot spot
	Y       int    `json:"y,omitempty"`
	PNG     []byte `json:"png,omitempty"`
}

// MaxCursor is the largest side of a pointer that is sent; the web views take no larger.
const MaxCursor = 128

// CursorPNG makes the picture of a pointer out of what it looks like over black and over white (BGRA, w*4 bytes a row), which is
// all a system without its pixels tells: the difference of the two is how much shows through. A pixel that inverts what is under
// it (the text pointer of Windows) becomes black with a white rim, so it is seen on any picture.
func CursorPNG(black, white []byte, w, h int) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	inverted := make([]bool, w*h)
	for i := 0; i < w*h; i++ {
		b, over := black[i*4:], white[i*4:]
		diff := (int(over[0]) - int(b[0]) + int(over[1]) - int(b[1]) + int(over[2]) - int(b[2])) / 3
		px := img.Pix[i*4 : i*4+4]
		if diff < -127 {
			inverted[i] = true
			px[3] = 255
			continue
		}
		a := 255 - max(0, min(255, diff))
		if a == 0 {
			continue
		}
		for c, at := range [3]int{2, 1, 0} { // red, green, blue from blue, green, red
			px[c] = byte(min(255, int(b[at])*255/a)) //nolint:gosec // at most 255
		}
		px[3] = byte(a) //nolint:gosec // 1..255
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.Pix[(y*w+x)*4+3] != 0 {
				continue
			}
			if (x > 0 && inverted[y*w+x-1]) || (x+1 < w && inverted[y*w+x+1]) || (y > 0 && inverted[(y-1)*w+x]) || (y+1 < h && inverted[(y+1)*w+x]) {
				copy(img.Pix[(y*w+x)*4:], []byte{255, 255, 255, 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
