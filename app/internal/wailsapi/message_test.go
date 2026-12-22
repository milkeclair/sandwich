package wailsapi

import (
	"encoding/json"
	"testing"
)

func TestDeviceRequest(t *testing.T) {
	const raw = `{"seq":8,"action":"sign","challenge":"sample"}`

	var req request
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		t.Fatal(err)
	}

	if req.Seq != 8 || req.Action != "sign" || req.Challenge != "sample" {
		t.Fatal("操作情報を読み取れません")
	}
}

func TestEmptyReply(t *testing.T) {
	raw, err := json.Marshal(result{Seq: 8})
	if err != nil {
		t.Fatal(err)
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"seq", "failed", "proof", "ready", "compare", "code", "commitment", "signature", "automatic", "self", "devices", "known"} {
		if _, ok := fields[name]; !ok {
			t.Errorf("必須項目 %s がありません", name)
		}
	}

	if len(fields) != 12 {
		t.Fatalf("未設定の項目を送信しました: %s", raw)
	}
}
