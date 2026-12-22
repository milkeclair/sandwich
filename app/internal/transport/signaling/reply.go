package signaling

import (
	"context"
	"encoding/json"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

func (c *Client) respond(ctx context.Context, link *connection, socket *websocket.Conn, flow *session.Exchange, offer authentication.Description, purpose authentication.Purpose) string {
	respond, view := c.AnswerRDP, c.ViewRDP
	if purpose == authentication.VNC {
		respond, view = c.AnswerVNC, c.ViewVNC
	} else if purpose != authentication.RDP {
		return reasonInvalid
	}

	if respond == nil || view == nil {
		return "unsupported"
	}

	desktop, answer, err := respond(ctx, offer)
	if err != nil || desktop == nil {
		return reasonInvalid
	}

	if desktop.Purpose() != purpose {
		desktop.Close()

		return reasonInvalid
	}

	payload, err := json.Marshal(map[string]string{typeField: answer.Type, sdpField: answer.SDP, signatureField: answer.Signature})
	if err != nil || len(payload) > messageLimit || answer.Type != answerType || !flow.Send(string(payload)) {
		desktop.Close()

		return reasonInvalid
	}

	if socket.Write(ctx, websocket.MessageText, payload) != nil || ctx.Err() != nil {
		desktop.Close()

		return reasonFailed
	}

	c.renew(link, link.notify)
	go view(link.nonce, desktop)

	return ""
}
