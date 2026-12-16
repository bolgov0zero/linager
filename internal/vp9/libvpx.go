//go:build vp9 && cgo

package vp9

/*
// libvpx is linked into the program. macOS gives the static library by CGO_LDFLAGS (see the Makefile): "-lvpx" would take
// the shared one, which the computers of people do not have.
#cgo linux LDFLAGS: -lvpx -lm -lpthread
#cgo windows LDFLAGS: -lvpx -lpthread

#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <vpx/vp8cx.h>
#include <vpx/vpx_encoder.h>

typedef struct {
	vpx_codec_ctx_t ctx;
	vpx_codec_enc_cfg_t cfg;
	vpx_image_t *img;
	vpx_codec_pts_t pts;
	uint8_t *out;
	size_t len, cap;
} lv_enc;

static void lv_free(lv_enc *e) {
	if (!e) return;
	if (e->img) vpx_img_free(e->img);
	vpx_codec_destroy(&e->ctx);
	free(e->out);
	free(e);
}

static lv_enc *lv_new(int w, int h, int kbps, int threads) {
	lv_enc *e = (lv_enc *)calloc(1, sizeof(lv_enc));
	if (!e) return NULL;
	if (vpx_codec_enc_config_default(vpx_codec_vp9_cx(), &e->cfg, 0) != VPX_CODEC_OK) { free(e); return NULL; }
	e->cfg.g_w = w;
	e->cfg.g_h = h;
	e->cfg.g_timebase.num = 1;
	e->cfg.g_timebase.den = 1000;
	e->cfg.g_threads = threads;
	e->cfg.g_lag_in_frames = 0; // every frame comes out at once
	e->cfg.rc_end_usage = VPX_CBR;
	e->cfg.rc_target_bitrate = kbps;
	e->cfg.rc_min_quantizer = 8;
	e->cfg.rc_max_quantizer = 52;
	e->cfg.rc_undershoot_pct = 50;
	e->cfg.rc_overshoot_pct = 50;
	e->cfg.rc_buf_sz = 600;
	e->cfg.rc_buf_initial_sz = 400;
	e->cfg.rc_buf_optimal_sz = 500;
	e->cfg.rc_dropframe_thresh = 0;
	e->cfg.kf_mode = VPX_KF_AUTO;
	e->cfg.kf_max_dist = 3000;
	if (vpx_codec_enc_init(&e->ctx, vpx_codec_vp9_cx(), &e->cfg, 0) != VPX_CODEC_OK) { free(e); return NULL; }
	vpx_codec_control(&e->ctx, VP8E_SET_CPUUSED, 8);
	vpx_codec_control(&e->ctx, VP9E_SET_ROW_MT, 1);
	vpx_codec_control(&e->ctx, VP9E_SET_TILE_COLUMNS, threads >= 4 ? 2 : (threads >= 2 ? 1 : 0));
	vpx_codec_control(&e->ctx, VP9E_SET_TUNE_CONTENT, VP9E_CONTENT_SCREEN);
	vpx_codec_control(&e->ctx, VP9E_SET_AQ_MODE, 3);
	vpx_codec_control(&e->ctx, VP9E_SET_COLOR_SPACE, VPX_CS_BT_709);
	e->img = vpx_img_alloc(NULL, VPX_IMG_FMT_I420, w, h, 16);
	if (!e->img) { lv_free(e); return NULL; }
	return e;
}

// BT.709, studio range; the colour of a block of four pixels is their mean.
static void lv_convert(lv_enc *e, const uint8_t *src) {
	const int w = e->cfg.g_w, h = e->cfg.g_h;
	for (int y = 0; y < h; y += 2) {
		const uint8_t *s0 = src + (size_t)y * w * 4;
		const uint8_t *s1 = y + 1 < h ? s0 + (size_t)w * 4 : s0;
		uint8_t *y0 = e->img->planes[VPX_PLANE_Y] + (size_t)y * e->img->stride[VPX_PLANE_Y];
		uint8_t *y1 = y + 1 < h ? y0 + e->img->stride[VPX_PLANE_Y] : y0;
		uint8_t *u = e->img->planes[VPX_PLANE_U] + (size_t)(y / 2) * e->img->stride[VPX_PLANE_U];
		uint8_t *v = e->img->planes[VPX_PLANE_V] + (size_t)(y / 2) * e->img->stride[VPX_PLANE_V];
		for (int x = 0; x < w; x += 2) {
			const int x1 = x + 1 < w ? x + 1 : x;
			const uint8_t *p[4] = {s0 + (size_t)x * 4, s0 + (size_t)x1 * 4, s1 + (size_t)x * 4, s1 + (size_t)x1 * 4};
			uint8_t *out[4] = {y0 + x, y0 + x1, y1 + x, y1 + x1};
			int b = 0, g = 0, r = 0;
			for (int i = 0; i < 4; i++) {
				*out[i] = (uint8_t)(16 + ((47 * p[i][2] + 157 * p[i][1] + 16 * p[i][0] + 128) >> 8));
				b += p[i][0];
				g += p[i][1];
				r += p[i][2];
			}
			b /= 4;
			g /= 4;
			r /= 4;
			u[x / 2] = (uint8_t)(128 + ((-26 * r - 86 * g + 112 * b + 128) >> 8));
			v[x / 2] = (uint8_t)(128 + ((112 * r - 102 * g - 10 * b + 128) >> 8));
		}
	}
}

// 0 on success; the frame is left in e->out.
static int lv_encode(lv_enc *e, const uint8_t *bgra, int key, int kbps, int ms, int *is_key) {
	if ((int)e->cfg.rc_target_bitrate != kbps) {
		e->cfg.rc_target_bitrate = kbps;
		if (vpx_codec_enc_config_set(&e->ctx, &e->cfg) != VPX_CODEC_OK) return 1;
	}
	lv_convert(e, bgra);
	if (vpx_codec_encode(&e->ctx, e->img, e->pts, ms, key ? VPX_EFLAG_FORCE_KF : 0, VPX_DL_REALTIME) != VPX_CODEC_OK) return 2;
	e->pts += ms;
	e->len = 0;
	*is_key = 0;
	vpx_codec_iter_t it = NULL;
	const vpx_codec_cx_pkt_t *pkt;
	while ((pkt = vpx_codec_get_cx_data(&e->ctx, &it)) != NULL) {
		if (pkt->kind != VPX_CODEC_CX_FRAME_PKT) continue;
		if (e->len + pkt->data.frame.sz > e->cap) {
			size_t cap = (e->len + pkt->data.frame.sz) * 2;
			uint8_t *out = (uint8_t *)realloc(e->out, cap);
			if (!out) return 3;
			e->out = out;
			e->cap = cap;
		}
		memcpy(e->out + e->len, pkt->data.frame.buf, pkt->data.frame.sz);
		e->len += pkt->data.frame.sz;
		if (pkt->data.frame.flags & VPX_FRAME_IS_KEY) *is_key = 1;
	}
	return 0;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"runtime"
	"time"
	"unsafe"
)

// Available says whether New can make an encoder.
func Available() bool { return true }

type libvpx struct {
	e    *C.lv_enc
	w, h int
}

// New makes an encoder of pictures of w by h pixels.
func New(w, h, kbps int) (Encoder, error) {
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 {
		return nil, fmt.Errorf("vp9: bad size %dx%d", w, h)
	}
	// half of the processors at most: the computer is in use while it is watched
	threads := max(1, min(4, runtime.NumCPU()/2))
	e := C.lv_new(C.int(w), C.int(h), C.int(kbps), C.int(threads))
	if e == nil {
		return nil, errors.New("vp9: the encoder did not start")
	}
	return &libvpx{e: e, w: w, h: h}, nil
}

func (v *libvpx) Encode(bgra []byte, key bool, kbps int, took time.Duration) ([]byte, bool, error) {
	if v.e == nil || len(bgra) < v.w*v.h*4 {
		return nil, false, errors.New("vp9: bad picture")
	}
	force := C.int(0)
	if key {
		force = 1
	}
	var isKey C.int
	if rc := C.lv_encode(v.e, (*C.uint8_t)(unsafe.Pointer(&bgra[0])), force, C.int(kbps), C.int(max(1, took.Milliseconds())), &isKey); rc != 0 {
		return nil, false, fmt.Errorf("vp9: encoding failed (%d)", int(rc))
	}
	if v.e.len == 0 {
		return nil, false, nil
	}
	return C.GoBytes(unsafe.Pointer(v.e.out), C.int(v.e.len)), isKey != 0, nil
}

func (v *libvpx) Close() {
	if v.e != nil {
		C.lv_free(v.e)
		v.e = nil
	}
}
