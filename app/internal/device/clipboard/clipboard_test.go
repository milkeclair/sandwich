package clipboard

import (
	"encoding/base64"
	"strings"
	"testing"
)

type local struct{ value string }

func (l *local) Text() (string, bool) { return l.value, true }

func (l *local) SetText(text string) bool { l.value = text; return true }

func TestInitial(t *testing.T) {
	m := Start(&local{value: "接続前"})
	if m.Changes() != "" {
		t.Fatal("接続前のテキストを送信")
	}
}

func TestBothWays(t *testing.T) {
	left, right := new(local), new(local)
	sender, receiver := Start(left), Start(right)

	left.value = "テスト@\n日本語"
	if !receiver.Receive(sender.Changes()) || right.value != left.value {
		t.Fatal("受信側に届かない")
	}

	right.value = "返信"
	if !sender.Receive(receiver.Changes()) || left.value != "返信" {
		t.Fatal("操作側に届かない")
	}
}

func TestNoEcho(t *testing.T) {
	m := Start(new(local))
	m.Receive(base64.StdEncoding.EncodeToString([]byte("sample")))

	if m.Changes() != "" {
		t.Fatal("相手から受け取った値を再送")
	}
}

func TestOversize(t *testing.T) {
	m := Start(new(local))
	if m.Receive(base64.StdEncoding.EncodeToString([]byte(strings.Repeat("a", limit+1)))) {
		t.Fatal("上限超過")
	}
}

func TestInvalid(t *testing.T) {
	m := Start(new(local))
	if m.Receive("AA==") {
		t.Fatal("NULを受理")
	}
}
