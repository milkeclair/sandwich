//go:build linux && !android && cgo

package host

import (
	"testing"

	"github.com/pion/webrtc/v4"
)

func TestVideoTracks(t *testing.T) {
	conn, err := webrtc.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	v, err := attach(conn, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer v.reset()
	if len(v.tracks) != 2 {
		t.Fatalf("モニター2台の映像トラック数 = %d", len(v.tracks))
	}
}
