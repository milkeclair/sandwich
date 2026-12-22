package signaling

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/coder/websocket"
	"github.com/milkeclair/sandwich/app/internal/security/authentication"
	"github.com/milkeclair/sandwich/app/internal/security/pairing"
	"github.com/milkeclair/sandwich/app/internal/transport/peer"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

// Owner は仲介先から届いた接続先と今回の照合用の乱数。
type Owner struct {
	Device pairing.Device `json:"device"`
	Nonce  string         `json:"nonce"`
}

func (o *Owner) receive(ctx context.Context, client *Client, link *connection, socket *websocket.Conn, flow *session.Exchange, raw []byte) (string, string) {
	var msg Incoming
	if json.Unmarshal(raw, &msg) != nil {
		return "", reasonInvalid
	}

	switch msg.Type {
	case offerType:
		return o.offer(ctx, client, link, socket, flow, msg, string(raw))
	case "challenge":
		return string(raw), ""
	case "owner":
		msg.Device.Binding = msg.Binding
		if link.expected != nil && *link.expected != msg.Device {
			return "", reasonMismatch
		}

		if !msg.Device.Bound() || msg.Nonce == "" {
			return "", reasonInvalid
		}

		o.Device, o.Nonce = msg.Device, msg.Nonce

		return "", ""
	case "hostKey":
		if client.Reveal == nil || o.Nonce == "" {
			return "", reasonInvalid
		}

		proof, decision, err := client.Reveal(ctx, link.nonce, *o, msg.Proof, link.expected != nil)
		if errors.Is(err, ErrRegistration) {
			return "", reasonMismatch
		}

		if err != nil || ctx.Err() != nil {
			return "", reasonInvalid
		}

		reply, err := json.Marshal(struct {
			Type string `json:"type"`
			authentication.Proof
		}{"viewerKey", proof})
		if err != nil || !flow.Send(string(reply)) {
			return "", reasonInvalid
		}

		if socket.Write(ctx, websocket.MessageText, reply) != nil {
			return "", reasonFailed
		}

		decision.Type = msg.Type

		result, err := json.Marshal(struct {
			Owner
			Decision
		}{*o, decision})
		if err != nil {
			return "", reasonInvalid
		}

		return string(result), ""
	default:
		return "", reasonInvalid
	}
}

func (link *connection) permits(payload string) bool {
	if link.host {
		return session.HostCommand(payload)
	}

	var msg struct{ Type, Nonce string }
	if json.Unmarshal([]byte(payload), &msg) != nil {
		return false
	}

	switch msg.Type {
	case "proof":
		return link.nonce != "" && msg.Nonce == link.nonce
	case checkedType, answerType:
		return true
	default:
		return false
	}
}

func (o *Owner) checkOffer(link *connection, purpose authentication.Purpose) string {
	if !link.desktopOnly {
		return ""
	}

	if link.expected == nil || !link.expected.Bound() || *link.expected != o.Device {
		return reasonInvalid
	}

	if purpose == authentication.VNC || purpose == authentication.RDP {
		return reasonBusy
	}

	return ""
}

func (o *Owner) offer(ctx context.Context, client *Client, link *connection, socket *websocket.Conn, flow *session.Exchange, msg Incoming, raw string) (string, string) {
	purpose := peer.OfferPurpose(msg.SDP)
	if reason := o.checkOffer(link, purpose); reason != "" {
		return "", reason
	}

	if purpose != authentication.Desktop {
		offer := authentication.Description{Type: msg.Type, Local: o.Nonce, Remote: link.nonce, SDP: msg.SDP, Signature: msg.Signature}

		return "", client.respond(ctx, link, socket, flow, offer, purpose)
	}

	return raw, ""
}
