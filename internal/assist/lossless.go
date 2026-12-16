package assist

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// Text and the flat parts of windows have few colours. JPEG blurs them, most of all coloured letters (it keeps one colour for four
// pixels), while a palette picture without loss is often no larger. So a run of tiles of at most 256 colours is sent as a PNG when
// that costs about no more than its JPEG; the rest (photographs, video, gradients) goes as JPEG. The viewer tells them apart by
// their first bytes.

// losslessColors is the most colours a palette picture holds.
const losslessColors = 256

// lossless marks a tile sent without loss in the memory of qualities: it is never sent again only to look better.
const lossless = 100

// palette collects the colours of a run of tiles.
type palette struct {
	index  map[uint32]uint8
	colors []uint32
}

func (p *palette) reset() {
	if p.index == nil {
		p.index = make(map[uint32]uint8, losslessColors)
	}
	clear(p.index)
	p.colors = p.colors[:0]
}

// add takes the colours of a rectangle of the picture (BGRA, stride bytes a row). False: they do not fit, and the palette is as
// it was before.
func (p *palette) add(pix []byte, stride, x0, y0, w, h int) bool {
	before := len(p.colors)
	for y := y0; y < y0+h; y++ {
		row := pix[y*stride+x0*4 : y*stride+(x0+w)*4]
		last, known := uint32(0), false
		for i := 0; i < len(row); i += 4 {
			c := uint32(row[i]) | uint32(row[i+1])<<8 | uint32(row[i+2])<<16
			if known && c == last { // long runs of one colour are the rule
				continue
			}
			last, known = c, true
			if _, ok := p.index[c]; ok {
				continue
			}
			if len(p.colors) == losslessColors {
				for _, gone := range p.colors[before:] {
					delete(p.index, gone)
				}
				p.colors = p.colors[:before]
				return false
			}
			p.index[c] = uint8(len(p.colors)) //nolint:gosec // below 256
			p.colors = append(p.colors, c)
		}
	}
	return true
}

var pngEncoder = png.Encoder{CompressionLevel: png.BestSpeed}

// encode makes the PNG of a rectangle whose colours were added.
func (p *palette) encode(pix []byte, stride, x0, y0, w, h int) ([]byte, error) {
	pal := make(color.Palette, len(p.colors))
	for i, c := range p.colors {
		pal[i] = color.RGBA{R: byte(c >> 16), G: byte(c >> 8), B: byte(c), A: 255} //nolint:gosec // one byte of each
	}
	img := image.NewPaletted(image.Rect(0, 0, w, h), pal)
	for y := 0; y < h; y++ {
		row := pix[(y0+y)*stride+x0*4 : (y0+y)*stride+(x0+w)*4]
		out := img.Pix[y*img.Stride : y*img.Stride+w]
		last, at := uint32(1<<31), uint8(0)
		for x := range out {
			c := uint32(row[x*4]) | uint32(row[x*4+1])<<8 | uint32(row[x*4+2])<<16
			if c != last {
				last, at = c, p.index[c]
			}
			out[x] = at
		}
	}
	var buf bytes.Buffer
	if err := pngEncoder.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
