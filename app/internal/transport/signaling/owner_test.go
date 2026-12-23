package signaling

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestOwnerChanged(t *testing.T) {
	link := &connection{expected: &pairing.Device{ID: "same", Key: "key", Binding: "previous"}}
	var owner Owner

	_, reason := owner.receive(t.Context(), nil, packet{link: link, socket: nil, flow: nil, payload: []byte(`{"type":"owner","device":{"id":"same","key":"key"},"binding":"new"}`)})
	if reason != "mismatch" {
		t.Fatal(reason)
	}
}

func TestOwnerKeyChanged(t *testing.T) {
	link := &connection{expected: &pairing.Device{ID: "same", Key: "key", Binding: "same"}}
	var owner Owner

	_, reason := owner.receive(t.Context(), nil, packet{link: link, socket: nil, flow: nil, payload: []byte(`{"type":"owner","device":{"id":"same","key":"different"},"binding":"same"}`)})
	if reason != "mismatch" {
		t.Fatal(reason)
	}
}

func TestDirectViewerKey(t *testing.T) {
	link := &connection{}
	if link.permits(`{"type":"viewerKey"}`) {
		t.Fatal("画面から直接照合の応答を送信できた")
	}
}

func TestViewerNonce(t *testing.T) {
	link := &connection{nonce: "current"}
	if link.permits(`{"type":"proof","nonce":"previous"}`) {
		t.Fatal("前の発信の証明が通過した")
	}
}
