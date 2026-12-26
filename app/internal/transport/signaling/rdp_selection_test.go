package signaling

import (
	"context"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

func TestAutomaticRDP(t *testing.T) {
	client, link := recoveryHost(t)
	client.AutomaticRDP, client.Recovery = client.Recovery, nil
	client.AutomaticRDP.Eligible = func(context.Context, string) bool { return true }
	client.Start = func(string, func(string)) { t.Fatal("同じ着信で通常共有を開始しました") }
	client.CanShare = func() bool {
		t.Fatal("RDPの着信に通常画面の確認を要求しました")

		return false
	}

	offered := false
	client.AutomaticRDP.Offer = func(context.Context, string) (*peer.Link, authentication.Description, error) {
		offered = true

		return nil, authentication.Description{}, pairing.ErrKey
	}
	client.Inspect = func(context.Context, string, Incoming) (authentication.Proof, Decision, error) {
		return authentication.Proof{}, Decision{Ready: true}, nil
	}

	_, reason := client.incoming(t.Context(), packet{link: link, payload: []byte(`{"type":"checked","rdp":true}`)})
	if !offered || reason != "invalid" {
		t.Fatal("照合済みの着信が標準 RDP に渡りませんでした", reason)
	}
}

func TestOrdinaryShare(t *testing.T) {
	client, link := recoveryHost(t)
	client.AutomaticRDP, client.Recovery = client.Recovery, nil
	client.AutomaticRDP.Eligible = func(context.Context, string) bool {
		t.Fatal("対応を提示していない相手の RDP 条件を確認しました")

		return false
	}
	client.AutomaticRDP.Offer = func(context.Context, string) (*peer.Link, authentication.Description, error) {
		t.Fatal("通常共有の着信を RDP で処理しました")

		return nil, authentication.Description{}, pairing.ErrKey
	}
	link.nonce = "local"
	link.notify = func(string, string) {}
	var started bool
	client.Start = func(string, func(string)) { started = true }
	client.Inspect = func(context.Context, string, Incoming) (authentication.Proof, Decision, error) {
		return authentication.Proof{}, Decision{Ready: true}, nil
	}

	_, reason := client.incoming(t.Context(), packet{link: link, payload: []byte(`{"type":"checked"}`)})

	if !started || reason != "" {
		t.Fatal("通常共有が開始されませんでした", reason)
	}
}

func TestUnavailableRDP(t *testing.T) {
	client, link := recoveryHost(t)
	client.AutomaticRDP, client.Recovery = client.Recovery, nil
	client.Start = func(string, func(string)) {}
	client.AutomaticRDP.Eligible = func(context.Context, string) bool { return false }
	request := packet{link: link, payload: []byte(`{"type":"checked","rdp":true}`)}

	if client.recoveryFor(t.Context(), request) != nil {
		t.Fatal("標準 RDP を利用できないときに選択しました")
	}
}

func TestRDPAdvertisement(t *testing.T) {
	const source = `{"type":"checked","signature":"test","rdp":true}`

	client := New("https://example.org/")
	client.AnswerRDP = func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error) {
		return nil, authentication.Description{}, nil
	}

	if got := client.advertiseRDP(&connection{}, source); got != `{"type":"checked","signature":"test"}` {
		t.Fatal("RDP を開けないクライアントが RDP を提示しました", got)
	}

	client.ViewRDP = func(string, *peer.Link) {}
	if got := client.advertiseRDP(&connection{}, source); got != source {
		t.Fatal("RDP 対応のクライアントが RDP を提示できませんでした", got)
	}

	if got := client.advertiseRDP(&connection{desktopOnly: true}, source); got != `{"type":"checked","signature":"test"}` {
		t.Fatal("通常共有に引き継ぐ接続で RDP を提示しました", got)
	}
}
