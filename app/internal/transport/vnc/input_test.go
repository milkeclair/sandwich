package vnc

import (
	"bytes"
	"errors"
	"io"
	"net"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/input"
)

func activeDisplay(t *testing.T) (*Display, *bytes.Buffer) {
	t.Helper()

	display, sent := openDisplay(t, []byte{
		0, 0, 0, 1, 0, 0, 0, 0, 0, 2, 0, 1, 0, 0, 0, 0, 1, 2, 3, 0, 4, 5, 6, 0,
	})
	if _, err := display.Next(); err != nil {
		t.Fatal(err)
	}

	sent.Reset()

	return display, sent
}

func (display *Display) apply(t *testing.T, event input.Event) {
	t.Helper()

	if err := display.Input(1, event); err != nil {
		t.Fatal(err)
	}
}

func TestBeforeFrame(t *testing.T) {
	display, sent := openDisplay(t, nil)
	display.apply(t, input.Event{Kind: "key", Code: "Enter", Down: true})

	if sent.Len() != 0 {
		t.Fatal("初回の画像より先に操作を送りました")
	}
}

func TestShiftRelease(t *testing.T) {
	display, sent := activeDisplay(t)
	display.apply(t, input.Event{Kind: "key", Code: "ShiftLeft", Down: true})
	display.apply(t, input.Event{Kind: "key", Code: "KeyA", Down: true})
	display.apply(t, input.Event{Kind: "key", Code: "ShiftLeft"})
	display.apply(t, input.Event{Kind: "key", Code: "KeyA"})

	if !bytes.Equal(sent.Bytes(), []byte{
		4, 1, 0, 0, 0, 0, 255, 225, 4, 1, 0, 0, 0, 0, 0, 'A',
		4, 0, 0, 0, 0, 0, 255, 225, 4, 0, 0, 0, 0, 0, 0, 'A',
	}) {
		t.Fatalf("Shift解放で文字が変わりました %x", sent.Bytes())
	}
}

func TestDrag(t *testing.T) {
	display, sent := activeDisplay(t)
	display.apply(t, input.Event{Kind: "button", Code: "right", Down: true})
	display.apply(t, input.Event{Kind: "move", X: 65535, Y: 65535})
	display.apply(t, input.Event{Kind: "button", Code: "right", X: 65535, Y: 65535})

	if !bytes.Equal(sent.Bytes(), []byte{5, 4, 0, 0, 0, 0, 5, 4, 0, 1, 0, 0, 5, 0, 0, 1, 0, 0}) {
		t.Fatal(sent.Bytes())
	}
}

func TestScroll(t *testing.T) {
	display, sent := activeDisplay(t)
	display.apply(t, input.Event{Kind: "button", Code: "left", Down: true})
	sent.Reset()
	display.apply(t, input.Event{Kind: "wheel", Y: -120})

	if !bytes.Equal(sent.Bytes(), []byte{5, 17, 0, 0, 0, 0, 5, 1, 0, 0, 0, 0}) {
		t.Fatal(sent.Bytes())
	}
}

func TestReset(t *testing.T) {
	display, sent := activeDisplay(t)
	display.apply(t, input.Event{Kind: "button", Code: "left", Down: true})
	display.apply(t, input.Event{Kind: "key", Code: "Enter", Down: true})
	sent.Reset()
	display.apply(t, input.Event{Kind: "reset"})

	if !bytes.Equal(sent.Bytes(), []byte{4, 0, 0, 0, 0, 0, 255, 13, 5, 0, 0, 0, 0, 0}) {
		t.Fatal(sent.Bytes())
	}
}

func TestOldInput(t *testing.T) {
	display, sent := activeDisplay(t)
	display.apply(t, input.Event{Kind: "key", Code: "KeyA", Down: true})
	sent.Reset()

	display.stream = wire{bytes.NewReader([]byte{
		0, 0, 0, 2, 0, 0, 0, 0, 0, 1, 0, 1, 255, 255, 255, 33,
		0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 1, 2, 3, 0,
	}), sent}
	if _, err := display.Next(); err != nil {
		t.Fatal(err)
	}

	display.apply(t, input.Event{Kind: "key", Code: "KeyB", Down: true})

	if !bytes.Equal(sent.Bytes()[10:], []byte{4, 0, 0, 0, 0, 0, 0, 'a'}) {
		t.Fatal(sent.Bytes())
	}
}

func TestPointerOutside(t *testing.T) {
	display, sent := activeDisplay(t)
	display.apply(t, input.Event{Kind: "move", X: 65536})

	if sent.Len() != 0 {
		t.Fatal("画面外への操作を送りました")
	}
}

func TestUnknownKey(t *testing.T) {
	display, sent := activeDisplay(t)
	display.apply(t, input.Event{Kind: "key", Code: "KeyAA", Down: true})

	if sent.Len() != 0 {
		t.Fatal("未知のキーを送りました")
	}
}

func TestWriteFailure(t *testing.T) {
	display, _ := activeDisplay(t)
	reader, writer := io.Pipe()
	_ = reader.Close()
	display.stream = wire{reader, writer}
	defer func() { _ = writer.Close() }()

	if err := display.Input(1, input.Event{Kind: "key", Code: "KeyA", Down: true}); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal(err)
	}
}

func TestInputWhileWaiting(t *testing.T) {
	display, _ := activeDisplay(t)
	client, server := timedPipe(t)
	display.stream = client
	done := make(chan error, 1)
	go func() { _, err := display.Next(); done <- err }()

	readRequest(t, server)
	result := make(chan error, 1)
	go func() { result <- display.Input(1, input.Event{Kind: "key", Code: "KeyA", Down: true}) }()

	var key [8]byte
	if _, err := io.ReadFull(server, key[:]); err != nil {
		t.Fatal(err)
	}

	if err := <-result; err != nil || key != [8]byte{4, 1, 0, 0, 0, 0, 0, 'a'} {
		t.Fatal(key, err)
	}

	_ = server.Close()

	if err := <-done; !errors.Is(err, io.EOF) {
		t.Fatal(err)
	}
}

func timedPipe(t *testing.T) (net.Conn, net.Conn) {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() { _ = client.Close(); _ = server.Close() })

	deadline := time.Now().Add(3 * time.Second)
	if err := server.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}

	if err := client.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}

	return client, server
}

func readRequest(t *testing.T, server net.Conn) {
	t.Helper()

	var request [10]byte
	if _, err := io.ReadFull(server, request[:]); err != nil {
		t.Fatal(err)
	}
}
