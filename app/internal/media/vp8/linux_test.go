//go:build linux && !android && cgo && integration

package vp8

import (
	"bytes"
	"encoding/binary"
	"image"
	"testing"
)

func TestSwitch(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	check := func() {
		t.Helper()
		packet := encoder.Encode(frame, 30)
		if len(packet) < 10 || packet[0]&1 != 0 || !bytes.Equal(packet[3:6], []byte{0x9d, 1, 0x2a}) {
			t.Fatal("VP8キーフレームなし")
		}
		if binary.LittleEndian.Uint16(packet[6:8])&0x3fff != 1280 || binary.LittleEndian.Uint16(packet[8:10])&0x3fff != 800 {
			t.Fatal("画面の寸法が不一致")
		}
	}
	check()
	encoder.Close()
	check()
}

func TestTruncated(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))
	frame.Pix = frame.Pix[:32]
	if encoder.Encode(frame, 30) != nil {
		t.Fatal("不完全な画像を圧縮")
	}
}

func TestKeyframe(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 641, 481))
	if len(encoder.Encode(frame, 60)) == 0 {
		t.Fatal("60fpsで開始できません")
	}
	encoder.RequestKeyframe()
	packet := encoder.Encode(frame, 60)
	if len(packet) < 10 || packet[0]&1 != 0 {
		t.Fatal("復帰要求直後のキーフレームがありません")
	}
}

func TestRateSwitch(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 640, 480))
	if len(encoder.Encode(frame, 30)) == 0 {
		t.Fatal("30fpsで開始できません")
	}
	packet := encoder.Encode(frame, 60)
	if len(packet) < 10 || packet[0]&1 != 0 {
		t.Fatal("60fpsへの切り替え後にキーフレームがありません")
	}
}
