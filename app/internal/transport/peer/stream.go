package peer

import (
	"io"
	"sync"
	"time"

	"github.com/pion/datachannel"
)

// SCTPのメッセージ境界と復旧用プロトコルの読み出し境界は一致しない。
const chunkSize = 16 << 10

// Stream は復旧専用の順序付きバイナリ通信。読み書きは各1か所が担当する。
type Stream struct {
	channel datachannel.ReadWriteCloserDeadliner
	link    *Link
	once    sync.Once
	buffer  [chunkSize]byte
	rest    []byte
}

// Read は1回の呼び出しで渡しきれない分を次に返す。
func (s *Stream) Read(buf []byte) (int, error) {
	if len(buf) == 0 {
		return 0, nil
	}

	select {
	case <-s.link.done:
		return 0, io.EOF
	default:
	}

	if len(s.rest) == 0 {
		count, text, err := s.channel.ReadDataChannel(s.buffer[:])
		if err != nil {
			return 0, err
		}

		if text || count == 0 {
			_ = s.Close()

			return 0, ErrClosed
		}

		s.rest = s.buffer[:count]
	}

	count := copy(buf, s.rest)
	s.rest = s.rest[count:]

	return count, nil
}

// Write は大きな書き込みを分割し、送信待ちの量をSCTP側で制限する。
func (s *Stream) Write(buf []byte) (int, error) {
	written := 0

	for len(buf) > 0 {
		select {
		case <-s.link.done:
			return written, io.ErrClosedPipe
		default:
		}

		size := min(len(buf), chunkSize)
		count, err := s.channel.WriteDataChannel(buf[:size], false)

		written += count
		if err != nil {
			return written, err
		}

		if count != size {
			return written, io.ErrShortWrite
		}

		buf = buf[size:]
	}

	return written, nil
}

// Close は相手からの切断応答を待たずにローカルの待機を解除する。
func (s *Stream) Close() error {
	s.once.Do(func() {
		now := time.Now()
		_ = s.channel.SetReadDeadline(now)
		_ = s.channel.SetWriteDeadline(now)
		s.link.Close()
	})

	return nil
}
