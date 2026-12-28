//go:build freerdp && cgo && freerdp_static

package rdp

import (
	"image"
	"image/color"
	"testing"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/transport/rdp/testdata/paint"
)

func display(t *testing.T) *Client {
	t.Helper()

	client := newClient(t)
	instance := unsafe.Pointer(client.instance)

	if !paint.Resize(instance, 641, 480) || !paint.SetActive(instance, true) {
		t.Fatal("描画の初期化に失敗しました")
	}

	client.connected = true

	return client
}

func (client *Client) draw(t *testing.T, red byte) {
	t.Helper()

	if !paint.Draw(unsafe.Pointer(client.instance), red) {
		t.Fatal("描画に失敗しました")
	}
}

func TestFrame(t *testing.T) {
	client := display(t)
	client.draw(t, 173)

	frame := client.Frame()
	if frame == nil || frame.RGBAAt(1, 1) != (color.RGBA{R: 173, G: 23, B: 80, A: 255}) {
		t.Fatal("描画色が一致しません")
	}
}

func TestFrameCopy(t *testing.T) {
	client := display(t)
	client.draw(t, 99)
	frame := client.Frame()
	client.draw(t, 127)

	if frame == nil || frame.RGBAAt(1, 1).R != 99 {
		t.Fatal("次の描画で取得済みの画像が変化しました")
	}
}

func TestIdleFrame(t *testing.T) {
	client := display(t)
	client.draw(t, 99)

	if !paint.Idle(unsafe.Pointer(client.instance)) {
		t.Fatal("描画に失敗しました")
	}

	if client.Frame() == nil || client.Frame() != nil {
		t.Fatal("未取得の画像を一度だけ取得できません")
	}
}

func TestResize(t *testing.T) {
	client := display(t)
	client.draw(t, 99)

	if !paint.Resize(unsafe.Pointer(client.instance), 800, 600) {
		t.Fatal("解像度の変更に失敗しました")
	}

	if client.Frame() != nil {
		t.Fatal("古い解像度の画像が残っています")
	}

	client.draw(t, 42)

	frame := client.Frame()
	if frame == nil || frame.Bounds() != image.Rect(0, 0, 800, 600) {
		t.Fatal("新しい解像度が反映されていません")
	}
}

func TestOversize(t *testing.T) {
	client := display(t)
	if paint.Resize(unsafe.Pointer(client.instance), 8193, 480) {
		t.Fatal("扱えない幅が設定されました")
	}
}

func TestFrameClosed(t *testing.T) {
	client := display(t)
	client.draw(t, 99)
	client.Close()

	if client.Frame() != nil {
		t.Fatal("終了後に画像が残っています")
	}
}

func TestInvalidResize(t *testing.T) {
	client := display(t)
	client.draw(t, 99)

	if paint.Resize(unsafe.Pointer(client.instance), 0, 480) {
		t.Fatal("幅0を受け入れました")
	}

	if client.Frame() != nil {
		t.Fatal("無効な解像度で古い画像を返しました")
	}
}
