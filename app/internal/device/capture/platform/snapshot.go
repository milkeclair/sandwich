//go:build (!windows && !darwin && !linux) || ios || (!cgo && !android)

package platform

import (
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"github.com/milkeclair/sandwich/app/internal/media/codec"
)

// Snapshot は送信用画像と符号化時間を返します。
func Snapshot(screen capture.Display) ([]byte, time.Duration) {
	frame := NewReader()(screen)
	start := time.Now()
	encoded := codec.Encode(frame)

	return encoded, time.Since(start)
}
