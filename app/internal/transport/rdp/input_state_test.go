//go:build freerdp && cgo && freerdp_static

package rdp

import (
	"errors"
	"testing"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp/testdata/paint"
)

func TestBeforeConnect(t *testing.T) {
	if err := newClient(t).Input(1, input.Event{Kind: "move"}); !errors.Is(err, ErrStream) {
		t.Fatal(err)
	}
}

func TestClosedInput(t *testing.T) {
	probe := interactive(t)
	probe.client.Close()

	if err := probe.client.Input(probe.generation, input.Event{Kind: "move"}); !errors.Is(err, ErrStream) {
		t.Fatal(err)
	}
}

func TestStaleClick(t *testing.T) {
	probe := interactive(t)

	instance := unsafe.Pointer(probe.client.instance)
	if !paint.Resize(instance, 800, 600) || !paint.Resize(instance, 641, 480) {
		t.Fatal("画面変更に失敗しました")
	}

	probe.client.draw(t, 17)
	current := probe.client.Frame().Generation
	click := input.Event{Kind: "button", Code: "left", Down: true}
	probe.send(t, click)

	if probe.record.Count() != 0 {
		t.Fatal("変更前のクリックを送信しました")
	}

	probe.generation = current
	probe.send(t, click)

	if probe.record.Count() != 1 {
		t.Fatal("変更後の入力が届きません")
	}
}

func TestResizeRelease(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "key", Code: "ShiftLeft", Down: true})

	if !paint.Resize(unsafe.Pointer(probe.client.instance), 800, 600) {
		t.Fatal("画面変更に失敗しました")
	}

	if _, err := probe.client.syncDisplay(); err != nil {
		t.Fatal(err)
	}

	if got := probe.record.Key(); got != [2]int{0x8000, 0x2a} {
		t.Fatal(got)
	}
}

func TestInactiveInput(t *testing.T) {
	probe := interactive(t)
	probe.client.draw(t, 24)

	if !paint.SetActive(unsafe.Pointer(probe.client.instance), false) {
		t.Fatal("再アクティブ化を開始できません")
	}

	probe.send(t, input.Event{Kind: "button", Code: "left", Down: true})

	if probe.client.Frame() != nil || probe.record.Count() != 0 {
		t.Fatal("再アクティブ化中に古い画面または入力を返しました")
	}
}

func TestReactivatedInput(t *testing.T) {
	probe := interactive(t)
	probe.client.draw(t, 24)

	instance := unsafe.Pointer(probe.client.instance)
	if !paint.SetActive(instance, false) || !paint.SetActive(instance, true) {
		t.Fatal("再アクティブ化できません")
	}

	click := input.Event{Kind: "button", Code: "left", Down: true}
	probe.send(t, click)

	if probe.client.Frame() != nil || probe.record.Count() != 0 {
		t.Fatal("更新前の画面に対する入力を渡しました")
	}

	probe.client.draw(t, 17)

	frame := probe.client.Frame()
	if frame == nil || frame.Generation == probe.generation {
		t.Fatal("同じ解像度で新しい画面の世代が反映されませんでした")
	}

	probe.generation = frame.Generation
	probe.send(t, click)

	if probe.record.Count() != 1 {
		t.Fatal("新しい画面への入力が届きませんでした")
	}
}
