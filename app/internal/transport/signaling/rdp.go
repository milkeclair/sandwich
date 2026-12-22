package signaling

import (
	"context"
	"encoding/json"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/application/session"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
)

func (c *Client) respond(ctx context.Context, link *connection, socket *websocket.Conn, flow *session.Exchange, offer authentication.Description) string {
	if c.AnswerRDP == nil || c.ViewRDP == nil {
		return "unsupported"
	}
	desktop, answer, err := c.AnswerRDP(ctx, offer)
	if err != nil || desktop == nil {
		return "invalid"
	}
	data, err := json.Marshal(map[string]string{"type": answer.Type, "sdp": answer.SDP, "signature": answer.Signature})
	if err != nil || len(data) > messageLimit || answer.Type != "answer" || !flow.Send(string(data)) {
		desktop.Close()
		return "invalid"
	}
	if socket.Write(ctx, websocket.MessageText, data) != nil || ctx.Err() != nil {
		desktop.Close()
		return "failed"
	}
	c.renew(link, link.notify)
	go c.ViewRDP(link.nonce, desktop)
	return ""
}
