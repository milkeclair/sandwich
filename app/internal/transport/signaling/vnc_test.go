package signaling

import (
	"context"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

const physicalOffer = `{"type":"offer","sdp":"v=0\r\na=sandwich-signin\r\nm=application 9\r\n","signature":"proof"}`

const vncOffer = `{"type":"offer","sdp":"v=0\r\na=sandwich-vnc\r\nm=application 9\r\n","signature":"proof"}`

func TestUnsupportedVNC(t *testing.T) {
	var owner Owner
	client := &Client{}
	client.AnswerRDP = func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
		t.Fatal("VNCをRDPとして処理しました")

		return nil, authentication.Description{}, pairing.ErrKey
	}
	client.ViewRDP = func(string, *peer.Link) { t.Error("RDP画面を開きました") }

	msg, reason := owner.receive(t.Context(), client, packet{link: &connection{}, socket: nil, flow: nil, payload: []byte(vncOffer)})
	if msg != "" || reason != "unsupported" {
		t.Fatal("未対応のVNCを通常共有へ渡しました")
	}
}

func TestMixedRecovery(t *testing.T) {
	var owner Owner
	const raw = `{"type":"offer","sdp":"v=0\r\na=sandwich-vnc\r\na=sandwich-rdp\r\nm=application 9\r\n"}`

	msg, reason := owner.receive(t.Context(), &Client{}, packet{link: &connection{}, socket: nil, flow: nil, payload: []byte(raw)})
	if msg != "" || reason != "invalid" {
		t.Fatal("複数の接続方式を拒否できません")
	}
}

func TestUnsupportedLogin(t *testing.T) {
	var owner Owner
	other := func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
		t.Error("物理サインインを別の復旧方式として処理しました")

		return nil, authentication.Description{}, pairing.ErrKey
	}
	client := &Client{}
	client.AnswerRDP, client.AnswerVNC = other, other
	client.ViewRDP, client.ViewVNC = func(string, *peer.Link) {}, func(string, *peer.Link) {}

	msg, reason := owner.receive(t.Context(), client, packet{link: &connection{}, payload: []byte(physicalOffer)})
	if msg != "" || reason != reasonUnsupported {
		t.Fatal("未対応の物理サインインを別方式に引き渡しました", reason)
	}
}

type recoveryReplyTest struct {
	purpose authentication.Purpose
	raw     string
}

func TestRecoveryPurpose(t *testing.T) {
	for _, test := range []recoveryReplyTest{
		{purpose: authentication.VNC, raw: vncOffer},
		{purpose: authentication.PhysicalSignIn, raw: physicalOffer},
	} {
		t.Run(string(test.purpose), func(t *testing.T) { checkRecoveryReply(t, test) })
	}
}

func checkRecoveryReply(t *testing.T, test recoveryReplyTest) {
	t.Helper()

	const wait = 5 * time.Second
	ctx, cancel := context.WithTimeout(t.Context(), wait)
	defer cancel()
	socket, received := replySocket(ctx, t)
	desktop := purposeLink(t, linkPolicy{purpose: test.purpose, allowed: func(context.Context, pairing.Device) (bool, error) { return true, nil }})
	link := &connection{cancel: cancel, notify: func(string, string) {}}
	client := &Client{active: link}
	defer client.Close()

	opened := make(chan *peer.Link, 1)
	setReplyRoute(t, replyRoute{client: client, purpose: test.purpose, desktop: desktop, opened: opened})

	var owner Owner

	msg, reason := owner.receive(ctx, client, packet{link: link, socket: socket, flow: pendingOffer(t, test.raw), payload: []byte(test.raw)})
	if msg != "" || reason != "" {
		t.Fatal("復旧要求に応答できません", reason)
	}

	awaitReply(ctx, t, received)

	if awaitReply(ctx, t, opened) != desktop {
		t.Fatal("別の通信を渡しました")
	}
}

type replyRoute struct {
	client  *Client
	purpose authentication.Purpose
	desktop *peer.Link
	opened  chan<- *peer.Link
}

func setReplyRoute(t *testing.T, route replyRoute) {
	t.Helper()

	client, purpose, desktop, opened := route.client, route.purpose, route.desktop, route.opened

	reject := func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
		t.Error("復旧要求を別の方式で処理しました")

		return nil, authentication.Description{}, pairing.ErrKey
	}
	rejectView := func(string, *peer.Link) { t.Error("別の復旧画面を開きました") }
	client.AnswerRDP, client.AnswerVNC, client.AnswerConsoleLogin = reject, reject, reject
	client.ViewRDP, client.ViewVNC, client.ViewConsoleLogin = rejectView, rejectView, rejectView

	answer := func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
		return desktop, authentication.Description{Type: "answer", SDP: "reply", Signature: "signed"}, nil
	}
	view := func(_ string, got *peer.Link) { opened <- got }

	switch purpose {
	case authentication.VNC:
		client.AnswerVNC, client.ViewVNC = answer, view
	case authentication.PhysicalSignIn:
		client.AnswerConsoleLogin, client.ViewConsoleLogin = answer, view
	case authentication.RDP, authentication.Desktop:
		t.Fatal("試験対象外の接続方式", purpose)
	}
}

func TestWrongLink(t *testing.T) {
	var owner Owner
	desktop := desktopLink(t)
	client := &Client{}
	client.AnswerVNC = func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
		return desktop, authentication.Description{Type: "answer"}, nil
	}
	client.ViewVNC = func(string, *peer.Link) { t.Error("異なる通信で画面を開きました") }

	msg, reason := owner.receive(t.Context(), client, packet{link: &connection{}, socket: nil, flow: nil, payload: []byte(vncOffer)})
	if msg != "" || reason != "invalid" {
		t.Fatal("RDP用の通信でVNCを開始しました")
	}
}

func TestHostWrongPurpose(t *testing.T) {
	client, _ := recoveryHost(t)
	desktop := desktopLink(t)

	client.Recovery.Offer = func(_ context.Context, local string) (*peer.Link, authentication.Description, error) {
		return desktop, authentication.Description{Type: "offer", Local: local, SDP: "v=0\r\na=sandwich-vnc\r\nm=application 9\r\n", Signature: "proof"}, nil
	}
	if reason := client.Recovery.receive(t.Context(), recoveryRequest{local: "local", socket: nil, flow: hostFlow(t)}); reason != "invalid" {
		t.Fatal("ホスト側と異なる方式で送信しました", reason)
	}
}
