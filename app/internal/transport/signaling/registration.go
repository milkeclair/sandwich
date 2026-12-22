package signaling

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	"github.com/milkeclair/sandwich/app/internal/transport/session"
)

type challenge struct {
	Type    string
	Nonce   string
	Lease   bool
	Version string
}

// 署名は要求を受け取った通信に直接返す。再試行間で共有する送信待ち行列には入れない。
func (c *Client) register(ctx context.Context, socket *websocket.Conn, flow *session.Exchange, path string, link *connection, notify func(string, string)) (string, string) {
	wait, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()

	kind, payload, err := socket.Read(wait)
	if err != nil {
		return "", closeReason(err)
	}

	var msg challenge
	if kind != websocket.MessageText || !flow.Receive(payload) || json.Unmarshal(payload, &msg) != nil || msg.Type != "challenge" {
		return "", reasonInvalid
	}

	if !msg.Lease {
		return "", "unsupported"
	}

	id, host := strings.CutPrefix(path, "/v2/host/")
	if !host || c.SignHost == nil {
		return "", reasonInvalid
	}

	key, signature, err := c.SignHost(wait, id, msg.Nonce)
	if reason := signatureFailure(wait, err, reasonStorage); reason != "" {
		return "", reason
	}

	local := uuid.NewString()

	proof, err := json.Marshal(map[string]any{
		typeField: "proof", nonceField: local, "name": link.name, "lease": true,
		"key": key, signatureField: signature, "viewerRevocation": true,
	})
	if err != nil || !flow.Send(string(proof)) {
		return "", reasonInvalid
	}

	if socket.Write(wait, websocket.MessageText, proof) != nil {
		return "", reasonFailed
	}

	kind, payload, err = socket.Read(wait)
	if err != nil {
		return "", closeReason(err)
	}

	if kind != websocket.MessageText || !flow.Receive(payload) || wait.Err() != nil {
		return "", reasonInvalid
	}

	ready, err := json.Marshal(map[string]string{typeField: "ready", nonceField: local, "version": msg.Version})
	if err != nil {
		return "", reasonInvalid
	}

	c.mu.Lock()
	link.nonce, link.notify = local, notify
	c.status(link.startup, "listening")
	c.mu.Unlock()

	return string(ready), ""
}
