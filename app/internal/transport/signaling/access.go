package signaling

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/cloudflare/cloudflared/token"
)

var client = &http.Client{Timeout: pollTimeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

const (
	pollTimeout   = 60 * time.Second
	loginTimeout  = 3 * time.Minute
	transferLimit = 65536
)

func authorize(ctx context.Context, origin string, open func(string) error) (string, error) {
	target, err := url.Parse(origin)
	if err != nil || target.Scheme != httpsScheme || target.Hostname() == "" || target.Path != "/" || target.User != nil || target.RawQuery != "" || target.Fragment != "" {
		return "", ErrAccess
	}

	info, err := token.GetAppInfo(target)
	if err != nil || info.AppAUD == "" || ctx.Err() != nil {
		return "", ErrAccess
	}

	box, err := token.NewEncrypter()
	if err != nil {
		return "", ErrAccess
	}

	key := box.PublicKey()
	loginURL(target, url.Values{"token": {key}, "aud": {info.AppAUD}})

	if ctx.Err() != nil || open(target.String()) != nil {
		return "", ErrAccess
	}

	return awaitLogin(ctx, box)
}

func awaitLogin(ctx context.Context, box *token.Encrypter) (string, error) {
	key := box.PublicKey()
	wait, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()

	for wait.Err() == nil {
		payload, server, err := poll(wait, key)
		if err != nil {
			return "", ErrAccess
		}

		if len(payload) == 0 {
			select {
			case <-wait.Done():
				return "", ErrAccess
			case <-time.After(time.Second):
			}

			continue
		}

		return openLogin(box, transfer{payload: payload, server: server})
	}

	return "", ErrAccess
}

type transfer struct {
	payload []byte
	server  string
}

func openLogin(box *token.Encrypter, message transfer) (string, error) {
	sealed, err := base64.StdEncoding.DecodeString(string(message.payload))
	if err != nil {
		return "", ErrAccess
	}

	plain, err := box.Decrypt(sealed, message.server)
	if err != nil {
		return "", ErrAccess
	}
	defer clear(plain)

	var result struct {
		App string `json:"app_token"`
	}
	if json.Unmarshal(plain, &result) != nil || result.App == "" || strings.ContainsAny(result.App, "\r\n; ") {
		return "", ErrAccess
	}

	return result.App, nil
}

func poll(ctx context.Context, key string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://login.cloudflareaccess.org/transfer/"+key, nil)
	if err != nil {
		return nil, "", ErrAccess
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", ErrAccess
	}

	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusAccepted, http.StatusNoContent, http.StatusNotFound:
		return nil, "", nil
	case http.StatusOK:
		payload, err := io.ReadAll(io.LimitReader(resp.Body, transferLimit))

		return payload, resp.Header.Get("service-public-key"), err
	default:
		return nil, "", ErrAccess
	}
}

func loginURL(target *url.URL, query url.Values) {
	target.RawQuery = query.Encode()
	query.Set("redirect_url", target.String())
	query.Set("send_org_token", "true")
	query.Set("edge_token_transfer", "true")
	query.Set("close_interstitial", "true")
	target.Path = "/cdn-cgi/access/cli"
	target.RawQuery = query.Encode()
}

func loginRequired(response *http.Response) bool {
	if response.StatusCode != http.StatusFound || response.Request == nil || response.Request.URL == nil {
		return false
	}

	dest, err := url.Parse(response.Header.Get("Location"))
	if err != nil || dest.Scheme != httpsScheme || dest.User != nil || dest.Port() != "" {
		return false
	}

	return strings.HasSuffix(strings.ToLower(dest.Hostname()), ".cloudflareaccess.com") &&
		dest.Path == token.AccessLoginWorkerPath+"/"+response.Request.URL.Hostname()
}
