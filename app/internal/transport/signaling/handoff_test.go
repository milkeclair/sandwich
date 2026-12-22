package signaling

import (
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func handoffOffer(t *testing.T, raw string) (string, string) {
	t.Helper()
	owner := Owner{Device: pairing.Device{Binding: strings.Repeat("a", 64)}}
	link := &connection{desktopOnly: true, expected: &owner.Device}

	return owner.receive(t.Context(), &Client{}, link, nil, nil, []byte(raw))
}

func TestHandoffDesktop(t *testing.T) {
	const raw = `{"type":"offer","sdp":"v=0\r\n"}`
	if data, reason := handoffOffer(t, raw); data != raw || reason != "" {
		t.Fatal("通常共有を開始できません", reason)
	}
}

func TestHandoffVNC(t *testing.T) {
	if data, reason := handoffOffer(t, vncOffer); data != "" || reason != "busy" {
		t.Fatal("WayVNCの終了を待てません", reason)
	}
}

func TestHandoffRDP(t *testing.T) {
	if data, reason := handoffOffer(t, recoveryOffer); data != "" || reason != "busy" {
		t.Fatal("RDPを開始せず通常共有を待つ必要があります", reason)
	}
}

func TestHandoffMissing(t *testing.T) {
	var owner Owner
	link := &connection{desktopOnly: true}

	_, reason := owner.receive(t.Context(), &Client{}, link, nil, nil, []byte(`{"type":"offer"}`))
	if reason != "invalid" {
		t.Fatal("登録先の指定がありません")
	}
}
