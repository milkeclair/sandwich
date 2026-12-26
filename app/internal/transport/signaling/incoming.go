package signaling

import (
	"context"
	"encoding/json"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

type identification struct {
	Device  pairing.Device
	Binding string
	Nonce   string
}

// Incoming は着信した通信から読み取った照合情報。
type Incoming struct {
	identification
	Type       string
	SDP        string
	Commitment string
	authentication.Proof
}

type approval struct {
	Known       bool `json:"known"`
	Automatic   bool `json:"automatic"`
	DesktopOnly bool `json:"-"`
}

// Decision は画面に表示する照合結果。相手の署名は画面を経由させない。
type Decision struct {
	approval
	Type    string `json:"type"`
	Compare bool   `json:"compare"`
	Code    string `json:"code"`
	Ready   bool   `json:"ready"`
}

func (c *Client) incoming(ctx context.Context, packet packet) (string, string) {
	link := packet.link

	var msg Incoming
	if c.Inspect == nil || json.Unmarshal(packet.payload, &msg) != nil {
		return "", reasonInvalid
	}

	if msg.Type == "request" {
		msg.Device.Binding = msg.Binding
		if link.expected != nil && *link.expected != msg.Device {
			return "", reasonMismatch
		}

		link.request = checkingRequest
	}

	proof, result, err := c.Inspect(ctx, link.nonce, msg)
	if err != nil || ctx.Err() != nil {
		return "", reasonInvalid
	}

	check := inspection{message: msg, proof: proof, result: result}
	if msg.Type == checkedType && result.Ready {
		check.recovery = c.recoveryFor(ctx, packet)
	}

	access := availability{automatic: result.Automatic, ready: result.Ready, rdp: check.recovery == c.AutomaticRDP && check.recovery != nil}
	if reason := c.unavailable(msg.Type, access); reason != "" {
		return "", packet.reject(ctx, reason)
	}

	return c.deliver(ctx, packet, check)
}

type inspection struct {
	message  Incoming
	proof    authentication.Proof
	result   Decision
	recovery *Recovery
}

func (c *Client) deliver(ctx context.Context, packet packet, check inspection) (string, string) {
	link, msg := packet.link, check.message

	if msg.Type == answerType {
		if c.Answer == nil || !c.Answer(link.nonce, msg.SDP) {
			return "", reasonInvalid
		}

		return "", ""
	}

	if msg.Type == "request" {
		if reason := packet.prove(ctx, "hostKey", check.proof); reason != "" {
			return "", reason
		}

		link.request = deliveredRequest

		return string(packet.payload), ""
	}

	check.result.Type = msg.Type

	return c.decision(ctx, packet.transport, check)
}

func (c *Client) decision(ctx context.Context, wire transport, check inspection) (string, string) {
	link, result, recovery := wire.link, check.result, check.recovery

	if result.Type == checkedType && recovery != nil {
		if !result.Ready || !c.canRecover(link, recovery) {
			return "", reasonInvalid
		}

		return "", recovery.receive(ctx, recoveryRequest{local: link.nonce, socket: wire.socket, flow: wire.flow})
	}

	if result.Type == checkedType && result.Ready && c.Start != nil {
		c.begin(link.nonce, result.Ready)

		return "", ""
	}

	payload, err := json.Marshal(result)
	if err != nil {
		return "", reasonInvalid
	}

	return string(payload), ""
}

type availability struct{ automatic, ready, rdp bool }

func (c *Client) unavailable(kind string, access availability) string {
	if kind == "viewerKey" && !access.automatic && (c.Recovery != nil || (c.CanApprove != nil && !c.CanApprove())) {
		return reasonApproval
	}

	// 通常の共有は現地の承認を待てるが、復旧受付ではこの要求を終了する。
	if kind == checkedType && c.Recovery != nil && !access.ready {
		return reasonApproval
	}

	// 照合中にロックや利用者切り替えが起きる場合がある。
	if kind == checkedType && access.ready && !access.rdp && c.CanShare != nil && !c.CanShare() {
		return "screen_unavailable"
	}

	return ""
}

func (wire transport) reject(ctx context.Context, reason string) string {
	payload, _ := json.Marshal(map[string]string{typeField: "reject", "reason": reason})
	if !wire.flow.Send(string(payload)) {
		return reasonInvalid
	}

	if wire.socket.Write(ctx, websocket.MessageText, payload) != nil {
		return reasonFailed
	}

	// 操作側から既に届いている照合完了を次の承認に進めない。
	_ = wire.socket.Close(websocket.StatusNormalClosure, "")

	return reason
}

func (wire transport) prove(ctx context.Context, kind string, proof authentication.Proof) string {
	reply, err := json.Marshal(struct {
		Type string `json:"type"`
		authentication.Proof
	}{kind, proof})
	if err != nil || !wire.flow.Send(string(reply)) {
		return reasonInvalid
	}

	if wire.socket.Write(ctx, websocket.MessageText, reply) != nil {
		return reasonFailed
	}

	return ""
}
