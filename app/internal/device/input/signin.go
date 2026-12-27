package input

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"unicode/utf8"
)

// SignInAction はサインイン画面の単発の操作。座標は表示中の画面を基準にする。
type SignInAction struct {
	Kind  string
	Code  string       `json:",omitempty"`
	Text  string       `json:",omitempty"`
	Point *SignInPoint `json:",omitempty"`
}

// SignInPoint は両軸の値が必須の正規化座標。
type SignInPoint struct{ X, Y *int32 }

func (action SignInAction) valid() bool {
	switch action.Kind {
	case "text":
		return action.Point == nil && action.Code == "" && managerText(action.Text) && utf8.RuneCountInString(action.Text) == 1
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

const signInInputLimit = 512

// WriteSignInAction は照合済みの通信路に、検査済みの操作を1件書き込む。
func WriteSignInAction(dst io.Writer, action SignInAction) error {
	if !action.valid() {
		return os.ErrInvalid
	}
	buf, err := json.Marshal(action)
	if err != nil || len(buf) > signInInputLimit {
		return os.ErrInvalid
	}
	packet := binary.BigEndian.AppendUint16(make([]byte, 0, 2+len(buf)), uint16(len(buf)))
	packet = append(packet, buf...)
	defer clear(buf)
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

// ReadSignInAction はサイズと操作の範囲を確認して、操作を1件取り出す。
func ReadSignInAction(src io.Reader) (SignInAction, error) {
	var header [2]byte
	if _, err := io.ReadFull(src, header[:]); err != nil {
		return SignInAction{}, err
	}
	size := binary.BigEndian.Uint16(header[:])
	if size == 0 || size > signInInputLimit {
		return SignInAction{}, os.ErrInvalid
	}
	var payload [signInInputLimit]byte
	defer clear(payload[:])
	if _, err := io.ReadFull(src, payload[:size]); err != nil {
		return SignInAction{}, err
	}
	if !utf8.Valid(payload[:size]) {
		return SignInAction{}, os.ErrInvalid
	}
	decoder := json.NewDecoder(bytes.NewReader(payload[:size]))
	decoder.DisallowUnknownFields()
	var action SignInAction
	var extra json.RawMessage
	if decoder.Decode(&action) != nil || !errors.Is(decoder.Decode(&extra), io.EOF) || !action.valid() {
		return SignInAction{}, os.ErrInvalid
	}
	return action, nil
}
