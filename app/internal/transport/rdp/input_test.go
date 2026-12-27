//go:build freerdp && cgo && freerdp_static

package rdp

import (
	"errors"
	"testing"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp/testdata/paint"
)

type inputProbe struct {
	client     *Client
	record     *paint.Record
	generation uint64
}

func interactive(t *testing.T) inputProbe {
	t.Helper()
	client := display(t)

	record := paint.Listen(unsafe.Pointer(client.instance))
	if record == nil {
		t.Fatal("入力試験を開始できません")
	}

	t.Cleanup(record.Close)
	t.Cleanup(client.Close)
	client.draw(t, 99)

	return inputProbe{client: client, record: record, generation: client.Frame().Generation}
}

func (probe inputProbe) send(t *testing.T, event input.Event) {
	t.Helper()

	if err := probe.client.Input(probe.generation, event); err != nil {
		t.Fatal(err)
	}
}

func TestPointerEdges(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "move", X: 65535, Y: 65535})

	if got := probe.record.Mouse(); got != [3]int{0x800, 640, 479} {
		t.Fatal(got)
	}

	probe.send(t, input.Event{Kind: "move"})

	if got := probe.record.Mouse(); got != [3]int{0x800, 0, 0} {
		t.Fatal(got)
	}
}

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

func TestButtonReset(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "button", Code: "left", Down: true})

	if got := probe.record.Mouse(); got[0] != 0x9000 {
		t.Fatal(got)
	}

	probe.send(t, input.Event{Kind: "reset"})

	if got := probe.record.Mouse(); got[0] != 0x1000 {
		t.Fatal(got)
	}
}

func TestRightClick(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "button", Code: "right", Down: true})

	if got := probe.record.Mouse(); got[0] != 0xa000 {
		t.Fatal(got)
	}

	probe.send(t, input.Event{Kind: "button", Code: "right"})

	if got := probe.record.Mouse(); got[0] != 0x2000 {
		t.Fatal(got)
	}
}

func TestScroll(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "wheel", Y: 120})

	if got := probe.record.Mouse(); got[0] != 0x278 {
		t.Fatal(got)
	}

	probe.send(t, input.Event{Kind: "wheel", Y: -120})

	if got := probe.record.Mouse(); got[0] != 0x388 {
		t.Fatal(got)
	}
}

func TestExtendedKey(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "key", Code: "ArrowLeft", Down: true})

	if got := probe.record.Key(); got != [2]int{0x100, 0x4b} {
		t.Fatal(got)
	}

	probe.send(t, input.Event{Kind: "key", Code: "ArrowLeft"})

	if got := probe.record.Key(); got != [2]int{0x8100, 0x4b} {
		t.Fatal(got)
	}
}

func TestKeyReset(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "key", Code: "ControlRight", Down: true})
	probe.send(t, input.Event{Kind: "reset"})
	probe.send(t, input.Event{Kind: "reset"})

	if probe.record.Count() != 2 || probe.record.Key() != [2]int{0x8100, 0x1d} {
		t.Fatal(probe.record.Count(), probe.record.Key())
	}
}

func TestCharacterKeys(t *testing.T) {
	probe := interactive(t)
	probe.send(t, input.Event{Kind: "key", Code: "KeyA", Down: true})

	if got := probe.record.Key(); got != [2]int{0, 0x1e} {
		t.Fatal(got)
	}

	probe.send(t, input.Event{Kind: "key", Code: "Digit0", Down: true})

	if got := probe.record.Key(); got != [2]int{0, 0x0b} {
		t.Fatal(got)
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

func TestReactivationDropsInputUntilFreshFrame(t *testing.T) {
	probe := interactive(t)
	probe.client.draw(t, 24)
	setPaintActivation(t, probe.client, false)

	click := input.Event{Kind: "button", Code: "left", Down: true}
	probe.send(t, click)

	if probe.client.Frame() != nil {
		t.Fatal("再アクティブ化中に古い画面を返しました")
	}

	setPaintActivation(t, probe.client, true)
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

func setPaintActivation(t *testing.T, client *Client, active bool) {
	t.Helper()

	if !paint.SetActive(unsafe.Pointer(client.instance), active) {
		t.Fatalf("RDPの描画状態を変更できません: active=%t", active)
	}
}
