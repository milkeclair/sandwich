package signaling

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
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
		return reasonInvalid
	}

	defer desktop.Close()

	if offer.Type != offerType || offer.Local != local || peer.OfferPurpose(offer.SDP) != desktop.Purpose() || offer.Signature == "" {
		return reasonInvalid
	}

	payload, err := json.Marshal(map[string]string{typeField: offerType, sdpField: offer.SDP, signatureField: offer.Signature})
	if err != nil || len(payload) > messageLimit || !flow.Send(string(payload)) {
		return reasonInvalid
	}

	if socket.Write(ctx, websocket.MessageText, payload) != nil {
		return reasonFailed
	}

	raw, reason := readRecovery(ctx, socket, flow, dialTimeout)
	if reason != "" {
		return reason
	}

	var msg Incoming
	if json.Unmarshal(raw, &msg) != nil || msg.Type != answerType {
		return reasonInvalid
	}

	answer := authentication.Description{Type: answerType, Local: offer.Remote, Remote: local, SDP: msg.SDP, Signature: msg.Signature}
	if desktop.Accept(ctx, answer) != nil || ctx.Err() != nil {
		return reasonInvalid
	}

	return r.serve(ctx, desktop, socket, flow)
}

func readRecovery(ctx context.Context, socket *websocket.Conn, flow *session.Exchange, timeout time.Duration) ([]byte, string) {
	wait, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	kind, payload, err := socket.Read(wait)
	if err != nil {
		return nil, closeReason(err)
	}

	if kind != websocket.MessageText || wait.Err() != nil || !flow.Receive(payload) {
		return nil, reasonInvalid
	}

	return payload, ""
}

// OS側の終了でも仲介側の失効でも、次の受付より先に中継と読み取りを終了する。
func (r *Recovery) serve(ctx context.Context, desktop *peer.Link, socket *websocket.Conn, flow *session.Exchange) string {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() { cancel(); desktop.Close(); workers.Wait() }()
	workers.Go(func() {
		defer cancel()
		r.Serve(ctx, desktop)
	})
	notices := make(chan string)
	workers.Go(func() { readLeases(ctx, socket, flow, notices) })

	// 仲介先に通知されないローカルの許可撤回は、通知が途切れても検出する。
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return reasonFailed
		case reason := <-notices:
			if reason != "" {
				return reason
			}
		case <-ticker.C:
		}

		if desktop.Recheck(ctx) != nil {
			return reasonApproval
		}
	}
}

func readLeases(ctx context.Context, socket *websocket.Conn, flow *session.Exchange, notices chan<- string) {
	for {
		payload, reason := readRecovery(ctx, socket, flow, session.LeaseDuration)
		if reason == "" && !session.IsLease(payload) {
			reason = reasonInvalid
		}

		select {
		case <-ctx.Done():
			return
		case notices <- reason:
		}

		if reason != "" {
			return
		}
	}
}
