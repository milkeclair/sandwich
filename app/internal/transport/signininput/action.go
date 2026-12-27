package signininput

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"unicode"
	"unicode/utf8"
)

// Action はサインイン画面の単発の操作。座標は表示中の画面を基準にする。
type Action struct {
	Kind  string
	Code  string `json:",omitempty"`
	Text  string `json:",omitempty"`
	Point *Point `json:",omitempty"`
}

// Point は両軸の値が必須の正規化座標。
type Point struct{ X, Y *int32 }

func (action Action) Valid() bool {
	switch action.Kind {
	case "text":
		character, size := utf8.DecodeRuneInString(action.Text)

		return action.Point == nil && action.Code == "" && unicode.IsPrint(character) &&
			size != 0 && size == len(action.Text) && utf8.ValidString(action.Text)
	case "key":
		if action.Point != nil || action.Text != "" {
			return false
		}

		switch action.Code {
		case "Backspace", "Tab", "Enter", "Escape", "Space", "Home", "End", "ArrowLeft", "ArrowUp", "ArrowRight", "ArrowDown", "Delete":
			return true
		}
	case "move", "click":
		const limit = 65535
		point := action.Point

		return action.Code == "" && action.Text == "" && point != nil && point.X != nil && point.Y != nil &&
			*point.X >= 0 && *point.X <= limit && *point.Y >= 0 && *point.Y <= limit
	}

	return false
}

const (
	signInInputLimit  = 512
	signInInputHeader = 2
)

// Write は照合済みの通信路に、検査済みの操作を1件書き込む。
func Write(dst io.Writer, action Action) error {
	if !action.Valid() {
		return os.ErrInvalid
	}

	buf, err := json.Marshal(action)
	if err != nil {
		return os.ErrInvalid
	}

	defer clear(buf)

	length := len(buf)
	if length > signInInputLimit {
		return os.ErrInvalid
	}

	packet := binary.BigEndian.AppendUint16(make([]byte, 0, signInInputHeader+length), uint16(length))
	packet = append(packet, buf...)
	defer clear(packet)

	count, err := dst.Write(packet)
	if err != nil {
		return err
	}

	if count != len(packet) {
		return io.ErrShortWrite
	}

	return nil
}

// Read はサイズと操作の範囲を確認して、操作を1件取り出す。
func Read(src io.Reader) (Action, error) {
	var header [signInInputHeader]byte
	if _, err := io.ReadFull(src, header[:]); err != nil {
		return Action{}, err
	}

	size := binary.BigEndian.Uint16(header[:])
	if size == 0 || size > signInInputLimit {
		return Action{}, os.ErrInvalid
	}

	var payload [signInInputLimit]byte
	defer clear(payload[:])

	if _, err := io.ReadFull(src, payload[:size]); err != nil {
		return Action{}, err
	}

	if !utf8.Valid(payload[:size]) {
		return Action{}, os.ErrInvalid
	}

	decoder := json.NewDecoder(bytes.NewReader(payload[:size]))
	decoder.DisallowUnknownFields()
	var action Action

	var extra json.RawMessage
	if decoder.Decode(&action) != nil || !errors.Is(decoder.Decode(&extra), io.EOF) || !action.Valid() {
		return Action{}, os.ErrInvalid
	}

	return action, nil
}
