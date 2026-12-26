package signaling

import (
	"context"
	"encoding/json"
	"errors"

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

func (o *Owner) receive(ctx context.Context, client *Client, packet packet) (string, string) {
	var msg Incoming
	if json.Unmarshal(packet.payload, &msg) != nil {
		return "", reasonInvalid
	}

	switch msg.Type {
	case offerType:
		return o.offer(ctx, proposal{client: client, packet: packet, msg: msg})
	case "challenge":
		return string(packet.payload), ""
	case "owner":
		msg.Device.Binding = msg.Binding
		if packet.link.expected != nil && *packet.link.expected != msg.Device {
			return "", reasonMismatch
		}

		if !msg.Device.Bound() || msg.Nonce == "" {
			return "", reasonInvalid
		}

		o.Device, o.Nonce = msg.Device, msg.Nonce

		return "", ""
	case "hostKey":
		return o.reveal(ctx, proposal{client: client, packet: packet, msg: msg})
	default:
		return "", reasonInvalid
	}
}

type proposal struct {
	client *Client
	packet packet
	msg    Incoming
}

func (o *Owner) reveal(ctx context.Context, request proposal) (string, string) {
	client, link, msg := request.client, request.packet.link, request.msg
	if client.Reveal == nil || o.Nonce == "" {
		return "", reasonInvalid
	}

	proof, decision, err := client.Reveal(ctx, Verification{Local: link.nonce, Owner: *o, Proof: msg.Proof, Resume: link.expected != nil})
	if errors.Is(err, ErrRegistration) {
		return "", reasonMismatch
	}

	if err != nil || ctx.Err() != nil {
		return "", reasonInvalid
	}

	if reason := request.packet.prove(ctx, "viewerKey", proof); reason != "" {
		return "", reason
	}

	client.mu.Lock()
	link.desktopOnly = decision.DesktopOnly
	client.mu.Unlock()
	decision.Type = msg.Type

	result, err := json.Marshal(struct {
		Owner
		Decision
	}{*o, decision})
	if err != nil {
		return "", reasonInvalid
	}

	return string(result), ""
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

func (link *connection) checkOffer(o *Owner, purpose authentication.Purpose) string {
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

func (o *Owner) offer(ctx context.Context, request proposal) (string, string) {
	client, link, msg := request.client, request.packet.link, request.msg

	purpose := peer.OfferPurpose(msg.SDP)
	if reason := link.checkOffer(o, purpose); reason != "" {
		return "", reason
	}

	if purpose != authentication.Desktop {
		offer := authentication.Description{Type: msg.Type, Local: o.Nonce, Remote: link.nonce, SDP: msg.SDP, Signature: msg.Signature}

		return "", client.respond(ctx, request.packet.transport, response{purpose: purpose, description: offer})
	}

	return string(request.packet.payload), ""
}

type Verification struct {
	Local  string
	Owner  Owner
	Proof  authentication.Proof
	Resume bool
}
