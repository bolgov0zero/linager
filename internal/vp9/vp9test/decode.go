//go:build vp9 && cgo && vp9dec

// Package vp9test decodes the frames of the VP9 encoder, to check them in tests. It is not part of any program: it is built only with the tags
// "vp9 vp9dec" (go test -tags "vp9 vp9dec" ./internal/vp9/...) and needs the decoder of libvpx.
package vp9test

/*
#cgo linux LDFLAGS: -lvpx -lm -lpthread
#cgo windows LDFLAGS: -lvpx -lpthread

#include <stdlib.h>
#include <vpx/vpx_decoder.h>
#include <vpx/vp8dx.h>

static vpx_codec_ctx_t *dec_new(void) {
	vpx_codec_ctx_t *c = (vpx_codec_ctx_t *)calloc(1, sizeof(vpx_codec_ctx_t));
	if (!c) return NULL;
	if (vpx_codec_dec_init(c, vpx_codec_vp9_dx(), NULL, 0) != VPX_CODEC_OK) { free(c); return NULL; }
	return c;
}

static int dec_frame(vpx_codec_ctx_t *c, const unsigned char *data, unsigned int len, vpx_image_t **img) {
	if (vpx_codec_decode(c, data, len, NULL, 0) != VPX_CODEC_OK) return 1;
	vpx_codec_iter_t it = NULL;
	*img = vpx_codec_get_frame(c, &it);
	return *img ? 0 : 2;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"
)

// Picture is a decoded frame: the planes of I420 without gaps.
type Picture struct {
	W, H    int
	Y, U, V []byte
}

// Decoder decodes the frames of one stream.
type Decoder struct{ c *C.vpx_codec_ctx_t }

func New() (*Decoder, error) {
	c := C.dec_new()
	if c == nil {
		return nil, errors.New("vp9test: no decoder")
	}
	return &Decoder{c: c}, nil
}

func plane(p *C.uchar, stride C.int, w, h int) []byte {
	out := make([]byte, 0, w*h)
	for y := 0; y < h; y++ {
		out = append(out, unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(p), y*int(stride))), w)...)
	}
	return out
}

// Decode takes one frame and returns the picture it makes.
func (d *Decoder) Decode(frame []byte) (Picture, error) {
	if len(frame) == 0 {
		return Picture{}, errors.New("vp9test: empty frame")
	}
	var img *C.vpx_image_t
	if rc := C.dec_frame(d.c, (*C.uchar)(unsafe.Pointer(&frame[0])), C.uint(len(frame)), &img); rc != 0 {
		return Picture{}, fmt.Errorf("vp9test: decoding failed (%d)", int(rc))
	}
	w, h := int(img.d_w), int(img.d_h)
	cw, ch := (w+1)/2, (h+1)/2
	return Picture{W: w, H: h,
		Y: plane(img.planes[0], img.stride[0], w, h),
		U: plane(img.planes[1], img.stride[1], cw, ch),
		V: plane(img.planes[2], img.stride[2], cw, ch)}, nil
}

func (d *Decoder) Close() {
	if d.c != nil {
		C.vpx_codec_destroy(d.c)
		C.free(unsafe.Pointer(d.c))
		d.c = nil
	}
}
