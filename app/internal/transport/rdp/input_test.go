//go:build freerdp && cgo && freerdp_static

package rdp

import (
	"errors"
	"testing"
	"unsafe"

	"github.com/milkeclair/sandwich/app/internal/device/input"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp/testdata/paint"
)

func interactive(t *testing.T) (*Client, *paint.Record, uint64) {
	t.Helper()
	client := display(t)
	record := paint.Listen(unsafe.Pointer(client.instance))
	if record == nil {
		t.Fatal("入力試験を開始できません")
	}
	t.Cleanup(record.Close)
	t.Cleanup(client.Close)
	draw(t, client, 99)
	return client, record, client.Frame().Generation
}

func send(t *testing.T, client *Client, generation uint64, event input.Event) {
	t.Helper()
	if err := client.Input(generation, event); err != nil {
		t.Fatal(err)
	}
}

func TestPointerEdges(t *testing.T) {
	client, record, generation := interactive(t)
	send(t, client, generation, input.Event{Kind: "move", X: 65535, Y: 65535})
	if got := record.Mouse(); got != [3]int{0x800, 640, 479} {
		t.Fatal(got)
	}
	send(t, client, generation, input.Event{Kind: "move"})
	if got := record.Mouse(); got != [3]int{0x800, 0, 0} {
		t.Fatal(got)
	}
}

func TestBeforeConnect(t *testing.T) {
	if err := newClient(t).Input(1, input.Event{Kind: "move"}); !errors.Is(err, ErrStream) {
		t.Fatal(err)
	}
}

func TestClosedInput(t *testing.T) {
	client, _, generation := interactive(t)
	client.Close()
	if err := client.Input(generation, input.Event{Kind: "move"}); !errors.Is(err, ErrStream) {
		t.Fatal(err)
	}
}

func TestButtonReset(t *testing.T) {
	client, record, generation := interactive(t)
	send(t, client, generation, input.Event{Kind: "button", Code: "left", Down: true})
	if got := record.Mouse(); got[0] != 0x9000 {
		t.Fatal(got)
	}
	send(t, client, generation, input.Event{Kind: "reset"})
	if got := record.Mouse(); got[0] != 0x1000 {
		t.Fatal(got)
	}
}

func TestRightClick(t *testing.T) {
	client, record, generation := interactive(t)
	send(t, client, generation, input.Event{Kind: "button", Code: "right", Down: true})
	if got := record.Mouse(); got[0] != 0xa000 {
		t.Fatal(got)
	}
	send(t, client, generation, input.Event{Kind: "button", Code: "right"})
	if got := record.Mouse(); got[0] != 0x2000 {
		t.Fatal(got)
	}
}

func TestScroll(t *testing.T) {
	client, record, generation := interactive(t)
	send(t, client, generation, input.Event{Kind: "wheel", Y: 120})
	if got := record.Mouse(); got[0] != 0x278 {
		t.Fatal(got)
	}
	send(t, client, generation, input.Event{Kind: "wheel", Y: -120})
	if got := record.Mouse(); got[0] != 0x388 {
		t.Fatal(got)
	}
}

func TestExtendedKey(t *testing.T) {
	client, record, generation := interactive(t)
	send(t, client, generation, input.Event{Kind: "key", Code: "ArrowLeft", Down: true})
	if got := record.Key(); got != [2]int{0x100, 0x4b} {
		t.Fatal(got)
	}
	send(t, client, generation, input.Event{Kind: "key", Code: "ArrowLeft"})
	if got := record.Key(); got != [2]int{0x8100, 0x4b} {
		t.Fatal(got)
	}
}

func TestKeyReset(t *testing.T) {
	client, record, generation := interactive(t)
	send(t, client, generation, input.Event{Kind: "key", Code: "ControlRight", Down: true})
	send(t, client, generation, input.Event{Kind: "reset"})
	send(t, client, generation, input.Event{Kind: "reset"})
	if record.Count() != 2 || record.Key() != [2]int{0x8100, 0x1d} {
		t.Fatal(record.Count(), record.Key())
	}
}

func TestCharacterKeys(t *testing.T) {
	client, record, generation := interactive(t)
	send(t, client, generation, input.Event{Kind: "key", Code: "KeyA", Down: true})
	if got := record.Key(); got != [2]int{0, 0x1e} {
		t.Fatal(got)
	}
	send(t, client, generation, input.Event{Kind: "key", Code: "Digit0", Down: true})
	if got := record.Key(); got != [2]int{0, 0x0b} {
		t.Fatal(got)
	}
}

func TestStaleClick(t *testing.T) {
	client, record, generation := interactive(t)
	instance := unsafe.Pointer(client.instance)
	if !paint.Resize(instance, 800, 600) || !paint.Resize(instance, 641, 480) {
		t.Fatal("画面変更に失敗しました")
	}
	draw(t, client, 17)
	current := client.Frame().Generation
	click := input.Event{Kind: "button", Code: "left", Down: true}
	send(t, client, generation, click)
	if record.Count() != 0 {
		t.Fatal("変更前のクリックを送信しました")
	}
	send(t, client, current, click)
	if record.Count() != 1 {
		t.Fatal("変更後の入力が届きません")
	}
}

func TestResizeRelease(t *testing.T) {
	client, record, generation := interactive(t)
	send(t, client, generation, input.Event{Kind: "key", Code: "ShiftLeft", Down: true})
	if !paint.Resize(unsafe.Pointer(client.instance), 800, 600) {
		t.Fatal("画面変更に失敗しました")
	}
	if _, err := client.syncDisplay(); err != nil {
		t.Fatal(err)
	}
	if got := record.Key(); got != [2]int{0x8000, 0x2a} {
		t.Fatal(got)
	}
}
