package signaling

import (
	"context"
	"encoding/json"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/application/session"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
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
	if json.Unmarshal(raw, &msg) != nil {
		return "", "invalid"
	}
	if c.Inspect == nil {
		return "", "invalid"
	}
	if msg.Type == "request" {
		msg.Device.Binding = msg.Binding
		if link.expected != nil && *link.expected != msg.Device {
			return "", "mismatch"
		}
	}
	proof, result, err := c.Inspect(ctx, link.nonce, msg)
	if err != nil || ctx.Err() != nil {
		return "", "invalid"
	}
	if msg.Type == "viewerKey" && !result.Automatic && c.CanApprove != nil && !c.CanApprove() {
		const reject = `{"type":"reject","reason":"approval_required"}`
		if !flow.Send(reject) {
			return "", "invalid"
		}
		if socket.Write(ctx, websocket.MessageText, []byte(reject)) != nil {
			return "", "failed"
		}
		// 操作側から既に届いている照合完了を次の承認に進めない。
		_ = socket.Close(websocket.StatusNormalClosure, "")
		return "", "approval_required"
	}
	if msg.Type == "answer" {
		if c.Answer == nil || !c.Answer(link.nonce, msg.SDP) {
			return "", "invalid"
		}
		return "", ""
	}
	if msg.Type == "request" {
		link.incoming = true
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
		return string(raw), ""
	}
	if msg.Type == "checked" && result.Ready && c.Start != nil {
		c.Begin(link.nonce)
		return "", ""
	}
	result.Type = msg.Type
	data, err := json.Marshal(result)
	if err != nil {
		return "", "invalid"
	}
	return string(data), ""
}
