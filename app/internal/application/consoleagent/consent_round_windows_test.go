//go:build windows && amd64

package consoleagent

import (
	"bytes"
	"testing"

	"github.com/google/uuid"
)

func TestRoundBinding(t *testing.T) {
	const approved = "12345678-1234-1234-1234-123456789012"
	for _, test := range []struct {
		name      string
		requested string
		accepted  bool
	}{
		{name: "approved", requested: approved, accepted: true},
		{name: "different share", requested: "12345678-1234-1234-1234-123456789013", accepted: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var request bytes.Buffer
			if err := writeConsoleRound(&request, consoleRound{mode: consentMode, share: test.requested, nonce: uuid.New()}); err != nil {
				t.Fatal(err)
			}

			mode, path, err := readConsoleRound(&request, approved)
			if (err == nil) != test.accepted || test.accepted && (mode != consentMode || path == "") {
				t.Fatalf("共有IDの照合結果: mode=%v, err=%v", mode, err)
			}
		})
	}
}

func TestRoundIsolation(t *testing.T) {
	const share = "12345678-1234-1234-1234-123456789012"
	var request bytes.Buffer
	first := uuid.New()
	second := uuid.New()

	if err := writeConsoleRound(&request, consoleRound{mode: administrativeMode, share: share, nonce: first}); err != nil {
		t.Fatal(err)
	}

	if err := writeConsoleRound(&request, consoleRound{mode: consentMode, share: share, nonce: second}); err != nil {
		t.Fatal(err)
	}

	mode, firstPath, err := readConsoleRound(&request, share)
	if err != nil || mode != administrativeMode || firstPath == "" {
		t.Fatalf("通常デスクトップの中継を開けない: %v, %v", mode, err)
	}

	mode, secondPath, err := readConsoleRound(&request, share)
	if err != nil || mode != consentMode || secondPath == firstPath || request.Len() != 0 {
		t.Fatalf("同じ承認で別のUAC中継を開けない: %v, %v", mode, err)
	}
}
