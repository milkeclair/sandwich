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
	if offer.Verify(authentication.Recipient{Purpose: authentication.RDP, Origin: host.setup.Origin, Self: viewer.setup.Self, Peer: host.setup.Self}) == nil {
		t.Fatal("属性を削除しても署名が有効です")
	}
}

func TestDesktopSignature(t *testing.T) {
	host, viewer := devices(t)

	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	offer.Signature, err = offer.Seal(authentication.Sender{Purpose: authentication.Desktop, Origin: host.setup.Origin, Key: host.key, Peer: viewer.setup.Self})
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

func TestVNCAttribute(t *testing.T) {
	host, _ := devices(t)
	host.setup.Purpose = authentication.VNC

	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(offer.SDP, "\r\na=sandwich-vnc\r\nm=application ") {
		t.Fatal("VNCを通常共有と区別できません")
	}
}

func TestMixedOffers(t *testing.T) {
	if OfferPurpose("v=0\r\na=sandwich-rdp\r\na=sandwich-vnc\r\nm=application 9\r\n") != "" {
		t.Fatal("異なる方式を同時に受理しました")
	}
}

func TestRepeatedOffer(t *testing.T) {
	if OfferPurpose("v=0\r\na=sandwich-vnc\r\na=sandwich-vnc\r\nm=application 9\r\n") != "" {
		t.Fatal("重複した方式を受理しました")
	}
}

func TestMediaAttribute(t *testing.T) {
	if OfferPurpose("v=0\r\nm=application 9\r\na=sandwich-vnc\r\n") != "" {
		t.Fatal("メディア単位で方式を変更できました")
	}
}

func TestUnknownAttribute(t *testing.T) {
	if OfferPurpose("v=0\r\na=sandwich-other\r\nm=application 9\r\n") != "" {
		t.Fatal("未知の方式を受理しました")
	}
}

func TestChangedVNC(t *testing.T) {
	host, viewer := devices(t)
	host.setup.Purpose = authentication.VNC

	offer, err := host.link(t).Offer(t.Context(), host.key)
	if err != nil {
		t.Fatal(err)
	}

	offer.SDP = strings.Replace(offer.SDP, vncAttribute, rdpAttribute, 1)
	if _, err = viewer.link(t).Answer(t.Context(), viewer.key, offer); !errors.Is(err, pairing.ErrKey) {
		t.Fatal("方式を変更した要求に応答しました", err)
	}
}
