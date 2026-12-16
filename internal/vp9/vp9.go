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

// Encoder turns screen shots of one size into VP9 frames. It is used by one goroutine.
type Encoder interface {
	// Encode takes a screen shot (BGRA, rows without gaps) that stayed for the given time and returns the frame; key asks
	// for one that needs no earlier frame. The bytes are valid until the next call.
	Encode(bgra []byte, key bool, kbps int, took time.Duration) (frame []byte, isKey bool, err error)
	Close()
}
