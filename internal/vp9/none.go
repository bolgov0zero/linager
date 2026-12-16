//go:build !(vp9 && cgo)

package vp9

// Available says whether New can make an encoder.
func Available() bool { return false }

// New makes an encoder of pictures of w by h pixels.
func New(_, _, _ int) (Encoder, error) { return nil, ErrUnavailable }
