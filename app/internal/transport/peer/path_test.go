package peer

import (
	"encoding/json"
	"testing"

	"github.com/pion/webrtc/v4"
)

func hostPair(local, remote string) *webrtc.ICECandidatePair {
	return webrtc.NewICECandidatePair(&webrtc.ICECandidate{Address: local, Typ: webrtc.ICECandidateTypeHost}, &webrtc.ICECandidate{Address: remote, Typ: webrtc.ICECandidateTypeHost})
}

func TestLAN(t *testing.T) {
	if classify(hostPair("192.168.1.8", "192.168.1.9")) != "lan" {
		t.Fatal("宅内の直接候補を識別できない")
	}
}

func TestWAN(t *testing.T) {
	pair := hostPair("192.168.1.8", "203.0.113.1")
	pair.Remote.Typ = webrtc.ICECandidateTypeSrflx

	if classify(pair) != "wan" {
		t.Fatal("外部の反射候補を識別できない")
	}
}

func TestLocalIPv6(t *testing.T) {
	if classify(hostPair("2001:db8::1", "2001:db8::2")) != "lan" {
		t.Fatal("同じIPv6プレフィックスを外部と判定した")
	}
}

func TestHiddenCandidate(t *testing.T) {
	if classify(hostPair("10.1.1.1", "sample.local")) != "unknown" {
		t.Fatal("解決できない候補を断定した")
	}
}

func TestRouteChange(t *testing.T) {
	var link Bandwidth
	link.selected(hostPair("10.1.1.1", "10.1.1.2"))
	link.selected(hostPair("10.1.1.1", "10.1.1.3"))
	encoded, err := json.Marshal(link.Route())

	if err != nil || string(encoded) != `{"kind":"lan","revision":2}` {
		t.Fatal("経路の種別と連番だけを送る", err)
	}
}
