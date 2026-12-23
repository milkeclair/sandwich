//go:build freerdp && cgo

package rdp

import (
	"context"
	"errors"
	"testing"
)

func TestPollBeforeConnect(t *testing.T) {
	client := newClient(t)
	if err := client.Poll(t.Context()); !errors.Is(err, ErrStream) {
		t.Fatal(err)
	}
}

func TestPollCanceled(t *testing.T) {
	client := newClient(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancel()

	if err := client.Poll(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestPollClosed(t *testing.T) {
	client := newClient(t)
	client.Close()

	if err := client.Poll(t.Context()); !errors.Is(err, ErrStream) {
		t.Fatal(err)
	}
}
