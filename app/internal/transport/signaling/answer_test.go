package signaling

import (
	"context"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestDirectAnswer(t *testing.T) {
	client := New("https://example.org/")
	client.Inspect = inspectTest
	var received string
	link := &connection{nonce: "local"}
	client.Answer = func(id, sdp string) bool {
		if id != link.nonce {
			return false
		}

		received = sdp

		return true
	}
	raw := []byte(`{"type":"answer","sdp":"verified"}`)

	message, failure := client.incoming(t.Context(), packet{link: link, socket: nil, flow: nil, payload: raw})
	if message != "" || failure != "" || received != "verified" {
		t.Fatal("確認した応答を画面を経由せずに渡せない")
	}
}

func TestRejectedAnswer(t *testing.T) {
	client := New("https://example.org/")
	client.Inspect = func(context.Context, string, Incoming) (authentication.Proof, Decision, error) {
		return authentication.Proof{}, Decision{}, pairing.ErrKey
	}
	client.Answer = func(string, string) bool {
		t.Fatal("確認できなかった応答を渡した")

		return false
	}

	raw := []byte(`{"type":"answer","sdp":"invalid"}`)
	if _, failure := client.incoming(t.Context(), packet{link: &connection{}, socket: nil, flow: nil, payload: raw}); failure != "invalid" {
		t.Fatal("確認できない応答で交渉を継続した")
	}
}
