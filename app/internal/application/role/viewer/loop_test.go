package viewer

import (
	"net"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
)

func TestLoopCandidates(t *testing.T) {
	conn := loop(t)
	if _, err := conn.CreateDataChannel("desktop", nil); err != nil {
		t.Fatal(err)
	}

	candidates := make(chan bool, 1)
	local := true
	found := false
	conn.OnICECandidate(func(candidate *webrtc.ICECandidate) {
		if candidate == nil {
			candidates <- found && local

			return
		}

		found = true

		if !net.ParseIP(candidate.Address).IsLoopback() {
			local = false
		}
	})

	offer, err := conn.CreateOffer(nil)
	if err != nil {
		t.Fatal(err)
	}

	if err = conn.SetLocalDescription(offer); err != nil {
		t.Fatal(err)
	}

	select {
	case ok := <-candidates:
		if !ok {
			t.Fatal("接続候補がループバックだけになっていません")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("候補の取得が終わりません")
	}
}
