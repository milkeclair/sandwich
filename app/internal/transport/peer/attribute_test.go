package peer

import (
	"errors"
	"strings"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

func TestRDPAttribute(t *testing.T) {
	host, _ := devices(t)
	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(offer.SDP, "\r\na=sandwich-rdp\r\nm=application ") {
		t.Fatal("接続全体の属性に復旧方式がありません")
	}
}

func TestChangedAttribute(t *testing.T) {
	host, viewer := devices(t)
	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}
	offer.SDP = strings.Replace(offer.SDP, rdpAttribute+"\r\n", "", 1)
	offer.Local, offer.Remote = offer.Remote, offer.Local
	if offer.Verify(authentication.RDP, host.setup.Origin, viewer.setup.Self, host.setup.Self) == nil {
		t.Fatal("属性を削除しても署名が有効です")
	}
}

func TestDesktopSignature(t *testing.T) {
	host, viewer := devices(t)
	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}
	offer.Signature, err = offer.Seal(authentication.Desktop, host.setup.Origin, host.key, viewer.setup.Self)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = viewer.link(t).Answer(t.Context(), viewer.key, offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("通常共有の署名で応答しました", err)
	}
}

func TestVNCOffer(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose, viewer.setup.Purpose = authentication.VNC, authentication.VNC
	exchange(t, host, viewer)
}
