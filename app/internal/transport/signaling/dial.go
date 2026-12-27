package signaling

import (
	"context"
	"net/http"
	"strings"

	"github.com/coder/websocket"
)

type dialTarget struct {
	link *connection
	path string
	key  string
}

func (c *Client) dial(ctx context.Context, target dialTarget) (*websocket.Conn, string) {
	origin := strings.TrimSuffix(c.origin, "/")
	headers := http.Header{"Origin": {origin}}
	dial, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()

	if target.link.receiver != nil {
		if failure := c.resume(dial, target.link, headers); failure != "" {
			return nil, failure
		}

		target.path = resumePath
	} else {
		headers.Set("Cookie", "CF_Authorization="+target.key)
	}

	url := "wss://" + strings.TrimPrefix(origin, "https://") + c.socketPath(target.path)
	socket, response, err := websocket.Dial(dial, url, &websocket.DialOptions{
		HTTPHeader: headers,
		HTTPClient: &http.Client{CheckRedirect: client.CheckRedirect, Transport: c.transport},
	})
	// 成功時のストリームは WebSocket が所有し、失敗時だけ診断用の本文が残る。
	if response != nil && response.Body != nil {
		_ = response.Body.Close()
	}

	if err != nil {
		return nil, c.dialFailure(target, response)
	}

	if !c.acceptSocket(response) {
		_ = socket.CloseNow()

		return nil, reasonUnsupported
	}

	return socket, ""
}

func (c *Client) socketPath(path string) string {
	if c.handoff {
		return path + "?handoff=1"
	}

	return path
}

func (c *Client) acceptSocket(response *http.Response) bool {
	return !c.handoff || (response != nil && response.Header.Get("Sandwich-Handoff") == "v1")
}

func (c *Client) dialFailure(target dialTarget, response *http.Response) string {
	link := target.link
	c.mu.Lock()
	defer c.mu.Unlock()

	if response == nil || c.active != link {
		return reasonFailed
	}

	switch response.StatusCode {
	case http.StatusConflict:
		return reasonBusy
	case http.StatusNotFound:
		return reasonUnavailable
	case http.StatusTooManyRequests:
		return link.limited(response)
	}

	code := response.StatusCode
	if code == http.StatusUnauthorized || code == http.StatusForbidden || code/100 == 3 {
		if link.receiver == nil && loginRequired(response) {
			return reasonLogin
		}

		return reasonDenied
	}

	return reasonFailed
}
