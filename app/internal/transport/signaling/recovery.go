package signaling

import (
	"context"
	"encoding/json"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/application/session"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

// Recovery は登録済み端末による起動時の受付専用。通常共有と同時に設定しない。
type Recovery struct {
	Offer func(context.Context, string) (*peer.Link, authentication.Description, error)
	Serve func(context.Context, *peer.Link)
}

func (c *Client) canRecover(link *connection) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return link.host && link.receiver != nil && link.startup != nil && c.startup == link.startup &&
		c.active == link && !c.paused && c.Start == nil && c.Recovery.Offer != nil && c.Recovery.Serve != nil
}

func (r *Recovery) receive(ctx context.Context, local string, socket *websocket.Conn, flow *session.Exchange) string {
	desktop, offer, err := r.Offer(ctx, local)
	if err != nil || desktop == nil {
		return "invalid"
	}
	defer desktop.Close()
	if offer.Type != "offer" || offer.Local != local || peer.OfferPurpose(offer.SDP) != desktop.Purpose() || offer.Signature == "" {
		return "invalid"
	}
	data, err := json.Marshal(map[string]string{"type": "offer", "sdp": offer.SDP, "signature": offer.Signature})
	if err != nil || len(data) > messageLimit || !flow.Send(string(data)) {
		return "invalid"
	}
	if socket.Write(ctx, websocket.MessageText, data) != nil {
		return "failed"
	}
	raw, reason := readRecovery(ctx, socket, flow, dialTimeout)
	if reason != "" {
		return reason
	}
	var msg Incoming
	if json.Unmarshal(raw, &msg) != nil || msg.Type != "answer" {
		return "invalid"
	}
	answer := authentication.Description{Type: "answer", Local: offer.Remote, Remote: local, SDP: msg.SDP, Signature: msg.Signature}
	if desktop.Accept(ctx, answer) != nil || ctx.Err() != nil {
		return "invalid"
	}
	return r.serve(ctx, desktop, socket, flow)
}

func readRecovery(ctx context.Context, socket *websocket.Conn, flow *session.Exchange, timeout time.Duration) ([]byte, string) {
	wait, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	kind, data, err := socket.Read(wait)
	if err != nil {
		return nil, closeReason(err)
	}
	if kind != websocket.MessageText || wait.Err() != nil || !flow.Receive(data) {
		return nil, "invalid"
	}
	return data, ""
}

// OS側の終了でも仲介側の失効でも、次の受付より先に両方の待機を終了する。
func (r *Recovery) serve(ctx context.Context, desktop *peer.Link, socket *websocket.Conn, flow *session.Exchange) string {
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	defer func() { cancel(); desktop.Close(); <-done }()
	go func() {
		defer close(done)
		defer cancel()
		r.Serve(ctx, desktop)
	}()
	for {
		data, reason := readRecovery(ctx, socket, flow, session.LeaseDuration)
		if reason != "" {
			return reason
		}
		if !session.IsLease(data) {
			return "invalid"
		}
		// 仲介先は端末内で取り消された自動許可を把握できない。
		if desktop.Recheck(ctx) != nil {
			return "approval_required"
		}
	}
}
