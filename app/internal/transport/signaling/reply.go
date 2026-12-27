package signaling

import (
	"context"
	"encoding/json"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

type response struct {
	purpose     authentication.Purpose
	description authentication.Description
}

func (c *Client) respond(ctx context.Context, wire transport, offer response) string {
	purpose := offer.purpose

	respond, view := c.AnswerRDP, c.ViewRDP

	switch purpose {
	case authentication.RDP:
	case authentication.VNC:
		respond, view = c.AnswerVNC, c.ViewVNC
	case authentication.PhysicalSignIn:
		respond, view = c.AnswerPhysicalSignIn, c.ViewPhysicalSignIn
	default:
		return reasonInvalid
	}

	if respond == nil || view == nil {
		return reasonUnsupported
	}

	desktop, answer, err := respond(ctx, offer.description)
	if err != nil || desktop == nil {
		return reasonInvalid
	}

	if desktop.Purpose() != purpose {
		desktop.Close()

		return reasonInvalid
	}

	if reason := wire.answer(ctx, answer); reason != "" {
		desktop.Close()

		return reason
	}

	c.renew(wire.link, wire.link.notify)
	go view(wire.link.nonce, desktop)

	return ""
}

func (wire transport) answer(ctx context.Context, answer authentication.Description) string {
	payload, err := json.Marshal(map[string]string{typeField: answer.Type, sdpField: answer.SDP, signatureField: answer.Signature})
	if err != nil || len(payload) > messageLimit || answer.Type != answerType || !wire.flow.Send(string(payload)) {
		return reasonInvalid
	}

	if wire.socket.Write(ctx, websocket.MessageText, payload) != nil || ctx.Err() != nil {
		return reasonFailed
	}

	return ""
}
