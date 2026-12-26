package host

import (
	"context"
	"encoding/json"
	"sync/atomic"

	"github.com/pion/webrtc/v4"
)

type incomingControl struct {
	queue   chan command
	stop    func()
	cancel  context.CancelCauseFunc
	enabled atomic.Bool
}

func (commands *incomingControl) receive(msg webrtc.DataChannelMessage) {
	var cmd command
	if !msg.IsString || len(msg.Data) > 512 || json.Unmarshal(msg.Data, &cmd) != nil {
		commands.cancel(nil)

		return
	}

	if cmd.Kind == "stop" {
		commands.stop()

		if cmd.Expired {
			commands.cancel(errLease)
		} else {
			commands.cancel(nil)
		}

		return
	}

	if !commands.enabled.Load() {
		return
	}

	select {
	case commands.queue <- cmd:
	default:
		commands.cancel(nil)
	}
}
