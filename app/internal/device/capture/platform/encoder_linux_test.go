//go:build linux && !android && cgo

package platform

import (
	"image"
	"testing"
)

func TestOddWidth(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()

	if encoder.Open(Profile{Size: image.Pt(641, 480), FPS: 30}, 4000000) {
		t.Fatal("奇数幅で圧縮開始")
	}
}

func TestDriver(t *testing.T) {
	var encoder Encoder
	defer encoder.Close()
	size := image.Pt(640, 480)

	const rate = 4000000
	if !encoder.Open(Profile{Size: size, FPS: 30}, rate) {
		t.Skip("NVENCでAV1を使用できません")
	}

	frame := image.NewRGBA(image.Rectangle{Max: size})
	if len(encoder.Encode(frame, Quality{BPS: rate, Key: true})) == 0 {
		t.Fatal("最初の画像を圧縮できません")
	}
}

func TestClosedEncoder(t *testing.T) {
	var encoder Encoder
	encoder.Close()

	if encoder.Encode(image.NewRGBA(image.Rect(0, 0, 8, 8)), Quality{BPS: 4000000}) != nil {
		t.Fatal("終了後もフレームを送出")
	}
}
