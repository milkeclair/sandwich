package input

import (
	"bufio"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

const beginAdministrative = `{"kind":"begin","share":"12345678-1234-1234-1234-123456789012"}` + "\n"

func TestManagerReadsScopedActions(t *testing.T) {
	for _, raw := range []string{
		`{"kind":"keepalive"}`,
		`{"kind":"click","code":"left","point":{"x":10,"y":20}}`,
		`{"kind":"key","code":"Tab"}`,
		`{"kind":"text","text":"設定🧪"}`,
		`{"kind":"wheel","scroll":-120}`,
	} {
		reader := bufio.NewReaderSize(strings.NewReader(raw+"\n"), 512)
		if _, err := readManagerAction(reader); err != nil {
			t.Fatalf("画面操作を拒否した: %s: %v", raw, err)
		}
	}
}

func TestManagerRejectsOtherOperations(t *testing.T) {
	for _, raw := range []string{
		`{"kind":"allow"}`,
		`{"kind":"key","code":"MetaLeft"}`,
		`{"kind":"text","text":"a\nb"}`,
		`{"kind":"text","text":"` + strings.Repeat("a", 33) + `"}`,
		`{"kind":"key","code":"KeyZ","down":true}`,
		`{"kind":"click","code":"left","point":{"x":10}}`,
		`{"kind":"click","code":"middle","point":{"x":10,"y":10}}`,
		`{"kind":"wheel","scroll":120,"point":{"x":10,"y":10}}`,
		`{"kind":"move","point":{"x":10,"y":10},"window":42}`,
		`{"kind":"keepalive"}{}`,
		`{"kind":"keepalive"}]`,
		`{"kind":"key","code":"` + strings.Repeat("a", 512) + `"}`,
	} {
		reader := bufio.NewReaderSize(strings.NewReader(raw+"\n"), 512)
		if _, err := readManagerAction(reader); err == nil {
			t.Fatal("範囲外の操作を受け付けた")
		}
	}
}

func TestManagerStopsOnRevocation(t *testing.T) {
	channel := &testManagerChannel{Reader: strings.NewReader(beginAdministrative + "{\"kind\":\"key\",\"code\":\"KeyA\"}\n")}
	checks := 0
	err := serveManager(t.Context(), channel, managerSession{
		approved: func() bool {
			checks++
			return checks < 4
		},
		apply: func(managerAction) bool {
			t.Error("許可の撤回後に入力した")
			return false
		},
	})
	if !errors.Is(err, os.ErrPermission) || !channel.closed || channel.deadline.IsZero() {
		t.Fatal("許可の撤回時に操作チャネルを停止しなかった", err)
	}
}

func TestManagerDropsInputBeforeShare(t *testing.T) {
	channel := &testManagerChannel{Reader: strings.NewReader("{\"kind\":\"key\",\"code\":\"KeyA\"}\n")}
	err := serveManager(t.Context(), channel, managerSession{
		approved: func() bool { return true },
		apply: func(managerAction) bool {
			t.Error("共有開始前に入力を受け付けた")
			return false
		},
	})
	if !errors.Is(err, os.ErrPermission) || !channel.closed {
		t.Fatal("開始前の入力を拒否しなかった", err)
	}
	if time.Until(channel.deadline) <= inputTimeout {
		t.Fatal("共有開始を待つ時間が短すぎる")
	}
}

func TestManagerRejectsSecondShare(t *testing.T) {
	channel := &testManagerChannel{Reader: strings.NewReader(beginAdministrative + beginAdministrative)}
	err := serveManager(t.Context(), channel, managerSession{
		approved: func() bool { return true },
		apply: func(managerAction) bool {
			t.Error("同じチャネルで別の共有を開始した")
			return false
		},
	})
	if !errors.Is(err, os.ErrPermission) || !channel.closed {
		t.Fatal("チャネルの再利用を拒否しなかった", err)
	}
}

type testManagerChannel struct {
	*strings.Reader
	closed   bool
	deadline time.Time
}

func (channel *testManagerChannel) Close() error {
	channel.closed = true
	return nil
}

func (channel *testManagerChannel) SetDeadline(deadline time.Time) error {
	channel.deadline = deadline
	return nil
}
