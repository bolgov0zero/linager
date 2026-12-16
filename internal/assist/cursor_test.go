package assist

import (
	"bytes"
	"image/png"
	"testing"
)

func TestCursorPNG(t *testing.T) {
	// four pixels: opaque red, transparent, half of blue, one that inverts
	black := []byte{0, 0, 255, 0, 0, 0, 0, 0, 128, 0, 0, 0, 255, 255, 255, 0}
	white := []byte{0, 0, 255, 0, 255, 255, 255, 0, 255, 127, 127, 0, 0, 0, 0, 0}
	raw, err := CursorPNG(black, white, 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	want := [][4]uint32{{255, 0, 0, 255}, {0, 0, 0, 0}, {0, 0, 128, 128}, {0, 0, 0, 255}}
	for x, w := range want {
		r, g, b, a := img.At(x, 0).RGBA()
		if x == 1 { // beside nothing that inverts, so it stays clear
			if a != 0 {
				t.Fatalf("pixel %d is not clear", x)
			}
			continue
		}
		if got := [4]uint32{r >> 8, g >> 8, b >> 8, a >> 8}; got != w {
			t.Fatalf("pixel %d: %v, want %v", x, got, w)
		}
	}
}
