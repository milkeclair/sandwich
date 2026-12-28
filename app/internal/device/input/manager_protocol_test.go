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

const sampleAdministrativeKey = `{"kind":"key","code":"KeyA","target":{"window":42,"pid":9}}` + "\n"

func TestManagerReadsScopedActions(t *testing.T) {
	for _, raw := range []string{
		`{"kind":"keepalive"}`,
		`{"target":{"window":42,"pid":9},"kind":"click","code":"left","point":{"x":10,"y":20}}`,
		`{"target":{"window":42,"pid":9},"kind":"key","code":"Tab"}`,
		`{"target":{"window":42,"pid":9},"kind":"text","text":"設定🧪"}`,
		`{"target":{"window":42,"pid":9},"kind":"wheel","scroll":-120}`,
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
		`{"kind":"key","code":"KeyA"}`,
		`{"kind":"key","code":"KeyA","target":{"window":0,"pid":9}}`,
		`{"kind":"key","code":"KeyA","target":{"window":42,"pid":0}}`,
		`{"kind":"keepalive","target":{"window":42,"pid":9}}`,
		`{"target":{"window":42,"pid":9},"kind":"key","code":"MetaLeft"}`,
		`{"target":{"window":42,"pid":9},"kind":"text","text":"a\nb"}`,
		`{"target":{"window":42,"pid":9},"kind":"text","text":"` + strings.Repeat("a", 33) + `"}`,
		`{"target":{"window":42,"pid":9},"kind":"key","code":"KeyZ","down":true}`,
		`{"target":{"window":42,"pid":9},"kind":"click","code":"left","point":{"x":10}}`,
		`{"target":{"window":42,"pid":9},"kind":"click","code":"middle","point":{"x":10,"y":10}}`,
		`{"target":{"window":42,"pid":9},"kind":"wheel","scroll":120,"point":{"x":10,"y":10}}`,
		`{"target":{"window":42,"pid":9},"kind":"move","point":{"x":10,"y":10},"window":42}`,
		`{"kind":"keepalive"}{}`,
		`{"kind":"keepalive"}]`,
		`{"target":{"window":42,"pid":9},"kind":"key","code":"` + strings.Repeat("a", 512) + `"}`,
	} {
		reader := bufio.NewReaderSize(strings.NewReader(raw+"\n"), 512)
		if _, err := readManagerAction(reader); err == nil {
			t.Fatal("範囲外の操作を受け付けた")
		}
	}
}

func TestManagerStopsOnRevocation(t *testing.T) {
	channel := &testManagerChannel{Reader: strings.NewReader(beginAdministrative + sampleAdministrativeKey)}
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
	channel := &testManagerChannel{Reader: strings.NewReader(sampleAdministrativeKey)}

	err := serveManager(t.Context(), channel, managerSession{
		approved: func() bool { return true },
		apply: func(managerAction) bool {
			t.Error("共有開始前に入力を受け付けた")

			return false
		},
		started: func(string) { t.Error("未承認の共有IDを通知した") },
	})
	if !errors.Is(err, os.ErrPermission) || !channel.closed {
		t.Fatal("開始前の入力を拒否しなかった", err)
	}

	if time.Until(channel.deadline) <= inputTimeout {
		t.Fatal("共有開始を待つ時間が短すぎる")
	}
}

func TestManagerRejectsSecondShare(t *testing.T) {
	var shares []string
	channel := &testManagerChannel{Reader: strings.NewReader(beginAdministrative + beginAdministrative)}

	err := serveManager(t.Context(), channel, managerSession{
		approved: func() bool { return true },
		apply: func(managerAction) bool {
			t.Error("同じチャネルで別の共有を開始した")

			return false
		},
		started: func(share string) { shares = append(shares, share) },
	})
	if !errors.Is(err, os.ErrPermission) || !channel.closed {
		t.Fatal("チャネルの再利用を拒否しなかった", err)
	}

	if len(shares) != 1 || shares[0] != "12345678-1234-1234-1234-123456789012" {
		t.Fatalf("最初に承認した共有IDだけを通知する: %v", shares)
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

func TestReopenedManagerRequiresOriginalShare(t *testing.T) {
	channel := &testManagerChannel{Reader: strings.NewReader(beginAdministrative + sampleAdministrativeKey)}

	err := serveManager(t.Context(), channel, managerSession{
		share:    "12345678-1234-1234-1234-123456789013",
		approved: func() bool { return true },
		apply:    func(managerAction) bool { t.Error("別の共有で入力した"); return false },
		started:  func(string) { t.Error("別の共有を開始できた") },
	})
	if !errors.Is(err, os.ErrPermission) || !channel.closed {
		t.Fatal("再開時の共有IDを照合しなかった", err)
	}
}
