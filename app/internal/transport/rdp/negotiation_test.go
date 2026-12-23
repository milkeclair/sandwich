//go:build freerdp && cgo

package rdp

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

func negotiation(t *testing.T) (net.Conn, uint32) {
	t.Helper()
	client := newClient(t)
	local, peer := net.Pipe()
	// t.ContextはCleanupの前に終了し、相手からの切断を隠す。
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	t.Cleanup(cancel)
	result := make(chan error, 1)
	go func() { result <- client.Connect(ctx, local) }()
	t.Cleanup(func() {
		_ = peer.Close()

		if err := <-result; !errors.Is(err, ErrStream) {
			t.Errorf("接続終了の結果 %v", err)
		}
	})

	if err := peer.SetDeadline(time.Now().Add(limit)); err != nil {
		t.Fatal(err)
	}

	return peer, readRequest(t, peer)
}

func readRequest(t *testing.T, peer net.Conn) uint32 {
	t.Helper()

	var header [4]byte
	if _, err := io.ReadFull(peer, header[:]); err != nil {
		t.Fatal(err)
	}

	length := int(binary.BigEndian.Uint16(header[2:])) - len(header)

	const negotiationSize = 8
	if length < negotiationSize {
		t.Fatal("要求された認証方式がありません")
	}

	packet := make([]byte, length)
	if _, err := io.ReadFull(peer, packet); err != nil {
		t.Fatal(err)
	}

	return binary.LittleEndian.Uint32(packet[length-4:])
}

func TestRequestedProtocol(t *testing.T) {
	_, protocols := negotiation(t)
	// MS-RDPBCGR 2.2.1.1.1。HYBRIDを要求するときはSSLも併記する。
	const tls, hybrid = 1, 2
	if protocols != tls|hybrid {
		t.Fatalf("要求した認証方式 %#x", protocols)
	}
}

func TestTLSOnly(t *testing.T) {
	peer, _ := negotiation(t)
	// X.224の接続確認でサーバーがTLS単独を選択。認証を続けず接続を閉じる。
	response := []byte{3, 0, 0, 19, 14, 0xd0, 0, 0, 0, 0, 0, 2, 0, 8, 0, 1, 0, 0, 0}
	if _, err := peer.Write(response); err != nil {
		t.Fatal(err)
	}

	if _, err := peer.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
		t.Fatalf("NLAなしで通信を継続 %v", err)
	}
}

func TestHybrid(t *testing.T) {
	peer, _ := negotiation(t)

	response := []byte{3, 0, 0, 19, 14, 0xd0, 0, 0, 0, 0, 0, 2, 0, 8, 0, 2, 0, 0, 0}
	if _, err := peer.Write(response); err != nil {
		t.Fatal(err)
	}

	var header [6]byte
	if _, err := io.ReadFull(peer, header[:]); err != nil {
		t.Fatal(err)
	}

	const handshake, hello = 22, 1
	if header[0] != handshake || header[5] != hello {
		t.Fatal("TLS接続を開始できません")
	}
}
