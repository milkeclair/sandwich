//go:build cgo && windows

package wailsapi

import (
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

func TestLocalNotice(t *testing.T) {
	host, _ := grantHost(t)
	req := selection{Seq: 2, Action: "recovery-list"}
	reply := grantRequest(t, grantCase{host: host, selection: req, allowed: true})

	if reply.Failed {
		t.Fatal("復旧許可を取得できません")
	}

	want := ""
	if err := rdphost.Check(); err != nil {
		want = err.Error() + "。"
	}

	if reply.Notice != want {
		t.Fatal("受付時と設定画面でOSの判定が一致しません", reply.Notice)
	}
}
