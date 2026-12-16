package vp9

import (
	"errors"
	"testing"
	"time"
)

func TestEncode(t *testing.T) {
	if !Available() {
		if _, err := New(64, 64, 500); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("a build without the encoder says so: %v", err)
		}
		return
	}
	// odd sizes: the colour planes are half, rounded up
	for _, size := range [][2]int{{640, 360}, {333, 201}} {
		w, h := size[0], size[1]
		enc, err := New(w, h, 1000)
		if err != nil {
			t.Fatal(err)
		}
		pix := make([]byte, w*h*4)
		for i := 0; i < 4; i++ {
			for p := 0; p < len(pix); p += 4 {
				pix[p], pix[p+1], pix[p+2] = byte(p/977+i*40), byte(p/331), byte(i*60)
			}
			frame, key, err := enc.Encode(pix, i == 2, 800+i*100, 66*time.Millisecond)
			if err != nil || len(frame) == 0 || frame[0]>>6 != 2 {
				t.Fatalf("frame %d of %dx%d: %d bytes, %v", i, w, h, len(frame), err)
			}
			if key != (i == 0 || i == 2) {
				t.Fatalf("frame %d of %dx%d: key %v", i, w, h, key)
			}
		}
		enc.Close()
		if _, _, err := enc.Encode(pix, false, 800, time.Second); err == nil {
			t.Fatal("a closed encoder encodes nothing")
		}
	}
}
