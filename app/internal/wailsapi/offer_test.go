package wailsapi

import (
	"context"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

func TestOfferSignature(t *testing.T) {
	host, req := approvedHost(t)
	if !host.StartHost(req.Exchange.Local) {
		t.Fatal("共有を開始できない")
	}

	signature, err := host.SignOffer(req.Exchange.Local, "sdp")
	if err != nil {
		t.Fatal(err)
	}

	desc := authentication.Description{
		Type: "offer", Local: host.connection.comparison.side.remote, Remote: req.Exchange.Local,
		SDP: "sdp", Signature: signature,
	}
	if err := desc.Verify(authentication.Recipient{Purpose: authentication.Desktop, Origin: host.profile.origin, Self: req.Device, Peer: authentication.Identity(host.profile.key)}); err != nil {
		t.Fatal(err)
	}
}

func TestOfferBeforeStart(t *testing.T) {
	host, req := approvedHost(t)
	if _, err := host.SignOffer(req.Exchange.Local, "sdp"); err == nil {
		t.Fatal("共有の開始前に署名した")
	}
}

func TestCancelledOffer(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	host, _ := signedAnswer(ctx, t)
	cancel()

	if _, err := host.SignOffer(sampleNonce, "sdp"); err == nil {
		t.Fatal("取り消した接続に署名した")
	}
}
