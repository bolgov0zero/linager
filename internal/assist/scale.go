package assist

import (
	"encoding/json"
	"errors"
	"math"
)

// View is the size the viewer shows the picture at, in the pixels of its screen; zero: as large as the computer has it.
type View struct {
	W int `json:"w"`
	H int `json:"h"`
}

// ParseView reads and checks the payload of a TypeView frame.
func ParseView(b []byte) (View, error) {
	var v View
	if len(b) > 64 {
		return v, errors.New("assist: view is too long")
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return v, err
	}
	if v.W < 0 || v.H < 0 || v.W > 16384 || v.H > 16384 {
		return v, errors.New("assist: bad view")
	}
	return v, nil
}

// The picture is made smaller in steps of an eighth, so that a window that is being resized does not change it all the time, and
// only when that saves something: a picture a little smaller than the screen costs sharpness for nothing.
const (
	scaleSteps = 8
	scaleMost  = 0.85
	scaleLeast = 0.25
)

// PictureSize is the size the picture of a screen of w by h pixels is sent at for the view: never fewer pixels than are shown.
func PictureSize(w, h int, v View) (int, int) {
	if v.W <= 0 || v.H <= 0 || w <= 0 || h <= 0 {
		return w, h
	}
	k := max(float64(v.W)/float64(w), float64(v.H)/float64(h))
	k = max(scaleLeast, math.Ceil(k*scaleSteps)/scaleSteps)
	if k > scaleMost {
		return w, h
	}
	return max(1, int(math.Round(float64(w)*k))), max(1, int(math.Round(float64(h)*k)))
}

// Scale makes a picture (BGRA, rows without gaps) smaller: every pixel is the mean of the part of the source it covers. dst is
// used when it is large enough; the result is returned.
func Scale(dst, src []byte, w, h, dw, dh int) []byte {
	n := dw * dh * 4
	if cap(dst) < n {
		dst = make([]byte, n)
	}
	dst = dst[:n]
	// the borders of the parts, in whole pixels of the source
	xs := make([]int, dw+1)
	for x := range xs {
		xs[x] = x * w / dw
	}
	for y := 0; y < dh; y++ {
		y0, y1 := y*h/dh, max((y+1)*h/dh, y*h/dh+1)
		for x := 0; x < dw; x++ {
			x0, x1 := xs[x], max(xs[x+1], xs[x]+1)
			var b, g, r uint32
			for sy := y0; sy < y1; sy++ {
				row := src[(sy*w+x0)*4 : (sy*w+x1)*4]
				for i := 0; i < len(row); i += 4 {
					b += uint32(row[i])
					g += uint32(row[i+1]) //nolint:gosec // the row is whole pixels of four bytes
					r += uint32(row[i+2]) //nolint:gosec // same
				}
			}
			count := uint32((y1 - y0) * (x1 - x0)) //nolint:gosec // a few pixels
			d := dst[(y*dw+x)*4 : (y*dw+x)*4+4]
			d[0], d[1], d[2], d[3] = byte((b+count/2)/count), byte((g+count/2)/count), byte((r+count/2)/count), 255 //nolint:gosec // means of bytes, d is four long
		}
	}
	return dst
}
