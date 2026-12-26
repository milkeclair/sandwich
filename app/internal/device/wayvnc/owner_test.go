//go:build linux && !android

package wayvnc

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"
	"time"
)

func TestOwnerGone(t *testing.T) {
	client, server := responsePair(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go watchOwner(ctx, server, cancel)

	if err := client.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("ログイン画面の終了後も受付が残っています")
	}
}

func TestUnexpectedData(t *testing.T) {
	client, server := responsePair(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go watchOwner(ctx, server, cancel)

	if _, err := client.Write([]byte{identityVersion}); err != nil {
		t.Fatal(err)
	}

	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("照合終了後の追加データを許可しました")
	}
}

func TestOwnerStopped(t *testing.T) {
	client, server := responsePair(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go watchOwner(ctx, server, cancel)
	cancel()

	if err := client.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}

	var reply [1]byte
	if _, err := client.Read(reply[:]); !errors.Is(err, io.EOF) {
		t.Fatal("受付終了後も照合用の接続が閉じません", err)
	}
}

func TestMissingStop(t *testing.T) {
	if err := (Greeter{}).Watch(t.Context(), nil); !errors.Is(err, os.ErrInvalid) {
		t.Fatal(err)
	}
}
