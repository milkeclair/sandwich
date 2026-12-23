package wailsapi

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

func viewerProof(t *testing.T) (comparison, string) {
	t.Helper()

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	check := comparison{side: participant{device: authentication.Identity(key)}, proof: verification{receipt: "signed exchange"}}
	sig := ed25519.Sign(key, check.confirmation())

	return check, base64.RawURLEncoding.EncodeToString(sig)
}

func TestNoConsent(t *testing.T) {
	check, sig := viewerProof(t)
	if err := check.verify(sig); err != nil {
		t.Fatal(err)
	}

	if check.consent.allowed {
		t.Fatal("相手の確認だけでホストが許可した")
	}
}

func TestOtherExchange(t *testing.T) {
	check, sig := viewerProof(t)

	check.proof.receipt = "another exchange"
	if check.verify(sig) == nil {
		t.Fatal("別の照合に対する確認を受け付けた")
	}
}

func TestDuplicateConfirmation(t *testing.T) {
	check, sig := viewerProof(t)
	if err := check.verify(sig); err != nil {
		t.Fatal(err)
	}

	if check.verify(sig) == nil {
		t.Fatal("同じ確認を再び受け付けた")
	}
}

func TestBeforeVerification(t *testing.T) {
	check, _ := viewerProof(t)
	check.side.local = "current"
	check.side.viewer = true
	check.consent.allowed = true
	devices := Devices{connection: connection{comparison: check}}

	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	devices.profile.key = key

	req := request{Action: "register", Device: check.side.device, Exchange: exchange{Local: check.side.local}}
	if devices.dispatch(t.Context(), operation{req: req, reply: &result{}, busy: true}) == nil {
		t.Fatal("接続情報の検証前に登録した")
	}
}

func TestDiscard(t *testing.T) {
	check, _ := viewerProof(t)
	check.side.local = "current"
	devices := Devices{connection: connection{comparison: check}}

	req := request{Action: "discard", Exchange: exchange{Local: check.side.local}}
	if err := devices.compare(t.Context(), req, &result{}); err != nil {
		t.Fatal(err)
	}

	if devices.connection.comparison != (comparison{}) {
		t.Fatal("取り消した照合の情報が残った")
	}
}
