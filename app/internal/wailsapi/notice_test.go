package wailsapi

import (
	"encoding/json"
	"testing"
)

func TestDeniedNotice(t *testing.T) {
	host, _ := grantHost(t)
	var reply grantReply
	raw := host.Grants(`{"seq":2,"action":"recovery-list"}`, false)

	if err := json.Unmarshal([]byte(raw), &reply); err != nil || !reply.Failed || reply.Notice != "" {
		t.Fatal("許可されていない要求に設定の情報を返しました", err)
	}
}

func TestSaveNotice(t *testing.T) {
	host, req := grantHost(t)

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}

	var reply grantReply
	if err := json.Unmarshal([]byte(host.Grants(string(raw), true)), &reply); err != nil || reply.Failed || reply.Notice != "" {
		t.Fatal("設定の確認結果が許可の保存に影響しました", err)
	}
}
