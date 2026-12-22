package signaling

import (
	"context"
	"crypto/ed25519"
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

const recoveryOffer = `{"type":"offer","sdp":"v=0\r\na=sandwich-rdp\r\nm=application 9\r\n","signature":"proof"}`

func TestNormalOffer(t *testing.T) {
	var owner Owner
	const raw = `{"type":"offer","sdp":"v=0\r\n"}`

	msg, failure := owner.receive(t.Context(), &Client{}, packet{link: &connection{}, socket: nil, flow: nil, payload: []byte(raw)})
	if failure != "" || msg != raw {
		t.Fatal("通常の要求が画面に届きません")
	}
}

func TestUnsupportedRDP(t *testing.T) {
	var owner Owner

	msg, failure := owner.receive(t.Context(), &Client{}, packet{link: &connection{}, socket: nil, flow: nil, payload: []byte(recoveryOffer)})
	if failure != "unsupported" || msg != "" {
		t.Fatal("未対応の復旧要求が通常の画面に届きました")
	}
}

func TestInvalidRDP(t *testing.T) {
	var owner Owner
	client := &Client{}
	client.AnswerRDP = func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
		return nil, authentication.Description{}, pairing.ErrKey
	}
	client.ViewRDP = func(string, *peer.Link) { t.Error("署名の照合に失敗しても操作が始まりました") }

	msg, failure := owner.receive(t.Context(), client, packet{link: &connection{}, socket: nil, flow: nil, payload: []byte(recoveryOffer)})
	if failure != "invalid" || msg != "" {
		t.Fatal("署名の照合に失敗した要求を通常共有へ渡しました")
	}
}

func pendingOffer(t *testing.T, raw string) *session.Exchange {
	t.Helper()

	flow := session.New(false)
	if !flow.Receive([]byte(`{"type":"challenge"}`)) || !flow.Send(`{"type":"proof"}`) ||
		!flow.Receive([]byte(`{"type":"owner"}`)) || !flow.Receive([]byte(`{"type":"hostKey"}`)) ||
		!flow.Send(`{"type":"viewerKey"}`) || !flow.Send(`{"type":"checked"}`) || !flow.Receive([]byte(raw)) {
		t.Fatal("要求を受け取れません")
	}

	return flow
}

func desktopLink(t *testing.T) *peer.Link {
	t.Helper()

	return checkedLink(t, func(context.Context, pairing.Device) (bool, error) { return true, nil })
}

func checkedLink(t *testing.T, allowed func(context.Context, pairing.Device) (bool, error)) *peer.Link {
	t.Helper()

	return purposeLink(t, authentication.RDP, allowed)
}

func purposeLink(t *testing.T, purpose authentication.Purpose, allowed func(context.Context, pairing.Device) (bool, error)) *peer.Link {
	t.Helper()

	local, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	remote, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	target := pairing.FromKey(remote)
	target.Binding = strings.Repeat("c", 64)

	desktop, err := peer.NewLink(t.Context(), peer.Recovery{
		Purpose: purpose, Origin: "https://example.org/", Local: strings.Repeat("a", 36), Remote: strings.Repeat("b", 36),
		Self: pairing.FromKey(local), Target: target, Allowed: allowed,
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(desktop.Close)

	return desktop
}
