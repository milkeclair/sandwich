//go:build cgo && (windows || linux || (darwin && !ios))

package vp9

import (
	"image"
	"time"
)

// Options は圧縮時のフレームレート、目標ビットレートと任意の色変換計測を指定する。
type Options struct {
	Output     image.Point
	FPS, Kbps  int
	BGRA       bool
	Conversion *time.Duration
}

type compression struct {
	output     image.Point
	frame      *image.RGBA
	bgra       bool
	fps, kbps  int
	conversion *time.Duration
	now        time.Time
}

// RequestKeyframe は欠落から復帰するため次の画像を独立して復号可能にする。
func (e *Encoder) RequestKeyframe() { e.force = 1 }

// Encode は寸法またはフレームレートの変更時にキーフレームから再開する。
func (e *Encoder) Encode(frame *image.RGBA, fps int) []byte {
	const initialKbps = 4000

	return e.Compress(frame, Options{FPS: fps, Kbps: initialKbps, Conversion: nil})
}

// Compress は計測時だけ色変換を独立して呼び出す。通常のフレームは一度のcgo呼び出しで処理する。
func (e *Encoder) Compress(frame *image.RGBA, options Options) []byte {
	return e.compress(compression{output: options.Output, frame: frame, bgra: options.BGRA, fps: options.FPS, kbps: options.Kbps, conversion: options.Conversion, now: time.Now()})
}

// 送出待ちで圧縮回数が減っても定期キーフレームの間隔を延ばさない。
func (e *Encoder) refresh(now time.Time) {
	if !e.keyframeAt.IsZero() && now.Sub(e.keyframeAt) >= 5*time.Second {
		e.RequestKeyframe()
	}
}
