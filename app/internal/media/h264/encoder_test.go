//go:build (windows || (darwin && !ios)) && cgo && integration

package h264

import (
	"bytes"
	"image"
	"testing"

	"github.com/pion/webrtc/v4/pkg/media/h264reader"
)

func TestVideo(t *testing.T) {
	var e Encoder
	defer e.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	first := e.Encode(frame, 30)
	checkIDR(t, first)
	next := e.Encode(frame, 30)
	if len(next) == 0 {
		t.Fatal("2枚目なし")
	}
	t.Log(len(first), len(next))
}

func TestRequestKeyframe(t *testing.T) {
	var e Encoder
	defer e.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	if len(e.Encode(frame, 60)) == 0 {
		t.Fatal("60fpsの開始に失敗")
	}
	e.RequestKeyframe()
	checkIDR(t, e.Encode(frame, 60))
}

func checkIDR(t *testing.T, data []byte) {
	t.Helper()
	reader, err := h264reader.NewReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var sps, pps bool
	// Media Foundation はパラメータセットより先に AUD を出力する。
	for {
		nal, err := reader.NextNAL()
		if err != nil {
			t.Fatal("IDRなし", err)
		}
		if nal.UnitType == h264reader.NalUnitTypeCodedSliceIdr {
			break
		}
		switch nal.UnitType {
		case h264reader.NalUnitTypeSPS:
			sps = true
		case h264reader.NalUnitTypePPS:
			pps = true
		}
	}
	if !sps || !pps {
		t.Fatal("IDRにパラメータセットがない")
	}
}

func TestRateSwitch(t *testing.T) {
	var e Encoder
	defer e.Close()
	frame := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	if len(e.Encode(frame, 30)) == 0 {
		t.Fatal("30fpsの開始に失敗")
	}
	reader, err := h264reader.NewReader(bytes.NewReader(e.Encode(frame, 60)))
	if err != nil {
		t.Fatal(err)
	}
	for {
		nal, err := reader.NextNAL()
		if err != nil {
			t.Fatal("60fpsへの切替時にIDRがない", err)
		}
		if nal.UnitType == h264reader.NalUnitTypeCodedSliceIdr {
			return
		}
	}
}
