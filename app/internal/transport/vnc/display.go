// Package vnc は認証済みのRFB接続で画面を受け取り操作を送る。
package vnc

import (
	"encoding/binary"
	"image"
	"io"
	"math"
	"sync"
)

// Screen は次の更新後も読み出せる。差分の基準なので画素は書き換えない。
type Screen struct {
	*image.RGBA
	Generation uint64
}

type frameState struct {
	size       image.Rectangle
	generation uint64
	last       *image.RGBA
}

// Display は接続ごとに差分の基準と入力先の世代を持つ。
type Display struct {
	frameState
	mu       sync.Mutex
	controls controls
	stream   io.ReadWriter
}

// start はRFBの認証が完了した後に呼び出す。既存の操作端末を切断しない。
func start(stream io.ReadWriter) (*Display, error) {
	if err := write(stream, []byte{1}); err != nil {
		return nil, err
	}

	var init [24]byte
	if _, err := io.ReadFull(stream, init[:]); err != nil {
		return nil, err
	}

	display := &Display{stream: stream}
	if err := display.resize(init[:]); err != nil {
		return nil, err
	}

	if err := display.skip(init[20:]); err != nil {
		return nil, err
	}

	// 32ビットのリトルエンディアンで赤、緑、青の順に受け取り、余りの1バイトを不透明にする。
	format := []byte{0, 0, 0, 0, 32, 24, 0, 1, 0, 255, 0, 255, 0, 255, 0, 8, 16, 0, 0, 0}
	if err := write(stream, format); err != nil {
		return nil, err
	}

	// RFC 6143 の Raw と DesktopSize (-223) だけを要求する。
	if err := write(stream, []byte{2, 0, 0, 2, 0, 0, 0, 0, 255, 255, 255, 33}); err != nil {
		return nil, err
	}

	return display, nil
}

func write(w io.Writer, payload []byte) error {
	n, err := w.Write(payload)
	if err == nil && n != len(payload) {
		return io.ErrShortWrite
	}

	return err
}

func (display *Display) resize(payload []byte) error {
	display.mu.Lock()
	defer display.mu.Unlock()

	width, height := pair(payload)
	if width == 0 || height == 0 || width > 8192 || height > 8192 || width*height > 1<<24 {
		return ErrProtocol
	}

	if err := display.release(); err != nil {
		return err
	}

	display.size = image.Rect(0, 0, width, height)
	display.generation++
	display.last = nil

	return nil
}

func putPair(dst []byte, point image.Point) error {
	if point.X < 0 || point.X > math.MaxUint16 || point.Y < 0 || point.Y > math.MaxUint16 {
		return ErrProtocol
	}

	binary.BigEndian.PutUint16(dst, uint16(point.X))
	binary.BigEndian.PutUint16(dst[2:], uint16(point.Y))

	return nil
}

func pair(payload []byte) (int, int) {
	return int(binary.BigEndian.Uint16(payload)), int(binary.BigEndian.Uint16(payload[2:]))
}

func (display *Display) skip(payload []byte) error {
	n := binary.BigEndian.Uint32(payload)
	if n > 1<<20 {
		return ErrProtocol
	}

	_, err := io.CopyN(io.Discard, display.stream, int64(n))

	return err
}

func (display *Display) request() error {
	display.mu.Lock()
	defer display.mu.Unlock()
	var payload [10]byte

	payload[0] = 3
	if display.last != nil {
		payload[1] = 1
	}

	if err := putPair(payload[6:], display.size.Size()); err != nil {
		return err
	}

	return write(display.stream, payload[:])
}

// Next は単一の読み取り側から呼び出す。エラー時は呼び出し側で接続を閉じる。
func (display *Display) Next() (*Screen, error) {
	for {
		if err := display.request(); err != nil {
			return nil, err
		}

		count, err := display.update()
		if err != nil {
			return nil, err
		}

		frame, err := display.rectangles(count)
		if err != nil {
			return nil, err
		}

		if frame != nil {
			display.mu.Lock()
			display.last = frame
			display.mu.Unlock()

			return &Screen{RGBA: frame, Generation: display.generation}, nil
		}
	}
}

func (display *Display) update() (int, error) {
	const (
		bell    = 2
		cutText = 3
	)

	var header [8]byte
	for {
		if _, err := io.ReadFull(display.stream, header[:1]); err != nil {
			return 0, err
		}

		switch header[0] {
		case 0:
			if _, err := io.ReadFull(display.stream, header[1:4]); err != nil {
				return 0, err
			}

			return int(binary.BigEndian.Uint16(header[2:4])), nil
		case bell:
			continue
		case cutText: // ServerCutText はローカルのクリップボードに反映しない。
			if _, err := io.ReadFull(display.stream, header[1:]); err != nil {
				return 0, err
			}

			if err := display.skip(header[4:]); err != nil {
				return 0, err
			}
		default:
			return 0, ErrProtocol
		}
	}
}
