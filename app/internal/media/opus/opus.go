// Package opus は48 kHz、モノラルの再生音を10 msずつ変換する。
package opus

/*
#cgo darwin,arm64 CFLAGS: -I${SRCDIR}/native/darwin-arm64/include
#cgo darwin,arm64 LDFLAGS: ${SRCDIR}/native/darwin-arm64/lib/libopus.a
#cgo darwin,amd64 CFLAGS: -I${SRCDIR}/native/darwin-amd64/include
#cgo darwin,amd64 LDFLAGS: ${SRCDIR}/native/darwin-amd64/lib/libopus.a
#cgo windows,amd64 CFLAGS: -I${SRCDIR}/native/windows-amd64/include
#cgo windows,amd64 LDFLAGS: ${SRCDIR}/native/windows-amd64/lib/libopus.a
#cgo android,arm64 CFLAGS: -I${SRCDIR}/native/android-arm64/include
#cgo android,arm64 LDFLAGS: ${SRCDIR}/native/android-arm64/lib/libopus.a
#cgo linux,!android,amd64 CFLAGS: -I${SRCDIR}/native/linux-amd64/include
#cgo linux,!android,amd64 LDFLAGS: ${SRCDIR}/native/linux-amd64/lib/libopus.a
#cgo linux,!android,arm64 CFLAGS: -I${SRCDIR}/native/linux-arm64/include
#cgo linux,!android,arm64 LDFLAGS: ${SRCDIR}/native/linux-arm64/lib/libopus.a
#cgo LDFLAGS: -lm
#include <opus/opus.h>

static OpusEncoder *create(void) {
    OpusEncoder *enc = opus_encoder_create(48000, 1, OPUS_APPLICATION_AUDIO, NULL);
    if (enc && opus_encoder_ctl(enc, OPUS_SET_BITRATE(96000)) != OPUS_OK) {
        opus_encoder_destroy(enc);
        return NULL;
    }
    return enc;
}
*/
import "C"

import (
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/media/audio"
)

const (
	samples  = audio.Size / 2
	maxBytes = 1200
	rate     = 48000
)

// Encoder は1接続分の圧縮状態を保持する。
type Encoder struct{ state *C.OpusEncoder }

// NewEncoder は初期化に失敗した場合にnilを返す。
func NewEncoder() *Encoder {
	state := C.create()
	if state == nil {
		return nil
	}
	return &Encoder{state: state}
}

// Close は音声送信の終了時に呼ぶ。
func (e *Encoder) Close() { C.opus_encoder_destroy(e.state) }

// Encode はRTPパケットに収まる音声を返す。
func (e *Encoder) Encode(p audio.Packet) []byte {
	var data [maxBytes]byte
	n := C.opus_encode(e.state, (*C.opus_int16)(unsafe.Pointer(&p[0])), samples, (*C.uchar)(&data[0]), maxBytes)
	if n <= 0 {
		return nil
	}
	return data[:n]
}

// Decoder は1トラック分の復号状態を保持する。
type Decoder struct{ state *C.OpusDecoder }

// NewDecoder は初期化に失敗した場合にnilを返す。
func NewDecoder() *Decoder {
	state := C.opus_decoder_create(rate, 1, nil)
	if state == nil {
		return nil
	}
	return &Decoder{state: state}
}

// Close はトラックの受信終了時に呼ぶ。
func (d *Decoder) Close() { C.opus_decoder_destroy(d.state) }

// Decode は1パケット分の音声を復号する。nilの場合は直前の音から欠落を補う。
func (d *Decoder) Decode(data []byte) (audio.Packet, bool) {
	var out audio.Packet
	length := len(data)
	if length > maxBytes || data != nil && length == 0 {
		return out, false
	}
	size := C.opus_int32(length)
	n := C.opus_decode(d.state, (*C.uchar)(unsafe.SliceData(data)), size, (*C.opus_int16)(unsafe.Pointer(&out[0])), samples, 0)
	return out, n == samples
}
