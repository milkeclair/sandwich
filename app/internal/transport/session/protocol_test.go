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

	viewer := introducedViewer(t)
	exchangeKeys(t, peers{host: requested(t), viewer: viewer})

	if !viewer.Receive(offer) {
		t.Fatal("仲介されたオファーを受理できない")
	}
}

func introducedViewer(t *testing.T) *Exchange {
	t.Helper()

	viewer := New(false)
	if !viewer.Receive([]byte(`{"type":"challenge"}`)) || !viewer.Send(`{"type":"proof"}`) || !viewer.Receive([]byte(`{"type":"owner"}`)) {
		t.Fatal("相手の確認に失敗")
	}

	return viewer
}

func TestMissingType(t *testing.T) {
	fixture, err := os.ReadFile("../../../../protocol/fixtures/missing.json")
	if err != nil {
		t.Fatal(err)
	}

	if introducedViewer(t).Receive(fixture) {
		t.Fatal("種別のないメッセージを受理した")
	}
}

func TestNumericType(t *testing.T) {
	fixture, err := os.ReadFile("../../../../protocol/fixtures/number.json")
	if err != nil {
		t.Fatal(err)
	}

	if introducedViewer(t).Receive(fixture) {
		t.Fatal("数値の種別を受理した")
	}
}

func TestUnknownType(t *testing.T) {
	fixture, err := os.ReadFile("../../../../protocol/fixtures/unknown.json")
	if err != nil {
		t.Fatal(err)
	}

	if introducedViewer(t).Receive(fixture) {
		t.Fatal("未定義の種別を受理した")
	}
}
