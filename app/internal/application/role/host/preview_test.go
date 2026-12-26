package host

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"testing"
	"testing/synctest"
	"time"
)

func TestPreviewDiscard(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var slot preview
		slot.start(t.Context(), candidate{ID: 1}, func(ctx context.Context) []byte {
			<-ctx.Done()

			return []byte("late")
		})
		slot.discard()
		synctest.Wait()

		if slot.take() != nil {
			t.Fatal("離脱後に画像を送信した")
		}
	})
}

func TestPreviewSingle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var slot preview
		slot.start(t.Context(), candidate{ID: 1}, func(context.Context) []byte { return []byte("one") })
		slot.start(t.Context(), candidate{ID: 2}, func(context.Context) []byte { panic("重複取得") })
		synctest.Wait()

		var msg candidate
		if json.Unmarshal(slot.take(), &msg) != nil || msg.ID != 1 || string(msg.Image) != "one" {
			t.Fatal("先読み結果が要求と一致しない")
		}
	})
}

func TestPreviewTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var slot preview
		slot.start(t.Context(), candidate{ID: 1}, func(context.Context) []byte {
			time.Sleep(time.Second)

			return []byte("late")
		})
		time.Sleep(2 * time.Second)
		synctest.Wait()

		if slot.take() != nil {
			t.Fatal("有効期限後に送信した")
		}
	})
}

func TestPreviewBusy(t *testing.T) {
	f := output{video: &video{rate: bitrate{bps: targetBPS}}}
	f.sender.load.slow = 1

	if f.spare() {
		t.Fatal("描画が遅れていても先読みした")
	}
}

func TestPreviewSize(t *testing.T) {
	frame := image.NewRGBA(image.Rect(-1920, 0, 0, 1080))
	encoded := compressPreview(t.Context(), frame)
	size, err := jpeg.DecodeConfig(bytes.NewReader(encoded))

	if err != nil || size.Width != 640 || size.Height != 360 || len(encoded) > previewBytes {
		t.Fatal("縮小寸法または送信量が不正", size, len(encoded), err)
	}
}

func BenchmarkPreview(b *testing.B) {
	frame := image.NewRGBA(image.Rect(0, 0, 1920, 1080))
	for i := range frame.Pix {
		frame.Pix[i] = byte(((i / 128) ^ (i / 8192)) & 255)
	}

	for b.Loop() {
		encoded := compressPreview(b.Context(), frame)
		if len(encoded) == 0 {
			b.Fatal("画像を生成できない")
		}

		b.ReportMetric(float64(len(encoded)), "bytes/image")
	}
}
