package assist

import (
	"bytes"
	"image"
	"testing"
	"time"
)

// Few colours go without loss and come back exactly; a photograph goes as JPEG; they are not put into one picture.
func TestEncoderSendsTextWithoutLoss(t *testing.T) {
	const w, h = 256, 64
	pix := noisy(w, h)
	// the left half is a "window": red letters on white
	for y := 0; y < h; y++ {
		for x := 0; x < 128; x++ {
			b, g, r := byte(255), byte(255), byte(255)
			if (x/2+y/3)%2 == 0 && x%7 < 3 {
				b, g = 0, 0
			}
			copy(pix[(y*w+x)*4:], []byte{b, g, r, 255})
		}
	}
	e := NewEncoder(Settings{Colors: Colors24, FPS: 15, NoLimit: true, Mbit: 4})
	tiles, err := e.Encode(pix, w, h, time.Unix(1, 0))
	if err != nil || len(tiles) != 2 {
		t.Fatalf("the window and the photograph apart: %d %v", len(tiles), err)
	}
	png, jpg := tiles[0], tiles[1]
	if !bytes.HasPrefix(png.Data, []byte("\x89PNG")) || !bytes.HasPrefix(jpg.Data, []byte{0xff, 0xd8}) || png.W != 128 || jpg.X != 128 {
		t.Fatalf("the kinds: %+v %+v", png.X, jpg.X)
	}
	img, _, err := image.Decode(bytes.NewReader(png.Data))
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < h; y++ {
		for x := 0; x < 128; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			want := pix[(y*w+x)*4:]
			if byte(r>>8) != want[2] || byte(g>>8) != want[1] || byte(b>>8) != want[0] { //nolint:gosec // 16 bits to 8
				t.Fatalf("pixel %d,%d is not exact", x, y)
			}
		}
	}
	// the other colour modes are unchanged: JPEG only
	e.SetSettings(Settings{Colors: Colors256, FPS: 15, NoLimit: true, Mbit: 4})
	tiles, _ = e.Encode(pix, w, h, time.Unix(2, 0))
	for _, tl := range tiles {
		if !bytes.HasPrefix(tl.Data, []byte{0xff, 0xd8}) {
			t.Fatal("256 colours go as JPEG")
		}
	}
}
