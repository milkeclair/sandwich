package input

import (
	"bytes"
	"errors"
	"os"
	"testing"
)

func TestPhysicalSignInActionRoundTrip(t *testing.T) {
	var wire bytes.Buffer
	want := SignInAction{Kind: "text", Text: "@"}
	if err := WriteSignInAction(&wire, want); err != nil {
		t.Fatal(err)
	}
	got, err := ReadSignInAction(&wire)
	if err != nil || got != want || wire.Len() != 0 {
		t.Fatal("サインインの文字入力を1件として受け取れなかった", err)
	}
}

func TestPhysicalSignInRejectsUnboundedActions(t *testing.T) {
	var origin, outside int32 = 0, 65536
	for _, action := range []SignInAction{
		{Kind: "key", Code: "ControlLeft"},
		{Kind: "key", Code: "AltLeft"},
		{Kind: "key", Code: "MetaLeft"},
		{Kind: "key", Code: "CtrlAltDelete"},
		{Kind: "text", Text: "ab"},
		{Kind: "text", Text: "\n"},
		{Kind: "click", Point: &SignInPoint{X: &origin}},
		{Kind: "move", Point: &SignInPoint{X: &origin, Y: &outside}},
	} {
		var wire bytes.Buffer
		if err := WriteSignInAction(&wire, action); !errors.Is(err, os.ErrInvalid) || wire.Len() != 0 {
			t.Fatal("サインイン画面の範囲外の操作を送信した", action.Kind, err)
		}
	}
}

func TestPhysicalSignInRejectsInvalidWireAction(t *testing.T) {
	packet := []byte{2, 1}
	if _, err := ReadSignInAction(bytes.NewReader(packet)); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("入力サイズの上限を適用しなかった", err)
	}
	data := []byte(`{"kind":"key","code":"Enter","down":true}`)
	packet = append([]byte{0, byte(len(data))}, data...)
	if _, err := ReadSignInAction(bytes.NewReader(packet)); !errors.Is(err, os.ErrInvalid) {
		t.Fatal("操作の押下状態を別に指定できた", err)
	}
}
