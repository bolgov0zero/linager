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
			frame, key, err := enc.Encode(pix, i == 2, 800+i*100, 66*time.Millisecond, nil)
			if err != nil || len(frame) == 0 || frame[0]>>6 != 2 {
				t.Fatalf("frame %d of %dx%d: %d bytes, %v", i, w, h, len(frame), err)
			}
			if key != (i == 0 || i == 2) {
				t.Fatalf("frame %d of %dx%d: key %v", i, w, h, key)
			}
		}
		enc.Close()
		if _, _, err := enc.Encode(pix, false, 800, time.Second, nil); err == nil {
			t.Fatal("a closed encoder encodes nothing")
		}
	}
}

func TestQuantizerBounds(t *testing.T) {
	for _, c := range []struct{ kbps, lo, hi int }{{100, 16, 50}, {1000, 16, 50}, {2399, 16, 50}, {2400, 12, 40}, {4000, 12, 40}, {7999, 12, 40}, {8000, 10, 32}, {12000, 10, 32}, {15999, 10, 32}, {16000, 8, 25}} {
		if lo, hi := QuantizerBounds(c.kbps); lo != c.lo || hi != c.hi {
			t.Errorf("%d kbit/s: %d..%d, want %d..%d", c.kbps, lo, hi, c.lo, c.hi)
		}
	}
	// a bigger budget never coarsens
	pl, ph := 63, 63
	for kbps := 100; kbps <= 20000; kbps += 100 {
		lo, hi := QuantizerBounds(kbps)
		if lo > pl || hi > ph {
			t.Fatalf("%d kbit/s is coarser than less: %d..%d after %d..%d", kbps, lo, hi, pl, ph)
		}
		pl, ph = lo, hi
	}
}

func TestBlocks(t *testing.T) {
	if c, r := Blocks(1920, 1080); c != 120 || r != 68 {
		t.Fatalf("1920x1080: %dx%d", c, r)
	}
	if c, r := Blocks(333, 201); c != 21 || r != 13 {
		t.Fatalf("333x201: %dx%d", c, r)
	}
}
