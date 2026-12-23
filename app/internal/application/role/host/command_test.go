package host

import (
	"encoding/json"
	"testing"
)

func TestControlCoordinates(t *testing.T) {
	var cmd command
	if err := json.Unmarshal([]byte(`{"kind":"button","screen":2,"generation":3,"x":15,"y":11,"code":"left","down":true}`), &cmd); err != nil {
		t.Fatal(err)
	}

	want := command{Kind: "button", Screen: 2, Generation: 3, X: 15, Y: 11, Code: "left", Down: true}
	if cmd != want {
		t.Fatalf("操作対象と押下情報が一致しない %+v", cmd)
	}
}

func TestStopExpired(t *testing.T) {
	var cmd command
	if err := json.Unmarshal([]byte(`{"kind":"stop","expired":true}`), &cmd); err != nil {
		t.Fatal(err)
	}

	if !cmd.Expired {
		t.Fatal("期限切れの通知を通常の切断として受信した")
	}
}
