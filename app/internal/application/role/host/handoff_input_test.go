package host

import (
	"testing"

	"github.com/pion/webrtc/v4"
)

func TestHandoffInput(t *testing.T) {
	controls := &incomingControl{queue: make(chan command, 1)}
	click := webrtc.DataChannelMessage{IsString: true, Data: []byte(`{"kind":"button"}`)}
	controls.receive(click)

	if len(controls.queue) != 0 {
		t.Fatal("引き継ぎ前に届いた入力を保存しました")
	}

	controls.enabled.Store(true)
	controls.receive(click)

	if len(controls.queue) != 1 {
		t.Fatal("引き継ぎ後に届いた入力を受け付けませんでした")
	}
}
