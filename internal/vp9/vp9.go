// Package vp9 encodes screen shots as a VP9 video stream with libvpx. It is in the program only when it is built with the
// tag "vp9" and cgo (the release builds of the agent); any other build says it is not available and the Assistant sends
// tiles.
package vp9

import (
	"errors"
	"time"
)

// ErrUnavailable: this build has no encoder.
var ErrUnavailable = errors.New("vp9: not built into this program")

// Block is the side of the squares of the picture that the encoder can leave out (a macroblock of VP9).
const Block = 16

// Blocks is the size of the grid of blocks of a picture of w by h pixels: the picture is covered by them, the last ones may stick out.
func Blocks(w, h int) (cols, rows int) { return (w + Block - 1) / Block, (h + Block - 1) / Block }

// QuantizerBounds are the lowest and the highest quantizer (0 is the sharpest, 63 the coarsest) the encoder may use at a bit rate of kbps.
// The more the line carries, the lower the ceiling: a high ceiling lets the rate control smear the picture before it spends the bits it
// was given. The steps are the ones of Aspia (taken as ideas only) for 300 KB/s, 1 MB/s and 2 MB/s.
func QuantizerBounds(kbps int) (lo, hi int) {
	switch bytesPerSecond := kbps * 125; {
	case bytesPerSecond < 300_000:
		return 16, 50
	case bytesPerSecond < 1_000_000:
		return 12, 40
	case bytesPerSecond < 2_000_000:
		return 10, 32
	default:
		return 8, 25
	}
}

// Encoder turns screen shots of one size into VP9 frames. It is used by one goroutine.
type Encoder interface {
	// Encode takes a screen shot (BGRA, rows without gaps) that stayed for the given time and returns the frame; key asks
	// for one that needs no earlier frame. active says which blocks of the picture the encoder looks at (one byte a block, row
	// after row, see Blocks; nonzero is active): what is not active is taken as it was in the last frame, and its pixels in bgra
	// are not read. nil: the whole picture. A key frame is always whole. The bytes are valid until the next call.
	Encode(bgra []byte, key bool, kbps int, took time.Duration, active []byte) (frame []byte, isKey bool, err error)
	// Quantizer says how coarse the last frame was and the finest the encoder is allowed (both 0..63). A still picture is sharpened by
	// encoding it again and again until the first reaches the second.
	Quantizer() (last, floor int)
	Close()
}
