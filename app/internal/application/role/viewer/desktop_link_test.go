//go:build freerdp && cgo

package viewer

import (
	"context"
	"crypto/ed25519"
	"errors"
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/rdp"
)

func unsignedLink(t *testing.T) *peer.Link {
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
	target.Binding = strings.Repeat("a", 64)

	link, err := peer.NewLink(t.Context(), peer.Recovery{
		Purpose: authentication.RDP, Origin: "https://example.org",
		Self: pairing.FromKey(local), Target: target,
		Local: strings.Repeat("a", 36), Remote: strings.Repeat("b", 36),
		Allowed: func(context.Context, pairing.Device) (bool, error) { return true, nil },
	})
	if err != nil {
		t.Fatal(err)
	}

	return link
}

func TestDesktopUnverified(t *testing.T) {
	link := unsignedLink(t)
	defer link.Close()
	desk := NewDesktop()

	prompt := func(context.Context, string) (rdp.Account, error) {
		t.Error("署名照合前に本人確認が始まりました")

		return rdp.Account{}, rdp.ErrLogin
	}
	if err := desk.Run(t.Context(), link, Controls{Prompt: prompt}); !errors.Is(err, pairing.ErrKey) {
		t.Fatal(err)
	}

	select {
	case _, ok := <-desk.Frames():
		if ok {
			t.Fatal("照合前に画像を受け取りました")
		}
	default:
		t.Fatal("表示待ちが終了していません")
	}
}
