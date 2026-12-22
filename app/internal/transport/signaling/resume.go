package signaling

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/milkeclair/sandwich/app/internal/security/pairing"
)

const resumePath = "/v2/resume"

// Receiver は端末鍵を通信層に渡さず、受信再開の要求にだけ署名する。
type Receiver struct {
	Device pairing.Device
	Sign   func(context.Context, string) (string, error)
}

func (c *Client) prepare(ctx context.Context, link *connection, path string) error {
	if !link.host || link.receiver != nil || link.verify || c.Receiver == nil {
		return nil
	}

	receiver, err := c.Receiver(ctx)
	if err != nil || receiver == nil {
		return err
	}

	if _, err := receiver.Device.PublicKey(); err != nil || path != "/v2/host/"+receiver.Device.ID || receiver.Sign == nil {
		return ErrAccess
	}

	link.receiver = receiver

	return nil
}

func (c *Client) resume(ctx context.Context, link *connection, headers http.Header) string {
	receiver := link.receiver

	target, err := url.Parse(c.origin)
	if err != nil || target.Scheme != "https" || target.Hostname() == "" || target.User != nil || c.origin != "https://"+target.Host+"/" {
		return "denied"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(c.origin, "/")+resumePath, nil)
	if err != nil {
		return "denied"
	}

	headers.Set("X-Device-Key", receiver.Device.Key)
	req.Header = headers.Clone()
	httpClient := &http.Client{CheckRedirect: client.CheckRedirect, Transport: c.transport}

	response, err := httpClient.Do(req)
	if err != nil {
		return "failed"
	}

	defer func() { _ = response.Body.Close() }()

	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusRequestTimeout:
		return "failed"
	case http.StatusTooManyRequests:
		return link.limited(response)
	default:
		if response.StatusCode >= http.StatusInternalServerError {
			return "failed"
		}

		return "denied"
	}

	const limit = 256
	var challenge struct{ Nonce string }

	payload, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return "failed"
	}

	if len(payload) > limit || json.Unmarshal(payload, &challenge) != nil {
		return "denied"
	}

	signature, err := receiver.Sign(ctx, challenge.Nonce)
	if reason := signatureFailure(ctx, err, "denied"); reason != "" {
		return reason
	}

	headers.Set("X-Device-Nonce", challenge.Nonce)
	headers.Set("X-Device-Signature", signature)

	return ""
}
