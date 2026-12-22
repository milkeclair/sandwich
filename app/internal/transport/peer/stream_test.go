package peer

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"
)

func streams(t *testing.T) (*Stream, *Stream) {
	t.Helper()
	host, viewer := devices(t)
	first, second := exchange(t, host, viewer)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	sender, err := first.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := second.Open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return sender, receiver
}

func TestBinaryStream(t *testing.T) {
	sender, receiver := streams(t)
	timer := time.AfterFunc(waitLimit, func() { _ = receiver.Close(); _ = sender.Close() })
	defer timer.Stop()
	data := bytes.Repeat([]byte{0, 1, 2, 3, 0xff}, chunkSize)
	if _, err := sender.Write(data); err != nil {
		t.Fatal(err)
	}
	result := make([]byte, len(data))
	for offset := 0; offset < len(data); {
		end := min(offset+137, len(data))
		if _, err := io.ReadFull(receiver, result[offset:end]); err != nil {
			t.Fatal(err)
		}
		offset = end
	}
	if !bytes.Equal(data, result) {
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
