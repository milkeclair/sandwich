//go:build cgo && windows

package wailsapi

import (
	"encoding/json"
	"testing"

	"github.com/milkeclair/sandwich/app/internal/device/rdphost"
)

func TestLocalNotice(t *testing.T) {
	host, _ := grantHost(t)
	var reply grantReply
	raw := host.Grants(`{"seq":2,"action":"recovery-list"}`, true)

	if err := json.Unmarshal([]byte(raw), &reply); err != nil || reply.Failed {
		t.Fatal("復旧許可を取得できません", err)
	}

	want := ""
	if err := rdphost.Check(); err != nil {
		want = err.Error() + "。"
	}

	if reply.Notice != want {
		t.Fatal("受付時と設定画面でOSの判定が一致しません", reply.Notice)
	}
}
