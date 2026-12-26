//go:build linux && !android

package wayvnc

import (
	"errors"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func TestInvalidProcess(t *testing.T) {
	reply := response{handle: -1}
	if reply.process([]byte{0, 0, 0}) {
		t.Fatal("途中で切れたプロセス参照を受理しました")
	}
}

func TestUnexpectedRights(t *testing.T) {
	file, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = file.Close() }()

	descriptor, err := unix.Dup(int(file.Fd()))
	if err != nil {
		t.Fatal(err)
	}

	messages, err := unix.ParseSocketControlMessage(unix.UnixRights(descriptor))
	if err != nil {
		t.Fatal(err)
	}

	reply := response{handle: -1}
	if reply.accept(messages[0]) {
		t.Fatal("不要なファイルを許可しました")
	}

	if _, err := unix.FcntlInt(uintptr(descriptor), unix.F_GETFD, 0); !errors.Is(err, unix.EBADF) {
		t.Fatal("拒否後もファイルが開いています", err)
	}
}
