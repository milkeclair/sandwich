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

	video, err := attach(conn, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer video.reset()

	if len(video.tracks) != 2 {
		t.Fatalf("モニター2台の映像トラック数 = %d", len(video.tracks))
	}
}

func TestX11(t *testing.T) {
	t.Setenv("XDG_SESSION_TYPE", "x11")
	t.Setenv("WAYLAND_DISPLAY", "")

	var d desktop
	if d.open(t.Context()) != noWayland {
		t.Fatal("X11 で受信を開始しました")
	}
}
