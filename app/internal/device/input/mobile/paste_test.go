package mobile

import (
	"encoding/base64"
	"encoding/json"
	"image"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/clipboard"
)

func TestPaste(t *testing.T) {
	var pointer Pointer
	mirror := clipboard.Start(clipboard.Inbox(pointer.Paste))

	text := base64.StdEncoding.EncodeToString([]byte("東京🥪\nURL"))
	if !mirror.Receive(text) {
		t.Fatal("受信できない")
	}

	pointer.Button(image.Pt(1, 2), pressed)

	if item, _ := pointer.Next(); item.Kind != "clipboard" || item.Text != text {
		t.Fatal("貼り付け操作より後に届いた")
	}
}

func TestPasteReset(t *testing.T) {
	var pointer Pointer
	pointer.Paste("old")
	pointer.Reset()
	pointer.Next()

	if _, ok := pointer.Next(); ok {
		t.Fatal("終了後にテキストを持ち越した")
	}
}

func TestInboxNoEcho(t *testing.T) {
	var pointer Pointer

	mirror := clipboard.Start(clipboard.Inbox(pointer.Paste))
	if !mirror.Receive("QQ==") || mirror.Changes() != "" {
		t.Fatal("受信したテキストを返送した")
	}
}

func TestGestureEncoding(t *testing.T) {
	var pointer Pointer
	pointer.Button(image.Pt(12, 25), pressed)
	item, _ := pointer.Next()

	raw, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}

	var command struct {
		Kind string
		X, Y int
	}
	if json.Unmarshal(raw, &command) != nil || command.Kind != "down" || command.X != 12 || command.Y != 25 {
		t.Fatal(string(raw))
	}
}

func TestInvalidPaste(t *testing.T) {
	var pointer Pointer
	mirror := clipboard.Start(clipboard.Inbox(pointer.Paste))
	mirror.Receive("AA==")

	if _, ok := pointer.Next(); ok {
		t.Fatal("無効な入力がAndroid側に届いた")
	}
}
