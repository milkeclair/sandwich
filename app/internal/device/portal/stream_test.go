//go:build linux && !android && cgo && integration

package portal

import (
	"image"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"golang.org/x/sys/unix"
)

func TestPipeWire(t *testing.T) {
	if os.Getenv("SANDWICH_TEST_NODE") == "" {
		t.Skip("build/pipewire.sh から実行してください")
	}
	id, err := strconv.ParseUint(os.Getenv("SANDWICH_TEST_NODE"), 10, 32)
	if err != nil {
		t.Fatal(err)
	}
	bus, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	defer bus.Close()
	fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(fd)
	if err = unix.Connect(fd, &unix.SockaddrUnix{Name: os.Getenv("XDG_RUNTIME_DIR") + "/pipewire-0"}); err != nil {
		t.Fatal(err)
	}
	m := capture.Display{ID: uint32(id), Bounds: image.Rect(0, 0, 320, 180)}
	v := openStream(fd, m)
	if v == nil {
		t.Fatal("画面を開けません")
	}
	defer v.close()
	s := Session{bus: bus, projection: projection{layout: capture.Layout{m}, monitor: m, video: v}}
	f := s.Frame(m)
	if f == nil {
		t.Fatal("最初のフレームなし")
	}
	t.Log(f.Bounds(), f.Pix[:4])
	if f.Pix[0] < 245 || f.Pix[1] > 10 || f.Pix[2] > 10 {
		t.Fatal("赤画面の色が不一致")
	}
	time.Sleep(200 * time.Millisecond)
	if s.Frame(m) == nil {
		t.Fatal("描画の再開に失敗")
	}
	if err := os.WriteFile(os.Getenv("XDG_RUNTIME_DIR")+"/stop", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for s.Frame(m) != nil {
		if time.Now().After(deadline) {
			t.Fatal("配信停止後も最後の画像を返しています")
		}
		time.Sleep(time.Millisecond * 20)
	}
}
