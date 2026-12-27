package signaling

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"

	"github.com/coder/websocket"
	"github.com/google/uuid"
)

type challenge struct {
	Permissions bool
	Type        string
	Nonce       string
	Lease       bool
	Version     string
}

// 署名は要求を受け取った通信に直接返す。再試行間で共有する送信待ち行列には入れない。
func (c *Client) register(ctx context.Context, wire transport, path string) (string, string) {
	wait, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()

	msg, failure := wire.challenge(wait)
	if failure != "" {
		return "", failure
	}

	target, host := strings.CutPrefix(path, "/v2/host/")
	if !host || c.SignHost == nil {
		return "", reasonInvalid
	}

	local, reason := c.registerHost(wait, wire, registration{id: target, nonce: msg.Nonce})
	if reason != "" {
		return "", reason
	}

	ready, err := json.Marshal(map[string]string{typeField: "ready", nonceField: local, "version": msg.Version})
	if err != nil {
		return "", reasonInvalid
	}

	c.mu.Lock()
	wire.link.nonce, wire.link.notify = local, wire.notify
	wire.link.permissions = runtime.GOOS == "android" && msg.Permissions
	c.status(wire.link.startup, "listening")
	c.mu.Unlock()

	return string(ready), ""
}

func (wire transport) challenge(wait context.Context) (challenge, string) {
	kind, payload, err := wire.socket.Read(wait)
	if err != nil {
		return challenge{}, closeReason(err)
	}

	var msg challenge
	if kind != websocket.MessageText || !wire.flow.Receive(payload) || json.Unmarshal(payload, &msg) != nil || msg.Type != "challenge" {
		return challenge{}, reasonInvalid
	}

	if !msg.Lease {
		return challenge{}, reasonUnsupported
	}

	return msg, ""
}

type registration struct {
	id, nonce string
}

func (c *Client) registerHost(wait context.Context, wire transport, request registration) (string, string) {
	key, signature, err := c.SignHost(wait, request.id, request.nonce)
	if reason := signatureFailure(wait, err, reasonStorage); reason != "" {
		return "", reason
	}

	var name string
	if c.Nickname != nil {
		name, err = c.Nickname(wait)
		if err != nil {
			return "", reasonStorage
		}
	}

	local := uuid.NewString()

	proof, err := json.Marshal(map[string]any{
		typeField: "proof", nonceField: local, "name": name, "lease": true,
		"key": key, signatureField: signature, "viewerRevocation": true,
	})
	if err != nil || !wire.flow.Send(string(proof)) {
		return "", reasonInvalid
	}

	if wire.socket.Write(wait, websocket.MessageText, proof) != nil {
		return "", reasonFailed
	}

	kind, payload, err := wire.socket.Read(wait)
	if err != nil {
		return "", closeReason(err)
	}

	if kind != websocket.MessageText || !wire.flow.Receive(payload) || wait.Err() != nil {
		return "", reasonInvalid
	}

	return local, ""
}
