//go:build linux && !android

package wayvnc

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func testProcess(t *testing.T) (*os.File, func()) {
	t.Helper()
	child := exec.CommandContext(t.Context(), "/bin/cat")

	input, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}

	if err := child.Start(); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		_ = input.Close()

		if child.ProcessState == nil {
			_ = child.Wait()
		}
	})

	descriptor, err := unix.PidfdOpen(child.Process.Pid, 0)
	if err != nil {
		t.Fatal(err)
	}

	process, err := processFile(descriptor)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = process.Close() })

	return process, func() {
		if err := input.Close(); err != nil {
			t.Fatal(err)
		}

		if err := child.Wait(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProcessExit(t *testing.T) {
	process, finish := testProcess(t)

	done := make(chan error, 1)
	go func() { done <- waitExit(process) }()

	finish()

	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("プロセスが終了しても監視が続いています")
	}
}

func localProcess(t *testing.T) *os.File {
	t.Helper()
	listen(t, runtimeDir(t))

	socket, err := Open()
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(socket.Close)

	conn, err := socket.Dial(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	process, err := peerProcess(conn)
	if err != nil {
		t.Fatal(err)
	}

	return process
}

func TestStopWatching(t *testing.T) {
	process := localProcess(t)
	done := make(chan error, 1)
	go func() { done <- waitExit(process) }()

	if err := process.Close(); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("監視の終了をプロセスの終了と誤認しました")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("接続終了後も監視が続いています")
	}
}
