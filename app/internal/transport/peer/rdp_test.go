//go:build freerdp && cgo

package peer

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

func TestRDPRequest(t *testing.T) {
	host, viewer := streams(t)
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()

	if err := host.SendName(ctx, "pc.example"); err != nil {
		t.Fatal(err)
	}

	name, err := viewer.ReadName(ctx)
	if err != nil {
		t.Fatal(err)
	}

	client, err := rdp.New(name)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	result := make(chan error, 1)
	go func() { result <- client.Connect(ctx, viewer) }()
	defer func() {
		cancel()

		if err := <-result; !errors.Is(err, context.Canceled) {
			t.Errorf("中止結果 %v", err)
		}
	}()
	checkRequest(t, host)
}

func checkRequest(t *testing.T, host io.Reader) {
	t.Helper()

	var header [4]byte
	if _, err := io.ReadFull(host, header[:]); err != nil {
		t.Fatal(err)
	}

	length := int(binary.BigEndian.Uint16(header[2:])) - len(header)
	if header[0] != 3 || length < 8 {
		t.Fatal("RDPの接続要求がありません")
	}

	packet := make([]byte, length)
	if _, err := io.ReadFull(host, packet); err != nil {
		t.Fatal(err)
	}

	const tls, hybrid = 1, 2
	if binary.LittleEndian.Uint32(packet[length-4:]) != tls|hybrid {
		t.Fatal("NLAの要求が届きません")
	}
}
