package signininput

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

func TestPhysicalSignInActionRoundTrip(t *testing.T) {
	var wire bytes.Buffer

	want := Action{Kind: "text", Text: "@"}
	if err := Write(&wire, want); err != nil {
		t.Fatal(err)
	}

	got, err := Read(&wire)
	if err != nil || got != want || wire.Len() != 0 {
		t.Fatal("サインインの文字入力を1件として受け取れなかった", err)
	}
}

func TestPhysicalSignInRejectsUnboundedActions(t *testing.T) {
	var origin, outside int32 = 0, 65536
	for _, action := range []Action{
		{Kind: "key", Code: "ControlLeft"},
		{Kind: "key", Code: "AltLeft"},
		{Kind: "key", Code: "MetaLeft"},
		{Kind: "key", Code: "CtrlAltDelete"},
		{Kind: "text", Text: ""},
		{Kind: "text", Text: "ab"},
		{Kind: "text", Text: "\n"},
		{Kind: "click", Point: &Point{X: &origin}},
		{Kind: "move", Point: &Point{X: &origin, Y: &outside}},
	} {
		var wire bytes.Buffer
		if err := Write(&wire, action); !errors.Is(err, os.ErrInvalid) || wire.Len() != 0 {
			t.Fatal("サインイン画面の範囲外の操作を送信した", action.Kind, err)
		}
	}
}

func TestPhysicalSignInRejectsInvalidWireAction(t *testing.T) {
	packet := []byte{2, 1}
	if _, err := Read(bytes.NewReader(packet)); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("入力サイズの上限を適用しなかった", err)
	}

	data := []byte(`{"kind":"key","code":"Enter","down":true}`)

	packet = append([]byte{0, byte(len(data))}, data...)
	if _, err := Read(bytes.NewReader(packet)); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("操作の押下状態を別に指定できた", err)
	}
}
