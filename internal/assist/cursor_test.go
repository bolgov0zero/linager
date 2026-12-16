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

func TestPictureSize(t *testing.T) {
	for _, tc := range []struct {
		v          View
		w, h, x, y int
	}{
		{View{}, 2560, 1440, 2560, 1440},                 // no window told: as it is
		{View{W: 1280, H: 720}, 2560, 1440, 1280, 720},   // half
		{View{W: 1300, H: 731}, 2560, 1440, 1600, 900},   // never fewer pixels than shown: the next step up
		{View{W: 2300, H: 1294}, 2560, 1440, 2560, 1440}, // nearly the whole: not worth it
		{View{W: 100, H: 60}, 3840, 2160, 960, 540},      // never below a quarter
		{View{W: 4000, H: 2000}, 1920, 1080, 1920, 1080}, // a larger window changes nothing
	} {
		if x, y := PictureSize(tc.w, tc.h, tc.v); x != tc.x || y != tc.y {
			t.Errorf("%+v on %dx%d: %dx%d, want %dx%d", tc.v, tc.w, tc.h, x, y, tc.x, tc.y)
		}
	}
}

func TestScale(t *testing.T) {
	// 4x2 to 2x1: every pixel is the mean of a square
	src := []byte{
		0, 0, 0, 255, 100, 0, 0, 255, 10, 20, 30, 255, 10, 20, 30, 255,
		100, 0, 0, 255, 200, 0, 0, 255, 10, 20, 30, 255, 10, 20, 30, 255,
	}
	got := Scale(nil, src, 4, 2, 2, 1)
	if want := []byte{100, 0, 0, 255, 10, 20, 30, 255}; !bytes.Equal(got, want) {
		t.Fatalf("%v", got)
	}
	// an odd ratio covers the whole source and stays inside it
	big := make([]byte, 7*5*4)
	for i := range big {
		big[i] = 80
	}
	out := Scale(got, big, 7, 5, 3, 2)
	if len(out) != 3*2*4 || out[0] != 80 || out[len(out)-4] != 80 {
		t.Fatalf("%v", out)
	}
}

func TestParseView(t *testing.T) {
	if v, err := ParseView([]byte(`{"w":800,"h":600}`)); err != nil || v.W != 800 || v.H != 600 {
		t.Fatalf("%+v %v", v, err)
	}
	for _, bad := range []string{`{"w":-1,"h":1}`, `{"w":99999,"h":1}`, `x`} {
		if _, err := ParseView([]byte(bad)); err == nil {
			t.Errorf("%s was taken", bad)
		}
	}
}
