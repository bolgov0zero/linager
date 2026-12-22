//go:build vp9 && cgo && vp9dec

package vp9

import (
	"math"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/internal/vp9/vp9test"
)

// A screen of text-like stripes and flat areas, with a patch that changes from frame to frame.
func region(w, h, n int) []byte {
	pix := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			v := byte(235)
			if y%14 < 2 && x%90 < 60 { // lines of "text"
				v = 30
			}
			pix[i], pix[i+1], pix[i+2], pix[i+3] = v, v, v, 255
			if x >= 320 && x < 480 && y >= 160 && y < 240 { // the patch that changes
				pix[i], pix[i+1], pix[i+2] = byte(40+n*37), byte(200-n*11), byte(90+n*23)
			}
		}
	}
	return pix
}

func lumaOf(p []byte, w, h int) []byte {
	y := make([]byte, w*h)
	for i := range y {
		y[i] = byte(16 + ((47*int(p[i*4+2]) + 157*int(p[i*4+1]) + 16*int(p[i*4]) + 128) >> 8))
	}
	return y
}

func psnr(a, b []byte) float64 {
	var s float64
	for i := range a {
		d := float64(a[i]) - float64(b[i])
		s += d * d
	}
	if s == 0 {
		return 99
	}
	return 10 * math.Log10(255*255*float64(len(a))/s)
}

// What is not active stays as it was, what is active follows the picture, and the stream still decodes.
func TestAssistRegionOnlyTheActiveBlocksChange(t *testing.T) {
	const w, h = 640, 360
	cols, rows := Blocks(w, h)
	enc, err := New(w, h, 4000)
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
	dec, err := vp9test.New()
	if err != nil {
		t.Skip("no decoder in this libvpx:", err)
	}
	defer dec.Close()

	first := region(w, h, 0)
	frame, key, err := enc.Encode(first, true, 4000, 66*time.Millisecond, nil)
	if err != nil || !key {
		t.Fatalf("key frame: %v %v", key, err)
	}
	pic, err := dec.Decode(frame)
	if err != nil {
		t.Fatal(err)
	}
	if p := psnr(pic.Y, lumaOf(first, w, h)); p < 30 {
		t.Fatalf("the first picture is too far from the screen: %.1f dB", p)
	}
	before := append([]byte(nil), pic.Y...)

	// only the blocks of the patch are active; the rest of the screen is changed in the input but must not be looked at
	second := region(w, h, 1)
	for i := 0; i < 200*4; i++ {
		second[i] ^= 0x55 // garbage outside the active blocks
	}
	active := make([]byte, cols*rows)
	for by := 160 / Block; by < (240+Block-1)/Block; by++ {
		for bx := 320 / Block; bx < 480/Block; bx++ {
			active[by*cols+bx] = 1
		}
	}
	frame, key, err = enc.Encode(second, false, 4000, 66*time.Millisecond, active)
	if err != nil || key || len(frame) == 0 {
		t.Fatalf("delta frame: key %v len %d err %v", key, len(frame), err)
	}
	pic, err = dec.Decode(frame)
	if err != nil {
		t.Fatal(err)
	}
	same, wrong := 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			inside := active[(y/Block)*cols+x/Block] != 0
			if !inside {
				if pic.Y[y*w+x] == before[y*w+x] {
					same++
				} else {
					wrong++
				}
			}
		}
	}
	if wrong != 0 {
		t.Fatalf("%d pixels outside the active blocks changed (%d stayed)", wrong, same)
	}
	// the patch follows the new picture
	want := lumaOf(region(w, h, 1), w, h)
	var got, ref []byte
	for y := 160; y < 240; y++ {
		got = append(got, pic.Y[y*w+320:y*w+480]...)
		ref = append(ref, want[y*w+320:y*w+480]...)
	}
	if p := psnr(got, ref); p < 28 {
		t.Fatalf("the patch is too far from the screen: %.1f dB", p)
	}
	// a frame with nothing active is tiny and decodes
	frame, _, err = enc.Encode(second, false, 4000, 66*time.Millisecond, make([]byte, cols*rows))
	if err != nil || len(frame) == 0 {
		t.Fatalf("empty map: %d %v", len(frame), err)
	}
	if _, err = dec.Decode(frame); err != nil {
		t.Fatal(err)
	}
	if len(frame) > 200 {
		t.Fatalf("a frame with nothing to look at is %d bytes", len(frame))
	}
}

// A still picture is sharpened by encoding it again: the quantizer falls toward the floor, and the picture gets closer to the screen.
func TestAssistRegionAStillPictureSharpens(t *testing.T) {
	const w, h = 640, 360
	cols, rows := Blocks(w, h)
	enc, err := New(w, h, 4000)
	if err != nil {
		t.Fatal(err)
	}
	defer enc.Close()
	dec, err := vp9test.New()
	if err != nil {
		t.Skip("no decoder in this libvpx:", err)
	}
	defer dec.Close()
	pix := region(w, h, 3)
	frame, _, _ := enc.Encode(pix, true, 4000, 66*time.Millisecond, nil)
	pic, _ := dec.Decode(frame)
	start := psnr(pic.Y, lumaOf(pix, w, h))
	lastQ, floor := enc.Quantizer()
	all := make([]byte, cols*rows)
	for i := range all {
		all[i] = 1
	}
	var end float64
	for i := 0; i < 40; i++ {
		frame, _, err = enc.Encode(pix, false, 4000, 66*time.Millisecond, all)
		if err != nil {
			t.Fatal(err)
		}
		if len(frame) == 0 {
			continue
		}
		if pic, err = dec.Decode(frame); err != nil {
			t.Fatal(err)
		}
		end = psnr(pic.Y, lumaOf(pix, w, h))
		lastQ, _ = enc.Quantizer()
	}
	t.Logf("start %.1f dB, after refinement %.1f dB, quantizer %d (floor %d)", start, end, lastQ, floor)
	if end < start-0.5 {
		t.Fatalf("encoding a still picture again made it worse: %.1f -> %.1f dB", start, end)
	}
	if lastQ < floor || lastQ > 63 {
		t.Fatalf("quantizer %d outside %d..63", lastQ, floor)
	}
}
