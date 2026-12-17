package session

import (
	"os"
	"testing"
)

func TestOffer(t *testing.T) {
	// 署名は受信端末が別途検証する。ここでは仲介先と共通の形式と順序だけを扱う。
	offer, err := os.ReadFile("../../../../protocol/offer.json")
	if err != nil {
		t.Fatal(err)
	}
	viewer := New(false)
	if !viewer.Receive([]byte(`{"type":"challenge"}`)) || !viewer.Send(`{"type":"proof"}`) || !viewer.Receive([]byte(`{"type":"owner"}`)) {
		t.Fatal("相手の確認に失敗")
	}
	if !viewer.Receive(offer) {
		t.Fatal("仲介されたオファーを受理できない")
	}
}
