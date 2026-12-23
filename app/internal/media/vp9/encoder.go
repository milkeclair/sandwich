//go:build cgo && (windows || linux || (darwin && !ios))

// Package vp9 は各端末の画面を WebRTC 用の Profile 0 映像に圧縮します。
package vp9

/*
#cgo linux,!android LDFLAGS: -Wl,-Bstatic -lvpx -lyuv -Wl,-Bdynamic -lm
#cgo darwin,arm64 CFLAGS: -I${SRCDIR}/native/darwin-arm64/include
#cgo darwin,arm64 LDFLAGS: -L${SRCDIR}/native/darwin-arm64/lib -lvpx -lyuv -lm
#cgo darwin,amd64 CFLAGS: -I${SRCDIR}/native/darwin-amd64/include
#cgo darwin,amd64 LDFLAGS: -L${SRCDIR}/native/darwin-amd64/lib -lvpx -lyuv -lm
#cgo windows,amd64 CFLAGS: -I${SRCDIR}/native/windows-amd64/include
#cgo windows,amd64 LDFLAGS: -static -L${SRCDIR}/native/windows-amd64/lib -lvpx -lyuv -lm
#cgo android,arm64 CFLAGS: -I${SRCDIR}/native/android-arm64/include
#cgo android,arm64 LDFLAGS: -L${SRCDIR}/native/android-arm64/lib -lvpx -lyuv -lm

#include <stdlib.h>
#include <vpx/vp8cx.h>
#include <vpx/vpx_encoder.h>
#include <libyuv/convert.h>

typedef struct {
    vpx_codec_ctx_t codec;
    vpx_image_t image;
    int64_t index, next_key;
    int speed;
} Encoder;

static void stop(Encoder *e) {
    vpx_img_free(&e->image);
    vpx_codec_destroy(&e->codec);
    free(e);
}

static Encoder *start(int w, int h, int fps, unsigned kbps) {
    vpx_codec_enc_cfg_t cfg;
    if (vpx_codec_enc_config_default(vpx_codec_vp9_cx(), &cfg, 0)) return NULL;
    cfg.g_w = w;
    cfg.g_h = h;
    cfg.g_threads = 4;
    // CBR では小さな移動が数フレーム続けて省略され、操作前の位置が残る。
    cfg.rc_end_usage = VPX_VBR;
    cfg.g_timebase = (vpx_rational_t){1, fps};
    cfg.g_lag_in_frames = 0;
    cfg.kf_max_dist = 5 * fps;
    cfg.rc_target_bitrate = kbps;
    cfg.rc_min_quantizer = 4;
    cfg.rc_max_quantizer = 63;
    cfg.rc_undershoot_pct = 100;
    cfg.rc_overshoot_pct = 100;
    Encoder *e = calloc(1, sizeof(*e));
    if (!e) return NULL;
    if (vpx_codec_enc_init(&e->codec, vpx_codec_vp9_cx(), &cfg, 0)) {
        free(e);
        return NULL;
    }
    if (vpx_codec_control(&e->codec, VP9E_SET_TILE_COLUMNS, 2) ||
        vpx_codec_control(&e->codec, VP9E_SET_ROW_MT, 1) ||
        // 色空間を省略すると、受信側が変換時と異なる係数を使い緑が暗くなることがある。
        vpx_codec_control(&e->codec, VP9E_SET_COLOR_SPACE, VPX_CS_BT_601) ||
        vpx_codec_control(&e->codec, VP9E_SET_COLOR_RANGE, VPX_CR_STUDIO_RANGE) ||
        vpx_codec_control(&e->codec, VP9E_SET_TUNE_CONTENT, VP9E_CONTENT_SCREEN) ||
        !vpx_img_alloc(&e->image, VPX_IMG_FMT_I420, w, h, 32)) {
        stop(e);
        return NULL;
    }
    return e;
}

static int adjust(Encoder *e, unsigned kbps) {
    vpx_codec_enc_cfg_t cfg = *e->codec.config.enc;
    cfg.rc_target_bitrate = kbps;
    return vpx_codec_enc_config_set(&e->codec, &cfg);
}

static int convert(Encoder *e, unsigned char *rgba, int stride) {
    vpx_image_t *img = &e->image;
    // libyuv の ABGR はリトルエンディアンのメモリ上では RGBA 順になる。
    return ABGRToI420(rgba, stride, img->planes[0], img->stride[0],
        img->planes[1], img->stride[1], img->planes[2], img->stride[2],
        img->d_w, img->d_h);
}

static void *encode(Encoder *e, unsigned char *rgba, int stride, int force, int *length) {
    vpx_image_t *img = &e->image;
    if (rgba && convert(e, rgba, stride)) return NULL;
    // 全画面の圧縮では送出待ちが支配的になる。差分では処理時間を優先する。
    int speed = (force || e->index == e->next_key) ? 7 : 8;
    if (e->speed != speed) {
        if (vpx_codec_control(&e->codec, VP8E_SET_CPUUSED, speed)) return NULL;
        e->speed = speed;
    }
    if (vpx_codec_encode(&e->codec, img, e->index++, 1,
        force ? VPX_EFLAG_FORCE_KF : 0, VPX_DL_REALTIME)) return NULL;
    vpx_codec_iter_t it = NULL;
    const vpx_codec_cx_pkt_t *pkt;
    while ((pkt = vpx_codec_get_cx_data(&e->codec, &it))) {
        if (pkt->kind != VPX_CODEC_CX_FRAME_PKT) continue;
        if (!pkt->data.frame.sz || pkt->data.frame.sz > (1 << 24)) return NULL;
        // 途中の復旧要求やシーン変更でも定期更新の起点が変わる。
        if (pkt->data.frame.flags & VPX_FRAME_IS_KEY)
            e->next_key = e->index - 1 + e->codec.config.enc->kf_max_dist;
        *length = pkt->data.frame.sz;
        return pkt->data.frame.buf;
    }
    return NULL;
}
*/
import "C"

