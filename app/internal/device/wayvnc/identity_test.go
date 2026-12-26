//go:build linux && !android

package wayvnc

import (
	"context"
	"errors"
	"net"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestOriginalWriter(t *testing.T) {
	client, server := responsePair(t)
	if err := identifyWriter(server); err != nil {
		t.Fatal(err)
	}

	if _, err := client.Write([]byte{identityVersion}); err != nil {
		t.Fatal(err)
	}

	if err := verifyWriter(server); err != nil {
		t.Fatal(err)
	}
}

func TestChangedWriter(t *testing.T) {
	client, server := responsePair(t)
	if err := identifyWriter(server); err != nil {
		t.Fatal(err)
	}

	if err := server.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}

	writeChild(t, client)

	if err := verifyWriter(server); !errors.Is(err, os.ErrPermission) {
		t.Fatal("接続元とは別のプロセスが書いた応答を許可しました", err)
	}
}

func TestCancelledService(t *testing.T) {
	client, _ := responsePair(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if err := VerifyService(ctx, client); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestSameOwner(t *testing.T) {
	_, server := responsePair(t)

	if _, err := verifyGreeter(t.Context(), server, os.Geteuid()); !errors.Is(err, os.ErrPermission) {
		t.Fatal("分離されていない所有者を受け付けました", err)
	}
}

func writeChild(t *testing.T, client *net.UnixConn) {
	t.Helper()

	file, err := client.File()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = file.Close() })

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)
	child := exec.CommandContext(ctx, "/bin/cat")
	child.Stdout = file

	input, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}

	if err := child.Start(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = input.Close(); _ = child.Wait() })

	if _, err := input.Write([]byte{identityVersion}); err != nil {
		t.Fatal(err)
	}
}
