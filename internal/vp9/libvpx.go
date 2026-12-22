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
	int last_q;    // the quantizer of the last frame, 0..63
	int map_cols, map_rows;
	int map_on;    // an active map is set in the encoder
} lv_enc;

static void lv_free(lv_enc *e) {
	if (!e) return;
	if (e->img) vpx_img_free(e->img);
	vpx_codec_destroy(&e->ctx);
	free(e->out);
	free(e);
}

// The normal speed of the frames that follow a key frame, and of the key frames themselves: at the highest speeds the encoder picks the
// modes of a key frame in a hurry and the frame comes out much larger and coarser.
#define LV_SPEED 8
#define LV_SPEED_KEY 7

static lv_enc *lv_new(int w, int h, int kbps, int threads, int minq, int maxq) {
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
	e->cfg.rc_min_quantizer = minq;
	e->cfg.rc_max_quantizer = maxq;
	e->cfg.rc_undershoot_pct = 50;
	e->cfg.rc_overshoot_pct = 50;
	e->cfg.rc_buf_sz = 1000; // a second of the bit rate: a change of the screen may take a burst of bits, so that it is sharp at once
	e->cfg.rc_buf_initial_sz = 500;
	e->cfg.rc_buf_optimal_sz = 600;
	e->cfg.rc_dropframe_thresh = 0;
	e->cfg.kf_mode = VPX_KF_AUTO;
	e->cfg.kf_max_dist = 10000; // key frames come when the viewer asks for one; this is only the longest stretch without one
	if (vpx_codec_enc_init(&e->ctx, vpx_codec_vp9_cx(), &e->cfg, 0) != VPX_CODEC_OK) { free(e); return NULL; }
	vpx_codec_control(&e->ctx, VP8E_SET_CPUUSED, LV_SPEED);
	vpx_codec_control(&e->ctx, VP9E_SET_ROW_MT, 1);
	vpx_codec_control(&e->ctx, VP9E_SET_TILE_COLUMNS, threads >= 4 ? 2 : (threads >= 2 ? 1 : 0));
	vpx_codec_control(&e->ctx, VP9E_SET_TUNE_CONTENT, VP9E_CONTENT_SCREEN);
	vpx_codec_control(&e->ctx, VP9E_SET_AQ_MODE, 3);
	vpx_codec_control(&e->ctx, VP9E_SET_NOISE_SENSITIVITY, 0);
	// the loop filter smears the low-contrast edges of windows and text; it is off in every frame
	vpx_codec_control(&e->ctx, VP9E_SET_DISABLE_LOOPFILTER, 2);
	vpx_codec_control(&e->ctx, VP9E_SET_COLOR_SPACE, VPX_CS_BT_709);
	e->img = vpx_img_alloc(NULL, VPX_IMG_FMT_I420, w, h, 16);
	if (!e->img) { lv_free(e); return NULL; }
	return e;
}

