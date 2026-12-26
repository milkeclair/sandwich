package wailsapi

import (
	"errors"
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/transport/signaling"
)

func TestHandoffBinding(t *testing.T) {
	fixture := invitation(t)
	original := fixture.owner.Device
	original.Binding = strings.Repeat("b", 64)
	fixture.viewer.connection.recovery.Handoff(original, viewerNonce)
	check := signaling.Verification{Local: sampleNonce, Owner: fixture.owner, Proof: fixture.proof, Resume: true}

	_, _, err := fixture.viewer.Reveal(t.Context(), check)
	if !errors.Is(err, signaling.ErrRegistration) {
		t.Fatal("通常画面の引き継ぎで別の世代の登録を受理しました", err)
	}
}

func TestHandoffWithoutResume(t *testing.T) {
	fixture := invitation(t)
	fixture.viewer.connection.recovery.Handoff(fixture.owner.Device, viewerNonce)
	check := signaling.Verification{Local: sampleNonce, Owner: fixture.owner, Proof: fixture.proof, Resume: false}

	_, _, err := fixture.viewer.Reveal(t.Context(), check)
	if !errors.Is(err, signaling.ErrRegistration) {
		t.Fatal("引き継ぎ中に接続先の指定がない発信を受理しました", err)
	}
}

func TestHandoffTarget(t *testing.T) {
	fixture := invitation(t)
	fixture.viewer.connection.recovery.Handoff(fixture.owner.Device, viewerNonce)
	check := signaling.Verification{Local: sampleNonce, Owner: fixture.owner, Proof: fixture.proof, Resume: true}

	_, result, err := fixture.viewer.Reveal(t.Context(), check)
	if err != nil || !result.DesktopOnly || result.Compare {
		t.Fatal("同一登録の通常画面だけを待つ判定になりません", err)
	}
}

func TestManualAfterHandoff(t *testing.T) {
	fixture := invitation(t)
	viewer := fixture.viewer
	viewer.connection.recovery.Handoff(fixture.owner.Device, viewerNonce)

	if err := viewer.dispatch(t.Context(), operation{req: request{Action: "begin"}, reply: &result{}}); err != nil {
		t.Fatal(err)
	}

	check := signaling.Verification{Local: sampleNonce, Owner: fixture.owner, Proof: fixture.proof, Resume: false}
	_, decision, err := viewer.Reveal(t.Context(), check)

	if err != nil || decision.DesktopOnly {
		t.Fatal("手動で開始した新規接続に引き継ぎ制限が残っています", err)
	}
}

func TestForgottenViewer(t *testing.T) {
	const known = false
	fixture := ownerInvitation(t, known)
	fixture.viewer.connection.recovery.Handoff(fixture.owner.Device, viewerNonce)
	check := signaling.Verification{Local: sampleNonce, Owner: fixture.owner, Proof: fixture.proof, Resume: true}

	_, _, err := fixture.viewer.Reveal(t.Context(), check)
	if !errors.Is(err, signaling.ErrRegistration) {
		t.Fatal("相手が登録を解除しても引き継ぎを続けました", err)
	}
}
