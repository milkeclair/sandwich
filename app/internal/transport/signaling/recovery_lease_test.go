package signaling

import (
	"context"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

func TestRecoveryWithdrawal(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	flow := hostFlow(t)
	if !flow.Send(recoveryOffer) || !flow.Receive([]byte(`{"type":"answer"}`)) {
		t.Fatal("応答を確認できません")
	}

	withdrawn := make(chan struct{})
	desktop := checkedLink(t, func(context.Context, pairing.Device) (bool, error) {
		select {
		case <-withdrawn:
			return false, nil
		default:
			return true, nil
		}
	})
	socket := recoverySocket(t, func(conn *websocket.Conn) {
		select {
		case <-withdrawn:
		case <-ctx.Done():
			return
		}

		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"lease"}`))
		_ = conn.Close(websocket.StatusNormalClosure, "ended")
	})
	stopped := false

	recovery := Recovery{Serve: func(run context.Context, _ *peer.Link) {
		close(withdrawn)
		<-run.Done()
		stopped = true
	}}
	if reason := recovery.serve(ctx, desktop, leaseStream{socket: socket, flow: flow}); reason != "approval_required" || !stopped {
		t.Fatal("許可撤回後の通知で復旧を終了できません", reason)
	}
}
