package signaling

import "encoding/json"

// SendOffer は署名を待つ間に受付が切り替わっていたら送信しない。
func (c *Client) SendOffer(local, sdp, signature string) bool {
	data, err := json.Marshal(map[string]string{"type": "offer", "sdp": sdp, "signature": signature})
	if err != nil || len(data) > messageLimit {
		return false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	link := c.active
	if link == nil || !link.host || local == "" || link.nonce != local {
		return false
	}

	select {
	case link.out <- string(data):
		return true
	default:
		return false
	}
}
