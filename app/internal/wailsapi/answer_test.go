package wailsapi

import (
	"context"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func signedAnswer(ctx context.Context, t *testing.T) (*Devices, signaling.Incoming) {
	t.Helper()
	host, viewer := registeredHost(t, "https://example.org/", true)
	device := authentication.Identity(viewer)
	device.Binding = testBinding
	host.comparison = comparison{
		device: device, local: sampleNonce, remote: viewerNonce, done: ctx.Done(),
		allowed: true, started: true,
	}
	desc := authentication.Description{Type: "answer", Local: viewerNonce, Remote: sampleNonce, SDP: "sample"}
	signature, err := desc.Seal(host.origin, viewer, authentication.Identity(host.key))
	if err != nil {
		t.Fatal(err)
	}
	msg := signaling.Incoming{Type: desc.Type, SDP: desc.SDP}
	msg.Signature = signature
	return host, msg
}

func TestSignedAnswer(t *testing.T) {
	host, msg := signedAnswer(t.Context(), t)
	_, _, err := host.Inspect(t.Context(), sampleNonce, msg)
	if err != nil || !host.comparison.verified {
		t.Fatal("署名のある応答を確認できない", err)
	}
}

func TestChangedAnswer(t *testing.T) {
	host, msg := signedAnswer(t.Context(), t)
	msg.SDP = "changed"
	if _, _, err := host.Inspect(t.Context(), sampleNonce, msg); err == nil || host.comparison.verified {
		t.Fatal("署名と一致しない応答を受理した")
	}
}

func TestStaleAnswer(t *testing.T) {
	host, msg := signedAnswer(t.Context(), t)
	other, cancel := context.WithCancel(t.Context())
	defer cancel()
	if _, _, err := host.Inspect(other, sampleNonce, msg); err == nil {
		t.Fatal("別の通信からの応答を受理した")
	}
}

func TestEarlyAnswer(t *testing.T) {
	host, msg := signedAnswer(t.Context(), t)
	host.comparison.started = false
	if _, _, err := host.Inspect(t.Context(), sampleNonce, msg); err == nil {
		t.Fatal("共有開始前の応答を受理した")
	}
}
