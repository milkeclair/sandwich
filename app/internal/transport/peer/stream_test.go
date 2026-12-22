package peer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func streams(t *testing.T) (*Stream, *Stream) {
	t.Helper()
	host, viewer := devices(t)
	first, second := exchange(t, host, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	sender, err := first.Open(ctx, authentication.RDP)
	if err != nil {
		t.Fatal(err)
	}

	receiver, err := second.Open(ctx, authentication.RDP)
	if err != nil {
		t.Fatal(err)
	}

	return sender, receiver
}

func TestBinaryStream(t *testing.T) {
	sender, receiver := streams(t)
	timer := time.AfterFunc(waitLimit, func() { _ = receiver.Close(); _ = sender.Close() })
	defer timer.Stop()

	payload := bytes.Repeat([]byte{0, 1, 2, 3, 0xff}, chunkSize)
	if _, err := sender.Write(payload); err != nil {
		t.Fatal(err)
	}

	result := make([]byte, len(payload))
	for offset := 0; offset < len(payload); {
		end := min(offset+137, len(payload))
		if _, err := io.ReadFull(receiver, result[offset:end]); err != nil {
			t.Fatal(err)
		}

		offset = end
	}

	if !bytes.Equal(payload, result) {
		t.Fatal("分割したデータが一致しません")
	}
}

func TestCloseReader(t *testing.T) {
	_, receiver := streams(t)
	result := make(chan error, 1)
	go func() { _, err := receiver.Read(make([]byte, 1)); result <- err }()

	if err := receiver.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-result:
		if err == nil {
			t.Fatal("終了後に読み出せました")
		}
	case <-time.After(waitLimit):
		t.Fatal("受信待ちが続いています")
	}
}

func TestWrongStream(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.VNC, authentication.VNC
	_, second := exchange(t, host, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if _, err := second.Open(ctx, authentication.RDP); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("別の用途で照合した接続を開きました")
	}
}
