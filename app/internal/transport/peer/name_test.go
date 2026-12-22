package peer

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

func TestReadName(t *testing.T) {
	host, viewer := streams(t)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if err := host.SendName(ctx, "PC-1.example"); err != nil {
		t.Fatal(err)
	}

	name, err := viewer.ReadName(ctx)
	if err != nil || name != "PC-1.example" {
		t.Fatal(name, err)
	}
}

func TestSplitName(t *testing.T) {
	host, viewer := streams(t)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if _, err := host.Write([]byte("\x0apc.")); err != nil {
		t.Fatal(err)
	}

	if _, err := host.Write([]byte("example\x03\x00")); err != nil {
		t.Fatal(err)
	}

	name, err := viewer.ReadName(ctx)
	if err != nil || name != "pc.example" {
		t.Fatal(name, err)
	}

	var header [2]byte
	if _, err = io.ReadFull(viewer, header[:]); err != nil || header != [2]byte{3, 0} {
		t.Fatal(header, err)
	}
}

func TestEmptyName(t *testing.T) {
	if _, err := readName(strings.NewReader("\x00")); !errors.Is(err, ErrName) {
		t.Fatal(err)
	}
}

func TestTruncatedName(t *testing.T) {
	if _, err := readName(strings.NewReader("\x0apc")); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatal(err)
	}
}

func TestNamePort(t *testing.T) {
	if _, err := readName(strings.NewReader("\x07pc:3389")); !errors.Is(err, ErrName) {
		t.Fatal(err)
	}
}

func TestLongLabel(t *testing.T) {
	if validName(strings.Repeat("x", 64) + ".example") {
		t.Fatal("ホスト名のラベルが長すぎます")
	}
}

func TestNameLength(t *testing.T) {
	if _, err := readName(strings.NewReader("\xfe")); !errors.Is(err, ErrName) {
		t.Fatal(err)
	}
}

func TestNamePurpose(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.VNC, authentication.VNC
	first, second := exchange(t, host, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	from, err := first.Open(ctx, authentication.VNC)
	if err != nil {
		t.Fatal(err)
	}

	receiver, err := second.Open(ctx, authentication.VNC)
	if err != nil {
		t.Fatal(err)
	}

	if err = from.SendName(ctx, "pc.example"); !errors.Is(err, ErrName) {
		t.Fatal(err)
	}

	if _, err = receiver.ReadName(ctx); !errors.Is(err, ErrName) {
		t.Fatal(err)
	}
}

func TestNameTimeout(t *testing.T) {
	host, viewer := streams(t)
	if _, err := host.Write([]byte("\x0apc")); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	result := make(chan error, 1)
	go func() { _, err := viewer.ReadName(ctx); result <- err }()

	select {
	case err := <-result:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
	case <-time.After(waitLimit):
		t.Fatal("名前の受信が終了しません")
	}
}
