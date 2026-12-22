package vnc

import (
	"bytes"
	"errors"
	"image/color"
	"io"
	"testing"
	"testing/iotest"
)

type wire struct {
	io.Reader
	io.Writer
}

func openDisplay(t *testing.T, updates []byte) (*Display, *bytes.Buffer) {
	t.Helper()
	init := make([]byte, 24)
	init[1] = 2
	init[3] = 1
	sent := new(bytes.Buffer)

	display, err := start(wire{iotest.OneByteReader(bytes.NewReader(append(init, updates...))), sent})
	if err != nil {
		t.Fatal(err)
	}

	sent.Reset()

	return display, sent
}

func TestResizeWithPixels(t *testing.T) {
	display, _ := openDisplay(t, []byte{
		0, 0, 0, 2,
		0, 0, 0, 0, 0, 1, 0, 1, 255, 255, 255, 33,
		0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 51, 102, 153, 0,
	})

	frame, err := display.Next()
	if err != nil {
		t.Fatal(err)
	}

	if frame.Generation != 2 || frame.RGBAAt(0, 0) != (color.RGBA{51, 102, 153, 255}) {
		t.Fatal("変更後の画面を取得できません")
	}
}

func TestResizeRequest(t *testing.T) {
	display, sent := openDisplay(t, []byte{
		0, 0, 0, 1, 0, 0, 0, 0, 0, 2, 0, 1, 0, 0, 0, 0, 255, 0, 0, 0, 255, 0, 0, 0,
		0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 1, 255, 255, 255, 33,
		0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 1, 2, 3, 0,
	})
	if _, err := display.Next(); err != nil {
		t.Fatal(err)
	}

	sent.Reset()

	if _, err := display.Next(); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(sent.Bytes(), []byte{3, 1, 0, 0, 0, 0, 0, 2, 0, 1, 3, 0, 0, 0, 0, 0, 0, 1, 0, 1}) {
		t.Fatalf("差分から全面の要求に切り替わりません %x", sent.Bytes())
	}
}

func TestPartial(t *testing.T) {
	display, _ := openDisplay(t, []byte{
		0, 0, 0, 1, 0, 0, 0, 0, 0, 2, 0, 1, 0, 0, 0, 0, 1, 2, 3, 0, 4, 5, 6, 0,
		2, 3, 0, 0, 0, 0, 0, 0, 1, 65,
		0, 0, 0, 1, 0, 1, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 7, 8, 9, 0,
	})

	prev, err := display.Next()
	if err != nil {
		t.Fatal(err)
	}

	next, err := display.Next()
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(next.Pix, []byte{1, 2, 3, 255, 7, 8, 9, 255}) || prev.RGBAAt(1, 0).R != 4 {
		t.Fatal("更新前後の画素が一致しません")
	}
}

func TestIncomplete(t *testing.T) {
	display, _ := openDisplay(t, []byte{0, 0, 0, 1, 0, 0, 0, 0, 0, 2, 0, 1, 0, 0, 0, 0, 1, 2, 3})

	f, err := display.Next()
	if f != nil || !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(f, err)
	}
}

func TestOverlap(t *testing.T) {
	display, _ := openDisplay(t, []byte{
		0, 0, 0, 2,
		0, 1, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 1, 2, 3, 0,
		0, 1, 0, 0, 0, 1, 0, 1, 0, 0, 0, 0, 4, 5, 6, 0,
	})

	f, err := display.Next()
	if f != nil || !errors.Is(err, ErrProtocol) {
		t.Fatal("初回画像に未受信の画素があります")
	}
}

func TestBounds(t *testing.T) {
	display, _ := openDisplay(t, []byte{0, 0, 0, 1, 0, 1, 0, 0, 0, 2, 0, 1, 0, 0, 0, 0})
	if _, err := display.Next(); !errors.Is(err, ErrProtocol) {
		t.Fatal(err)
	}
}

func TestLargeDisplay(t *testing.T) {
	header := make([]byte, 24)

	header[0], header[2] = 32, 32
	if _, err := start(wire{bytes.NewReader(header), io.Discard}); !errors.Is(err, ErrProtocol) {
		t.Fatal(err)
	}
}
