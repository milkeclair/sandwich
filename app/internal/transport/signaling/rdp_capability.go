package signaling

import "encoding/json"

type confirmation struct {
	Type      string `json:"type"`
	Signature string `json:"signature"`
	RDP       bool   `json:"rdp,omitempty"`
}

// advertiseRDP は通常のデスクトップへの引き継ぎでは標準RDPを提示しない。
func (c *Client) advertiseRDP(link *connection, payload string) string {
	if link.host || len(payload) > messageLimit {
		return payload
	}

	var msg confirmation
	if json.Unmarshal([]byte(payload), &msg) != nil || msg.Type != checkedType {
		return payload
	}

	msg.RDP = !link.desktopOnly && c.AnswerRDP != nil && c.ViewRDP != nil

	encoded, err := json.Marshal(msg)
	if err != nil {
		return payload
	}

	return string(encoded)
}