import (
	"image"
	"time"
	"unsafe"
)

// Encoder は同一画面の差分を保持するため、同じ送信ループから使用する。
type Encoder struct {
	rates
	codec         *C.Encoder
	width, height C.int
	force         C.int
}

// Close は切り替え前の画面を次の差分に使わないよう参照画像を破棄する。
func (e *Encoder) Close() {
	if e.codec != nil {
		C.stop(e.codec)
	}
	*e = Encoder{}
}

// RequestKeyframe は欠落から復帰するため次の画像を独立して復号可能にする。
func (e *Encoder) RequestKeyframe() { e.force = 1 }

// Encode は寸法またはフレームレートの変更時にキーフレームから再開する。
func (e *Encoder) Encode(frame *image.RGBA, fps int) []byte {
	const initialKbps = 4000
	return e.Compress(frame, fps, initialKbps, nil)
}

// Compress は計測時だけ色変換を独立して呼び出す。通常のフレームは一度のcgo呼び出しで処理する。
func (e *Encoder) Compress(frame *image.RGBA, fps, kbps int, conversion *time.Duration) []byte {
	size, ok := dimensions(frame)
	if !ok || kbps < 500 || kbps > 20000 || (fps != 30 && fps != 60) {
		return nil
	}
	if !e.configure(size, rates{fps: C.int(fps), kbps: C.uint(kbps)}) {
		return nil
	}

	var length C.int
	pixels := (*C.uchar)(unsafe.Pointer(&frame.Pix[0]))
	if conversion != nil {
		start := time.Now()
		if C.convert(e.codec, pixels, size.stride) != 0 {
			e.Close()
			return nil
		}
		*conversion = time.Since(start)
		pixels = nil
	}
	data := C.encode(e.codec, pixels, size.stride, e.force, &length)
	if data == nil {
		e.Close()
		return nil
	}
	e.force = 0
	return C.GoBytes(data, length)
}

type rates struct {
	fps  C.int
	kbps C.uint
}

func (e *Encoder) configure(size layout, rate rates) bool {
	fps, kbps := rate.fps, rate.kbps
	width, height := size.width, size.height
	if fps != e.fps || width != e.width || height != e.height {
		e.Close()
		e.codec = C.start(width, height, fps, kbps)
		if e.codec == nil {
			return false
		}
		e.fps = fps
		e.width, e.height = width, height
	} else if e.kbps != kbps {
		if C.adjust(e.codec, kbps) != 0 {
			e.Close()
			return false
		}
	}
	e.kbps = kbps

	return true
}
