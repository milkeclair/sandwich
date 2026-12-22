package signaling

import (
	"context"
	"encoding/json"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

// Incoming は着信した通信から読み取った照合情報。
type Incoming struct {
	Type       string
	Device     pairing.Device
	Binding    string
	Nonce      string
	SDP        string
	Commitment string
	authentication.Proof
}

// Decision は画面に表示する照合結果。相手の署名は画面を経由させない。
type Decision struct {
	Type      string `json:"type"`
	Known     bool   `json:"known"`
	Automatic bool   `json:"automatic"`
	Compare   bool   `json:"compare"`
	Code      string `json:"code"`
	Ready     bool   `json:"ready"`
}

func (c *Client) incoming(ctx context.Context, link *connection, socket *websocket.Conn, flow *session.Exchange, raw []byte) (string, string) {
	var msg Incoming
	if c.Inspect == nil || json.Unmarshal(raw, &msg) != nil {
		return "", "invalid"
	}

	if msg.Type == "request" {
		msg.Device.Binding = msg.Binding
		if link.expected != nil && *link.expected != msg.Device {
			return "", "mismatch"
		}

		link.request = checkingRequest
	}

	proof, result, err := c.Inspect(ctx, link.nonce, msg)
	if err != nil || ctx.Err() != nil {
		return "", "invalid"
	}

	if reason := c.unavailable(msg.Type, result); reason != "" {
		return "", rejectIncoming(ctx, socket, flow, reason)
	}

	if msg.Type == "answer" {
		if c.Answer == nil || !c.Answer(link.nonce, msg.SDP) {
			return "", "invalid"
		}

		return "", ""
	}

	if msg.Type == "request" {
		reply, err := json.Marshal(struct {
			Type string `json:"type"`
			authentication.Proof
		}{"hostKey", proof})
		if err != nil || !flow.Send(string(reply)) {
			return "", "invalid"
		}

		if socket.Write(ctx, websocket.MessageText, reply) != nil {
			return "", "failed"
		}

		link.request = deliveredRequest

		return string(raw), ""
	}

	if msg.Type == "checked" && c.Recovery != nil {
		if !result.Ready || !c.canRecover(link) {
			return "", "invalid"
		}

		return "", c.Recovery.receive(ctx, link.nonce, socket, flow)
	}

	if msg.Type == "checked" && result.Ready && c.Start != nil {
		c.begin(link.nonce, true)

		return "", ""
	}

	result.Type = msg.Type

	payload, err := json.Marshal(result)
	if err != nil {
		return "", "invalid"
	}

	return string(payload), ""
}

func (c *Client) unavailable(kind string, result Decision) string {
	if kind == "viewerKey" && !result.Automatic && (c.Recovery != nil || (c.CanApprove != nil && !c.CanApprove())) {
		return "approval_required"
	}

	// 照合中にロックや利用者切り替えが起きる場合がある。
	if kind == "checked" && result.Ready && c.CanShare != nil && !c.CanShare() {
		return "screen_unavailable"
	}

	return ""
}

func rejectIncoming(ctx context.Context, socket *websocket.Conn, flow *session.Exchange, reason string) string {
	payload, _ := json.Marshal(map[string]string{"type": "reject", "reason": reason})
	if !flow.Send(string(payload)) {
		return "invalid"
	}

	if socket.Write(ctx, websocket.MessageText, payload) != nil {
		return "failed"
	}

	// 操作側から既に届いている照合完了を次の承認に進めない。
	_ = socket.Close(websocket.StatusNormalClosure, "")

	return reason
}
