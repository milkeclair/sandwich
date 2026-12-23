//go:build freerdp && cgo

package rdp

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func (client *Client) handshake(t *testing.T, pair tls.Certificate) error {
	t.Helper()
	local, peer := net.Pipe()
	ctx, cancel := context.WithTimeout(t.Context(), limit)
	defer cancel()
	var result error
	done := make(chan struct{})
	go func() { defer close(done); result = client.Connect(ctx, local) }()
	defer func() { _ = peer.Close(); cancel(); <-done }()
	acceptRequest(t, peer)

	server := tls.Server(peer, &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12})
	if err := server.HandshakeContext(ctx); err != nil {
		t.Fatal(err)
	}

	checkDisconnect(t, server)
	<-done

	return result
}

func TestVerifiedPrompt(t *testing.T) {
	pair, roots := testPair(t)
	client := newClient(t)
	client.roots = roots
	calls := 0

	client.Prompt = func(_ context.Context, host string) (Account, error) {
		calls++

		if host != "pc.example" {
			t.Errorf("照合した接続先と異なります %q", host)
		}

		return Account{}, context.Canceled
	}
	if err := client.handshake(t, pair); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}

	if calls != 1 {
		t.Fatalf("確認回数 %d", calls)
	}
}

func TestUntrustedPrompt(t *testing.T) {
	pair, _ := testPair(t)
	client := newClient(t)
	client.roots = x509.NewCertPool()

	client.Prompt = func(context.Context, string) (Account, error) {
		t.Error("未確認の接続先で本人認証を要求しました")

		return Account{}, context.Canceled
	}
	if err := client.handshake(t, pair); !errors.Is(err, ErrCertificate) {
		t.Fatal(err)
	}
}

func TestMissingPrompt(t *testing.T) {
	pair, roots := testPair(t)
	client := newClient(t)

	client.roots = roots
	if err := client.handshake(t, pair); !errors.Is(err, ErrLogin) {
		t.Fatal(err)
	}
}

func TestWrongName(t *testing.T) {
	pair, roots := testPair(t)

	client, err := New("different.example")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	client.roots = roots

	client.Prompt = func(context.Context, string) (Account, error) {
		t.Error("別のホスト名の接続先で本人認証を要求しました")

		return Account{}, context.Canceled
	}
	if err := client.handshake(t, pair); !errors.Is(err, ErrCertificate) {
		t.Fatal(err)
	}
}

func acceptRequest(t *testing.T, peer net.Conn) {
	t.Helper()

	if err := peer.SetDeadline(time.Now().Add(limit)); err != nil {
		t.Fatal(err)
	}

	readRequest(t, peer)

	response := []byte{3, 0, 0, 19, 14, 0xd0, 0, 0, 0, 0, 0, 2, 0, 8, 0, 2, 0, 0, 0}
	if _, err := peer.Write(response); err != nil {
		t.Fatal(err)
	}
}

func checkDisconnect(t *testing.T, server io.Reader) {
	t.Helper()
	// FreeRDPは認証を中止するとMCSの切断通知だけを送ることがある。
	disconnect := []byte{3, 0, 0, 9, 2, 0xf0, 0x80, 0x21, 0x80}

	payload, err := io.ReadAll(io.LimitReader(server, int64(len(disconnect)+1)))
	if err != nil || len(payload) > 0 && !bytes.Equal(payload, disconnect) {
		t.Fatal("切断通知以外のデータを受信しました", err)
	}
}
