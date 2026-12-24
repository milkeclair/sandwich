//go:build cgo && (windows || linux || (darwin && !ios))

package vp9

import (
	"image"
	"time"
)

type compression struct {
	frame      *image.RGBA
	fps, kbps  int
	conversion *time.Duration
	now        time.Time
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
	return e.compress(compression{frame: frame, fps: fps, kbps: kbps, conversion: conversion, now: time.Now()})
}

// 送出待ちで圧縮回数が減っても定期キーフレームの間隔を延ばさない。
func (e *Encoder) refresh(now time.Time) {
	if !e.keyframeAt.IsZero() && now.Sub(e.keyframeAt) >= 5*time.Second {
		e.RequestKeyframe()
	}
}
