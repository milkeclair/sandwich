// Package clipboard は通常の画面共有に限って、新しくコピーしたテキストを受け渡す。
package clipboard

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"unicode/utf8"
)

const limit = 8 << 10

type Port interface {
	Text() (string, bool)
	SetText(string) bool
}

type Mirror struct {
	port  Port
	last  [sha256.Size]byte
	ready bool
}

// 接続前の値は送らず、比較に使うダイジェストだけを保持する。
func Start(port Port) *Mirror {
	m := &Mirror{port: port}
	m.Changes()

	return m
}

func valid(value string) bool {
	return value != "" && len(value) <= limit && utf8.ValidString(value) && !strings.ContainsRune(value, 0)
}

func (m *Mirror) Changes() string {
	text, ok := m.port.Text()
	if !ok {
		return ""
	}

	sum := sha256.Sum256([]byte(text))
	changed := m.ready && sum != m.last
	m.ready, m.last = true, sum

	if !changed || !valid(text) {
		return ""
	}

	return base64.StdEncoding.EncodeToString([]byte(text))
}

func (m *Mirror) Receive(encoded string) bool {
	if len(encoded) > base64.StdEncoding.EncodedLen(limit) {
		return false
	}

	raw, err := base64.StdEncoding.Strict().DecodeString(encoded)
	if err != nil || !valid(string(raw)) {
		return false
	}

	sum := sha256.Sum256(raw)
	if m.ready && m.last == sum {
		return true
	}

	if !m.port.SetText(string(raw)) {
		return false
	}

	m.ready, m.last = true, sum

	return true
}
