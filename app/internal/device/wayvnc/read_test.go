//go:build linux && !android

package wayvnc

import (
	"context"
	"errors"
	"net"
	"os"
	"testing"
	"time"
)

func responsePair(t *testing.T) (*net.UnixConn, *net.UnixConn) {
	t.Helper()
	address := &net.UnixAddr{Net: "unix", Name: runtimeDir(t)}

	listener, err := net.ListenUnix("unix", address)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = listener.Close() }()

	client, err := net.DialUnix("unix", nil, address)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = client.Close() })

	server, err := listener.AcceptUnix()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = server.Close() })

	return client, server
}

func TestMissingIdentity(t *testing.T) {
	client, server := responsePair(t)
	if _, err := server.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}

	if value, err := readService(t.Context(), client); value != 0 || !errors.Is(err, os.ErrPermission) {
		t.Fatal("送信元を確認できない応答を受理しました", err)
	}
}

func TestCancelResponse(t *testing.T) {
	client, _ := responsePair(t)

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)

	go func() { _, err := readService(ctx, client); done <- err }()

	select {
	case err := <-done:
		if err == nil || ctx.Err() == nil {
			t.Fatal("応答の取り消しを確認できません", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("取り消した応答を待ち続けています")
	}
}
