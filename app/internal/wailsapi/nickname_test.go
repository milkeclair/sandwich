package wailsapi

import (
	"crypto/ed25519"
	"encoding/json"
	"testing"
)

const nicknameBusy = false

func TestNicknameRestart(t *testing.T) {
	_, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}

	profile := identitySource{dir: t.TempDir(), root: key}
	first := openIdentity(t, profile)
	first.Handle(`{"seq":1,"action":"nickname","nickname":"  書斎のPC  "}`, nicknameBusy)
	first.Close()
	reopened := openIdentity(t, profile)
	raw, _ := reopened.Handle(`{"seq":2,"action":"nickname"}`, nicknameBusy)

	var reply struct {
		Nickname string
		Failed   bool
	}
	if json.Unmarshal([]byte(raw), &reply) != nil || reply.Failed || reply.Nickname != "書斎のPC" {
		t.Fatalf("再起動後の端末名は%q、取得失敗=%t", reply.Nickname, reply.Failed)
	}
}

func TestViewerNickname(t *testing.T) {
	devices := registeredReceiver(t)
	devices.Handle(`{"action":"nickname","nickname":"ノートPC"}`, nicknameBusy)
	req := request{Action: "sign", Challenge: "viewer/ABCD-EFGH-JKMN/" + sampleNonce}

	var reply result
	if err := devices.dispatch(t.Context(), operation{req: req, reply: &reply}); err != nil || reply.Nickname != "ノートPC" {
		t.Fatal("発信時に保存した端末名がない", err)
	}
}

func TestClearNickname(t *testing.T) {
	devices := registeredReceiver(t)
	devices.Handle(`{"action":"nickname","nickname":"PC"}`, nicknameBusy)
	devices.Handle(`{"action":"nickname","nickname":""}`, nicknameBusy)

	if name, err := devices.Nickname(t.Context()); err != nil || name != "" {
		t.Fatal("端末名を消せない", err)
	}
}

func TestInvalidNickname(t *testing.T) {
	devices := registeredReceiver(t)
	devices.Handle(`{"action":"nickname","nickname":"前の名前"}`, nicknameBusy)
	devices.Handle(`{"action":"nickname","nickname":"改\n行"}`, nicknameBusy)

	if name, err := devices.Nickname(t.Context()); err != nil || name != "前の名前" {
		t.Fatal("無効な入力で変更された", err)
	}
}
