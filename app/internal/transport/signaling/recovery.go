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

// Recovery は復旧を許可した端末をOS標準サービスにつなぐ。
type Recovery struct {
	Offer    func(context.Context, string) (*peer.Link, authentication.Description, error)
	Serve    func(context.Context, *peer.Link)
	Eligible func(context.Context, string) bool
}

func (c *Client) canRecover(link *connection, recovery *Recovery) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	standby := c.Start == nil && recovery == c.Recovery
	automatic := c.Start != nil && recovery == c.AutomaticRDP

	return recovery != nil && recovery.Offer != nil && recovery.Serve != nil && (standby || automatic) &&
		link.host && link.receiver != nil && link.startup != nil && c.startup == link.startup &&
		c.active == link && !c.paused
}

func (c *Client) recoveryFor(ctx context.Context, request packet) *Recovery {
	if c.Recovery != nil {
		return c.Recovery
	}

	rdp := c.AutomaticRDP
	if !c.canRecover(request.link, rdp) || rdp.Eligible == nil {
		return nil
	}

	var checked confirmation
	if json.Unmarshal(request.payload, &checked) != nil || !checked.RDP || !rdp.Eligible(ctx, request.link.nonce) {
		return nil
	}

	return rdp
}

type leaseStream struct {
	socket *websocket.Conn
	flow   *session.Exchange
}
type recoveryRequest struct {
	leaseStream
	local string
}

func (r *Recovery) receive(ctx context.Context, request recoveryRequest) string {
	local := request.local

	desktop, offer, err := r.Offer(ctx, local)
	if err != nil || desktop == nil {
		return reasonInvalid
	}

	defer desktop.Close()

	if offer.Type != offerType || offer.Local != local || peer.OfferPurpose(offer.SDP) != desktop.Purpose() || offer.Signature == "" {
		return reasonInvalid
	}

	payload, err := json.Marshal(map[string]string{typeField: offerType, sdpField: offer.SDP, signatureField: offer.Signature})
	if err != nil || len(payload) > messageLimit || !request.flow.Send(string(payload)) {
		return reasonInvalid
	}

	if request.socket.Write(ctx, websocket.MessageText, payload) != nil {
		return reasonFailed
	}

	if reason := request.accept(ctx, desktop, offer.Remote); reason != "" {
		return reason
	}

	return r.serve(ctx, desktop, request.leaseStream)
}

func (request recoveryRequest) accept(ctx context.Context, desktop *peer.Link, remote string) string {
	raw, reason := request.read(ctx, dialTimeout)
	if reason != "" {
		return reason
	}

	var msg Incoming
	if json.Unmarshal(raw, &msg) != nil || msg.Type != answerType {
		return reasonInvalid
	}

	answer := authentication.Description{Type: answerType, Local: remote, Remote: request.local, SDP: msg.SDP, Signature: msg.Signature}
	if desktop.Accept(ctx, answer) != nil || ctx.Err() != nil {
		return reasonInvalid
	}

	return ""
}

func (wire leaseStream) read(ctx context.Context, timeout time.Duration) ([]byte, string) {
	wait, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	kind, payload, err := wire.socket.Read(wait)
	if err != nil {
		return nil, closeReason(err)
	}

	if kind != websocket.MessageText || wait.Err() != nil || !wire.flow.Receive(payload) {
		return nil, reasonInvalid
	}

	return payload, ""
}

// OS側の終了でも仲介側の失効でも、次の受付より先に中継と読み取りを終了する。
func (r *Recovery) serve(ctx context.Context, desktop *peer.Link, wire leaseStream) string {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer func() { cancel(); desktop.Close(); workers.Wait() }()
	workers.Go(func() {
		defer cancel()
		r.Serve(ctx, desktop)
	})
	notices := make(chan string)
	workers.Go(func() { defer close(notices); wire.readLeases(ctx, notices) })

	// 仲介先に通知されないローカルの許可撤回は、通知が途切れても検出する。
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return reasonFailed
		case reason, ok := <-notices:
			if !ok {
				return reasonFailed
			}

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

func (wire leaseStream) readLeases(ctx context.Context, notices chan<- string) {
	for {
		payload, reason := wire.read(ctx, session.LeaseDuration)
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
