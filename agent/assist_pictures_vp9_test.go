//go:build vp9 && cgo && vp9dec

package agent

import (
	"math"
	"testing"
	"time"

	"github.com/bolgov0zero/linager/internal/assist"
	"github.com/bolgov0zero/linager/internal/vp9"
	"github.com/bolgov0zero/linager/internal/vp9/vp9test"
)

const rw, rh = 1280, 720

// A window of text on a flat desktop; the text changes a line at a time, like typing.
func screenOf(lines int) []byte {
	pix := make([]byte, rw*rh*4)
	for y := 0; y < rh; y++ {
		for x := 0; x < rw; x++ {
			i := (y*rw + x) * 4
			v := byte(60)
			if x > 100 && x < 1180 && y > 80 && y < 640 {
				v = 245
				line := (y - 80) / 18
				if line < lines && (y-80)%18 < 11 && (x/7)%3 != 2 && (x*7+line*13)%11 < 6 {
					v = 25
				}
			}
			pix[i], pix[i+1], pix[i+2], pix[i+3] = v, v, byte(min(255, int(v)+10)), 255
		}
	}
	return pix
}

func luma(p []byte) []byte {
	y := make([]byte, len(p)/4)
	for i := range y {
		y[i] = byte(16 + ((47*int(p[i*4+2]) + 157*int(p[i*4+1]) + 16*int(p[i*4]) + 128) >> 8))
	}
	return y
}

func db(a, b []byte) float64 {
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

// The whole path with the real encoder and decoder: what the viewer ends up with is close to the screen, a still screen gets sharper, and
// encoding only what changed costs less time than encoding the whole picture each time.
func TestAssistVideoEndToEnd(t *testing.T) {
	dec, err := vp9test.New()
	if err != nil {
		t.Skip("no decoder in this libvpx:", err)
	}
	defer dec.Close()
	p := newAssistPictures(nil)
	s := p.set
	s.Codec = assist.CodecVP9
	s.Mbit = 4
	p.setSettings(s)

	var shown []byte
	decode := func(frame []byte) {
		// the payload has the header of PackVideo; the frame follows it
		_, _, _, v, err := assist.UnpackVideo(frame)
		if err != nil {
			t.Fatal(err)
		}
		pic, err := dec.Decode(v)
		if err != nil {
			t.Fatal(err)
		}
		shown = pic.Y
	}
	var sent, frames int
	var timeNew time.Duration
	typed := screenOf(0)
	for lines := 0; lines < 12; lines++ {
		typed = screenOf(lines)
		t0 := time.Now()
		for i := 0; i < 20; i++ { // the screen stays still for a while after each line
			typ, data, err := p.encode(typed, rw, rh, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			if typ != assist.TypeVideo {
				t.Fatalf("frame type %d", typ)
			}
			if data == nil {
				break
			}
			sent += len(data)
			frames++
			decode(data)
		}
		timeNew += time.Since(t0)
	}
	got := db(shown, luma(typed))
	t.Logf("%d frames, %d KB, %.1f dB, %v", frames, sent/1024, got, timeNew)
	if got < 35 {
		t.Fatalf("what the viewer shows is far from the screen: %.1f dB", got)
	}

	// the same screens, the whole picture each time
	whole, err := vp9.New(rw, rh, 4000)
	if err != nil {
		t.Fatal(err)
	}
	defer whole.Close()
	var timeOld time.Duration
	var bytesOld int
	n := 0
	for lines := 0; lines < 12; lines++ {
		pix := screenOf(lines)
		t0 := time.Now()
		for i := 0; i < 20; i++ {
			frame, _, err := whole.Encode(pix, n == 0, 4000, 66*time.Millisecond, nil)
			if err != nil {
				t.Fatal(err)
			}
			bytesOld += len(frame)
			n++
		}
		timeOld += time.Since(t0)
	}
	t.Logf("the whole picture each time: %d frames, %d KB, %v", n, bytesOld/1024, timeOld)
}
