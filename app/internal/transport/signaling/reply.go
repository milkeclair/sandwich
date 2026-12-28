package signaling

import (
	"context"
	"encoding/json"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
)

type response struct {
	purpose     authentication.Purpose
	description authentication.Description
}

type recoveryRoute struct {
	answer func(context.Context, authentication.Description) (*peer.Link, authentication.Description, error)
	view   func(string, *peer.Link)
}

func (c *Client) routeFor(purpose authentication.Purpose) (recoveryRoute, bool) {
	switch purpose {
	case authentication.RDP:
		return recoveryRoute{answer: c.AnswerRDP, view: c.ViewRDP}, true
	case authentication.VNC:
		return recoveryRoute{answer: c.AnswerVNC, view: c.ViewVNC}, true
	case authentication.PhysicalSignIn:
		return recoveryRoute{answer: c.AnswerPhysicalSignIn, view: c.ViewPhysicalSignIn}, true
	case authentication.Desktop:
	}

	return recoveryRoute{}, false
}

func (c *Client) respond(ctx context.Context, wire transport, offer response) string {
	route, valid := c.routeFor(offer.purpose)
	if !valid {
		return reasonInvalid
	}

	if route.answer == nil || route.view == nil {
		return reasonUnsupported
	}

	desktop, answer, err := route.answer(ctx, offer.description)
	if err != nil || desktop == nil {
		return reasonInvalid
	}

	if desktop.Purpose() != offer.purpose {
		desktop.Close()

		return reasonInvalid
	}

	if reason := wire.answer(ctx, answer); reason != "" {
		desktop.Close()

		return reason
	}

	c.renew(wire.link, wire.link.notify)
	go route.view(wire.link.nonce, desktop)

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
