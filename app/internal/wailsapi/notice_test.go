package wailsapi

import "testing"

func TestDeniedNotice(t *testing.T) {
	host, _ := grantHost(t)
	req := selection{Seq: 2, Action: "recovery-list"}
	reply := grantRequest(t, grantCase{host: host, selection: req, allowed: false})

	if !reply.Failed || reply.Notice != "" {
		t.Fatal("許可されていない要求に設定の情報を返しました")
	}
}

func TestSaveNotice(t *testing.T) {
	host, req := grantHost(t)
	reply := grantRequest(t, grantCase{host: host, selection: req, allowed: true})

	if reply.Failed || reply.Notice != "" {
		t.Fatal("設定の確認結果が許可の保存に影響しました")
	}
}
