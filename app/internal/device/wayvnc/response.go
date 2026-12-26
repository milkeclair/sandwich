//go:build linux && !android

package wayvnc

import (
	"encoding/binary"
	"net"
	"os"

	"github.com/godbus/dbus/v5"
	"golang.org/x/sys/unix"
)

type response struct {
	writer *unix.Ucred
	handle dbus.UnixFD
	value  byte
}

func (r response) close() {
	if r.handle >= 0 {
		_ = unix.Close(int(r.handle))
	}
}

func readReply(conn *net.UnixConn) (response, error) {
	const width = 4

	var first [1]byte

	control := make([]byte, unix.CmsgSpace(unix.SizeofUcred)+unix.CmsgSpace(width))

	read, size, flags, _, err := conn.ReadMsgUnix(first[:], control)
	if err != nil {
		return response{}, err
	}

	messages, err := unix.ParseSocketControlMessage(control[:size])
	if err != nil {
		return response{}, err
	}

	reply := response{handle: -1, value: first[0]}
	valid := read == 1 && flags&(unix.MSG_CTRUNC|unix.MSG_TRUNC) == 0
	// 拒否する応答でもカーネルが渡した記述子は全て閉じる。
	for _, message := range messages {
		if !reply.accept(message) {
			valid = false
		}
	}

	if !valid || reply.writer == nil || reply.handle < 0 {
		reply.close()

		return response{}, os.ErrPermission
	}

	return reply, nil
}

func (r *response) accept(message unix.SocketControlMessage) bool {
	if message.Header.Level != unix.SOL_SOCKET {
		return false
	}

	switch message.Header.Type {
	case unix.SCM_CREDENTIALS:
		if r.writer != nil {
			return false
		}

		cred, err := unix.ParseUnixCredentials(&message)
		r.writer = cred

		return err == nil
	case unix.SCM_PIDFD:
		return r.process(message.Data)
	case unix.SCM_RIGHTS:
		files, _ := unix.ParseUnixRights(&message)
		for _, descriptor := range files {
			_ = unix.Close(descriptor)
		}
	}

	return false
}

func (r *response) process(payload []byte) bool {
	const width = 4
	if len(payload) != width {
		return false
	}

	var descriptor int32
	if _, err := binary.Decode(payload, binary.NativeEndian, &descriptor); err != nil || descriptor < 0 {
		return false
	}

	if r.handle >= 0 {
		_ = unix.Close(int(descriptor))

		return false
	}

	r.handle = dbus.UnixFD(descriptor)

	return true
}
