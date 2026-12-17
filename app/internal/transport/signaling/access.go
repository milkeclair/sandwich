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

var client = &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func authorize(ctx context.Context, origin string, open func(string) error) (string, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.Path != "/" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", ErrAccess
	}
	info, err := token.GetAppInfo(u)
	if err != nil || info.AppAUD == "" || ctx.Err() != nil {
		return "", ErrAccess
	}
	box, err := token.NewEncrypter()
	if err != nil {
		return "", ErrAccess
	}
	key := box.PublicKey()
	q := url.Values{"token": {key}, "aud": {info.AppAUD}}
	u.RawQuery = q.Encode()
	q.Set("redirect_url", u.String())
	q.Set("send_org_token", "true")
	q.Set("edge_token_transfer", "true")
	q.Set("close_interstitial", "true")
	u.Path = "/cdn-cgi/access/cli"
	u.RawQuery = q.Encode()
	if ctx.Err() != nil || open(u.String()) != nil {
		return "", ErrAccess
	}
	wait, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	for wait.Err() == nil {
		data, server, err := poll(wait, key)
		if err != nil {
			return "", ErrAccess
		}
		if len(data) == 0 {
			select {
			case <-wait.Done():
				return "", ErrAccess
			case <-time.After(time.Second):
			}
			continue
		}
		sealed, err := base64.StdEncoding.DecodeString(string(data))
		if err != nil {
			return "", ErrAccess
		}
		plain, err := box.Decrypt(sealed, server)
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
	return "", ErrAccess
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
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 202, 204, 404:
		return nil, "", nil
	case 200:
		data, err := io.ReadAll(io.LimitReader(resp.Body, 65536))
		return data, resp.Header.Get("service-public-key"), err
	default:
		return nil, "", ErrAccess
	}
}
