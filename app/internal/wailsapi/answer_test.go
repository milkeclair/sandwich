package wailsapi

import (
	"context"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func signedAnswer(ctx context.Context, t *testing.T) (*Devices, signaling.Incoming) {
	t.Helper()
	host, viewer := registeredHost(ctx, hostSetup{test: t, automatic: true})
	device := authentication.Identity(viewer)
	device.Binding = testBinding
	host.connection.comparison = comparison{
		side:     participant{device: device, local: sampleNonce, remote: viewerNonce, done: ctx.Done()},
		consent:  permission{allowed: true},
		progress: sharing{started: true},
	}
	desc := authentication.Description{Type: "answer", Local: viewerNonce, Remote: sampleNonce, SDP: "sample"}

	signature, err := desc.Seal(authentication.Sender{Purpose: authentication.Desktop, Origin: host.profile.origin, Key: viewer, Peer: authentication.Identity(host.profile.key)})
	if err != nil {
		t.Fatal(err)
	}

	msg := signaling.Incoming{
		Type: desc.Type, SDP: desc.SDP,
		Signature: signature,
	}

	return host, msg
}

func TestSignedAnswer(t *testing.T) {
	host, msg := signedAnswer(t.Context(), t)

	_, _, err := host.Inspect(t.Context(), sampleNonce, msg)
	if err != nil || !host.connection.comparison.proof.verified {
		t.Fatal("署名のある応答を確認できない", err)
	}
}

func TestChangedAnswer(t *testing.T) {
	host, msg := signedAnswer(t.Context(), t)

	msg.SDP = "changed"
	if _, _, err := host.Inspect(t.Context(), sampleNonce, msg); err == nil || host.connection.comparison.proof.verified {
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

	host.connection.comparison.progress.started = false
	if _, _, err := host.Inspect(t.Context(), sampleNonce, msg); err == nil {
		t.Fatal("共有開始前の応答を受理した")
	}
}

func TestViewerPurpose(t *testing.T) {
	viewer, req := pendingViewer(t)

	ctx := t.Context()
	if err := viewer.dispatch(ctx, operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	req.Action = "verify"
	if err := viewer.dispatch(ctx, operation{req: req, reply: &result{}, busy: true}); err != nil {
		t.Fatal(err)
	}

	req.Action = "seal"
	req.Description.Type = "answer"
	req.Description.Signature = ""

	var reply result
	if err := viewer.dispatch(ctx, operation{req: req, reply: &reply, busy: true}); err != nil {
		t.Fatal(err)
	}

	desc := req.Description
	desc.Signature = reply.Signature

	desc.Local, desc.Remote = desc.Remote, desc.Local
	if desc.Verify(authentication.Recipient{Purpose: authentication.RDP, Origin: viewer.profile.origin, Self: req.Device, Peer: reply.Self}) == nil {
		t.Fatal("通常共有の応答をRDPとして受理")
	}
}
