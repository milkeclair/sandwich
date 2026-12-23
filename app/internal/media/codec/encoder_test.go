//go:build android || (cgo && (windows || (darwin && !ios) || linux))

package codec

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"math"
	"testing"
)

func TestFrame(t *testing.T) {
	frame := image.NewRGBA(image.Rect(0, 0, 46, 29))
	draw.Draw(frame, frame.Bounds(), image.NewUniform(color.RGBA{R: 240, A: 255}), image.Point{}, draw.Src)
	part, ok := frame.SubImage(image.Rect(4, 4, 39, 28)).(*image.RGBA)

	if !ok {
		t.Fatal("切り出した画像がRGBAではありません")
	}

	result, err := jpeg.Decode(bytes.NewReader(Encode(part)))
	if err != nil {
		t.Fatal(err)
	}

	if result.Bounds() != image.Rect(0, 0, 35, 24) {
		t.Fatal(result.Bounds())
	}

	red, _, blue, _ := result.At(12, 12).RGBA()
	if red < 50000 || blue > 10000 {
		t.Fatal(red, blue)
	}
}

func TestMissing(t *testing.T) {
	if Encode(nil) != nil {
		t.Fatal("空の画像を受理した")
	}
}

func TestShortFrame(t *testing.T) {
	frame := image.NewRGBA(image.Rect(0, 0, 8, 8))

	frame.Pix = frame.Pix[:255]
	if Encode(frame) != nil {
		t.Fatal("データ不足の画像を受理した")
	}
}

func TestReversedBounds(t *testing.T) {
	frame := image.NewRGBA(image.Rect(0, 0, 1, 1))
	frame.Rect.Min.X = math.MaxInt
	frame.Rect.Max.X = math.MinInt

	if Encode(frame) != nil {
		t.Fatal("左右が逆転した画像を受理した")
	}
}

func TestShortStride(t *testing.T) {
	frame := image.NewRGBA(image.Rect(0, 0, 8, 8))
	frame.Stride--

	if Encode(frame) != nil {
		t.Fatal("1行分の画素を格納できない行幅を受理した")
	}
}
