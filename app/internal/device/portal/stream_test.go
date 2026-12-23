//go:build linux && !android && cgo && integration

package portal

import (
	"image"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/milkeclair/sandwich/app/internal/device/capture"
	"golang.org/x/sys/unix"
)

func connectPipe(t *testing.T) int {
	t.Helper()

	socket, err := unix.Socket(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := unix.Close(socket); err != nil {
			t.Error(err)
		}
	})

	if err := unix.Connect(socket, &unix.SockaddrUnix{Name: os.Getenv("XDG_RUNTIME_DIR") + "/pipewire-0"}); err != nil {
		t.Fatal(err)
	}

	return socket
}

func stopSource(t *testing.T) {
	t.Helper()

	root, err := os.OpenRoot(os.Getenv("XDG_RUNTIME_DIR"))
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()

	stop, err := root.OpenFile("stop", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}

	if err := stop.Close(); err != nil {
		t.Fatal(err)
	}
}

func testStream(t *testing.T) *Session {
	t.Helper()

	nodeID, err := strconv.ParseUint(os.Getenv("SANDWICH_TEST_NODE"), 10, 32)
	if err != nil {
		t.Fatal(err)
	}

	bus := testBus(t)
	socket := connectPipe(t)
	monitor := capture.Display{ID: uint32(nodeID), Bounds: image.Rect(0, 0, 320, 180)}

	video := openStream(socket, monitor)
	if video == nil {
		t.Fatal("画面を開けません")
	}

	t.Cleanup(video.close)

	return &Session{bus: bus, layout: capture.Layout{monitor}, monitor: monitor, video: video}
}

func TestPipeWire(t *testing.T) {
	if os.Getenv("SANDWICH_TEST_NODE") == "" {
		t.Skip("build/pipewire.sh から実行してください")
	}

	session := testStream(t)

	frame := session.Frame(session.monitor)
	if frame == nil {
		t.Fatal("最初のフレームなし")
	}

	t.Log(frame.Bounds(), frame.Pix[:4])

	if frame.Pix[0] < 245 || frame.Pix[1] > 10 || frame.Pix[2] > 10 {
		t.Fatal("赤画面の色が不一致")
	}

	time.Sleep(200 * time.Millisecond)

	if session.Frame(session.monitor) == nil {
		t.Fatal("描画の再開に失敗")
	}

	stopSource(t)

	deadline := time.Now().Add(time.Second)
	for session.Frame(session.monitor) != nil {
		if time.Now().After(deadline) {
			t.Fatal("配信停止後も最後の画像を返しています")
		}

		time.Sleep(time.Millisecond * 20)
	}
}