// BT.709, studio range; the colour of a block of four pixels is their mean. Converts the rectangle x0..x1, y0..y1 (x0 and y0 even).
static void lv_convert(lv_enc *e, const uint8_t *src, int x0, int y0, int x1, int y1) {
	const int w = e->cfg.g_w, h = e->cfg.g_h;
	if (x1 > w) x1 = w;
	if (y1 > h) y1 = h;
	for (int y = y0; y < y1; y += 2) {
		const uint8_t *s0 = src + (size_t)y * w * 4;
		const uint8_t *s1 = y + 1 < h ? s0 + (size_t)w * 4 : s0;
		uint8_t *y0p = e->img->planes[VPX_PLANE_Y] + (size_t)y * e->img->stride[VPX_PLANE_Y];
		uint8_t *y1p = y + 1 < h ? y0p + e->img->stride[VPX_PLANE_Y] : y0p;
		uint8_t *u = e->img->planes[VPX_PLANE_U] + (size_t)(y / 2) * e->img->stride[VPX_PLANE_U];
		uint8_t *v = e->img->planes[VPX_PLANE_V] + (size_t)(y / 2) * e->img->stride[VPX_PLANE_V];
		for (int x = x0; x < x1; x += 2) {
			const int xn = x + 1 < w ? x + 1 : x;
			const uint8_t *p[4] = {s0 + (size_t)x * 4, s0 + (size_t)xn * 4, s1 + (size_t)x * 4, s1 + (size_t)xn * 4};
			uint8_t *out[4] = {y0p + x, y0p + xn, y1p + x, y1p + xn};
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

// Tells the encoder which blocks to look at (map: one byte a block), or all of them (map NULL).
static int lv_set_map(lv_enc *e, unsigned char *map, int cols, int rows) {
	if (!map && !e->map_on) return 0;
	vpx_active_map_t m;
	m.active_map = map;
	m.cols = cols;
	m.rows = rows;
	if (vpx_codec_control(&e->ctx, VP8E_SET_ACTIVEMAP, &m) != VPX_CODEC_OK) return 1;
	e->map_on = map != NULL;
	return 0;
}

// 0 on success; the frame is left in e->out. active is one byte for every 16x16 block (NULL: the whole picture).
static int lv_encode(lv_enc *e, const uint8_t *bgra, int key, int kbps, int minq, int maxq, int ms, unsigned char *active, int cols, int rows, int *is_key) {
	if ((int)e->cfg.rc_target_bitrate != kbps || (int)e->cfg.rc_min_quantizer != minq || (int)e->cfg.rc_max_quantizer != maxq) {
		e->cfg.rc_target_bitrate = kbps;
		e->cfg.rc_min_quantizer = minq;
		e->cfg.rc_max_quantizer = maxq;
		if (vpx_codec_enc_config_set(&e->ctx, &e->cfg) != VPX_CODEC_OK) return 1;
	}
	const int w = e->cfg.g_w, h = e->cfg.g_h;
	if (key || !active) {
		if (lv_set_map(e, NULL, cols, rows)) return 4;
		lv_convert(e, bgra, 0, 0, w, h);
	} else {
		// the active blocks, a run of neighbours in a row at a time
		for (int by = 0; by < rows; by++) {
			int bx = 0;
			while (bx < cols) {
				if (!active[by * cols + bx]) { bx++; continue; }
				int run = bx;
				while (run < cols && active[by * cols + run]) run++;
				lv_convert(e, bgra, bx * 16, by * 16, run * 16, by * 16 + 16);
				bx = run;
			}
		}
		if (lv_set_map(e, active, cols, rows)) return 4;
	}
	if (key) vpx_codec_control(&e->ctx, VP8E_SET_CPUUSED, LV_SPEED_KEY);
	vpx_codec_err_t err = vpx_codec_encode(&e->ctx, e->img, e->pts, ms, key ? VPX_EFLAG_FORCE_KF : 0, VPX_DL_REALTIME);
	if (key) vpx_codec_control(&e->ctx, VP8E_SET_CPUUSED, LV_SPEED);
	if (err != VPX_CODEC_OK) return 2;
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
	int q = 0;
	if (vpx_codec_control(&e->ctx, VP8E_GET_LAST_QUANTIZER_64, &q) == VPX_CODEC_OK) e->last_q = q;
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
	e          *C.lv_enc
	w, h       int
	cols, rows int
}

// New makes an encoder of pictures of w by h pixels.
func New(w, h, kbps int) (Encoder, error) {
	if w <= 0 || h <= 0 || w > 16384 || h > 16384 {
		return nil, fmt.Errorf("vp9: bad size %dx%d", w, h)
	}
	// half of the processors at most: the computer is in use while it is watched
	threads := max(1, min(4, runtime.NumCPU()/2))
	lo, hi := QuantizerBounds(kbps)
	e := C.lv_new(C.int(w), C.int(h), C.int(kbps), C.int(threads), C.int(lo), C.int(hi))
	if e == nil {
		return nil, errors.New("vp9: the encoder did not start")
	}
	cols, rows := Blocks(w, h)
	return &libvpx{e: e, w: w, h: h, cols: cols, rows: rows}, nil
}

func (v *libvpx) Encode(bgra []byte, key bool, kbps int, took time.Duration, active []byte) ([]byte, bool, error) {
	if v.e == nil || len(bgra) < v.w*v.h*4 {
		return nil, false, errors.New("vp9: bad picture")
	}
	if active != nil && len(active) != v.cols*v.rows {
		return nil, false, fmt.Errorf("vp9: the map has %d blocks, the picture %d", len(active), v.cols*v.rows)
	}
	force := C.int(0)
	if key {
		force = 1
	}
	var mp *C.uchar
	if active != nil && !key {
		mp = (*C.uchar)(unsafe.Pointer(&active[0]))
	}
	lo, hi := QuantizerBounds(kbps)
	var isKey C.int
	if rc := C.lv_encode(v.e, (*C.uint8_t)(unsafe.Pointer(&bgra[0])), force, C.int(kbps), C.int(lo), C.int(hi), C.int(max(1, took.Milliseconds())), mp, C.int(v.cols), C.int(v.rows), &isKey); rc != 0 {
		return nil, false, fmt.Errorf("vp9: encoding failed (%d)", int(rc))
	}
	if v.e.len == 0 {
		return nil, false, nil
	}
	return C.GoBytes(unsafe.Pointer(v.e.out), C.int(v.e.len)), isKey != 0, nil
}

func (v *libvpx) Quantizer() (last, floor int) {
	if v.e == nil {
		return 0, 0
	}
	return int(v.e.last_q), int(v.e.cfg.rc_min_quantizer)
}

func (v *libvpx) Close() {
	if v.e != nil {
		C.lv_free(v.e)
		v.e = nil
	}
}
